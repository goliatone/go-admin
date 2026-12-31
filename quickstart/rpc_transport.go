package quickstart

import (
	"fmt"
	"path"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/goliatone/go-admin/admin"
	cmdrpc "github.com/goliatone/go-command/rpc"
	router "github.com/goliatone/go-router"
	"github.com/goliatone/go-router/rpcfiber"
)

// RPCTransportConfig configures optional RPC transport endpoint mounting.
type RPCTransportConfig struct {
	Enabled bool `json:"enabled,omitempty"`

	// StrictStartup rejects invalid or unverifiable exposure at router finalization.
	StrictStartup bool `json:"strict_startup,omitempty"`

	InvokePath string `json:"invoke_path,omitempty"`

	RequireAuth          bool                           `json:"require_auth,omitempty"`
	AllowUnauthenticated bool                           `json:"allow_unauthenticated,omitempty"`
	DiscoveryEnabled     bool                           `json:"discovery_enabled,omitempty"`
	PermissionMode       admin.RPCCommandPermissionMode `json:"permission_mode,omitempty"`

	CommandRules map[string]admin.RPCCommandRule `json:"command_rules,omitempty"`
	Authorize    admin.RPCCommandPolicyHook      `json:"-"`

	// ErrorMapper opts into structured invocation errors. Use
	// admin.DefaultRPCErrorMapper for safe admin domain classification.
	// Nil retains legacy RPC codes; raw diagnostic causes are always omitted.
	ErrorMapper cmdrpc.ErrorMapper `json:"-"`

	// ErrorObserver receives privileged diagnostic causes without changing public errors.
	// It must not write a response or retain the pooled router context.
	// Nil disables observation; observer panics are contained by the transport.
	ErrorObserver rpcfiber.ErrorObserver `json:"-"`

	MetaExtractor rpcfiber.MetaExtractor    `json:"-"`
	BeforeInvoke  rpcfiber.BeforeInvokeHook `json:"-"`
	AfterInvoke   rpcfiber.AfterInvokeHook  `json:"-"`
}

// WithRPCTransport mounts go-router RPC transport routes for the admin RPC server.
func WithRPCTransport(cfg RPCTransportConfig) AdminOption {
	return func(opts *adminOptions) {
		if opts == nil {
			return
		}
		opts.rpcTransportConfig = cfg
		opts.rpcTransportConfigSet = true
	}
}

func applyRPCTransportPolicyConfig(cfg *admin.Config, opts *adminOptions) {
	if cfg == nil || opts == nil || !opts.rpcTransportConfigSet || !opts.rpcTransportConfig.Enabled {
		return
	}
	transport := normalizeRPCTransportConfig(nil, opts.rpcTransportConfig)
	cfg.Commands.RPC.DiscoveryEnabled = transport.DiscoveryEnabled
	cfg.Commands.RPC.PermissionMode = transport.PermissionMode
	if transport.CommandRules != nil {
		cfg.Commands.RPC.Commands = cloneQuickstartRPCCommandRules(transport.CommandRules)
	}
	if transport.Authorize != nil {
		opts.deps.RPCCommandPolicyHook = transport.Authorize
	}
}

func applyTranslationSuggestionRPCCommandRule(cfg *admin.Config, opts *adminOptions) {
	if cfg == nil || opts == nil || !opts.translationQueueConfigSet || opts.translationQueueConfig.SuggestionService == nil {
		return
	}
	if !opts.rpcTransportConfigSet || !opts.rpcTransportConfig.Enabled {
		return
	}
	if opts.rpcTransportConfig.CommandRules != nil {
		return
	}
	if cfg.Commands.RPC.Commands == nil {
		cfg.Commands.RPC.Commands = map[string]admin.RPCCommandRule{}
	}
	commandID := (admin.TranslationSuggestionInput{}).Type()
	if _, exists := cfg.Commands.RPC.Commands[commandID]; exists {
		return
	}
	cfg.Commands.RPC.Commands[commandID] = admin.DefaultTranslationSuggestionRPCCommandRule()
}

func configureRPCTransport(adm *admin.Admin, opts adminOptions) error {
	if adm == nil {
		return nil
	}
	admin.RegisterRPCExposureDoctorCheck(adm)
	if !opts.rpcTransportConfigSet {
		return nil
	}
	config := opts.rpcTransportConfig
	if !config.Enabled {
		adm.ConfigureRPCExposure(admin.RPCExposureConfig{})
		return nil
	}
	rpcServer := adm.RPCServer()
	if rpcServer == nil {
		return fmt.Errorf("rpc transport enabled but rpc server is not configured")
	}
	cfg := normalizeRPCTransportConfig(adm, config)
	if err := validateRPCTransportExposureConfig(cfg); err != nil {
		return err
	}

	exposure := admin.RPCExposureConfig{Enabled: true, RequireAuth: cfg.RequireAuth, DiscoveryEnabled: cfg.DiscoveryEnabled, InvokePath: cfg.InvokePath,
		Snapshot: func() (router.RegistrationSnapshot, bool) { return rpcRegistrationSnapshot(adm.PublicRouter()) }}
	adm.ConfigureRPCExposure(exposure)
	mount := func(r admin.AdminRouter) error {
		exposure.Snapshot = func() (router.RegistrationSnapshot, bool) { return rpcRegistrationSnapshot(r) }
		if rpcTargetRegistered(r, cfg.InvokePath) {
			exposure.MountError = "RPC target was already registered before transport mounting."
		}
		adm.ConfigureRPCExposure(exposure)
		if err := mountRPCTransportRouter(adm, r, rpcServer, cfg, opts.rpcTransportConfigSet); err != nil {
			return err
		}
		if cfg.StrictStartup {
			registrar := rpcStartupRegistrar(r)
			if registrar == nil {
				return fmt.Errorf("strict RPC startup requires router startup validation capability")
			}
			return registrar.RegisterStartupValidator("go-admin.rpc:"+cfg.InvokePath, adm.ValidateRPCExposure)
		}
		return nil
	}
	if r := adm.PublicRouter(); r != nil {
		return mount(r)
	}
	adm.AddInitHook(func(_ admin.AdminRouter) error {
		return mount(adm.PublicRouter())
	})
	return nil
}

func mountRPCTransportRouter(adm *admin.Admin, r admin.AdminRouter, rpcServer *cmdrpc.Server, cfg RPCTransportConfig, explicit bool) error {
	if r == nil {
		return nil
	}
	if cfg.RequireAuth && !adm.HasAuthenticator() {
		return fmt.Errorf("rpc transport requires authenticator")
	}
	if rt := resolveRPCFiberV3Router(r); rt != nil {
		return rpcfiber.Mount(rt, rpcServer, rpcTransportOptions(adm, cfg)...)
	}
	rt := resolveRPCFiberRouter(r)
	if rt == nil {
		if explicit {
			return fmt.Errorf("rpc transport requires Fiber router")
		}
		return nil
	}
	return rpcfiber.Mount(rt, rpcServer, rpcTransportOptions(adm, cfg)...)
}

type rpcUnderlyingRouter interface {
	UnderlyingRouter() any
}

func resolveRPCFiberRouter(r any) router.Router[*fiber.App] {
	return resolveRPCFiberRouterDepth(r, 0)
}

func resolveRPCFiberRouterDepth(r any, depth int) router.Router[*fiber.App] {
	if r == nil {
		return nil
	}
	if rt, ok := r.(router.Router[*fiber.App]); ok {
		return rt
	}
	if depth >= 8 {
		return nil
	}
	underlying, ok := r.(rpcUnderlyingRouter)
	if !ok {
		return nil
	}
	return resolveRPCFiberRouterDepth(underlying.UnderlyingRouter(), depth+1)
}

func rpcTransportOptions(adm *admin.Admin, cfg RPCTransportConfig) []rpcfiber.Option {
	rpcOpts := []rpcfiber.Option{
		rpcfiber.WithInvokePath(cfg.InvokePath),
		rpcfiber.WithDiscoveryEnabled(cfg.DiscoveryEnabled),
		rpcfiber.WithMetaMergePolicy(rpcfiber.MetaMergePolicyTransportOverrides),
	}
	if cfg.DiscoveryEnabled {
		rpcOpts = append(rpcOpts, rpcfiber.WithEndpointsPath(path.Join(cfg.InvokePath, "endpoints")))
	}
	if cfg.RequireAuth {
		rpcOpts = append(rpcOpts, rpcTransportAuthOptions(adm)...)
	}
	if cfg.MetaExtractor != nil {
		rpcOpts = append(rpcOpts, rpcfiber.WithMetaExtractor(cfg.MetaExtractor))
	}
	if cfg.BeforeInvoke != nil {
		rpcOpts = append(rpcOpts, rpcfiber.WithBeforeInvokeHook(cfg.BeforeInvoke))
	}
	if cfg.AfterInvoke != nil {
		rpcOpts = append(rpcOpts, rpcfiber.WithAfterInvokeHook(cfg.AfterInvoke))
	}
	if cfg.ErrorMapper != nil {
		rpcOpts = append(rpcOpts, rpcfiber.WithErrorMapper(cfg.ErrorMapper))
	}
	if cfg.ErrorObserver != nil {
		rpcOpts = append(rpcOpts, rpcfiber.WithErrorObserver(cfg.ErrorObserver))
	}
	return rpcOpts
}

func rpcTransportAuthOptions(adm *admin.Admin) []rpcfiber.Option {
	wrapper := adm.AuthWrapper()
	authMiddleware := router.MiddlewareFunc(func(next router.HandlerFunc) router.HandlerFunc {
		if wrapper == nil {
			return next
		}
		return wrapper(next)
	})
	return []rpcfiber.Option{
		rpcfiber.WithInvokeMiddlewares(authMiddleware),
		rpcfiber.WithDiscoveryMiddlewares(authMiddleware),
	}
}

func normalizeRPCTransportConfig(adm *admin.Admin, cfg RPCTransportConfig) RPCTransportConfig {
	apiBase := ""
	if adm != nil {
		apiBase = strings.TrimSpace(adm.AdminAPIBasePath())
	}
	if apiBase == "" {
		apiBase = "/api"
	}
	cfg.InvokePath = normalizeRPCPath(cfg.InvokePath, path.Join(apiBase, "rpc"))
	cfg.RequireAuth = resolveRPCTransportRequireAuth(cfg)
	if strings.TrimSpace(string(cfg.PermissionMode)) == "" {
		cfg.PermissionMode = admin.RPCCommandPermissionModeResourceRole
	}
	cfg.CommandRules = cloneQuickstartRPCCommandRules(cfg.CommandRules)
	return cfg
}

func validateRPCTransportExposureConfig(cfg RPCTransportConfig) error {
	if !cfg.Enabled || !cfg.AllowUnauthenticated {
		return nil
	}
	if cfg.DiscoveryEnabled {
		return fmt.Errorf("rpc transport unauthenticated mode does not allow discovery")
	}
	for _, rule := range cfg.CommandRules {
		if rule.AllowUnauthenticated {
			return nil
		}
	}
	return fmt.Errorf("rpc transport unauthenticated mode requires at least one command rule with allow_unauthenticated")
}

func resolveRPCTransportRequireAuth(cfg RPCTransportConfig) bool {
	if cfg.AllowUnauthenticated {
		return false
	}
	if cfg.RequireAuth {
		return true
	}
	return true
}

func cloneQuickstartRPCCommandRules(in map[string]admin.RPCCommandRule) map[string]admin.RPCCommandRule {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]admin.RPCCommandRule, len(in))
	for rawName, rawRule := range in {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		out[name] = admin.RPCCommandRule{
			Permission:           strings.TrimSpace(rawRule.Permission),
			Resource:             strings.TrimSpace(rawRule.Resource),
			PermissionMode:       rawRule.PermissionMode,
			AllowUnauthenticated: rawRule.AllowUnauthenticated,
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeRPCPath(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = strings.TrimSpace(fallback)
	}
	if value == "" {
		value = "/"
	}
	value = path.Join("/", value)
	return value
}

// A missing router is still initializing; an opaque router is unverifiable.
func rpcRegistrationSnapshot(value any) (router.RegistrationSnapshot, bool) {
	if value == nil {
		return router.RegistrationSnapshot{State: router.RegistrationCollecting}, true
	}
	for range 8 {
		if inspector, ok := value.(router.RegistrationInspector); ok {
			return inspector.RegistrationSnapshot(), true
		}
		underlying, ok := value.(rpcUnderlyingRouter)
		if !ok {
			break
		}
		value = underlying.UnderlyingRouter()
	}
	return router.RegistrationSnapshot{}, false
}
func rpcStartupRegistrar(value any) router.StartupValidatorRegistrar {
	for range 8 {
		if registrar, ok := value.(router.StartupValidatorRegistrar); ok {
			return registrar
		}
		underlying, ok := value.(rpcUnderlyingRouter)
		if !ok {
			break
		}
		value = underlying.UnderlyingRouter()
	}
	return nil
}

func rpcTargetRegistered(r admin.AdminRouter, invoke string) bool {
	snapshot, ok := rpcRegistrationSnapshot(r)
	if !ok {
		return false
	}
	discovery := path.Join(invoke, "endpoints")
	for _, route := range snapshot.DeclaredRoutes {
		if route.Method == router.POST && route.Path == invoke || route.Method == router.GET && route.Path == discovery {
			return true
		}
	}
	return false
}
