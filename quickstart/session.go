package quickstart

import (
	"context"
	"maps"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/goliatone/go-admin/admin"
	authlib "github.com/goliatone/go-auth"
	fggate "github.com/goliatone/go-featuregate/gate"
)

var (
	sessionTenantMetadataKeys       = []string{admin.ScopeTenantIDKey, admin.ScopeTenantKey, admin.ScopeDefaultTenantKey, admin.ScopeDefaultTenantIDKey}
	sessionOrganizationMetadataKeys = []string{admin.ScopeOrganizationIDKey, admin.ScopeOrgIDKey, admin.ScopeOrgKey}
)

// SessionUser captures session metadata to expose in templates and APIs.
type SessionUser struct {
	ID              string            `json:"id,omitempty"`
	Subject         string            `json:"subject,omitempty"`
	Username        string            `json:"username,omitempty"`
	Email           string            `json:"email,omitempty"`
	Role            string            `json:"role,omitempty"`
	TenantID        string            `json:"tenant_id,omitempty"`
	OrganizationID  string            `json:"organization_id,omitempty"`
	Environment     string            `json:"environment,omitempty"`
	ResourceRoles   map[string]string `json:"resource_roles,omitempty"`
	Metadata        map[string]any    `json:"metadata,omitempty"`
	Scopes          []string          `json:"scopes,omitempty"`
	IssuedAt        *time.Time        `json:"issued_at,omitempty"`
	ExpiresAt       *time.Time        `json:"expires_at,omitempty"`
	IsAuthenticated bool              `json:"is_authenticated"`
	DisplayName     string            `json:"display_name,omitempty"`
	Subtitle        string            `json:"subtitle,omitempty"`
	Initial         string            `json:"initial,omitempty"`
	AvatarURL       string            `json:"avatar_url,omitempty"`
}

// BuildSessionUser extracts actor/claims data from the request context.
func BuildSessionUser(ctx context.Context) SessionUser {
	session := SessionUser{}
	if ctx == nil {
		return session
	}

	actor, _ := authlib.ActorFromContext(ctx)
	claims, _ := authlib.GetClaims(ctx)
	claimScopes := claimScopesFromClaims(claims)

	if actor != nil {
		session.ID = firstNonEmpty(session.ID, actor.ActorID, actor.Subject)
		session.Subject = firstNonEmpty(session.Subject, actor.Subject, actor.ActorID)
		session.Role = firstNonEmpty(session.Role, actor.Role)
		session.TenantID = actor.TenantID
		session.OrganizationID = actor.OrganizationID
		session.ResourceRoles = cloneStringMap(actor.ResourceRoles)
		session.Metadata = cloneAnyMap(actor.Metadata)
	}

	applyClaimsToSession(&session, claims)

	session.IsAuthenticated = actor != nil || claims != nil

	session.Email = firstNonEmpty(session.Email,
		stringFromMetadata(session.Metadata, "email", "user_email"),
	)
	session.Username = firstNonEmpty(session.Username,
		stringFromMetadata(session.Metadata, "username", "user", "name"),
	)
	session.TenantID = firstNonEmpty(session.TenantID,
		stringFromMetadata(session.Metadata, admin.ScopeTenantIDKey, admin.ScopeTenantKey, admin.ScopeDefaultTenantKey),
	)
	session.OrganizationID = firstNonEmpty(session.OrganizationID,
		stringFromMetadata(session.Metadata, admin.ScopeOrganizationIDKey, admin.ScopeOrgIDKey, admin.ScopeOrgKey),
	)
	session.Environment = firstNonEmpty(session.Environment,
		stringFromMetadata(session.Metadata, "environment", "env"),
	)
	session.AvatarURL = firstNonEmpty(session.AvatarURL,
		stringFromMetadata(session.Metadata, "avatar", "avatar_url", "picture", "image_url"),
	)

	session.Scopes = collectScopes(session.Metadata, session.ResourceRoles, claimScopes)

	session.DisplayName = firstNonEmpty(session.DisplayName,
		stringFromMetadata(session.Metadata, "name", "display_name"),
		session.Username,
		session.Email,
	)
	if session.DisplayName == "" {
		if session.IsAuthenticated {
			session.DisplayName = "Authenticated User"
		} else {
			session.DisplayName = "Guest"
		}
	}

	session.Subtitle = buildSubtitle(session)
	session.Initial = strings.ToUpper(initialRune(session.DisplayName))

	return session
}

func applyClaimsToSession(session *SessionUser, claims authlib.AuthClaims) {
	if session == nil || claims == nil {
		return
	}
	if session.ID == "" {
		session.ID = claims.UserID()
	}
	session.Subject = firstNonEmpty(session.Subject, claims.Subject(), claims.UserID())
	session.Role = firstNonEmpty(session.Role, claims.Role())
	applyClaimsResourceRoles(session, claims)

	if carrier, ok := claims.(interface{ ClaimsMetadata() map[string]any }); ok {
		session.Metadata = mergeAnyMaps(session.Metadata, carrier.ClaimsMetadata())
	}
	if issued := claims.IssuedAt(); !issued.IsZero() {
		session.IssuedAt = new(issued)
	}
	if exp := claims.Expires(); !exp.IsZero() {
		session.ExpiresAt = new(exp)
	}
}

func applyClaimsResourceRoles(session *SessionUser, claims authlib.AuthClaims) {
	carrier, ok := claims.(interface{ ResourceRoles() map[string]string })
	if !ok {
		return
	}
	if session.ResourceRoles == nil {
		session.ResourceRoles = cloneStringMap(carrier.ResourceRoles())
		return
	}
	session.ResourceRoles = mergeStringMaps(session.ResourceRoles, carrier.ResourceRoles())
}

// FilterSessionUser hides tenant/org data when those features are disabled.
func FilterSessionUser(session SessionUser, gate fggate.FeatureGate) SessionUser {
	return filterSessionUser(context.Background(), session, gate)
}

func filterSessionUser(ctx context.Context, session SessionUser, gate fggate.FeatureGate) SessionUser {
	system := fggate.ScopeChain{{Kind: fggate.ScopeSystem}}
	if !featureEnabledWithContext(ctx, gate, string(admin.FeatureTenants), system) {
		session.TenantID = ""
		session.Metadata = pruneSessionMetadata(session.Metadata, sessionTenantMetadataKeys)
	}
	if !featureEnabledWithContext(ctx, gate, string(admin.FeatureOrganizations), system) {
		session.OrganizationID = ""
		session.Metadata = pruneSessionMetadata(session.Metadata, sessionOrganizationMetadataKeys)
	}
	return session
}

// ToViewContext converts the session into snake_case keys for templates.
func (s SessionUser) ToViewContext() map[string]any {
	view := map[string]any{
		"id":                         s.ID,
		"subject":                    s.Subject,
		"username":                   s.Username,
		"email":                      s.Email,
		"role":                       s.Role,
		admin.ScopeTenantIDKey:       s.TenantID,
		admin.ScopeOrganizationIDKey: s.OrganizationID,
		"environment":                s.Environment,
		"resource_roles":             s.ResourceRoles,
		"metadata":                   s.Metadata,
		"scopes":                     s.Scopes,
		"is_authenticated":           s.IsAuthenticated,
		"display_name":               s.DisplayName,
		"subtitle":                   s.Subtitle,
		"initial":                    s.Initial,
		"avatar_url":                 s.AvatarURL,
	}

	if s.IssuedAt != nil {
		view["issued_at"] = *s.IssuedAt
	}
	if s.ExpiresAt != nil {
		view["expires_at"] = *s.ExpiresAt
	}

	return view
}

func stringFromMetadata(metadata map[string]any, keys ...string) string {
	if len(metadata) == 0 {
		return ""
	}
	for _, key := range keys {
		if val, ok := metadata[key]; ok {
			if str, ok := val.(string); ok && strings.TrimSpace(str) != "" {
				return strings.TrimSpace(str)
			}
		}
	}
	return ""
}

func mergeAnyMaps(base map[string]any, src map[string]any) map[string]any {
	if len(src) == 0 {
		return cloneAnyMap(base)
	}

	out := cloneAnyMap(base)
	if out == nil {
		out = map[string]any{}
	}
	maps.Copy(out, src)
	return out
}

func mergeStringMaps(base map[string]string, src map[string]string) map[string]string {
	if len(src) == 0 {
		return cloneStringMap(base)
	}
	out := cloneStringMap(base)
	if out == nil {
		out = map[string]string{}
	}
	maps.Copy(out, src)
	return out
}

func pruneSessionMetadata(metadata map[string]any, keys []string) map[string]any {
	if len(metadata) == 0 || len(keys) == 0 {
		return metadata
	}
	out := cloneAnyMap(metadata)
	for _, key := range keys {
		delete(out, key)
	}
	return out
}

func collectScopes(meta map[string]any, roles map[string]string, claimScopes []string) []string {
	scopes := map[string]struct{}{}

	for resource, role := range roles {
		resource = strings.TrimSpace(resource)
		role = strings.TrimSpace(role)
		if resource == "" || role == "" {
			continue
		}
		scopes[resource+":"+role] = struct{}{}
	}

	for _, scope := range claimScopes {
		scope = strings.TrimSpace(scope)
		if scope == "" {
			continue
		}
		scopes[scope] = struct{}{}
	}

	for _, scope := range scopesFromMetadata(meta["scopes"]) {
		scopes[scope] = struct{}{}
	}

	if len(scopes) == 0 {
		return nil
	}

	out := make([]string, 0, len(scopes))
	for scope := range scopes {
		out = append(out, scope)
	}
	sort.Strings(out)
	return out
}

func scopesFromMetadata(raw any) []string {
	switch vals := raw.(type) {
	case []string:
		return normalizeScopeStrings(vals)
	case []any:
		out := make([]string, 0, len(vals))
		for _, value := range vals {
			if str, ok := value.(string); ok {
				out = append(out, str)
			}
		}
		return normalizeScopeStrings(out)
	case string:
		return normalizeScopeStrings(strings.Fields(vals))
	default:
		return nil
	}
}

func normalizeScopeStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func claimScopesFromClaims(claims authlib.AuthClaims) []string {
	if claims == nil {
		return nil
	}
	typed, ok := claims.(*authlib.JWTClaims)
	if !ok || typed == nil || len(typed.Scopes) == 0 {
		return nil
	}
	out := make([]string, 0, len(typed.Scopes))
	for _, scope := range typed.Scopes {
		scope = strings.TrimSpace(scope)
		if scope == "" {
			continue
		}
		out = append(out, scope)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func buildSubtitle(session SessionUser) string {
	if session.Role != "" && session.TenantID != "" {
		return session.Role + " @ " + session.TenantID
	}
	if session.Role != "" {
		return session.Role
	}
	return ""
}

func initialRune(s string) string {
	if s == "" {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(strings.TrimSpace(s))
	if r == utf8.RuneError {
		return ""
	}
	return string(r)
}
