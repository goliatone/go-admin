package quickstart

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/goliatone/go-admin/admin"
	auth "github.com/goliatone/go-auth"
	router "github.com/goliatone/go-router"
	"github.com/goliatone/go-users/pkg/types"
	"github.com/google/uuid"
)

func TestFeatureFlagsAPIListAndMutate(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		Title:         "Admin",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	store := admin.NewInMemoryPreferencesStore()
	defaults := map[string]bool{
		"users.signup": true,
	}
	gate := buildFeatureGate(cfg, defaults, store)

	adm, err := admin.New(cfg, admin.Dependencies{
		FeatureGate:      gate,
		PreferencesStore: store,
		Authorizer:       allowAllQuickstartAuthorizer{},
	})
	if err != nil {
		t.Fatalf("admin.New error: %v", err)
	}

	server := router.NewFiberAdapter()
	if err = adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize error: %v", err)
	}

	flags := getFeatureFlags(t, server, "/admin/api/feature-flags?scope=system")
	flag := findFlag(flags, "users.signup")
	if flag == nil {
		t.Fatalf("expected users.signup flag in list")
	}

	parent := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/admin/api/feature-flags", strings.NewReader(`{"key":"users","enabled":true,"scope":"system"}`))
	parent.Header.Set("Content-Type", "application/json")
	parentResp, err := server.WrappedRouter().Test(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer closeResponseBody(t, parentResp)
	if parentResp.StatusCode != http.StatusOK {
		t.Fatal(parentResp.StatusCode)
	}
	postBody := `{"key":"users.signup","enabled":false,"scope":"system"}`
	postReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/admin/api/feature-flags", strings.NewReader(postBody))
	postReq.Header.Set("Content-Type", "application/json")
	postResp, err := server.WrappedRouter().Test(postReq)
	if err != nil {
		t.Fatalf("feature flag set request error: %v", err)
	}
	defer closeResponseBody(t, postResp)
	if postResp.StatusCode != http.StatusOK {
		t.Fatalf("expected set status 200, got %d", postResp.StatusCode)
	}

	flags = getFeatureFlags(t, server, "/admin/api/feature-flags?scope=system")
	flag = findFlag(flags, "users.signup")
	if flag == nil {
		t.Fatalf("expected users.signup flag in list after set")
	}
	if effective, ok := flag["effective"].(bool); !ok || effective {
		t.Fatalf("expected effective false after set, got %v", flag["effective"])
	}
	if override := flagMap(flag["override"]); override["state"] != "disabled" {
		t.Fatalf("expected override state disabled, got %v", override["state"])
	}

	inherited := findFlag(getFeatureFlags(t, server, "/admin/api/feature-flags?scope=tenant&scope_id=tenant-1"), "users.signup")
	if o := flagMap(inherited["override"]); inherited["effective"] != false || o["state"] != "missing" || o["inherited_from"] != "system" || o["value"] != nil {
		t.Fatalf("expected inherited system value with no tenant override, got %v", inherited)
	}

	deleteBody := `{"key":"users.signup","scope":"system"}`
	deleteReq := httptest.NewRequestWithContext(context.Background(), http.MethodDelete, "/admin/api/feature-flags", strings.NewReader(deleteBody))
	deleteReq.Header.Set("Content-Type", "application/json")
	deleteResp, err := server.WrappedRouter().Test(deleteReq)
	if err != nil {
		t.Fatalf("feature flag unset request error: %v", err)
	}
	defer closeResponseBody(t, deleteResp)
	if deleteResp.StatusCode != http.StatusOK {
		t.Fatalf("expected unset status 200, got %d", deleteResp.StatusCode)
	}

	flags = getFeatureFlags(t, server, "/admin/api/feature-flags?scope=system")
	flag = findFlag(flags, "users.signup")
	if flag == nil {
		t.Fatalf("expected users.signup flag in list after unset")
	}
	override := flagMap(flag["override"])
	if override["state"] == "enabled" || override["state"] == "disabled" {
		t.Fatalf("expected override cleared after unset, got %v", override["state"])
	}

	if parent := findFlag(flags, "users"); flagMap(parent["override"])["state"] != "enabled" {
		t.Fatalf("child write changed parent %v", parent)
	}
	scopeFlags := getFeatureFlags(t, server, "/admin/api/feature-flags?scope=tenant&scope_id=tenant-1")
	flag = findFlag(scopeFlags, "users.signup")
	if flag == nil {
		t.Fatalf("expected users.signup flag in tenant scope list")
	}
}

type brokenFlagStore struct{ admin.PreferencesStore }

func (brokenFlagStore) Resolve(context.Context, admin.PreferencesResolveInput) (admin.PreferenceSnapshot, error) {
	return admin.PreferenceSnapshot{}, admin.ErrForbidden
}

type flagViewer struct{}

func (flagViewer) Can(_ context.Context, action, resource string) bool {
	return action == "flags.read" && resource == "feature_flags"
}

func TestFeatureFlagsPermissions(t *testing.T) {
	cfg := admin.Config{BasePath: "/admin", AuthConfig: &admin.AuthConfig{AllowUnauthenticatedRoutes: true}, FeatureFlagsViewPermission: "flags.read", FeatureFlagsUpdatePermission: "flags.write"}
	store := admin.NewInMemoryPreferencesStore()
	adm, err := admin.New(cfg, admin.Dependencies{FeatureGate: buildFeatureGate(cfg, map[string]bool{"users.signup": true}, store), PreferencesStore: store, Authorizer: flagViewer{}})
	if err != nil {
		t.Fatal(err)
	}
	server := router.NewFiberAdapter()
	if err = adm.Initialize(server.Router()); err != nil {
		t.Fatal(err)
	}
	if err = RegisterAdminUIRoutes(server.Router(), cfg, adm, nil, WithUIFeatureFlagsRoute(true)); err != nil {
		t.Fatal(err)
	}
	const api = "/admin/api/feature-flags"
	check := func(method, path, body string, want int) {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res, requestErr := server.WrappedRouter().Test(req)
		if requestErr != nil {
			t.Fatal(requestErr)
		}
		defer closeResponseBody(t, res)
		if res.StatusCode != want {
			t.Fatalf("%s %s status %d, want %d", method, path, res.StatusCode, want)
		}
		if want == 200 {
			var payload map[string]any
			if decodeErr := json.NewDecoder(res.Body).Decode(&payload); decodeErr != nil || payload["mutable"] != false {
				t.Fatalf("expected read-only response, got %v, %v", payload, decodeErr)
			}
		}
	}
	check("GET", api, "", 200)
	check("POST", api, `{"key":"users.signup","enabled":false}`, 403)
	check("DELETE", api, `{"key":"users.signup"}`, 403)
	adm.WithAuthorizer(denyAllQuickstartAuthorizer{})
	check("GET", api, "", 403)
	check("GET", "/admin/feature-flags", "", 403)
	failed := brokenFlagStore{store}
	adm, err = admin.New(cfg, admin.Dependencies{FeatureGate: buildFeatureGate(cfg, nil, failed), PreferencesStore: store, Authorizer: flagViewer{}})
	if err != nil {
		t.Fatal(err)
	}
	server = router.NewFiberAdapter()
	if err = adm.Initialize(server.Router()); err != nil {
		t.Fatal(err)
	}
	check("GET", api, "", 503)
}

func TestFeatureFlagsAPIIncludesUsersDescriptionAndDefault(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		Title:         "Admin",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	catalogPath := filepath.Join(t.TempDir(), "feature_catalog.yaml")
	catalogBody := []byte("users: \"User and role management.\"\n")
	if err := os.WriteFile(catalogPath, catalogBody, 0o600); err != nil {
		t.Fatalf("write catalog: %v", err)
	}
	cfg.FeatureCatalogPath = catalogPath

	store := admin.NewInMemoryPreferencesStore()
	defaults := map[string]bool{
		"users": true,
	}
	gate := buildFeatureGate(cfg, defaults, store)

	adm, err := admin.New(cfg, admin.Dependencies{
		FeatureGate:      gate,
		PreferencesStore: store,
		Authorizer:       allowAllQuickstartAuthorizer{},
	})
	if err != nil {
		t.Fatalf("admin.New error: %v", err)
	}

	server := router.NewFiberAdapter()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize error: %v", err)
	}

	flags := getFeatureFlags(t, server, "/admin/api/feature-flags?scope=system")
	flag := findFlag(flags, "users")
	if flag == nil {
		t.Fatalf("expected users flag in list")
	}
	if description, ok := flag["description"].(string); !ok || description == "" {
		t.Fatalf("expected users description, got %v", flag["description"])
	}
	defaultInfo, ok := flag["default"].(map[string]any)
	if !ok {
		t.Fatalf("expected default info for users, got %v", flag["default"])
	}
	if set, ok := defaultInfo["set"].(bool); !ok || !set {
		t.Fatalf("expected default set true, got %v", defaultInfo["set"])
	}
	if value, ok := defaultInfo["value"].(bool); !ok || !value {
		t.Fatalf("expected default value true, got %v", defaultInfo["value"])
	}
}

func TestFeatureFlagsAPIMutateAllScopesWithGoUsersPreferencesStore(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		Title:         "Admin",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	repo := newStubPreferenceRepo()
	store, err := NewGoUsersPreferencesStore(repo)
	if err != nil {
		t.Fatalf("new go-users preferences store: %v", err)
	}
	defaults := map[string]bool{
		"translations.exchange": false,
	}
	gate := buildFeatureGate(cfg, defaults, store)

	adm, err := admin.New(cfg, admin.Dependencies{
		FeatureGate:      gate,
		PreferencesStore: store,
		Authorizer:       allowAllQuickstartAuthorizer{},
	})
	if err != nil {
		t.Fatalf("admin.New error: %v", err)
	}

	server := router.NewFiberAdapter()
	actorID := uuid.New()
	server.Router().Use(func(next router.HandlerFunc) router.HandlerFunc {
		return func(c router.Context) error {
			actor := &auth.ActorContext{
				ActorID: actorID.String(),
				Subject: actorID.String(),
				Role:    "admin",
			}
			c.SetContext(auth.WithActorContext(c.Context(), actor))
			return next(c)
		}
	})
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize error: %v", err)
	}

	tenantID := uuid.New()
	orgID := uuid.New()
	userID := uuid.New()
	cases := []struct {
		name        string
		body        map[string]any
		level       types.PreferenceLevel
		userID      uuid.UUID
		scopeTenant uuid.UUID
		scopeOrg    uuid.UUID
	}{
		{
			name:   "system",
			body:   map[string]any{"key": "translations.exchange", "enabled": true, "scope": "system"},
			level:  types.PreferenceLevelSystem,
			userID: uuid.Nil,
		},
		{
			name:        "tenant",
			body:        map[string]any{"key": "translations.exchange", "enabled": true, "scope": "tenant", "tenant_id": tenantID.String()},
			level:       types.PreferenceLevelTenant,
			userID:      uuid.Nil,
			scopeTenant: tenantID,
		},
		{
			name:     "org",
			body:     map[string]any{"key": "translations.exchange", "enabled": true, "scope": "org", "org_id": orgID.String()},
			level:    types.PreferenceLevelOrg,
			userID:   uuid.Nil,
			scopeOrg: orgID,
		},
		{
			name:   "user",
			body:   map[string]any{"key": "translations.exchange", "enabled": true, "scope": "user", "user_id": userID.String()},
			level:  types.PreferenceLevelUser,
			userID: userID,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.body)
			if err != nil {
				t.Fatalf("marshal body: %v", err)
			}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/admin/api/feature-flags", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := server.WrappedRouter().Test(req)
			if err != nil {
				t.Fatalf("feature flag set request error: %v", err)
			}
			defer closeResponseBody(t, resp)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected set status 200, got %d", resp.StatusCode)
			}
		})
	}

	targetKey := "feature_flags.translations.exchange"
	for _, tc := range cases {
		found := false
		for _, record := range repo.records {
			if record.Level != tc.level || record.Key != targetKey {
				continue
			}
			if record.UserID != tc.userID {
				continue
			}
			if record.Scope.TenantID != tc.scopeTenant {
				continue
			}
			if record.Scope.OrgID != tc.scopeOrg {
				continue
			}
			if record.UpdatedBy != actorID {
				t.Fatalf("expected actor %s for %s, got %s", actorID, tc.name, record.UpdatedBy)
			}
			found = true
			break
		}
		if !found {
			t.Fatalf("expected persisted override for scope %s", tc.name)
		}
	}

	flags := getFeatureFlags(t, server, "/admin/api/feature-flags?scope=system")
	flag := findFlag(flags, "translations.exchange")
	if flag == nil {
		t.Fatalf("expected translations.exchange flag after mutate")
	}
}

func getFeatureFlags(t *testing.T, server router.Server[*fiber.App], path string) []any {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
	resp, err := server.WrappedRouter().Test(req)
	if err != nil {
		t.Fatalf("feature flags list request error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected list status 200, got %d", resp.StatusCode)
	}
	defer closeResponseBody(t, resp)

	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	flags, ok := payload["flags"].([]any)
	if !ok {
		t.Fatalf("expected flags array, got %v", payload["flags"])
	}
	return flags
}

func findFlag(flags []any, key string) map[string]any {
	for _, raw := range flags {
		flag, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if flag["key"] == key {
			return flag
		}
	}
	return nil
}

func flagMap(raw any) map[string]any {
	if raw == nil {
		return map[string]any{}
	}
	if cast, ok := raw.(map[string]any); ok {
		return cast
	}
	return map[string]any{}
}
