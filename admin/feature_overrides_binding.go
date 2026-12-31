package admin

import (
	"context"
	"github.com/goliatone/go-admin/internal/primitives"
	"net/http"
	"strings"

	"github.com/goliatone/go-admin/admin/internal/boot"
	goauthadapter "github.com/goliatone/go-auth/adapters/featuregate"
	goerrors "github.com/goliatone/go-errors"
	"github.com/goliatone/go-featuregate/ferrors"
	fggate "github.com/goliatone/go-featuregate/gate"
	router "github.com/goliatone/go-router"
)

const (
	featureOverrideScopeSystem = "system"
	featureOverrideScopeTenant = "tenant"
	featureOverrideScopeOrg    = "org"
	featureOverrideScopeUser   = "user"
	featureOverrideAliasSignup = "users.self_registration"
)

type featureOverridesBinding struct {
	admin *Admin
}

func newFeatureOverridesBinding(a *Admin) boot.FeatureOverridesBinding {
	if a == nil {
		return nil
	}
	return &featureOverridesBinding{admin: a}
}

// FeatureFlagsViewAllowed checks the same actor and scope as the flags API.
func (a *Admin) FeatureFlagsViewAllowed(c router.Context) bool {
	if a == nil || c == nil {
		return false
	}
	ctx := a.adminContextFromRequest(c, a.config.DefaultLocale)
	return a.requirePermission(ctx, a.config.FeatureFlagsViewPermission, "feature_flags") == nil
}

func (b *featureOverridesBinding) List(c router.Context) (map[string]any, error) {
	if b == nil || b.admin == nil {
		return nil, goerrors.New("admin required", goerrors.CategoryInternal).WithCode(http.StatusInternalServerError)
	}
	adminCtx := b.admin.adminContextFromRequest(c, b.admin.config.DefaultLocale)
	if err := b.admin.requirePermission(adminCtx, b.admin.config.FeatureFlagsViewPermission, "feature_flags"); err != nil {
		return nil, err
	}

	scopeName, scopeRef, scopeID, err := parseFeatureOverrideScope(adminCtx, featureOverrideBodyFromQuery(c))
	if err != nil {
		return nil, err
	}
	scopeChain := scopeChainForOverride(scopeRef)
	adminCtx.Context = WithResolvedPermissionsCache(adminCtx.Context)

	keys := parseFeatureOverrideKeys(c)
	if len(keys) == 0 {
		keys = b.admin.featureFlagKeys()
	}
	flags := make([]map[string]any, 0, len(keys))
	includeTrace := parseFeatureOverrideTrace(c)
	for _, key := range keys {
		record, err := b.resolveFeatureFlag(adminCtx.Context, key, scopeChain, includeTrace)
		if err != nil {
			return nil, err
		}
		if len(record) > 0 {
			flags = append(flags, record)
		}
	}

	_, mutable := b.admin.featureGate.(fggate.MutableFeatureGate)
	payload := map[string]any{
		"scope":   scopeName,
		"flags":   flags,
		"mutable": mutable && permissionAllowed(b.admin.authorizer, adminCtx.Context, b.admin.config.FeatureFlagsUpdatePermission, "feature_flags"),
	}
	if scopeID != "" {
		payload["scope_id"] = scopeID
	}
	return payload, nil
}

func (b *featureOverridesBinding) Set(c router.Context, body map[string]any) (map[string]any, error) {
	return b.applyOverride(c, body, true)
}

func (b *featureOverridesBinding) Unset(c router.Context, body map[string]any) (map[string]any, error) {
	return b.applyOverride(c, body, false)
}

func (b *featureOverridesBinding) applyOverride(c router.Context, body map[string]any, set bool) (map[string]any, error) {
	if b == nil || b.admin == nil {
		return nil, goerrors.New("admin required", goerrors.CategoryInternal).WithCode(http.StatusInternalServerError)
	}
	if body == nil {
		body = map[string]any{}
	}
	adminCtx := b.admin.adminContextFromRequest(c, b.admin.config.DefaultLocale)
	if err := b.admin.requirePermission(adminCtx, b.admin.config.FeatureFlagsUpdatePermission, "feature_flags"); err != nil {
		return nil, err
	}

	key, err := parseFeatureOverrideKey(body)
	if err != nil {
		return nil, err
	}

	scopeName, scopeRef, scopeID, err := parseFeatureOverrideScope(adminCtx, body)
	if err != nil {
		return nil, err
	}

	mutable, ok := b.admin.featureGate.(fggate.MutableFeatureGate)
	if !ok || mutable == nil {
		return nil, ferrors.WrapSentinel(ferrors.ErrStoreUnavailable, "feature overrides require a mutable feature gate", nil)
	}

	actor, _ := actorRefFromContext(adminCtx.Context)
	if set {
		enabled, ok := parseOverrideEnabled(body)
		if !ok {
			return nil, goerrors.New("enabled must be a boolean", goerrors.CategoryBadInput).
				WithCode(http.StatusBadRequest).
				WithTextCode(TextCodeFeatureEnabledRequired)
		}
		if err := mutable.Set(adminCtx.Context, key, scopeRef, enabled, actor); err != nil {
			return nil, err
		}
		response := map[string]any{
			"status":  "ok",
			"key":     key,
			"enabled": enabled,
			"scope":   scopeName,
		}
		if scopeID != "" {
			response["scope_id"] = scopeID
		}
		return response, nil
	}

	if err := mutable.Unset(adminCtx.Context, key, scopeRef, actor); err != nil {
		return nil, err
	}
	response := map[string]any{
		"status": "ok",
		"key":    key,
		"scope":  scopeName,
	}
	if scopeID != "" {
		response["scope_id"] = scopeID
	}
	return response, nil
}

func (b *featureOverridesBinding) resolveFeatureFlag(ctx context.Context, key string, scopeChain fggate.ScopeChain, includeTrace bool) (map[string]any, error) {
	if b == nil || b.admin == nil || b.admin.featureGate == nil {
		return nil, ferrors.WrapSentinel(ferrors.ErrGateRequired, "feature gate required", nil)
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, nil
	}
	key = fggate.NormalizeKey(key)
	if key == "" {
		return nil, nil
	}
	traceable, ok := b.admin.featureGate.(fggate.TraceableFeatureGate)
	if ok {
		return b.resolveTraceableFeatureFlag(ctx, key, scopeChain, includeTrace, traceable)
	}

	value, err := b.admin.featureGate.Enabled(ctx, key, fggate.WithScopeChain(scopeChain))
	if err != nil {
		return nil, err
	}
	record := map[string]any{
		"key":       key,
		"effective": value,
		"source":    "unknown",
	}
	if description := b.admin.featureFlagDescription(ctx, key); description != "" {
		record["description"] = description
	}
	return record, nil
}

func (b *featureOverridesBinding) resolveTraceableFeatureFlag(ctx context.Context, key string, scopeChain fggate.ScopeChain, includeTrace bool, traceable fggate.TraceableFeatureGate) (map[string]any, error) {
	value, trace, err := traceable.ResolveWithTrace(ctx, key, fggate.WithScopeChain(scopeChain))
	if err != nil {
		return nil, err
	}
	// Runtime resolution can fall back on store failure. The editor must not
	// present that fallback as an authoritative read.
	if trace.Override.Error != nil || trace.Default.Error != nil {
		return nil, goerrors.New("feature flag state unavailable", goerrors.CategoryInternal).WithCode(http.StatusServiceUnavailable)
	}
	overrideState := trace.Override.State
	if overrideState == "" {
		overrideState = fggate.OverrideStateMissing
	}
	override := map[string]any{
		"state": overrideState,
	}
	if len(scopeChain) > 1 && trace.Override.Match.Kind == fggate.ScopeSystem &&
		(overrideState == fggate.OverrideStateEnabled || overrideState == fggate.OverrideStateDisabled) {
		override["state"] = fggate.OverrideStateMissing
		override["inherited_from"] = featureOverrideScopeSystem
	} else if trace.Override.Value != nil {
		override["value"] = *trace.Override.Value
	}
	defaultInfo := map[string]any{
		"set": trace.Default.Set,
	}
	if trace.Default.Set {
		defaultInfo["value"] = trace.Default.Value
	}
	record := map[string]any{
		"key":       trace.NormalizedKey,
		"effective": value,
		"source":    trace.Source,
		"override":  override,
		"default":   defaultInfo,
	}
	if description := b.admin.featureFlagDescription(ctx, trace.NormalizedKey); description != "" {
		record["description"] = description
	}
	if includeTrace {
		record["trace"] = trace
	}
	return record, nil
}

func parseFeatureOverrideKey(body map[string]any) (string, error) {
	key := strings.TrimSpace(toString(body["key"]))
	if key == "" {
		key = strings.TrimSpace(toString(body["feature"]))
	}
	if key == "" {
		return "", goerrors.New("feature key required", goerrors.CategoryBadInput).
			WithCode(http.StatusBadRequest).
			WithTextCode(ferrors.TextCodeInvalidKey)
	}
	if strings.EqualFold(strings.TrimSpace(key), featureOverrideAliasSignup) {
		return "", goerrors.New("feature alias not supported", goerrors.CategoryBadInput).
			WithCode(http.StatusBadRequest).
			WithTextCode(TextCodeFeatureAliasDisabled)
	}
	if fggate.IsAlias(key) {
		return "", goerrors.New("feature alias not supported", goerrors.CategoryBadInput).
			WithCode(http.StatusBadRequest).
			WithTextCode(TextCodeFeatureAliasDisabled)
	}
	return fggate.NormalizeKey(key), nil
}

func parseFeatureOverrideScope(ctx AdminContext, body map[string]any) (string, fggate.ScopeRef, string, error) {
	scopeName := strings.ToLower(strings.TrimSpace(toString(body["scope"])))
	if scopeName == "" {
		scopeName = featureOverrideScopeSystem
	}
	scopeID := strings.TrimSpace(toString(body["scope_id"]))
	tenantID := strings.TrimSpace(toString(body[ScopeTenantIDKey]))
	orgID := strings.TrimSpace(toString(body[ScopeOrgIDKey]))
	userID := strings.TrimSpace(toString(body["user_id"]))

	switch scopeName {
	case featureOverrideScopeSystem:
		return scopeName, fggate.ScopeRef{Kind: fggate.ScopeSystem}, "", nil
	case featureOverrideScopeTenant:
		id := primitives.FirstNonEmptyRaw(tenantID, scopeID, ctx.TenantID)
		if id == "" {
			return "", fggate.ScopeRef{}, "", goerrors.New("tenant scope requires tenant_id", goerrors.CategoryBadInput).
				WithCode(http.StatusBadRequest).
				WithTextCode(ferrors.TextCodeScopeMetadataMissing)
		}
		return scopeName, fggate.ScopeRef{Kind: fggate.ScopeTenant, ID: id}, id, nil
	case featureOverrideScopeOrg:
		id := primitives.FirstNonEmptyRaw(orgID, scopeID, ctx.OrgID)
		if id == "" {
			return "", fggate.ScopeRef{}, "", goerrors.New("org scope requires org_id", goerrors.CategoryBadInput).
				WithCode(http.StatusBadRequest).
				WithTextCode(ferrors.TextCodeScopeMetadataMissing)
		}
		return scopeName, fggate.ScopeRef{Kind: fggate.ScopeOrg, ID: id}, id, nil
	case featureOverrideScopeUser:
		id := primitives.FirstNonEmptyRaw(userID, scopeID, ctx.UserID)
		if id == "" {
			return "", fggate.ScopeRef{}, "", goerrors.New("user scope requires user_id", goerrors.CategoryBadInput).
				WithCode(http.StatusBadRequest).
				WithTextCode(ferrors.TextCodeScopeMetadataMissing)
		}
		return scopeName, fggate.ScopeRef{Kind: fggate.ScopeUser, ID: id}, id, nil
	default:
		return "", fggate.ScopeRef{}, "", goerrors.New("invalid scope", goerrors.CategoryBadInput).
			WithCode(http.StatusBadRequest).
			WithTextCode(ferrors.TextCodeScopeInvalid)
	}
}

func scopeChainForOverride(scopeRef fggate.ScopeRef) fggate.ScopeChain {
	if scopeRef.Kind == fggate.ScopeSystem {
		return fggate.ScopeChain{scopeRef}
	}
	return fggate.ScopeChain{
		scopeRef,
		{Kind: fggate.ScopeSystem},
	}
}

func actorRefFromContext(ctx context.Context) (fggate.ActorRef, bool) {
	return goauthadapter.ActorRefFromContext(ctx)
}

func parseOverrideEnabled(body map[string]any) (bool, bool) {
	switch val := body["enabled"].(type) {
	case bool:
		return val, true
	case string:
		if strings.EqualFold(val, "true") {
			return true, true
		}
		if strings.EqualFold(val, "false") {
			return false, true
		}
	}
	return false, false
}

func parseFeatureOverrideKeys(c router.Context) []string {
	if c == nil {
		return nil
	}
	raw := strings.TrimSpace(c.Query("keys"))
	if raw == "" {
		raw = strings.TrimSpace(c.Query("key"))
	}
	if raw == "" {
		raw = strings.TrimSpace(c.Query("feature"))
	}
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	keys := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		keys = append(keys, part)
	}
	return keys
}

func parseFeatureOverrideTrace(c router.Context) bool {
	if c == nil {
		return false
	}
	raw := strings.TrimSpace(c.Query("trace"))
	if raw == "" {
		raw = strings.TrimSpace(c.Query("include_trace"))
	}
	switch strings.ToLower(raw) {
	case "true", "1", "yes", "on":
		return true
	default:
		return false
	}
}

func featureOverrideBodyFromQuery(c router.Context) map[string]any {
	if c == nil {
		return map[string]any{}
	}
	body := map[string]any{}
	if value := strings.TrimSpace(c.Query("scope")); value != "" {
		body["scope"] = value
	}
	if value := strings.TrimSpace(c.Query("scope_id")); value != "" {
		body["scope_id"] = value
	}
	if value := strings.TrimSpace(c.Query(ScopeTenantIDKey)); value != "" {
		body[ScopeTenantIDKey] = value
	}
	if value := strings.TrimSpace(c.Query(ScopeOrgIDKey)); value != "" {
		body[ScopeOrgIDKey] = value
	}
	if value := strings.TrimSpace(c.Query("user_id")); value != "" {
		body["user_id"] = value
	}
	return body
}
