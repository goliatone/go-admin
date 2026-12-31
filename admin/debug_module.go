package admin

import (
	"context"
	debugpanels "github.com/goliatone/go-admin/admin/internal/debugpanels"
	"github.com/goliatone/go-admin/admin/routing"
	debugregistry "github.com/goliatone/go-admin/debug"
	templateview "github.com/goliatone/go-admin/internal/templateview"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
	fiber3 "github.com/gofiber/fiber/v3"
	dashcmp "github.com/goliatone/go-dashboard/components/dashboard"
	dashboardrouter "github.com/goliatone/go-dashboard/components/dashboard/gorouter"
	router "github.com/goliatone/go-router"
	urlkit "github.com/goliatone/go-urlkit"
	"github.com/julienschmidt/httprouter"
)

const (
	debugModuleID                 = "debug"
	debugRoutingSlug              = "debug_tools"
	debugRouteKey                 = "debug_tools.index"
	debugWSRouteKey               = "debug_tools.ws"
	debugSessionWSRouteKey        = "debug_tools.session_ws"
	debugREPLAppRouteKey          = "debug_tools.repl_app"
	debugREPLShellRouteKey        = "debug_tools.repl_shell"
	debugPanelsRouteKey           = "debug_tools.api.panels"
	debugSnapshotRouteKey         = "debug_tools.api.snapshot"
	debugCommandRunLookupRouteKey = "debug_tools.api.command_run_lookup"
	debugSessionsRouteKey         = "debug_tools.api.sessions"
	debugClearRouteKey            = "debug_tools.api.clear"
	debugClearPanelRouteKey       = "debug_tools.api.clear_panel"
	debugPanelActionRouteKey      = "debug_tools.api.panel_action"
	debugDoctorActionRouteKey     = "debug_tools.api.doctor_action"
	debugPanelOrderPrefsRouteKey  = "debug_tools.api.panel_order_preferences"
	debugErrorsRouteKey           = "debug_tools.api.errors"
	debugDashboardRouteKey        = "debug_tools.api.dashboard"
	debugDashboardWidgetsRouteKey = "debug_tools.api.dashboard_widgets"
	debugDashboardWidgetRouteKey  = "debug_tools.api.dashboard_widget"
	debugDashboardReorderRouteKey = "debug_tools.api.dashboard_reorder"
	debugDashboardRefreshRouteKey = "debug_tools.api.dashboard_refresh"
	debugDashboardPrefsRouteKey   = "debug_tools.api.dashboard_preferences"
	debugDashboardWSRouteKey      = "debug_tools.api.dashboard_ws"
	debugWidgetAreaCode           = "admin.debug"
	debugWidgetAreaName           = "Debug Console"
	debugProviderCodePrefix       = "debug."
	debugPanelDefaultSpan         = 12
)

type debugPanelMeta = debugpanels.PanelMeta

var debugPanelDefaults = map[string]debugPanelMeta{
	DebugPanelTemplate:    {Label: "Template Context", Span: debugPanelDefaultSpan},
	DebugPanelSession:     {Label: "Session", Span: debugPanelDefaultSpan},
	DebugPanelRequests:    {Label: "Requests", Span: debugPanelDefaultSpan},
	DebugPanelSQL:         {Label: "SQL Queries", Span: debugPanelDefaultSpan},
	DebugPanelLogs:        {Label: "Logs", Span: debugPanelDefaultSpan},
	DebugPanelConfig:      {Label: "Config", Span: debugPanelDefaultSpan},
	DebugPanelDeployment:  {Label: "Deployment", Icon: "iconoir-server", Span: debugPanelDefaultSpan},
	DebugPanelRoutes:      {Label: "Routes", Span: debugPanelDefaultSpan},
	DebugPanelCustom:      {Label: "Custom", Span: debugPanelDefaultSpan},
	DebugPanelJSErrors:    {Label: "JS Errors", Icon: "iconoir-warning-triangle", Span: debugPanelDefaultSpan},
	DebugPanelPermissions: {Label: "Permissions", Icon: "iconoir-shield-check", Span: debugPanelDefaultSpan},
	DebugPanelActions:     {Label: "Actions", Icon: "iconoir-flash", Span: debugPanelDefaultSpan},
	DebugPanelCommands:    {Label: "Commands", Icon: "iconoir-terminal-tag", Span: debugPanelDefaultSpan},
	DebugPanelDoctor:      {Label: "Doctor", Icon: "iconoir-heart", Span: debugPanelDefaultSpan},
}

// DebugModule registers the debug dashboard integration and menu entry.
type DebugModule struct {
	hostMu        sync.Mutex
	host          *ConsoleHost
	admin         *Admin
	collector     *DebugCollector
	config        DebugConfig
	basePath      string
	adminBasePath string
	urls          urlkit.Resolver
	menuCode      string
	locale        string
	permission    string
	menuParent    string
	uiGroupPath   string
	sessionStore  DebugUserSessionStore
}

// NewDebugModule constructs a debug module with the provided configuration.
func NewDebugModule(config DebugConfig) *DebugModule {
	return &DebugModule{config: config}
}

func (m *DebugModule) consoleHost() *ConsoleHost {
	m.hostMu.Lock()
	defer m.hostMu.Unlock()
	if m.host == nil {
		m.host = compatibilityConsoleHost(debugModuleID, debugregistry.DefaultRegistry())
	}
	return m.host
}

// Close releases Debug-owned delivery without stopping a shared command runtime
// or dashboard. The router retains startup routes, which now deny access.
func (m *DebugModule) Close() error {
	if m == nil {
		return nil
	}
	return m.consoleHost().Close()
}

func (m *DebugModule) Manifest() ModuleManifest {
	featureKey := strings.TrimSpace(m.config.FeatureKey)
	if featureKey == "" {
		featureKey = debugDefaultFeatureKey
	}
	return ModuleManifest{
		ID:             debugModuleID,
		NameKey:        "modules.debug.name",
		DescriptionKey: "modules.debug.description",
		FeatureFlags:   []string{featureKey},
	}
}

func (m *DebugModule) Register(ctx ModuleContext) error {
	if m.consoleHost().closed() {
		return ErrForbidden
	}
	if ctx.Admin == nil {
		return serviceNotConfiguredDomainError("admin", map[string]any{"component": "debug_module"})
	}

	cfg := normalizeDebugConfig(m.config, ctx.Admin.BasePath())
	m.config = cfg
	if !debugConfigEnabled(cfg) {
		return nil
	}

	m.admin = ctx.Admin
	m.applyModuleDefaults(ctx.Admin, cfg)
	m.configureCollector(ctx.Admin, cfg)
	m.collector.registry = m.consoleHost().config.Registry
	m.collector.host = m.consoleHost()
	if err := m.startCommandRunRuntime(ctx.Admin, cfg); err != nil {
		return err
	}
	m.captureResolvedPaths(ctx)
	ctx.Admin.debugCollector = m.collector
	RegisterCommandRunsDebugPanel(ctx.Admin)
	m.captureConfigSnapshot(ctx.Admin)
	m.captureRoutesSnapshot(ctx.Admin)
	m.registerDashboardArea(ctx.Admin)
	m.registerDashboardProviders(ctx.Admin)
	m.registerDebugRoutes(ctx.Admin)
	m.registerDebugWebSocket(ctx.Admin)
	m.registerDebugSessionWebSocket(ctx.Admin)
	m.registerDebugREPLShellWebSocket(ctx.Admin)
	m.registerDebugREPLAppWebSocket(ctx.Admin)
	if cfg.CommandLauncherDoctorEnabled {
		RegisterCommandLauncherDoctorCheck(ctx.Admin)
	}
	RegisterCommandLauncherDebugPanel(ctx.Admin)
	RegisterPermissionsDebugPanel(ctx.Admin)
	RegisterActionDiagnosticsDebugPanel(ctx.Admin)
	RegisterDoctorDebugPanel(ctx.Admin)
	RegisterDeploymentDebugPanel(ctx.Admin)
	return nil
}

func (m *DebugModule) startCommandRunRuntime(admin *Admin, cfg DebugConfig) error {
	if admin == nil || !cfg.CommandRuns.Enabled {
		return nil
	}
	runtimeConfig := cfg.CommandRuns
	if runtimeConfig.ApplicationID == "" {
		runtimeConfig.ApplicationID = cfg.AppID
	}
	if runtimeConfig.EnvironmentID == "" {
		runtimeConfig.EnvironmentID = cfg.Environment
	}
	previous := runtimeConfig.OnProjected
	runtimeConfig.OnProjected = func(ctx context.Context, record CommandRunRecord) error {
		var callbackErr error
		if previous != nil {
			callbackErr = previous(ctx, record.Clone())
		}
		if m.collector != nil {
			m.collector.PublishEvent(commandRunDebugEventType, record.Clone())
			m.collector.PublishEvent(commandStatusEventType, commandStatusEventFromCommandRunRecord(record))
		}
		return callbackErr
	}
	if err := admin.StartCommandRunRuntime(admin.LifecycleContext(), runtimeConfig); err != nil {
		return err
	}
	if runtime := admin.CommandRunRuntime(); runtime != nil {
		runtime.setLauncherCompatibility(true)
		if m.collector != nil {
			m.collector.SetDeliveryFailureHandler(func(event DebugEvent) {
				if event.Type == commandRunDebugEventType {
					runtime.recordBrowserDeliveryDrop()
				}
			})
		}
	}
	return nil
}

func (m *DebugModule) applyModuleDefaults(admin *Admin, cfg DebugConfig) {
	if m.basePath == "" {
		m.basePath = cfg.BasePath
	}
	if m.adminBasePath == "" {
		m.adminBasePath = admin.BasePath()
	}
	if m.menuCode == "" {
		m.menuCode = admin.NavMenuCode()
	}
	if m.locale == "" {
		m.locale = admin.DefaultLocale()
	}
	if m.permission == "" {
		m.permission = cfg.Permission
	}
	if m.urls == nil {
		m.urls = admin.URLs()
	}
}

func (m *DebugModule) configureCollector(admin *Admin, cfg DebugConfig) {
	if m.collector == nil {
		m.collector = NewDebugCollector(cfg)
	}
	m.collector.SetJSErrorRouteEnabled(debugJSErrorRouteEnabled(admin, cfg))
	m.collector.SetLiveTransportEnabled(false)
	m.collector.WithURLs(admin.URLs())
	if m.sessionStore == nil {
		m.sessionStore = admin.DebugUserSessions()
	}
	if m.sessionStore != nil {
		m.collector.WithSessionStore(m.sessionStore)
	}
}

func (m *DebugModule) captureResolvedPaths(ctx ModuleContext) {
	if strings.TrimSpace(ctx.Routing.Resolved.UIGroupPath) != "" {
		m.uiGroupPath = strings.TrimSpace(ctx.Routing.Resolved.UIGroupPath)
	}
	if path := ctx.Routing.RoutePath(routing.SurfaceUI, debugRouteKey); path != "" {
		m.basePath = path
	}
}

func (m *DebugModule) RouteContract() routing.ModuleContract {
	return routing.ModuleContract{
		Slug:                debugRoutingSlug,
		UIRoutes:            debugModuleContractRoutes(),
		UIRouteDeclarations: debugModuleRouteDeclarations(),
	}
}

func (m *DebugModule) MenuItems(locale string) []MenuItem {
	if !debugConfigEnabled(m.config) {
		return nil
	}
	basePath := m.basePath
	if basePath == "" {
		basePath = normalizeDebugConfig(m.config, m.adminBasePath).BasePath
	}
	if m.urls != nil {
		group := strings.TrimSpace(m.uiGroupPath)
		if group == "" {
			group = routing.DefaultUIGroupPath()
		}
		if resolved := resolveURLWith(m.urls, group, debugRouteKey, nil, nil); resolved != "" {
			basePath = resolved
		}
	}
	if locale == "" {
		locale = m.locale
	}
	permissions := []string{}
	if m.permission != "" {
		permissions = []string{m.permission}
	}
	return []MenuItem{
		{
			ID:          debugModuleID,
			Label:       "Debug",
			LabelKey:    "menu.debug",
			Icon:        "bug",
			Target:      map[string]any{"type": "url", "path": basePath, "key": debugModuleID},
			Permissions: permissions,
			Menu:        m.menuCode,
			Locale:      locale,
			Position:    new(999),
			ParentID:    m.menuParent,
		},
	}
}

func debugModuleRoutes() map[string]string {
	return map[string]string{
		debugRouteKey:                 "/",
		debugWSRouteKey:               "/ws",
		debugSessionWSRouteKey:        "/session/:sessionId/ws",
		debugREPLAppRouteKey:          "/repl/app/ws",
		debugREPLShellRouteKey:        "/repl/shell/ws",
		debugPanelsRouteKey:           "/api/panels",
		debugSnapshotRouteKey:         "/api/snapshot",
		debugCommandRunLookupRouteKey: "/api/command-runs/lookup",
		debugSessionsRouteKey:         "/api/sessions",
		debugClearRouteKey:            "/api/clear",
		debugClearPanelRouteKey:       "/api/clear/:panel",
		debugPanelActionRouteKey:      "/api/panels/:panel/actions/:action",
		debugDoctorActionRouteKey:     "/api/doctor/:check/action",
		debugPanelOrderPrefsRouteKey:  "/api/preferences/panel-order",
		debugErrorsRouteKey:           "/api/errors",
		debugDashboardRouteKey:        "/api/dashboard",
		debugDashboardWidgetsRouteKey: "/api/dashboard/widgets",
		debugDashboardWidgetRouteKey:  "/api/dashboard/widgets/:id",
		debugDashboardReorderRouteKey: "/api/dashboard/widgets/reorder",
		debugDashboardRefreshRouteKey: "/api/dashboard/widgets/refresh",
		debugDashboardPrefsRouteKey:   "/api/dashboard/preferences",
		debugDashboardWSRouteKey:      "/api/dashboard/ws",
	}
}

func debugModuleContractRoutes() map[string]string {
	declarations := debugModuleRouteDeclarations()
	routes := make(map[string]string, len(declarations))
	for key, declaration := range declarations {
		routes[key] = declaration.Path
	}
	return routes
}

func debugModuleRouteDeclarations() map[string]routing.RouteDeclaration {
	return map[string]routing.RouteDeclaration{
		debugRouteKey:                 {Method: router.GET, Path: "/"},
		debugWSRouteKey:               {Method: router.GET, Path: "/ws"},
		debugSessionWSRouteKey:        {Method: router.GET, Path: "/session/:sessionId/ws"},
		debugREPLAppRouteKey:          {Method: router.GET, Path: "/repl/app/ws"},
		debugREPLShellRouteKey:        {Method: router.GET, Path: "/repl/shell/ws"},
		debugPanelsRouteKey:           {Method: router.GET, Path: "/api/panels"},
		debugSnapshotRouteKey:         {Method: router.GET, Path: "/api/snapshot"},
		debugCommandRunLookupRouteKey: {Method: router.GET, Path: "/api/command-runs/lookup"},
		debugSessionsRouteKey:         {Method: router.GET, Path: "/api/sessions"},
		debugClearRouteKey:            {Method: router.POST, Path: "/api/clear"},
		debugClearPanelRouteKey:       {Method: router.POST, Path: "/api/clear/:panel"},
		debugPanelActionRouteKey:      {Method: router.POST, Path: "/api/panels/:panel/actions/:action"},
		debugDoctorActionRouteKey:     {Method: router.POST, Path: "/api/doctor/:check/action"},
		debugPanelOrderPrefsRouteKey:  {Method: router.GET, Path: "/api/preferences/panel-order"},
		debugErrorsRouteKey:           {Method: router.POST, Path: "/api/errors"},
	}
}

// WithMenuParent nests the debug navigation under a parent menu item ID.
func (m *DebugModule) WithMenuParent(parent string) *DebugModule {
	m.menuParent = parent
	return m
}

func (m *DebugModule) registerDashboardArea(admin *Admin) {
	if admin == nil {
		return
	}
	admin.RegisterWidgetArea(WidgetAreaDefinition{
		Code:  debugWidgetAreaCode,
		Name:  debugWidgetAreaName,
		Scope: "admin",
	})
}

func (m *DebugModule) registerDashboardProviders(admin *Admin) {
	if admin == nil || m.collector == nil {
		return
	}
	for _, panelID := range m.config.Panels {
		meta := debugPanelMetaFor(panelID)
		if collectorMeta, ok := m.collector.panelMeta(panelID); ok {
			if collectorMeta.Label != "" {
				meta.Label = collectorMeta.Label
			}
			if collectorMeta.Icon != "" {
				meta.Icon = collectorMeta.Icon
			}
			if collectorMeta.Span > 0 {
				meta.Span = collectorMeta.Span
			}
		}
		panelLabel := meta.Label
		panelSpan := meta.Span
		panelIcon := meta.Icon
		if panelSpan <= 0 {
			panelSpan = debugPanelDefaultSpan
		}
		admin.Dashboard().RegisterProvider(DashboardProviderSpec{
			Code:        debugProviderCodePrefix + panelID,
			Name:        panelLabel,
			DefaultArea: debugWidgetAreaCode,
			DefaultSpan: panelSpan,
			Permission:  m.permission,
			Handler: func(ctx AdminContext, cfg map[string]any) (WidgetPayload, error) {
				_ = cfg
				if m.consoleHost().closed() {
					return EmptyWidgetPayload(), ErrForbidden
				}
				currentCtx, err := debugCurrentContext(admin, m.config, ctx.Context, m.permission)
				if err != nil {
					return EmptyWidgetPayload(), err
				}
				ctx.Context = currentCtx
				panelData, _ := m.collector.panelSnapshotWithContext(ctx.Context, panelID)
				return WidgetPayloadOf(DebugPanelWidgetPayload{
					Panel: panelID,
					Label: panelLabel,
					Icon:  panelIcon,
					Data:  panelData,
				}), nil
			},
		})
	}
}

func (a *Admin) registerDebugDashboardRoutes() error {
	if a == nil || a.router == nil || a.debugCollector == nil {
		return nil
	}
	cfg := a.debugCollector.config
	if !debugConfigEnabled(cfg) || cfg.LayoutMode != DebugLayoutDashboard {
		return nil
	}
	if err := a.ensureDashboard(context.Background()); err != nil {
		return err
	}
	if a.dashboardRuntime() == nil {
		return nil
	}
	basePath, routes := debugDashboardRouteConfig(a, cfg)
	viewerResolver := a.debugDashboardViewerResolver(cfg)
	access := debugAccessMiddleware(a, cfg, cfg.Permission)
	authHandler := debugAuthHandler(a, cfg, cfg.Permission)
	registerFallback := a.debugDashboardFallbackRegistrar(cfg, access)
	captureRoutesSnapshotForCollector(a.debugCollector, a.router)
	controller := a.debugDashboardController(cfg)
	assetRegistration := debugDashboardAssetRegistration(a.router)
	registered, err := registerDashboardRoutesByRouterType(a.router, dashboardRouteRegistrars{
		HTTP: func(rt router.Router[*httprouter.Router]) error {
			return registerDebugDashboardRouter(a, rt, basePath, routes, access, authHandler, viewerResolver, controller, assetRegistration)
		},
		Fiber: func(rt router.Router[*fiber.App]) error {
			return registerDebugDashboardRouter(a, rt, basePath, routes, access, authHandler, viewerResolver, controller, assetRegistration)
		},
		FiberV3: func(rt router.Router[*fiber3.App]) error {
			return registerDebugDashboardRouter(a, rt, basePath, routes, access, authHandler, viewerResolver, controller, assetRegistration)
		},
	})
	if err != nil {
		return err
	}
	if registered {
		return nil
	}
	if err := registerFallback(); err != nil {
		return err
	}
	return nil
}

func registerDebugDashboardRouter[T any](
	admin *Admin,
	rt router.Router[T],
	basePath string,
	routes dashboardrouter.RouteConfig,
	access router.MiddlewareFunc,
	authHandler router.HandlerFunc,
	viewerResolver dashboardrouter.ViewerResolver,
	controller *dashcmp.Controller,
	assetRegistration dashboardrouter.AssetRegistrationMode,
) error {
	runtime := admin.dashboardRuntime()
	group := rt.Group(basePath)
	if access != nil {
		group.Use(access)
	}
	if err := dashboardrouter.Register(dashboardrouter.Config[T]{
		Router:            group,
		AssetRouter:       rt,
		Controller:        controller,
		API:               runtime.API,
		Broadcast:         nil,
		ViewerResolver:    viewerResolver,
		BasePath:          "/",
		Routes:            routes,
		AssetRegistration: assetRegistration,
	}); err != nil {
		return err
	}
	registerDebugDashboardWebSocket(group, routes.WebSocket, runtime.Broadcast, authHandler, admin, admin.debugCollector.config)
	return nil
}

func debugDashboardAssetRegistration(rt AdminRouter) dashboardrouter.AssetRegistrationMode {
	if provider, ok := rt.(DashboardAssetOwnershipProvider); ok && provider.DashboardAssetsManagedExternally() {
		return dashboardrouter.AssetRegistrationModeExternal
	}
	return dashboardrouter.AssetRegistrationModeRouter
}

func (a *Admin) debugDashboardViewerResolver(cfg DebugConfig) func(router.Context) dashcmp.ViewerContext {
	defaultLocale := a.config.DefaultLocale
	return func(c router.Context) dashcmp.ViewerContext {
		locale := strings.TrimSpace(c.Query("locale"))
		if locale == "" {
			locale = defaultLocale
		}
		adminCtx := a.adminContextFromRequest(c, locale)
		if c != nil {
			chrome := adminChromeStateFromViewContext(a.debugDashboardPageViewContext(cfg, c))
			c.SetContext(withAdminDashboardChrome(adminCtx.Context, chrome))
		}
		return dashcmp.ViewerContext{
			UserID:          adminCtx.UserID,
			Locale:          locale,
			FallbackLocales: append([]string{}, adminCtx.FallbackLocales...),
		}
	}
}

func (a *Admin) debugDashboardPageViewContext(cfg DebugConfig, c router.Context) router.ViewContext {
	adminBase := strings.TrimSpace(adminBasePath(a.config))
	if adminBase == "" {
		adminBase = "/"
	}
	debugPath := debugRoutePath(a, cfg, "admin.debug", "index")
	if debugPath == "" {
		debugPath = debugBasePath(a, cfg)
	}
	view := router.ViewContext{
		"title":           "Debug Console",
		"base_path":       adminBase,
		"asset_base_path": adminBase,
		"api_base_path":   strings.TrimRight(debugPath, "/") + "/api",
		"debug_path":      debugPath,
	}
	return buildDebugViewContext(a, cfg, c, view)
}

func (a *Admin) debugDashboardFallbackRegistrar(cfg DebugConfig, access router.MiddlewareFunc) func() error {
	return func() error {
		debugPath := debugRoutePath(a, cfg, "admin.debug", "index")
		if debugPath == "" {
			debugPath = debugBasePath(a, cfg)
		}
		adminBase := strings.TrimSpace(adminBasePath(a.config))
		handler := func(c router.Context) error {
			viewCtx := router.ViewContext{
				"title":                   "Debug Console",
				"base_path":               adminBase,
				"debug_path":              debugPath,
				"panels":                  cfg.Panels,
				"repl_commands":           debugREPLCommandsForRequest(a, cfg, c),
				"max_log_entries":         cfg.MaxLogEntries,
				"max_sql_queries":         cfg.MaxSQLQueries,
				"slow_query_threshold_ms": cfg.SlowQueryThreshold.Milliseconds(),
			}
			viewCtx = buildDebugViewContext(a, cfg, c, viewCtx)
			return templateview.RenderTemplateView(c, debugPageTemplate(cfg, c), viewCtx)
		}
		if access != nil {
			a.router.Get(debugPath, handler, access)
		} else {
			a.router.Get(debugPath, handler)
		}
		return nil
	}
}

func (a *Admin) debugDashboardController(cfg DebugConfig) *dashcmp.Controller {
	runtime := a.dashboardRuntime()
	template := debugDefaultDashboardTemplate
	if cfg.DashboardTemplate != "" && cfg.DashboardTemplate != debugDefaultDashboardTemplate && runtime.Service != nil {
		template = cfg.DashboardTemplate
	}
	return dashcmp.NewController(dashcmp.ControllerOptions{
		Service:       runtime.Service,
		Renderer:      a.dashboardRenderer(),
		Template:      template,
		Areas:         []dashcmp.AreaSlot{{Slot: "main", Code: debugWidgetAreaCode}},
		PageDecorator: decorateDashboardControllerPage,
	})
}

func debugDashboardRouteConfig(admin *Admin, cfg DebugConfig) (string, dashboardrouter.RouteConfig) {
	if admin == nil {
		return "", dashboardrouter.RouteConfig{}
	}
	adminBase := strings.TrimSpace(adminBasePath(admin.config))
	debugBase := strings.TrimSpace(debugBasePath(admin, cfg))
	if debugBase == "" {
		debugBase = strings.TrimSpace(debugRoutePath(admin, cfg, "admin.debug", "index"))
	}

	basePath := adminBase
	relative := false
	if adminBase != "" {
		if debugBase == adminBase {
			relative = true
		} else if strings.HasPrefix(debugBase, adminBase+"/") {
			relative = true
		}
	}
	if !relative {
		basePath = debugBase
	}

	htmlPath := debugRoutePath(admin, cfg, "admin.debug", "index")
	layoutPath := debugAPIRoutePath(admin, cfg, "dashboard")
	widgetsPath := debugAPIRoutePath(admin, cfg, "dashboard.widgets")
	widgetIDPath := debugAPIRoutePath(admin, cfg, "dashboard.widget")
	reorderPath := debugAPIRoutePath(admin, cfg, "dashboard.widgets.reorder")
	refreshPath := debugAPIRoutePath(admin, cfg, "dashboard.widgets.refresh")
	prefsPath := debugAPIRoutePath(admin, cfg, "dashboard.preferences")
	wsPath := debugAPIRoutePath(admin, cfg, "dashboard.ws")

	return basePath, dashboardrouter.RouteConfig{
		HTML:        relativeRoutePath(basePath, htmlPath),
		Layout:      relativeRoutePath(basePath, layoutPath),
		Widgets:     relativeRoutePath(basePath, widgetsPath),
		WidgetID:    relativeRoutePath(basePath, widgetIDPath),
		Reorder:     relativeRoutePath(basePath, reorderPath),
		Refresh:     relativeRoutePath(basePath, refreshPath),
		Preferences: relativeRoutePath(basePath, prefsPath),
		WebSocket:   relativeRoutePath(basePath, wsPath),
	}
}

func relativeRoutePath(basePath, fullPath string) string {
	fullPath = strings.TrimSpace(fullPath)
	if fullPath == "" {
		return ""
	}
	basePath = normalizeBasePath(basePath)
	fullPath = ensureLeadingSlashPath(fullPath)
	if basePath == "" || basePath == "/" {
		return fullPath
	}
	if fullPath == basePath {
		return "/"
	}
	if strings.HasPrefix(fullPath, basePath+"/") {
		return strings.TrimPrefix(fullPath, basePath)
	}
	return fullPath
}

func debugPanelMetaFor(panelID string) debugPanelMeta {
	return debugpanels.PanelMetaFor(panelID, debugPanelDefaults, debugPanelDefaultSpan)
}
