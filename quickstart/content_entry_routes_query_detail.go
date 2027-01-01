package quickstart

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"

	"github.com/goliatone/go-admin/admin"
	authlib "github.com/goliatone/go-auth"
	router "github.com/goliatone/go-router"
	urlkit "github.com/goliatone/go-urlkit"
)

type contentEntryListViewParams struct {
	Panel                *admin.Panel
	PanelName            string
	ContentType          *admin.CMSContentType
	AdminCtx             admin.AdminContext
	Items                []map[string]any
	Total                int
	Filters              []map[string]any
	Columns              []map[string]any
	URLs                 urlkit.Resolver
	BasePath             string
	PreferencesAPI       string
	PreferencesWritable  bool
	Slug                 string
	ActionBase           string
	Routes               contentEntryRoutes
	RoutesMap            map[string]string
	DataTableID          string
	ListAPI              string
	BulkCtx              contentEntryBulkActionContext
	TranslationUXEnabled bool
	StateStoreCfg        PanelDataGridStateStoreOptions
	Request              router.Context
}

func (h *contentEntryHandlers) List(c router.Context) error {
	return h.listForPanel(c, "")
}

func (h *contentEntryHandlers) listForPanel(c router.Context, panelSlug string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	if guardErr := h.guardPanel(c, panelName, panel, "read"); guardErr != nil {
		return guardErr
	}
	schema := h.panelSchema(adminCtx, panel)
	filters := contentEntryFilters(schema)
	columns := contentEntryColumns(schema, contentType, filters, h.defaultRenderers)
	columns = h.withContentEntryBlockIcons(columns, adminCtx)
	var urls urlkit.Resolver
	if h.admin != nil {
		urls = h.admin.URLs()
	}
	basePath := resolveAdminBasePath(urls, h.cfg.BasePath)
	preferencesAPI, preferencesWritable := resolveAuthorizedAdminPreferencesAPICollectionPath(
		h.admin,
		h.cfg,
		basePath,
		c.Context(),
	)
	slug := contentTypeSlug(contentType, panelName)
	actionBase := path.Join(basePath, "content", slug)
	routes := newContentEntryRoutes(basePath, slug, adminCtx.Channel)
	routesMap := routes.routesMap()
	if contentTypeSchema(contentType, schema) == nil {
		routesMap["new"] = ""
		routesMap["create"] = ""
	}
	dataTableID := "content-" + slug
	listAPI := resolveAdminPanelAPICollectionURL(urls, h.cfg, basePath, panelName)
	bulkCtx := buildContentEntryBulkActionContext(h.admin, schema, panelName, c, urls, h.cfg, basePath)
	translationUXEnabled := h.translationUX && contentEntryPanelSupportsTranslationUX(panel)
	stateStoreCfg := h.listStateStoreConfig(panelName, preferencesAPI != "")

	viewCtx := h.contentEntryListViewContext(contentEntryListViewParams{
		Panel: panel, PanelName: panelName, ContentType: contentType, AdminCtx: adminCtx,
		Items: nil, Total: 0, Filters: filters, Columns: columns, URLs: urls,
		BasePath: basePath, PreferencesAPI: preferencesAPI, PreferencesWritable: preferencesWritable,
		Slug: slug, ActionBase: actionBase,
		Routes: routes, RoutesMap: routesMap, DataTableID: dataTableID, ListAPI: listAPI,
		BulkCtx: bulkCtx, TranslationUXEnabled: translationUXEnabled, StateStoreCfg: stateStoreCfg,
		Request: c,
	})
	if h.viewContext != nil {
		viewCtx = h.viewContext(viewCtx, panelName, c)
	}
	templateName := h.listTemplate
	if slug == "media" {
		mediaView := normalizeMediaContentEntryView(c.Query("view"))
		viewCtx = mergeViewContext(viewCtx, mediaContentEntryViewContext(basePath, mediaView))
		if mediaView == "grid" {
			templateName = "resources/media/gallery"
		}
	}
	return h.renderTemplate(c, contentTypeSlug(contentType, panelName), templateName, viewCtx)
}

func (h *contentEntryHandlers) contentEntryListViewContext(params contentEntryListViewParams) router.ViewContext {
	viewCtx := router.ViewContext{
		"title":                    h.cfg.Title,
		"base_path":                params.BasePath,
		"resource":                 "content",
		"resource_label":           contentTypeLabel(params.ContentType, params.PanelName),
		"routes":                   params.RoutesMap,
		"action_base":              params.ActionBase,
		"items":                    params.Items,
		"columns":                  params.Columns,
		"filters":                  params.Filters,
		"total":                    params.Total,
		"render_datagrid_shell":    strings.TrimSpace(params.ListAPI) != "",
		"datatable_id":             params.DataTableID,
		"list_api":                 params.ListAPI,
		"channel":                  params.AdminCtx.Channel,
		"channel_query_key":        admin.ContentChannelScopeQueryParam,
		"panel_name":               params.PanelName,
		"preferences_api_path":     params.PreferencesAPI,
		"preferences_api_writable": params.PreferencesAPI != "" && params.PreferencesWritable,
		"content_type":             contentEntryListContentTypePayload(params.ContentType, params.PanelName, params.Slug),
	}
	viewCtx = ApplyPanelBreadcrumbs(viewCtx, params.Panel, params.BasePath, contentTypeLabel(params.ContentType, params.PanelName), params.Routes.index(), BreadcrumbRouteList, nil)
	applyContentEntryBulkViewContext(viewCtx, params.BulkCtx)
	return mergeViewContext(viewCtx, h.contentEntryListCapabilities(params))
}

func contentEntryListContentTypePayload(contentType *admin.CMSContentType, panelName string, slug string) map[string]any {
	return map[string]any{
		"id":     contentTypeID(contentType),
		"name":   contentTypeLabel(contentType, panelName),
		"slug":   slug,
		"icon":   contentTypeIcon(contentType),
		"status": contentTypeStatus(contentType),
	}
}

func applyContentEntryBulkViewContext(viewCtx router.ViewContext, bulkCtx contentEntryBulkActionContext) {
	if len(bulkCtx.Primary) > 0 {
		viewCtx["bulk_actions_primary"] = bulkCtx.Primary
	}
	if len(bulkCtx.Overflow) > 0 {
		viewCtx["bulk_actions_overflow"] = bulkCtx.Overflow
	}
	if bulkCtx.BaseURL != "" && (len(bulkCtx.Primary) > 0 || len(bulkCtx.Overflow) > 0) {
		viewCtx["bulk_base"] = bulkCtx.BaseURL
	}
}

func (h *contentEntryHandlers) contentEntryListCapabilities(params contentEntryListViewParams) router.ViewContext {
	requestContext := context.Background()
	if params.Request != nil {
		requestContext = params.Request.Context()
	}
	definition := canonicalPanelName(params.PanelName)
	var exportConfig *admin.ExportConfig
	if h.admin != nil {
		exportConfig = h.admin.ResolvePanelExportConfig(requestContext, definition, params.AdminCtx.Channel)
	}
	bulkEnabled := params.BulkCtx.BaseURL != "" &&
		(len(params.BulkCtx.Primary) > 0 || len(params.BulkCtx.Overflow) > 0)
	capabilities := admin.ResolvePanelListCapabilities(bulkEnabled, exportConfig != nil)
	return BuildPanelViewCapabilities(h.cfg, PanelViewCapabilityOptions{
		BasePath:       params.BasePath,
		URLResolver:    params.URLs,
		Definition:     definition,
		Variant:        params.AdminCtx.Channel,
		ResolvedExport: exportConfig,
		Capabilities:   &capabilities,
		DataGrid: PanelDataGridConfigOptions{
			TableID:             params.DataTableID,
			APIEndpoint:         params.ListAPI,
			ActionBase:          params.ActionBase,
			PaginationMode:      "semantic",
			PreferencesEndpoint: params.PreferencesAPI,
			PreferencesWritable: params.PreferencesWritable,
			TranslationUX:       params.TranslationUXEnabled,
			EnableGroupedMode:   params.TranslationUXEnabled,
			DefaultViewMode:     contentEntryTranslationDefaultViewMode(params.TranslationUXEnabled),
			GroupByField:        contentEntryFamilyGroupByField(params.TranslationUXEnabled),
			StateStore:          params.StateStoreCfg,
			URLState:            h.dataGridURLState,
		},
	})
}

func mediaContentEntryViewContext(basePath string, view string) router.ViewContext {
	basePath = "/" + strings.Trim(strings.TrimSpace(basePath), "/")
	if basePath == "/" {
		basePath = ""
	}
	view = normalizeMediaContentEntryView(view)
	contentMediaPath := path.Join("/", strings.Trim(basePath, "/"), "content", "media")
	return router.ViewContext{
		"media_view":                  view,
		"media_gallery_path":          contentMediaPath + "?view=grid",
		"media_list_path":             contentMediaPath + "?view=list",
		"media_library_path":          path.Join("/", strings.Trim(basePath, "/"), "api", "media", "assets"),
		"media_item_path":             path.Join("/", strings.Trim(basePath, "/"), "api", "media", "assets", ":id"),
		"media_resolve_path":          path.Join("/", strings.Trim(basePath, "/"), "api", "media", "resolve"),
		"media_upload_path":           path.Join("/", strings.Trim(basePath, "/"), "api", "media", "upload"),
		"media_presign_path":          path.Join("/", strings.Trim(basePath, "/"), "api", "media", "presign"),
		"media_confirm_path":          path.Join("/", strings.Trim(basePath, "/"), "api", "media", "confirm"),
		"media_capabilities_path":     path.Join("/", strings.Trim(basePath, "/"), "api", "media", "capabilities"),
		"media_asset_url_template":    path.Join("/", strings.Trim(basePath, "/"), "api", "media", "delivery", ":id", "asset"),
		"media_stream_url_template":   path.Join("/", strings.Trim(basePath, "/"), "api", "media", "delivery", ":id", "stream"),
		"media_poster_url_template":   path.Join("/", strings.Trim(basePath, "/"), "api", "media", "delivery", ":id", "poster"),
		"media_download_url_template": path.Join("/", strings.Trim(basePath, "/"), "api", "media", "delivery", ":id", "download"),
		"media_default_value_mode":    string(admin.MediaValueModeURL),
	}
}

func normalizeMediaContentEntryView(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "grid") {
		return "grid"
	}
	return "list"
}

func (h *contentEntryHandlers) withContentEntryBlockIcons(columns []map[string]any, adminCtx admin.AdminContext) []map[string]any {
	if !contentEntryNeedsBlocksChips(columns) {
		return columns
	}
	iconMap := contentEntryBlockIconsMap(adminCtx, h.admin)
	if iconMap == nil {
		return columns
	}
	return contentEntryAttachBlocksIconMap(columns, iconMap)
}

func (h *contentEntryHandlers) listStateStoreConfig(panelName string, preferencesAvailable bool) PanelDataGridStateStoreOptions {
	stateStoreCfg := h.dataGridStateStore
	if strings.EqualFold(strings.TrimSpace(stateStoreCfg.Mode), "preferences") && !preferencesAvailable {
		stateStoreCfg.Mode = "local"
	}
	stateStoreConfigured := strings.TrimSpace(stateStoreCfg.Mode) != "" ||
		strings.TrimSpace(stateStoreCfg.Resource) != "" ||
		stateStoreCfg.SyncDebounceMS > 0 ||
		stateStoreCfg.HydrateTimeoutMS > 0 ||
		stateStoreCfg.MaxShareEntries > 0
	if stateStoreConfigured && strings.TrimSpace(stateStoreCfg.Resource) == "" {
		stateStoreCfg.Resource = panelName
	}
	return stateStoreCfg
}

func (h *contentEntryHandlers) Detail(c router.Context) error {
	return h.detailForPanel(c, "")
}

func (h *contentEntryHandlers) entryForPanel(c router.Context, panelSlug string, entryMode admin.PanelEntryMode) error {
	switch entryMode {
	case admin.PanelEntryModeDetailCurrentUser:
		adminCtx := adminContextFromRequest(h.admin, c, h.cfg.DefaultLocale)
		userID := strings.TrimSpace(adminCtx.UserID)
		if userID == "" {
			return admin.ErrForbidden
		}
		return h.detailForPanelWithID(c, panelSlug, userID)
	default:
		return h.listForPanel(c, panelSlug)
	}
}

func (h *contentEntryHandlers) detailForPanel(c router.Context, panelSlug string) error {
	return h.detailForPanelWithID(c, panelSlug, strings.TrimSpace(c.Param("id")))
}

func (h *contentEntryHandlers) detailForPanelWithID(c router.Context, panelSlug string, id string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	if guardErr := h.guardPanel(c, panelName, panel, "read"); guardErr != nil {
		return guardErr
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return admin.ErrNotFound
	}
	record, err := panel.Get(adminCtx, id)
	if err != nil {
		return contentEntryRouteError(panelName, "load detail record", id, err)
	}
	if record, err = h.redactedRecord(adminCtx, panel, contentType, record); err != nil {
		return err
	}
	routes := newContentEntryRoutes(h.cfg.BasePath, contentTypeSlug(contentType, panelName), adminCtx.Channel)
	baseSlug := contentTypeSlug(contentType, panelName)
	if record != nil {
		record = h.hydrateDetailRelationLinks(panelName, record, adminCtx.Channel)
		record = contentEntryAttachTranslationFamilyLink(record, h.adminURLs(), h.translationUX && contentEntryPanelSupportsTranslationUX(panel), adminCtx.Channel)
		record = contentEntryAttachTranslationLocaleLinks(record, routes, false, h.translationUX && contentEntryPanelSupportsTranslationUX(panel))
		record["actions"] = map[string]string{
			"edit":   routes.edit(id),
			"delete": routes.delete(id),
		}
	}
	fields := detailFieldsForRecord(h.panelSchema(adminCtx, panel), contentType, record)
	saveSuccess := queryParamEnabled(c, "saved")
	viewCtx := router.ViewContext{
		"title":          h.cfg.Title,
		"base_path":      h.cfg.BasePath,
		"resource":       "content",
		"resource_label": contentTypeLabel(contentType, panelName),
		"panel_name":     baseSlug,
		"routes":         routes.routesMap(),
		"resource_item":  record,
		"fields":         fields,
		"upload_success": queryParamEnabled(c, "created"),
		"saved":          saveSuccess,
		"save_success":   saveSuccess,
		"content_type": map[string]any{
			"id":     contentTypeID(contentType),
			"name":   contentTypeLabel(contentType, panelName),
			"slug":   baseSlug,
			"icon":   contentTypeIcon(contentType),
			"status": contentTypeStatus(contentType),
		},
	}
	viewCtx = ApplyPanelBreadcrumbs(
		viewCtx,
		panel,
		resolveAdminBasePath(h.adminURLs(), h.cfg.BasePath),
		contentTypeLabel(contentType, panelName),
		routes.index(),
		BreadcrumbRouteDetail,
		record,
	)
	if h.viewContext != nil {
		viewCtx = h.viewContext(viewCtx, panelName, c)
	}
	return h.renderTemplate(c, contentTypeSlug(contentType, panelName), h.detailTemplate, viewCtx)
}

func (h *contentEntryHandlers) resolvePanelContext(c router.Context, panelSlug string) (*admin.Panel, string, *admin.CMSContentType, admin.AdminContext, error) {
	if h.admin == nil || h.admin.Registry() == nil {
		return nil, "", nil, admin.AdminContext{}, admin.ErrNotFound
	}
	name := strings.TrimSpace(panelSlug)
	fromContentNameParam := false
	if name == "" && c != nil {
		name = strings.TrimSpace(c.Param("name"))
		fromContentNameParam = name != ""
	}
	if name == "" {
		return nil, "", nil, admin.AdminContext{}, admin.ErrNotFound
	}
	adminCtx := adminContextFromRequest(h.admin, c, h.cfg.DefaultLocale)
	panel, panelName, err := h.panelFor(name, adminCtx.Channel)
	if err != nil {
		return nil, "", nil, adminCtx, err
	}
	// Generic /content/:name routes should not serve panels that explicitly own
	// their UI route surface (e.g. /users is owned by dedicated handlers).
	if fromContentNameParam && panel != nil && panel.UIRouteMode() == admin.PanelUIRouteModeCustom {
		return nil, "", nil, adminCtx, admin.ErrNotFound
	}
	contentType, err := h.contentTypeFor(adminCtx.Context, name, adminCtx.Channel)
	if err != nil {
		if !errors.Is(err, admin.ErrNotFound) {
			return nil, "", nil, adminCtx, err
		}
		contentType = nil
	}
	return panel, panelName, contentType, adminCtx, nil
}

func (h *contentEntryHandlers) panelFor(slug string, env string) (*admin.Panel, string, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, "", admin.ErrNotFound
	}
	panelName := slug
	if strings.TrimSpace(env) != "" {
		panelName = slug + "@" + strings.TrimSpace(env)
	}
	if panel, ok := h.admin.Registry().Panel(panelName); ok && panel != nil {
		return panel, panelName, nil
	}
	if panel, ok := h.admin.Registry().Panel(slug); ok && panel != nil {
		return panel, slug, nil
	}
	return nil, panelName, admin.ErrNotFound
}

func (h *contentEntryHandlers) contentTypeFor(ctx context.Context, slug string, env string) (*admin.CMSContentType, error) {
	if h.contentTypes == nil {
		return nil, admin.ErrNotFound
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, admin.ErrNotFound
	}
	env = strings.TrimSpace(env)
	if env == "" {
		contentType, err := h.contentTypes.ContentTypeBySlug(ctx, slug)
		if err != nil {
			return nil, err
		}
		if !contentEntryContentTypePublished(contentType) {
			return nil, admin.ErrNotFound
		}
		return contentType, nil
	}
	types, err := h.contentTypes.ContentTypes(ctx)
	if err != nil {
		return nil, err
	}
	for _, ct := range types {
		ctChannel := strings.TrimSpace(admin.CMSContentTypeChannel(ct))
		if !strings.EqualFold(ctChannel, env) {
			continue
		}
		if !contentEntryContentTypePublished(&ct) {
			continue
		}
		panelSlug := contentTypePanelSlug(&ct)
		if strings.EqualFold(strings.TrimSpace(ct.Slug), slug) || (panelSlug != "" && strings.EqualFold(panelSlug, slug)) {
			contentType := ct
			return &contentType, nil
		}
	}
	contentType, err := h.contentTypes.ContentTypeBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if !contentEntryContentTypePublished(contentType) {
		return nil, admin.ErrNotFound
	}
	return contentType, nil
}

func contentEntryContentTypePublished(contentType *admin.CMSContentType) bool {
	if contentType == nil {
		return false
	}
	status := strings.ToLower(strings.TrimSpace(contentType.Status))
	return status == "active" || status == "published"
}

func (h *contentEntryHandlers) hydrateDetailRelationLinks(panelName string, record map[string]any, channel string) map[string]any {
	if len(record) == 0 {
		return record
	}
	var urls urlkit.Resolver
	if h != nil && h.admin != nil {
		urls = h.admin.URLs()
	}
	links := contentEntryRecordLinks(record["links"])
	for key, rawID := range record {
		key = strings.TrimSpace(key)
		if key == "" || key == "id" || !strings.HasSuffix(strings.ToLower(key), "_id") {
			continue
		}
		relationID := strings.TrimSpace(anyToString(rawID))
		if relationID == "" {
			continue
		}
		relationName := strings.TrimSuffix(key, "_id")
		relationPanel := h.resolveRelationPanelName(panelName, relationName, channel)
		if relationPanel == "" {
			continue
		}
		relationURL := strings.TrimSpace(resolveAdminPanelDetailURL(urls, h.cfg.BasePath, relationPanel, relationID))
		if relationURL == "" {
			continue
		}
		relationURL = contentEntryURLWithChannel(relationURL, channel)
		record[relationName+"_url"] = relationURL
		links[relationName] = relationURL
		links[key] = relationURL
	}
	if len(links) > 0 {
		record["links"] = links
	}
	return record
}

func (h *contentEntryHandlers) resolveRelationPanelName(panelName, relationName, env string) string {
	candidates := relationPanelCandidates(panelName, relationName)
	if len(candidates) == 0 {
		return ""
	}
	env = strings.TrimSpace(env)
	registry := h.admin
	if registry == nil || registry.Registry() == nil {
		return candidates[0]
	}
	for _, candidate := range candidates {
		if _, ok := registry.Registry().Panel(candidate); ok {
			return candidate
		}
		if env != "" {
			if _, ok := registry.Registry().Panel(candidate + "@" + env); ok {
				return candidate
			}
		}
	}
	return ""
}

func relationPanelCandidates(panelName, relationName string) []string {
	relationName = strings.TrimSpace(relationName)
	if relationName == "" {
		return nil
	}
	normalized := strings.ReplaceAll(relationName, "-", "_")
	plural := normalizeRelationPlural(normalized)
	prefix := relationPanelPrefix(panelName)
	out := make([]string, 0, 6)
	add := func(candidate string) {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			return
		}
		for _, existing := range out {
			if strings.EqualFold(existing, candidate) {
				return
			}
		}
		out = append(out, candidate)
	}
	if prefix != "" {
		add(prefix + "_" + plural)
		add(prefix + "_" + normalized)
	}
	add(plural)
	add(normalized)
	return out
}

func relationPanelPrefix(panelName string) string {
	panelName = strings.TrimSpace(canonicalPanelName(panelName))
	if panelName == "" {
		return ""
	}
	split := strings.FieldsFunc(panelName, func(r rune) bool {
		return r == '_' || r == '-'
	})
	if len(split) < 2 {
		return ""
	}
	return strings.TrimSpace(split[0])
}

func normalizeRelationPlural(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasSuffix(value, "s") {
		return value
	}
	return value + "s"
}

func contentEntryRecordLinks(raw any) map[string]string {
	links := map[string]string{}
	switch typed := raw.(type) {
	case map[string]string:
		for key, value := range typed {
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			if key == "" || value == "" {
				continue
			}
			links[key] = value
		}
	case map[string]any:
		for key, value := range typed {
			key = strings.TrimSpace(key)
			parsed := strings.TrimSpace(anyToString(value))
			if key == "" || parsed == "" {
				continue
			}
			links[key] = parsed
		}
	}
	return links
}

func contentEntryURLWithChannel(rawURL, channel string) string {
	rawURL = strings.TrimSpace(rawURL)
	channel = strings.TrimSpace(channel)
	if rawURL == "" || channel == "" {
		return rawURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	query := parsed.Query()
	if strings.TrimSpace(query.Get("channel")) == "" {
		query.Set("channel", channel)
		parsed.RawQuery = query.Encode()
	}
	return parsed.String()
}

func (h *contentEntryHandlers) guardPanel(c router.Context, panelName string, panel *admin.Panel, action string) error {
	if c == nil {
		return admin.ErrForbidden
	}
	permission := strings.TrimSpace(h.permission)
	if permission == "" && panel != nil {
		perms := panel.Schema().Permissions
		switch action {
		case "read":
			permission = perms.View
		case "create":
			permission = perms.Create
		case "edit":
			permission = perms.Edit
		case "delete":
			permission = perms.Delete
		}
	}
	if permission != "" {
		if authz := h.admin.Authorizer(); authz != nil {
			if authz.Can(c.Context(), permission, panelName) {
				return nil
			}
			return admin.ErrForbidden
		}
	}
	resource := h.authResource
	if resource == "" {
		resource = "admin"
	}
	if authlib.Can(c.Context(), resource, action) {
		return nil
	}
	if permission == "" {
		return nil
	}
	return admin.ErrForbidden
}
