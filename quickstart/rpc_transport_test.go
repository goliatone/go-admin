package quickstart

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/admin"
	auth "github.com/goliatone/go-auth"
	"github.com/goliatone/go-command"
	cmdrpc "github.com/goliatone/go-command/rpc"
	router "github.com/goliatone/go-router"
)

type quickstartRPCDispatchMessage struct{}

func (quickstartRPCDispatchMessage) Type() string { return "quickstart.rpc.dispatch.test" }

type rpcTestAuthenticator struct {
	calls int
}

func (a *rpcTestAuthenticator) Wrap(ctx router.Context) error {
	if ctx == nil {
		return nil
	}
	a.calls++
	ctx.SetContext(auth.WithActorContext(ctx.Context(), &auth.ActorContext{
		ActorID:        "rpc-user",
		Subject:        "rpc-user",
		TenantID:       "tenant-1",
		OrganizationID: "org-1",
	}))
	return nil
}

func (a *rpcTestAuthenticator) WrapHandler(handler router.HandlerFunc) router.HandlerFunc {
	if handler == nil {
		handler = func(c router.Context) error { return nil }
	}
	return func(c router.Context) error {
		a.calls++
		if c != nil {
			c.SetContext(auth.WithActorContext(c.Context(), &auth.ActorContext{
				ActorID:        "rpc-user",
				Subject:        "rpc-user",
				TenantID:       "tenant-1",
				OrganizationID: "org-1",
			}))
		}
		return handler(c)
	}
}

type rpcTestAuthorizer struct {
	allow map[string]bool
}

func (a rpcTestAuthorizer) Can(_ context.Context, action string, resource string) bool {
	if a.allow == nil {
		return false
	}
	if a.allow[action] {
		return true
	}
	return a.allow[action+"|"+resource]
}

func TestNewAdminWithoutRPCTransportDoesNotMountRPCRoutes(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	cfg.AuthConfig = &admin.AuthConfig{AllowUnauthenticatedRoutes: true}
	adm, _, err := NewAdmin(cfg, AdapterHooks{})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}

	server := router.NewFiberAdapter()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}

	invokePath := path.Join(adm.AdminAPIBasePath(), "rpc")
	endpointsPath := path.Join(invokePath, "endpoints")
	if hasRoute(server.Router().Routes(), router.POST, invokePath) {
		t.Fatalf("did not expect rpc invoke route %q", invokePath)
	}
	if hasRoute(server.Router().Routes(), router.GET, endpointsPath) {
		t.Fatalf("did not expect rpc discovery route %q", endpointsPath)
	}
}

func TestWithRPCTransportRequiresAuthenticatorByDefaultAtInitialize(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(cfg, AdapterHooks{}, WithRPCTransport(RPCTransportConfig{Enabled: true}))
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	server := router.NewFiberAdapter()
	err = adm.Initialize(server.Router())
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "authenticator") {
		t.Fatalf("expected authenticator startup failure during initialize, got %v", err)
	}
}

func TestWithRPCTransportAllowsAuthConfiguredAfterNewAdmin(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	authn := &rpcTestAuthenticator{}
	cfg := NewAdminConfig("/admin", "Admin", "en")
	cfg.AuthConfig = &admin.AuthConfig{AllowUnauthenticatedRoutes: true}
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithRPCTransport(RPCTransportConfig{Enabled: true}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	adm.WithAuth(authn, nil)
	adm.WithAuthorizer(rpcTestAuthorizer{allow: map[string]bool{
		"admin.commands.dispatch|commands": true,
	}})

	server := router.NewFiberAdapter()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}

	invokePath := path.Join(adm.AdminAPIBasePath(), "rpc")
	if !hasRoute(server.Router().Routes(), router.POST, invokePath) {
		t.Fatalf("expected rpc invoke route %q", invokePath)
	}
}

func TestWithRPCTransportMountsInvokeRouteAndHidesDiscoveryByDefault(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	authn := &rpcTestAuthenticator{}
	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithAdminDependencies(admin.Dependencies{
			Authenticator: authn,
			Authorizer: rpcTestAuthorizer{allow: map[string]bool{
				"admin.commands.dispatch|commands": true,
			}},
		}),
		WithRPCTransport(RPCTransportConfig{Enabled: true}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	server := router.NewFiberAdapter()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}

	invokePath := path.Join(adm.AdminAPIBasePath(), "rpc")
	endpointsPath := path.Join(invokePath, "endpoints")
	if !hasRoute(server.Router().Routes(), router.POST, invokePath) {
		t.Fatalf("expected rpc invoke route %q", invokePath)
	}
	if hasRoute(server.Router().Routes(), router.GET, endpointsPath) {
		t.Fatalf("did not expect rpc discovery route by default: %q", endpointsPath)
	}

	resp := testFiberRequest(t, server.WrappedRouter(), http.MethodPost, invokePath, `{"method":"admin.commands.dispatch","params":{"data":{"name":"missing"}}}`)
	defer closeResponseBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected invoke response status 200, got %d", resp.StatusCode)
	}
	if authn.calls == 0 {
		t.Fatalf("expected authenticator middleware to run for invoke route")
	}
}

func TestWithRPCTransportMountsThroughHostAdminRouter(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	authn := &rpcTestAuthenticator{}
	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithAdminDependencies(admin.Dependencies{
			Authenticator: authn,
			Authorizer: rpcTestAuthorizer{allow: map[string]bool{
				"admin.commands.dispatch|commands": true,
			}},
		}),
		WithRPCTransport(RPCTransportConfig{Enabled: true}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	server := router.NewFiberAdapter()
	host := NewHostRouter(server.Router(), cfg)
	if err := adm.Initialize(host.Admin()); err != nil {
		t.Fatalf("initialize admin with host admin router: %v", err)
	}

	invokePath := path.Join(adm.AdminAPIBasePath(), "rpc")
	if !hasRoute(server.Router().Routes(), router.POST, invokePath) {
		t.Fatalf("expected rpc invoke route %q", invokePath)
	}

	resp := testFiberRequest(t, server.WrappedRouter(), http.MethodPost, invokePath, `{"method":"admin.commands.dispatch","params":{"data":{"name":"missing"}}}`)
	defer closeResponseBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected invoke response status 200, got %d", resp.StatusCode)
	}
	if authn.calls == 0 {
		t.Fatalf("expected authenticator middleware to run for host-mounted invoke route")
	}
}

type rpcTransportUnderlyingRouterStub struct {
	underlying any
}

func (s rpcTransportUnderlyingRouterStub) UnderlyingRouter() any {
	return s.underlying
}

type rpcTransportLoopingUnderlyingRouterStub struct{}

func (rpcTransportLoopingUnderlyingRouterStub) UnderlyingRouter() any {
	return rpcTransportLoopingUnderlyingRouterStub{}
}

func TestResolveRPCFiberRouterSupportsUnderlyingRouterWrappers(t *testing.T) {
	fiberServer := router.NewFiberAdapter()
	if rt := resolveRPCFiberRouter(rpcTransportUnderlyingRouterStub{underlying: fiberServer.Router()}); rt == nil {
		t.Fatalf("expected wrapped Fiber router to resolve")
	}

	httpServer := router.NewHTTPServer()
	if rt := resolveRPCFiberRouter(rpcTransportUnderlyingRouterStub{underlying: httpServer.Router()}); rt != nil {
		t.Fatalf("expected wrapped HTTP router not to resolve as Fiber router")
	}

	if rt := resolveRPCFiberRouter(rpcTransportLoopingUnderlyingRouterStub{}); rt != nil {
		t.Fatalf("expected looping underlying router wrapper not to resolve")
	}
}

func TestWithRPCTransportCanEnableDiscoveryRoute(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithAdminDependencies(admin.Dependencies{
			Authenticator: &rpcTestAuthenticator{},
			Authorizer: rpcTestAuthorizer{allow: map[string]bool{
				"admin.commands.read|commands": true,
			}},
		}),
		WithRPCTransport(RPCTransportConfig{
			Enabled:          true,
			DiscoveryEnabled: true,
		}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	server := router.NewFiberAdapter()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}
	invokePath := path.Join(adm.AdminAPIBasePath(), "rpc")
	endpointsPath := path.Join(invokePath, "endpoints")
	if !hasRoute(server.Router().Routes(), router.GET, endpointsPath) {
		t.Fatalf("expected rpc endpoints route %q", endpointsPath)
	}
}

func TestWithRPCTransportCanExplicitlyAllowUnauthenticatedRoutes(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	cfg.AuthConfig = &admin.AuthConfig{AllowUnauthenticatedRoutes: true}
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithRPCTransport(RPCTransportConfig{
			Enabled:              true,
			AllowUnauthenticated: true,
			CommandRules: map[string]admin.RPCCommandRule{
				"rpc.transport.public": {AllowUnauthenticated: true},
			},
		}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	server := router.NewFiberAdapter()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}

	invokePath := path.Join(adm.AdminAPIBasePath(), "rpc")
	if !hasRoute(server.Router().Routes(), router.POST, invokePath) {
		t.Fatalf("expected rpc invoke route %q", invokePath)
	}
}

func TestWithRPCTransportRejectsUnauthenticatedModeWithoutExplicitAnonymousRule(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	_, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithRPCTransport(RPCTransportConfig{
			Enabled:              true,
			AllowUnauthenticated: true,
			CommandRules: map[string]admin.RPCCommandRule{
				"rpc.transport.private": {Permission: "admin.rpc.private"},
			},
		}),
	)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "allow_unauthenticated") {
		t.Fatalf("expected explicit anonymous rule config failure, got %v", err)
	}
}

func TestWithRPCTransportRejectsUnauthenticatedDiscovery(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	cfg.AuthConfig = &admin.AuthConfig{AllowUnauthenticatedRoutes: true}
	_, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithRPCTransport(RPCTransportConfig{
			Enabled:              true,
			AllowUnauthenticated: true,
			DiscoveryEnabled:     true,
			CommandRules: map[string]admin.RPCCommandRule{
				"rpc.transport.public": {AllowUnauthenticated: true},
			},
		}),
	)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "discovery") {
		t.Fatalf("expected unauthenticated discovery config failure, got %v", err)
	}
}

func TestWithRPCTransportFailsForHTTPRouter(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithAdminDependencies(admin.Dependencies{
			Authenticator: &rpcTestAuthenticator{},
		}),
		WithRPCTransport(RPCTransportConfig{Enabled: true}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	server := router.NewHTTPServer()
	err = adm.Initialize(server.Router())
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "fiber") {
		t.Fatalf("expected fiber startup error, got %v", err)
	}
}

func TestWithRPCTransportFailsForHTTPHostAdminRouter(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithAdminDependencies(admin.Dependencies{
			Authenticator: &rpcTestAuthenticator{},
		}),
		WithRPCTransport(RPCTransportConfig{Enabled: true}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	server := router.NewHTTPServer()
	host := NewHostRouter(server.Router(), cfg)
	err = adm.Initialize(host.Admin())
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "fiber") {
		t.Fatalf("expected fiber startup error, got %v", err)
	}
}

func TestWithRPCTransportAppliesCommandRulesAndPolicyHook(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })

	hookCalls := 0
	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(
		cfg,
		AdapterHooks{},
		WithAdminDependencies(admin.Dependencies{
			Authenticator: &rpcTestAuthenticator{},
			Authorizer: rpcTestAuthorizer{allow: map[string]bool{
				"admin.commands.dispatch|commands": true,
				"admin.rpc.custom|commands":        true,
			}},
		}),
		WithRPCTransport(RPCTransportConfig{
			Enabled: true,
			CommandRules: map[string]admin.RPCCommandRule{
				"rpc.transport.test": {Permission: "admin.rpc.custom"},
			},
			Authorize: func(_ context.Context, input admin.RPCCommandPolicyInput) error {
				hookCalls++
				if input.CommandName != "rpc.transport.test" {
					t.Fatalf("unexpected command name %q", input.CommandName)
				}
				return nil
			},
		}),
	)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}

	bus := adm.Commands()
	if bus == nil {
		t.Fatalf("expected command bus")
	}
	if _, err = admin.RegisterCommand(bus, command.CommandFunc[quickstartRPCDispatchMessage](func(_ context.Context, _ quickstartRPCDispatchMessage) error {
		return nil
	})); err != nil {
		t.Fatalf("register command: %v", err)
	}
	if err = admin.RegisterMessageFactory(bus, "rpc.transport.test", func(payload map[string]any, ids []string) (quickstartRPCDispatchMessage, error) {
		_, _ = payload, ids
		return quickstartRPCDispatchMessage{}, nil
	}); err != nil {
		t.Fatalf("register message factory: %v", err)
	}

	ctx := auth.WithActorContext(context.Background(), &auth.ActorContext{ActorID: "rpc-user", Subject: "rpc-user", TenantID: "tenant-1", OrganizationID: "org-1"})
	result, err := adm.RPCServer().Invoke(ctx, admin.RPCMethodCommandDispatch, &cmdrpc.RequestEnvelope[admin.RPCCommandDispatchRequest]{
		Data: admin.RPCCommandDispatchRequest{Name: "rpc.transport.test"},
	})
	if err != nil {
		t.Fatalf("invoke rpc dispatch: %v", err)
	}
	if hookCalls == 0 {
		t.Fatalf("expected policy hook to run")
	}
	resp, ok := result.(cmdrpc.ResponseEnvelope[admin.RPCCommandDispatchResponse])
	if !ok || !resp.Data.Receipt.Accepted {
		t.Fatalf("expected accepted dispatch response, got %#v", result)
	}
}

func hasRoute(routes []router.RouteDefinition, method router.HTTPMethod, path string) bool {
	for _, route := range routes {
		if route.Method == method && route.Path == path {
			return true
		}
	}
	return false
}

func testFiberRequest(t *testing.T, app interface {
	Test(req *http.Request, msTimeout ...int) (*http.Response, error)
}, method, target, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request failed: %v", err)
	}
	return resp
}

// Route diagnostics must not finalize registration: hosts may still add routes
// after admin initialization, before starting their own Fiber adapter.
func TestRPCTransportRegistrationSnapshotLifecycle(t *testing.T) {
	t.Run("fiber2", func(t *testing.T) { assertRPCSnapshotLifecycle(t, router.NewFiberAdapter()) })
	t.Run("fiber3", func(t *testing.T) { assertRPCSnapshotLifecycle(t, router.NewFiberV3Adapter()) })
}

func assertRPCSnapshotLifecycle[T any](t *testing.T, server router.Server[T]) {
	t.Helper()
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })
	cfg := NewAdminConfig("/admin", "Admin", "en")
	adm, _, err := NewAdmin(cfg, AdapterHooks{},
		WithAdminDependencies(admin.Dependencies{Authenticator: &rpcTestAuthenticator{}, Authorizer: rpcTestAuthorizer{}}),
		WithRPCTransport(RPCTransportConfig{Enabled: true}))
	if err != nil {
		t.Fatal(err)
	}
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatal(err)
	}
	inspector := requireTestValue[router.RegistrationInspector](t, server.Router(), "router.RegistrationInspector")
	before := inspector.RegistrationSnapshot()
	for range 3 {
		snapshot := inspector.RegistrationSnapshot()
		if snapshot.State != router.RegistrationCollecting || snapshot.Revision != before.Revision {
			t.Fatalf("snapshot read mutated registration: state=%s revision=%d, before=%d", snapshot.State, snapshot.Revision, before.Revision)
		}
	}
	server.Router().Get("/late-rpc-host-route", func(c router.Context) error { return c.SendStatus(204) })
	server.WrappedRouter()
	after := inspector.RegistrationSnapshot()
	if after.State != router.RegistrationSealed {
		t.Fatalf("state=%s, want sealed", after.State)
	}
	invoke := path.Join(adm.AdminAPIBasePath(), "rpc")
	for _, route := range []struct {
		method router.HTTPMethod
		path   string
	}{{router.GET, "/late-rpc-host-route"}, {router.POST, invoke}} {
		if !hasRoute(after.MountedRoutes, route.method, route.path) {
			t.Fatalf("missing physical route %s %s", route.method, route.path)
		}
	}
	if hasRoute(after.MountedRoutes, router.GET, path.Join(invoke, "endpoints")) {
		t.Fatal("diagnostics enabled RPC discovery")
	}
}
