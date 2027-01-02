package admin

import (
	"context"
	"errors"
	"net"
	"strings"

	"github.com/goliatone/go-admin/admin/internal/listquery"
	"github.com/goliatone/go-admin/internal/primitives"
	auth "github.com/goliatone/go-auth"
	router "github.com/goliatone/go-router"
)

type menuByLocationWithOptions interface {
	MenuByLocationWithOptions(ctx context.Context, location, locale string, opts SiteMenuReadOptions) (*Menu, error)
}

type menuByCodeWithOptions interface {
	MenuByCodeWithOptions(ctx context.Context, code, locale string, opts SiteMenuReadOptions) (*Menu, error)
}

type siteRequestOptions struct {
	Query SiteQuery   `json:"query"`
	List  ListOptions `json:"list"`
}

// RegisterPublicAPI registers read-only endpoints for content delivery.
func (a *Admin) RegisterPublicAPI(r AdminRouter) {
	if r == nil {
		return
	}
	target := r
	if siteReadRequiresAuth(a) && a != nil && a.authenticator != nil {
		target = wrapAdminRouter(r, a.authWrapper())
	}
	register := func(route string, handler router.HandlerFunc) {
		path := publicAPIRoutePath(a, route)
		if path == "" {
			return
		}
		target.Get(path, handler)
	}

	// Legacy read routes.
	register("content", a.handlePublicContentList)
	register("content.type", a.handlePublicContentList)
	register("content.item", a.handlePublicContent)
	register("menu", a.handlePublicMenu)
	register("preview", a.handlePublicPreview)

	// Normalized site routes.
	register(SiteRouteContentList, a.handleSiteContentList)
	register(SiteRouteContentDetail, a.handleSiteContentDetail)
	register(SiteRouteNavigationLegacy, a.handleSiteMenuByLocation)
	a.registerSiteMenuRoutes(target)
}

func (a *Admin) registerPreviewRoutes() {
	if a == nil || a.preview == nil || a.router == nil {
		return
	}
	path := adminAPIRoutePath(a, "preview")
	if path == "" {
		return
	}
	target := a.router
	if siteReadRequiresAuth(a) && a.authenticator != nil {
		target = wrapAdminRouter(a.router, a.authWrapper())
	}
	target.Get(path, a.handlePublicPreview)
}

func (a *Admin) registerSiteMenuRoutes(r AdminRouter) {
	if a == nil || r == nil {
		return
	}
	locationPath := strings.TrimSpace(publicAPIRoutePath(a, SiteRouteMenuByLocation))
	if locationPath == "" {
		return
	}
	base := strings.TrimSuffix(locationPath, "/:location")
	if base == locationPath {
		base = strings.TrimRight(locationPath, "/")
	}
	if base == "" {
		return
	}
	r.Get(base+"/*menu_ref", a.handleSiteMenuDispatch)
}

func (a *Admin) handlePublicContent(c router.Context) error {
	if err := a.authorizeSiteRead(c); err != nil {
		return writeError(c, err)
	}
	if a.contentSvc == nil {
		return writeError(c, serviceUnavailableDomainError("content service not available", map[string]any{
			"service": "content",
		}))
	}
	options := a.parseSiteRequestOptions(c, false)
	if err := a.authorizeSiteDraftRead(c, options.Query, false); err != nil {
		return writeError(c, err)
	}
	contentType := publicContentType(c)
	slug := c.Param("slug", "")
	if slug == "" {
		slug = c.Query("slug")
	}
	if slug == "" {
		return writeError(c, validationDomainError("content slug required", map[string]any{
			"field": "slug",
		}))
	}
	ctx := a.siteContextFromRequest(c, options.Query.Locale)
	content, err := a.findPublicContent(ctx, options.Query.Locale, contentType, slug, c.Query("category"), options.Query.IncludeDrafts)
	if err != nil {
		return writeError(c, err)
	}
	if content != nil {
		return writeJSON(c, content)
	}
	return writeError(c, ErrNotFound)
}

func (a *Admin) handlePublicContentList(c router.Context) error {
	if err := a.authorizeSiteRead(c); err != nil {
		return writeError(c, err)
	}
	if a.contentSvc == nil {
		return writeError(c, serviceUnavailableDomainError("content service not available", map[string]any{
			"service": "content",
		}))
	}

	options := a.parseSiteRequestOptions(c, false)
	if err := a.authorizeSiteDraftRead(c, options.Query, false); err != nil {
		return writeError(c, err)
	}
	contentType := publicContentType(c)
	category := c.Query("category")
	slug := c.Query("slug")
	ctx := a.siteContextFromRequest(c, options.Query.Locale)

	contents, err := a.listPublicContentsRaw(ctx, options.Query.Locale, contentType, category, options.Query.IncludeDrafts)
	if err != nil {
		return writeError(c, err)
	}

	if slug != "" {
		for i := range contents {
			if contentMatchesSlug(contents[i], slug) {
				return writeJSON(c, contents[i])
			}
		}
		return writeError(c, ErrNotFound)
	}
	return writeJSON(c, contents)
}

func (a *Admin) handleSiteContentList(c router.Context) error {
	if err := a.authorizeSiteRead(c); err != nil {
		return writeError(c, err)
	}
	if a.contentSvc == nil {
		return writeError(c, serviceUnavailableDomainError("content service not available", map[string]any{
			"service": "content",
		}))
	}
	options := a.parseSiteRequestOptions(c, true)
	if err := a.authorizeSiteDraftRead(c, options.Query, false); err != nil {
		return writeError(c, err)
	}

	contentType := publicContentType(c)
	ctx := a.siteContextFromRequest(c, options.Query.Locale)
	contents, err := a.listPublicContentsRaw(ctx, options.Query.Locale, contentType, c.Query("category"), options.Query.IncludeDrafts)
	if err != nil {
		return writeError(c, err)
	}
	if !siteLocaleFallbackAllowed(a) {
		contents = filterMissingRequestedLocale(contents)
	}

	records := a.contentRecordsForSite(contents, options.Query.Locale)
	paged, total := applyListOptionsToRecordMaps(records, options.List, listRecordOptions{
		PredicateMatcher: cmsContentRecordPredicateMatcher,
		SearchMatcher:    cmsContentRecordSearchMatcher,
	})
	meta := siteMetaForList(options.Query, total, paged)
	return writeJSON(c, SiteContentListResponse{Data: paged, Meta: meta})
}

func (a *Admin) handleSiteContentDetail(c router.Context) error {
	if err := a.authorizeSiteRead(c); err != nil {
		return writeError(c, err)
	}
	if a.contentSvc == nil {
		return writeError(c, serviceUnavailableDomainError("content service not available", map[string]any{
			"service": "content",
		}))
	}
	options := a.parseSiteRequestOptions(c, true)
	if err := a.authorizeSiteDraftRead(c, options.Query, false); err != nil {
		return writeError(c, err)
	}

	contentType := publicContentType(c)
	slug := strings.TrimSpace(c.Param("slug", ""))
	if slug == "" {
		slug = strings.TrimSpace(c.Query("slug"))
	}
	if slug == "" {
		return writeError(c, validationDomainError("content slug required", map[string]any{
			"field": "slug",
		}))
	}
	ctx := a.siteContextFromRequest(c, options.Query.Locale)
	content, err := a.findPublicContent(ctx, options.Query.Locale, contentType, slug, c.Query("category"), options.Query.IncludeDrafts)
	if err != nil {
		return writeError(c, err)
	}
	if content == nil {
		return writeError(c, ErrNotFound)
	}
	record := a.contentRecordForSite(*content, options.Query.Locale)
	meta := siteMetaForRecord(options.Query, record)
	return writeJSON(c, SiteContentDetailResponse{Data: record, Meta: meta})
}

func (a *Admin) handlePublicMenu(c router.Context) error {
	if err := a.authorizeSiteRead(c); err != nil {
		return writeError(c, err)
	}
	if a.menuSvc == nil {
		return writeError(c, serviceUnavailableDomainError("menu service not available", map[string]any{
			"service": "menu",
		}))
	}
	location := c.Param("location", "")
	options := a.parseSiteRequestOptions(c, true)
	ctx := a.siteContextFromRequest(c, options.Query.Locale)
	previewValidated := false
	if token := strings.TrimSpace(options.Query.PreviewToken); token != "" {
		validated, err := a.previewTokenFromQuery(token)
		if err != nil {
			return writeError(c, err)
		}
		previewValidated = previewTokenAllowsMenuDrafts(validated)
		_, env := splitPreviewEntityType(validated.EntityType)
		if env != "" {
			ctx = WithEnvironment(ctx, env)
		}
		if previewValidated {
			options.Query.IncludeDrafts = true
		}
	}
	if err := a.authorizeSiteDraftRead(c, options.Query, previewValidated); err != nil {
		return writeError(c, err)
	}
	menu, err := a.menuByLocation(ctx, location, options.menuReadOptions(c, a))
	if err != nil {
		return writeError(c, err)
	}
	menu = LocalizeMenu(menu, a.translator, options.Query.Locale)
	if menu != nil && a.contentSvc != nil {
		a.resolveMenuTargets(ctx, menu.Items, options.Query.Locale)
	}
	return writeJSON(c, menu)
}

func (a *Admin) handleSiteMenuByLocation(c router.Context) error {
	return a.handleSiteMenuByLocationPath(c, c.Param("location", ""))
}

func (a *Admin) handleSiteMenuDispatch(c router.Context) error {
	raw := strings.Trim(strings.TrimSpace(c.Param("menu_ref", "")), "/")
	if raw == "" {
		return writeError(c, validationDomainError("menu location required", map[string]any{
			"field": "location",
		}))
	}
	if after, ok := strings.CutPrefix(raw, "code/"); ok {
		code := strings.Trim(after, "/")
		return a.handleSiteMenuByCodePath(c, code)
	}
	return a.handleSiteMenuByLocationPath(c, raw)
}

func (a *Admin) handleSiteMenuByLocationPath(c router.Context, location string) error {
	location = strings.TrimSpace(location)
	if location == "" {
		return writeError(c, validationDomainError("menu location required", map[string]any{
			"field": "location",
		}))
	}
	return a.handleSiteMenuPath(c, location, "location", "menu location required", func(ctx context.Context, value string, opts SiteMenuReadOptions) (*Menu, error) {
		return a.menuByLocation(ctx, value, opts)
	})
}

func (a *Admin) handleSiteMenuByCodePath(c router.Context, code string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return writeError(c, validationDomainError("menu code required", map[string]any{"field": "code"}))
	}
	return a.handleSiteMenuPath(c, code, "code", "menu code required", func(ctx context.Context, value string, opts SiteMenuReadOptions) (*Menu, error) {
		return a.menuByCode(ctx, value, opts)
	})
}

func (a *Admin) handleSiteMenuPath(
	c router.Context,
	value string,
	field string,
	requiredMessage string,
	resolve func(context.Context, string, SiteMenuReadOptions) (*Menu, error),
) error {
	if err := a.authorizeSiteRead(c); err != nil {
		return writeError(c, err)
	}
	if a.menuSvc == nil {
		return writeError(c, serviceUnavailableDomainError("menu service not available", map[string]any{
			"service": "menu",
		}))
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return writeError(c, validationDomainError(requiredMessage, map[string]any{"field": field}))
	}
	options := a.parseSiteRequestOptions(c, true)
	ctx := a.siteContextFromRequest(c, options.Query.Locale)
	previewValidated := false
	if token := strings.TrimSpace(options.Query.PreviewToken); token != "" {
		validated, err := a.previewTokenFromQuery(token)
		if err != nil {
			return writeError(c, err)
		}
		previewValidated = previewTokenAllowsMenuDrafts(validated)
		_, env := splitPreviewEntityType(validated.EntityType)
		if env != "" {
			ctx = WithEnvironment(ctx, env)
		}
		if previewValidated {
			options.Query.IncludeDrafts = true
		}
	}
	if err := a.authorizeSiteDraftRead(c, options.Query, previewValidated); err != nil {
		return writeError(c, err)
	}
	menuReadOpts := options.menuReadOptions(c, a)
	if menuReadOpts.ViewProfile == "" && previewValidated {
		menuReadOpts.ViewProfile = strings.TrimSpace(options.Query.ViewProfile)
	}
	menu, err := resolve(ctx, value, menuReadOpts)
	if err != nil {
		return writeError(c, err)
	}
	menu = LocalizeMenu(menu, a.translator, options.Query.Locale)
	if menu != nil && a.contentSvc != nil {
		a.resolveMenuTargets(ctx, menu.Items, options.Query.Locale)
	}
	query := options.Query
	query.ViewProfile = menuReadOpts.ViewProfile
	return writeJSON(c, SiteMenuResponse{Data: menu, Meta: siteMetaForMenu(query)})
}

func (a *Admin) handlePublicPreview(c router.Context) error {
	if err := a.authorizeSiteRead(c); err != nil {
		return writeError(c, err)
	}
	tokenString := c.Param("token", "")
	if a.preview == nil {
		return writeError(c, serviceUnavailableDomainError("preview service not available", map[string]any{
			"service": "preview",
		}))
	}

	token, err := a.preview.Validate(tokenString)
	if err != nil {
		return writeError(c, err)
	}

	if a.contentSvc == nil {
		return writeError(c, serviceUnavailableDomainError("content service not available", map[string]any{
			"service": "content",
		}))
	}

	locale := publicLocale(a, c)
	entityType, env := splitPreviewEntityType(token.EntityType)
	ctx := a.siteContextFromRequest(c, locale)
	if env != "" {
		ctx = WithEnvironment(ctx, env)
	}

	shown, err := a.previewedEntry(ctx, a.siteEntries(WithContentChannel(ctx, env)), entityType, token.ContentID, locale)
	if err != nil {
		return writeError(c, err)
	}
	return writeJSON(c, shown)
}

// previewedEntry returns the entry or the page of a preview link without its secrets.
func (a *Admin) previewedEntry(ctx context.Context, entries publicEntries, entityType, id, locale string) (any, error) {
	content, err := a.contentSvc.Content(ctx, id, locale)
	if content != nil && matchesContentType(CMSContent{ContentTypeSlug: CMSPageContentTypeSlug}, entityType) &&
		!IsCMSPageContentRecord(content.ContentType, content.ContentTypeSlug) {
		content = nil // In memory, a page and another entry can share an id.
	}
	if err == nil && content != nil {
		applyEmbeddedBlocksToContent(content)
		return entries.content(*content)
	}
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	page, err := a.contentSvc.Page(ctx, id, locale)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return nil, ErrNotFound
	}
	applyEmbeddedBlocksToPage(page)
	return entries.page(*page)
}

func (a *Admin) parseSiteRequestOptions(c router.Context, includeContributionsDefault bool) siteRequestOptions {
	listOpts := parseListOptions(c)
	query := SiteQuery{
		Locale:               publicLocale(a, c),
		Page:                 listOpts.Page,
		PerPage:              listOpts.PerPage,
		Sort:                 strings.TrimSpace(listOpts.SortBy),
		SortDesc:             listOpts.SortDesc,
		Fields:               append([]string{}, listOpts.Fields...),
		Filters:              siteFilterValues(listOpts.Filters),
		Q:                    strings.TrimSpace(listOpts.Search),
		IncludeDrafts:        queryBool(c, "include_drafts", false),
		IncludeContributions: queryBool(c, "include_contributions", includeContributionsDefault),
		PreviewToken:         strings.TrimSpace(c.Query("preview_token")),
		ViewProfile:          strings.TrimSpace(c.Query("view_profile")),
	}
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PerPage <= 0 {
		query.PerPage = 10
	}
	return siteRequestOptions{Query: query, List: listOpts}
}

func (o siteRequestOptions) menuReadOptions(c router.Context, admin *Admin) SiteMenuReadOptions {
	viewProfile := o.Query.ViewProfile
	if strings.TrimSpace(viewProfile) != "" && !siteViewProfileOverrideAllowed(c, admin) {
		viewProfile = ""
	}
	return SiteMenuReadOptions{
		Locale:               o.Query.Locale,
		IncludeDrafts:        o.Query.IncludeDrafts,
		IncludeContributions: o.Query.IncludeContributions,
		PreviewToken:         o.Query.PreviewToken,
		ViewProfile:          strings.TrimSpace(viewProfile),
	}
}

func (a *Admin) siteContextFromRequest(c router.Context, locale string) context.Context {
	ctx := c.Context()
	if strings.TrimSpace(locale) != "" {
		ctx = WithLocale(ctx, locale)
	}
	ctx = WithLocaleFallback(ctx, siteLocaleFallbackAllowed(a))
	if channel := strings.TrimSpace(resolveContentChannelFromRouter(c)); channel != "" {
		ctx = WithContentChannel(ctx, channel)
	}
	return ctx
}

func siteLocaleFallbackAllowed(a *Admin) bool {
	if a == nil || a.config.Site.AllowLocaleFallback == nil {
		return true
	}
	return *a.config.Site.AllowLocaleFallback
}

func (a *Admin) authorizeSiteRead(c router.Context) error {
	if a == nil || siteAllowsUnauthenticatedReads(a) {
		return nil
	}
	if c == nil || !authenticatedAdminRequest(c.Context()) {
		return ErrForbidden
	}
	permission := strings.TrimSpace(a.config.Site.ReadPermission)
	return requirePermissionWithAuthorizer(a.authorizer, c.Context(), permission, "site")
}

func siteAllowsUnauthenticatedReads(a *Admin) bool {
	if a == nil {
		return false
	}
	if a.config.Site.Protected {
		return false
	}
	return a.config.Site.AllowUnauthenticatedReads
}

func siteReadRequiresAuth(a *Admin) bool {
	return !siteAllowsUnauthenticatedReads(a)
}

func (a *Admin) authorizeSiteDraftRead(c router.Context, query SiteQuery, previewValidated bool) error {
	if !query.IncludeDrafts {
		return nil
	}
	if previewValidated {
		return nil
	}
	if a != nil && a.config.Site.TrustPrivateNetworkDraftReads && isInternalSiteRequest(c) {
		return nil
	}
	permission := PermAdminSiteReadDrafts
	if a != nil {
		permission = strings.TrimSpace(a.config.Site.DraftReadPermission)
	}
	if permission == "" {
		permission = PermAdminSiteReadDrafts
	}
	if c != nil && authenticatedAdminRequest(c.Context()) && a != nil && permissionAllowed(a.authorizer, c.Context(), permission, "site") {
		return nil
	}
	return permissionDenied(permission, "site")
}

func isInternalSiteRequest(c router.Context) bool {
	if c == nil {
		return false
	}
	if siteRequestHasForwardedClientIP(c) {
		return false
	}
	host := net.ParseIP(strings.TrimSpace(c.IP()))
	if host == nil {
		return false
	}
	return host.IsLoopback() || host.IsPrivate()
}

func siteRequestHasForwardedClientIP(c router.Context) bool {
	if c == nil {
		return false
	}
	for _, header := range []string{"X-Forwarded-For", "Forwarded", "X-Real-IP"} {
		if strings.TrimSpace(c.Header(header)) != "" {
			return true
		}
	}
	return false
}

func hasAuthActor(ctx context.Context) bool {
	actor, ok := auth.ActorFromContext(ctx)
	return ok && actor != nil
}

func authenticatedAdminRequest(ctx context.Context) bool {
	return hasAuthActor(ctx) || authenticatedRequestFromContext(ctx)
}

func siteViewProfileOverrideAllowed(c router.Context, admin *Admin) bool {
	if c == nil || !authenticatedAdminRequest(c.Context()) {
		return false
	}
	if admin == nil {
		return false
	}
	permission := strings.TrimSpace(admin.config.Site.ViewProfileOverridePermission)
	return permissionAllowedWithOptionalAuthorizer(admin.authorizer, c.Context(), permission, "site")
}

func (a *Admin) previewTokenFromQuery(token string) (*PreviewToken, error) {
	if strings.TrimSpace(token) == "" {
		return nil, nil
	}
	if a == nil || a.preview == nil {
		return nil, serviceUnavailableDomainError("preview service not available", map[string]any{"service": "preview"})
	}
	return a.preview.Validate(token)
}

func (a *Admin) menuByLocation(ctx context.Context, location string, opts SiteMenuReadOptions) (*Menu, error) {
	if a == nil || a.menuSvc == nil {
		return nil, ErrNotFound
	}
	if svc, ok := a.menuSvc.(menuByLocationWithOptions); ok && svc != nil {
		return svc.MenuByLocationWithOptions(ctx, location, opts.Locale, opts)
	}
	return a.menuSvc.MenuByLocation(ctx, location, opts.Locale)
}

func (a *Admin) menuByCode(ctx context.Context, code string, opts SiteMenuReadOptions) (*Menu, error) {
	if a == nil || a.menuSvc == nil {
		return nil, ErrNotFound
	}
	if svc, ok := a.menuSvc.(menuByCodeWithOptions); ok && svc != nil {
		return svc.MenuByCodeWithOptions(ctx, code, opts.Locale, opts)
	}
	return a.menuSvc.Menu(ctx, code, opts.Locale)
}

func (a *Admin) resolveMenuTargets(ctx context.Context, items []MenuItem, locale string) {
	for i := range items {
		item := &items[i]
		a.resolveMenuItemTarget(ctx, item, locale)
		a.resolveMenuTargets(ctx, item.Children, locale)
	}
}

func (a *Admin) resolveMenuItemTarget(ctx context.Context, item *MenuItem, locale string) {
	if a == nil || a.contentSvc == nil || item == nil || item.Target == nil || menuItemHasTargetURL(item.Target) {
		return
	}
	if url := a.resolvePageTargetURL(ctx, item.Target, locale); url != "" {
		item.Target["url"] = url
		return
	}
	if url := a.resolveContentTargetURL(ctx, item.Target, locale); url != "" {
		item.Target["url"] = url
	}
}

func menuItemHasTargetURL(target map[string]any) bool {
	rawURL, ok := target["url"].(string)
	return ok && strings.TrimSpace(rawURL) != ""
}

func (a *Admin) resolvePageTargetURL(ctx context.Context, target map[string]any, locale string) string {
	pageID, ok := target["page_id"].(string)
	if !ok || pageID == "" {
		return ""
	}
	page, err := a.contentSvc.Page(ctx, pageID, locale)
	if err != nil || page == nil {
		return ""
	}
	path := extractPathFromData(page.Data, page.Slug)
	if path == "" {
		return ""
	}
	return CanonicalPath(strings.TrimSpace(path), "")
}

func (a *Admin) resolveContentTargetURL(ctx context.Context, target map[string]any, locale string) string {
	contentID, ok := target["content_id"].(string)
	if !ok || contentID == "" {
		return ""
	}
	content, err := a.contentSvc.Content(ctx, contentID, locale)
	if err != nil || content == nil {
		return ""
	}
	return buildContentURL(content)
}

func extractPathFromData(data map[string]any, fallback string) string {
	return ExtractContentPath(data, nil, fallback)
}

func buildContentURL(content *CMSContent) string {
	if content == nil {
		return ""
	}
	segment := strings.Trim(primitives.FirstNonEmptyRaw(content.ContentTypeSlug, content.ContentType), "/")
	return CanonicalContentPath(segment, content.Slug)
}

func publicLocale(a *Admin, c router.Context) string {
	if a == nil {
		return ""
	}
	locale := strings.TrimSpace(c.Query("locale"))
	if locale == "" {
		locale = a.config.DefaultLocale
	}
	return locale
}

func publicContentType(c router.Context) string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(primitives.FirstNonEmptyRaw(
		c.Param("type", ""),
		c.Query("type"),
		c.Query("content_type"),
	))
}

func splitPreviewEntityType(raw string) (string, string) {
	entityType := strings.ToLower(strings.TrimSpace(raw))
	if entityType == "" {
		return "", ""
	}
	if idx := strings.LastIndex(entityType, "@"); idx > 0 && idx+1 < len(entityType) {
		env := strings.TrimSpace(entityType[idx+1:])
		entityType = strings.TrimSpace(entityType[:idx])
		return entityType, env
	}
	return entityType, ""
}

func previewTokenAllowsMenuDrafts(token *PreviewToken) bool {
	if token == nil {
		return false
	}
	entityType, _ := splitPreviewEntityType(token.EntityType)
	return previewEntityAllowsMenuDrafts(entityType)
}

func previewEntityAllowsMenuDrafts(raw string) bool {
	entityType := strings.ToLower(strings.TrimSpace(raw))
	if entityType == "" {
		return false
	}
	switch entityType {
	case "menu", "menus", "navigation", "menu_binding", "menu_bindings", "menu_view_profile", "menu_view_profiles":
		return true
	default:
		return false
	}
}

func (a *Admin) listPublicContentsRaw(ctx context.Context, locale, contentType, category string, includeDrafts bool) ([]CMSContent, error) {
	contents, err := a.listPublicContentsScoped(ctx, locale, contentType)
	if err != nil {
		return nil, err
	}
	out := make([]CMSContent, 0, len(contents))
	entries := a.siteEntries(ctx)
	for _, cnt := range contents {
		if !allowPublicStatus(cnt.Status, includeDrafts) {
			continue
		}
		if contentType != "" && !matchesContentType(cnt, contentType) {
			continue
		}
		applyEmbeddedBlocksToContent(&cnt)
		// Filters and search only see what the answer shows, so nobody can guess the rest.
		if cnt, err = entries.content(cnt); err != nil {
			return nil, err
		}
		if category != "" {
			if cat, ok := cnt.Data["category"].(string); !ok || !strings.EqualFold(strings.TrimSpace(cat), strings.TrimSpace(category)) {
				continue
			}
		}
		out = append(out, cnt)
	}
	return out, nil
}

func (a *Admin) listPublicContentsScoped(ctx context.Context, locale, contentType string) ([]CMSContent, error) {
	if a == nil || a.contentSvc == nil {
		return nil, ErrNotFound
	}
	contentTypeID := a.resolvePublicContentTypeID(ctx, contentType)
	if contentTypeID == "" {
		return a.contentSvc.Contents(ctx, locale)
	}
	svc, ok := resolveCMSContentListOptionsService(a.contentSvc)
	if !ok || svc == nil {
		return a.contentSvc.Contents(ctx, locale)
	}
	contents, err := svc.ContentsWithOptions(ctx, locale, WithTranslations(), WithDerivedFields(), WithContentTypeID(contentTypeID))
	if err == nil {
		return contents, nil
	}
	if errors.Is(err, ErrNotFound) {
		return a.contentSvc.Contents(ctx, locale)
	}
	return nil, err
}

func (a *Admin) resolvePublicContentTypeID(ctx context.Context, contentType string) string {
	contentType = strings.TrimSpace(contentType)
	if a == nil || contentType == "" {
		return ""
	}
	types := contentTypeServiceFromServices(a.contentSvc, a.contentTypeSvc)
	if types == nil {
		return ""
	}
	if ct, err := types.ContentTypeBySlug(ctx, contentType); err == nil && ct != nil {
		if id := strings.TrimSpace(ct.ID); id != "" {
			return id
		}
	}
	if ct, err := types.ContentType(ctx, contentType); err == nil && ct != nil {
		if id := strings.TrimSpace(ct.ID); id != "" {
			return id
		}
	}
	items, err := types.ContentTypes(ctx)
	if err != nil {
		return ""
	}
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item.Slug), contentType) ||
			strings.EqualFold(strings.TrimSpace(item.Name), contentType) ||
			strings.EqualFold(strings.TrimSpace(item.ID), contentType) {
			return strings.TrimSpace(item.ID)
		}
	}
	return ""
}

func (a *Admin) findPublicContent(ctx context.Context, locale, contentType, slug, category string, includeDrafts bool) (*CMSContent, error) {
	contents, err := a.listPublicContentsRaw(ctx, locale, contentType, category, includeDrafts)
	if err != nil {
		return nil, err
	}
	for i := range contents {
		if !contentMatchesSlug(contents[i], slug) {
			continue
		}
		if contents[i].MissingRequestedLocale && !localeFallbackAllowed(ctx) {
			requested := strings.TrimSpace(primitives.FirstNonEmptyRaw(locale, localeFromContext(ctx), contents[i].RequestedLocale))
			return nil, translationMissingNotFoundError(requested, contents[i].AvailableLocales, map[string]any{
				"content_type": primitives.FirstNonEmptyRaw(contents[i].ContentTypeSlug, contents[i].ContentType, contentType),
				"slug":         strings.TrimSpace(slug),
			})
		}
		return &contents[i], nil
	}
	return nil, nil
}

func (a *Admin) contentRecordsForSite(contents []CMSContent, locale string) []map[string]any {
	out := make([]map[string]any, 0, len(contents))
	for _, item := range contents {
		out = append(out, a.contentRecordForSite(item, locale))
	}
	return out
}

func (a *Admin) contentRecordForSite(item CMSContent, locale string) map[string]any {
	item = normalizeCMSContentLocaleState(item, locale)
	applyEmbeddedBlocksToContent(&item)
	return cmsContentRecord(item, cmsContentRecordOptions{
		includeBlocks:   true,
		includeData:     true,
		includeMetadata: true,
	})
}

func allowPublicStatus(status string, includeDrafts bool) bool {
	if includeDrafts {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(status), "published")
}

func matchesContentType(content CMSContent, contentType string) bool {
	filter := strings.TrimSpace(contentType)
	if filter == "" {
		return true
	}
	if strings.EqualFold(content.ContentTypeSlug, filter) || strings.EqualFold(content.ContentType, filter) {
		return true
	}
	if before, ok := strings.CutSuffix(filter, "s"); ok {
		filter = before
		if strings.EqualFold(content.ContentTypeSlug, filter) || strings.EqualFold(content.ContentType, filter) {
			return true
		}
	}
	if strings.HasSuffix(content.ContentTypeSlug, "s") && strings.EqualFold(strings.TrimSuffix(content.ContentTypeSlug, "s"), filter) {
		return true
	}
	if strings.HasSuffix(content.ContentType, "s") && strings.EqualFold(strings.TrimSuffix(content.ContentType, "s"), filter) {
		return true
	}
	return false
}

func contentMatchesSlug(content CMSContent, slug string) bool {
	if matchesSlug(content.Slug, slug) {
		return true
	}
	path := strings.TrimSpace(toString(content.Data["path"]))
	return matchesSlug(path, slug)
}

func matchesSlug(value, slug string) bool {
	value = strings.TrimSpace(value)
	slug = strings.TrimSpace(slug)
	if value == "" || slug == "" {
		return false
	}
	if strings.EqualFold(value, slug) {
		return true
	}
	return strings.EqualFold(strings.Trim(value, "/"), strings.Trim(slug, "/"))
}

func siteFilterValues(filters map[string]any) map[string][]string {
	if len(filters) == 0 {
		return map[string][]string{}
	}
	out := make(map[string][]string, len(filters))
	for key, raw := range filters {
		if strings.TrimSpace(key) == "" {
			continue
		}
		out[key] = append([]string{}, listquery.ValuesFromAny(raw)...)
	}
	return out
}

func queryBool(c router.Context, key string, def bool) bool {
	if c == nil {
		return def
	}
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return def
	}
	return toBool(raw)
}

func siteMetaForList(query SiteQuery, total int, records []map[string]any) SiteResponseMeta {
	meta := SiteResponseMeta{
		RequestedLocale: strings.TrimSpace(query.Locale),
		Page:            query.Page,
		PerPage:         query.PerPage,
		Total:           total,
		Query:           query,
	}
	if len(records) == 0 {
		return meta
	}
	if resolved := strings.TrimSpace(toString(records[0]["resolved_locale"])); resolved != "" {
		meta.ResolvedLocale = resolved
	} else {
		meta.ResolvedLocale = strings.TrimSpace(toString(records[0]["locale"]))
	}
	if meta.RequestedLocale == "" {
		meta.RequestedLocale = strings.TrimSpace(toString(records[0]["requested_locale"]))
	}
	return meta
}

func siteMetaForRecord(query SiteQuery, record map[string]any) SiteResponseMeta {
	meta := SiteResponseMeta{
		RequestedLocale: strings.TrimSpace(query.Locale),
		Query:           query,
	}
	if resolved := strings.TrimSpace(toString(record["resolved_locale"])); resolved != "" {
		meta.ResolvedLocale = resolved
	} else {
		meta.ResolvedLocale = strings.TrimSpace(toString(record["locale"]))
	}
	if meta.RequestedLocale == "" {
		meta.RequestedLocale = strings.TrimSpace(toString(record["requested_locale"]))
	}
	return meta
}

func siteMetaForMenu(query SiteQuery) SiteResponseMeta {
	return SiteResponseMeta{
		RequestedLocale: strings.TrimSpace(query.Locale),
		Query:           query,
	}
}

func filterMissingRequestedLocale(contents []CMSContent) []CMSContent {
	if len(contents) == 0 {
		return contents
	}
	out := make([]CMSContent, 0, len(contents))
	for _, content := range contents {
		if content.MissingRequestedLocale {
			continue
		}
		out = append(out, content)
	}
	return out
}
