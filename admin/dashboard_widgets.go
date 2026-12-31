package admin

import (
	"context"
	usertypes "github.com/goliatone/go-users/pkg/types"
	"slices"
	"strings"

	dashinternal "github.com/goliatone/go-admin/admin/internal/dashboard"
	uiplacement "github.com/goliatone/go-admin/ui/placement"
)

type userStatsWidgetConfig struct {
	Metric string `json:"metric"`
	Title  string `json:"title"`
}

type quickActionsWidgetConfig struct {
	Actions []QuickActionWidgetPayload `json:"actions"`
}

type chartSampleWidgetConfig struct {
	Title string `json:"title"`
	Type  string `json:"type"`
}

type settingsOverviewWidgetConfig struct {
	Keys []string `json:"keys"`
}

type limitWidgetConfig struct {
	Limit int `json:"limit"`
}

type activityWidgetConfig struct {
	Limit   int    `json:"limit"`
	Channel string `json:"channel"`
}

func (a *Admin) registerWidgetAreas() error {
	if a == nil {
		return nil
	}
	features := dashinternal.FeatureFlags{
		CMS:       featureEnabled(a.featureGate, FeatureCMS),
		Dashboard: featureEnabled(a.featureGate, FeatureDashboard),
		Settings:  featureEnabled(a.featureGate, FeatureSettings),
	}
	return dashinternal.RegisterWidgetAreas(
		a.dashboardAreaAdapter(),
		a.widgetServiceAdapter(),
		features,
	)
}

func (a *Admin) registerDefaultWidgets() error {
	if a == nil {
		return nil
	}
	features := dashinternal.FeatureFlags{
		CMS:       featureEnabled(a.featureGate, FeatureCMS),
		Dashboard: featureEnabled(a.featureGate, FeatureDashboard),
		Settings:  featureEnabled(a.featureGate, FeatureSettings),
	}
	return dashinternal.RegisterDefaultWidgets(
		a.widgetServiceAdapter(),
		features,
		nil,
	)
}

func (a *Admin) registerDashboardProviders() error {
	if a == nil || a.dashboard == nil {
		return nil
	}
	if a.commandBus != nil {
		a.dashboard.WithCommandBus(a.commandBus)
	}
	features := a.dashboardFeatureFlags()
	return dashinternal.RegisterProviders(
		a.providerHostAdapter(),
		a.widgetServiceAdapter(),
		a.authorizer,
		features,
		func() error {
			a.registerDefaultDashboardProvider(a.userStatsDashboardProvider())
			a.registerDefaultDashboardProvider(a.quickActionsDashboardProvider())
			a.registerDefaultDashboardProvider(a.chartSampleDashboardProvider())
			if queueStats := translationQueueStatsServiceFromAdmin(a); queueStats != nil {
				RegisterTranslationProgressWidget(a.dashboard, queueStats, a.urlManager)
			}
			return nil
		},
	)
}

func (a *Admin) dashboardFeatureFlags() dashinternal.FeatureFlags {
	return dashinternal.FeatureFlags{
		CMS:       featureEnabled(a.featureGate, FeatureCMS),
		Dashboard: featureEnabled(a.featureGate, FeatureDashboard),
		Settings:  featureEnabled(a.featureGate, FeatureSettings),
	}
}

func (a *Admin) userStatsDashboardProvider() DashboardProviderSpec {
	return DashboardProviderSpec{
		Code:          WidgetUserStats,
		Name:          "User Statistics",
		DefaultArea:   uiplacement.DashboardAreaCodeForPlacement(uiplacement.DashboardPlacementMain, ""),
		DefaultConfig: map[string]any{"metric": "activity", "title": "Activity"},
		DefaultSpan:   4,
		CommandName:   "dashboard.provider.user_stats",
		Handler:       a.userStatsDashboardHandler(),
	}
}

func (a *Admin) userStatsDashboardHandler() WidgetProvider {
	return func(ctx AdminContext, cfg map[string]any) (WidgetPayload, error) {
		resolvedCfg, err := DecodeWidgetConfig[userStatsWidgetConfig](cfg)
		if err != nil {
			return WidgetPayload{}, err
		}
		metric := strings.TrimSpace(resolvedCfg.Metric)
		if metric == "" {
			metric = "activity"
		}
		title := strings.TrimSpace(resolvedCfg.Title)
		if title == "" {
			title = "Statistic"
		}
		value, err := a.dashboardUserStatValue(ctx, metric)
		if err != nil {
			return WidgetPayload{}, err
		}
		return WidgetPayloadOf(UserStatsWidgetPayload{
			Title:  title,
			Metric: metric,
			Value:  value,
		}), nil
	}
}

func (a *Admin) dashboardUserStatValue(ctx AdminContext, metric string) (int, error) {
	switch metric {
	case "notifications":
		items, err := a.dashboardNotifications(ctx)
		return len(items), err
	case "activity":
		_, total, err := a.dashboardActivity(ctx, 0, "")
		return total, err
	default:
		if err := a.requirePermission(ctx, a.config.SettingsPermission, "settings"); err != nil {
			return 0, err
		}
		if a.settings != nil && systemFeatureEnabled(ctx.Context, a.featureGate, FeatureSettings) {
			if v, ok := a.settings.ResolveAll(ctx.UserID)[metric]; ok {
				if iv, ok := v.Value.(int); ok {
					return iv, nil
				}
			}
		}
		return 0, FeatureDisabledError{Feature: "settings"}
	}
}

func (a *Admin) dashboardNotifications(ctx AdminContext) ([]Notification, error) {
	if err := a.requirePermission(ctx, a.config.NotificationsPermission, "notifications"); err != nil {
		return nil, err
	}
	if a.notifications == nil || !systemFeatureEnabled(ctx.Context, a.featureGate, FeatureNotifications) {
		return nil, FeatureDisabledError{Feature: "notifications"}
	}
	return a.notifications.List(ctx.Context)
}

func (a *Admin) quickActionsDashboardProvider() DashboardProviderSpec {
	return DashboardProviderSpec{
		Code:          WidgetQuickActions,
		Name:          "Quick Actions",
		DefaultArea:   uiplacement.DashboardAreaCodeForPlacement(uiplacement.DashboardPlacementSidebar, ""),
		DefaultConfig: map[string]any{},
		Permission:    "admin.quick_actions.view",
		Handler:       a.quickActionsDashboardHandler(),
	}
}

func (a *Admin) quickActionsDashboardHandler() WidgetProvider {
	return func(_ AdminContext, cfg map[string]any) (WidgetPayload, error) {
		resolvedCfg, err := DecodeWidgetConfig[quickActionsWidgetConfig](cfg)
		if err != nil {
			return WidgetPayload{}, err
		}
		actions := append([]QuickActionWidgetPayload{}, resolvedCfg.Actions...)
		if len(actions) == 0 {
			actions = a.defaultQuickActions()
		}
		return WidgetPayloadOf(QuickActionsWidgetPayload{Actions: actions}), nil
	}
}

func (a *Admin) defaultQuickActions() []QuickActionWidgetPayload {
	actions := []QuickActionWidgetPayload{}
	if cmsURL := resolveURLWith(a.urlManager, "admin", "content", nil, nil); cmsURL != "" {
		actions = append(actions, QuickActionWidgetPayload{Label: "Go to CMS", URL: cmsURL, Icon: "file"})
	}
	if usersURL := resolveURLWith(a.urlManager, "admin", "users", nil, nil); usersURL != "" {
		actions = append(actions, QuickActionWidgetPayload{Label: "View Users", URL: usersURL, Icon: "users"})
	}
	return actions
}

func (a *Admin) chartSampleDashboardProvider() DashboardProviderSpec {
	return DashboardProviderSpec{
		Code:          WidgetChartSample,
		Name:          "Sample Chart",
		DefaultConfig: map[string]any{"title": "Weekly Totals", "type": "line"},
		Handler:       chartSampleDashboardHandler(),
	}
}

func chartSampleDashboardHandler() WidgetProvider {
	return func(_ AdminContext, cfg map[string]any) (WidgetPayload, error) {
		resolvedCfg, err := DecodeWidgetConfig[chartSampleWidgetConfig](cfg)
		if err != nil {
			return WidgetPayload{}, err
		}
		return WidgetPayloadOf(LegacyChartSampleWidgetPayload{
			Title: resolvedCfg.Title,
			Type:  resolvedCfg.Type,
			Data:  defaultChartSamplePoints(),
		}), nil
	}
}

func defaultChartSamplePoints() []ChartPointWidgetPayload {
	points := []map[string]any{
		{"label": "Mon", "value": 10},
		{"label": "Tue", "value": 15},
		{"label": "Wed", "value": 7},
		{"label": "Thu", "value": 20},
		{"label": "Fri", "value": 12},
	}
	out := make([]ChartPointWidgetPayload, 0, len(points))
	for _, point := range points {
		out = append(out, ChartPointWidgetPayload{
			Label: toString(point["label"]),
			Value: dashinternal.NumericToInt(point["value"]),
		})
	}
	return out
}

func (a *Admin) registerDefaultDashboardProvider(spec DashboardProviderSpec) {
	if a == nil || a.dashboard == nil {
		return
	}
	if a.dashboard.HasProvider(spec.Code) {
		return
	}
	a.dashboard.RegisterProvider(spec)
}

func (a *Admin) registerSettingsWidget() error {
	if a == nil || a.dashboard == nil || a.settings == nil || !featureEnabled(a.featureGate, FeatureSettings) {
		return nil
	}
	handler := func(ctx AdminContext, cfg map[string]any) (WidgetPayload, error) {
		if err := a.requirePermission(ctx, a.config.SettingsPermission, "settings"); err != nil {
			return WidgetPayload{}, err
		}
		values := a.settings.ResolveAll(ctx.UserID)
		resolvedCfg, err := DecodeWidgetConfig[settingsOverviewWidgetConfig](cfg)
		if err != nil {
			return WidgetPayload{}, err
		}
		keys := append([]string{}, resolvedCfg.Keys...)
		shouldInclude := func(key string) bool {
			if len(keys) == 0 {
				return true
			}
			return slices.Contains(keys, key)
		}
		payload := map[string]SettingOverviewValuePayload{}
		for key, val := range values {
			if !shouldInclude(key) {
				continue
			}
			payload[key] = SettingOverviewValuePayload{
				Value:      val.Value,
				Provenance: val.Provenance,
			}
		}
		return WidgetPayloadOf(SettingsOverviewWidgetPayload{Values: payload}), nil
	}
	a.registerDefaultDashboardProvider(DashboardProviderSpec{
		Code:          WidgetSettingsOverview,
		Name:          "Settings Overview",
		DefaultArea:   uiplacement.DashboardAreaCodeForPlacement(uiplacement.DashboardPlacementSidebar, ""),
		DefaultConfig: map[string]any{"keys": []string{"admin.title", "admin.default_locale"}},
		Permission:    a.config.SettingsPermission,
		Handler:       handler,
	})
	return nil
}

func (a *Admin) registerNotificationsWidget() error {
	if a == nil || a.dashboard == nil || a.notifications == nil || !featureEnabled(a.featureGate, FeatureDashboard) || !featureEnabled(a.featureGate, FeatureNotifications) {
		return nil
	}
	handler := func(ctx AdminContext, cfg map[string]any) (WidgetPayload, error) {
		resolvedCfg, err := DecodeWidgetConfig[limitWidgetConfig](cfg)
		if err != nil {
			return WidgetPayload{}, err
		}
		limit := resolvedCfg.Limit
		if limit <= 0 {
			limit = 5
		}
		items, err := a.dashboardNotifications(ctx)
		if err != nil {
			return WidgetPayload{}, err
		}
		unread := 0
		for _, item := range items {
			if !item.Read {
				unread++
			}
		}
		if len(items) > limit {
			items = items[:limit]
		}
		return WidgetPayloadOf(NotificationsWidgetPayload{
			Notifications: items,
			Unread:        unread,
		}), nil
	}
	a.registerDefaultDashboardProvider(DashboardProviderSpec{
		Code:          WidgetNotifications,
		Permission:    a.config.NotificationsPermission,
		Name:          "Notifications",
		DefaultArea:   uiplacement.DashboardAreaCodeForPlacement(uiplacement.DashboardPlacementSidebar, ""),
		DefaultConfig: map[string]any{"limit": 5},
		Handler:       handler,
	})
	return nil
}

// A zero limit requests just the scoped total. Query-backed feeds can
// return the total with one row, regardless of history size.
func (a *Admin) dashboardActivity(ctx AdminContext, limit int, channel string) ([]ActivityEntry, int, error) {
	if a.activityFeed != nil {
		if !systemFeatureEnabled(ctx.Context, a.featureGate, FeatureActivity) {
			return nil, 0, FeatureDisabledError{Feature: "activity"}
		}
		result, err := a.readActivity(ctx, func(actor usertypes.ActorRef, scope usertypes.ScopeFilter) (usertypes.ActivityFilter, error) {
			return usertypes.ActivityFilter{Actor: actor, Scope: scope, Channel: channel, Pagination: usertypes.Pagination{Limit: max(1, limit)}}, nil
		})
		if err != nil {
			return nil, 0, err
		}
		if limit == 0 {
			return nil, result.page.Total, nil
		}
		entries := make([]ActivityEntry, len(result.entries))
		for i, item := range result.entries {
			entries[i] = item.ActivityEntry
		}
		return entries, result.page.Total, nil
	}
	if err := a.requirePermission(ctx, a.config.ActivityPermission, "activity"); err != nil {
		return nil, 0, err
	}
	if a.activity == nil {
		return nil, 0, FeatureDisabledError{Feature: "activity"}
	}
	var filters []ActivityFilter
	if channel != "" {
		filters = []ActivityFilter{{Channel: channel}}
	}
	entries, err := a.activity.List(ctx.Context, limit, filters...)
	return entries, len(entries), err
}

func (a *Admin) registerActivityWidget() error {
	if a == nil || a.dashboard == nil || a.activity == nil || !featureEnabled(a.featureGate, FeatureDashboard) {
		return nil
	}
	handler := func(ctx AdminContext, cfg map[string]any) (WidgetPayload, error) {
		resolvedCfg, err := DecodeWidgetConfig[activityWidgetConfig](cfg)
		if err != nil {
			return WidgetPayload{}, err
		}
		limit := resolvedCfg.Limit
		if limit <= 0 {
			limit = 5
		}
		entries, _, err := a.dashboardActivity(ctx, limit, strings.TrimSpace(resolvedCfg.Channel))
		if err != nil {
			return WidgetPayload{}, err
		}
		return WidgetPayloadOf(ActivityFeedWidgetPayload{Entries: entries}), nil
	}
	a.registerDefaultDashboardProvider(DashboardProviderSpec{
		Code:          WidgetActivityFeed,
		Name:          "Recent Activity",
		DefaultArea:   uiplacement.DashboardAreaCodeForPlacement(uiplacement.DashboardPlacementMain, ""),
		DefaultConfig: map[string]any{"limit": 5},
		Permission:    a.config.ActivityPermission,
		Handler:       handler,
	})
	return nil
}

func (a *Admin) dashboardAreaAdapter() dashinternal.DashboardAreaRegistrar {
	if a == nil || a.dashboard == nil {
		return nil
	}
	return dashboardAreaAdapter{dash: a.dashboard}
}

func (a *Admin) widgetServiceAdapter() dashinternal.WidgetService {
	if a == nil || a.widgetSvc == nil {
		return nil
	}
	if svc, ok := a.widgetSvc.(dashinternal.WidgetService); ok {
		return svc
	}
	return cmsWidgetServiceAdapter{svc: a.widgetSvc}
}

func (a *Admin) providerHostAdapter() dashinternal.ProviderHost {
	if a == nil || a.dashboard == nil {
		return nil
	}
	return dashboardProviderHost{dash: a.dashboard}
}

type dashboardAreaAdapter struct {
	dash *Dashboard
}

func (d dashboardAreaAdapter) Areas() []dashinternal.WidgetAreaDefinition {
	if d.dash == nil {
		return nil
	}
	return d.dash.Areas()
}

func (d dashboardAreaAdapter) RegisterArea(def dashinternal.WidgetAreaDefinition) {
	if d.dash != nil {
		d.dash.RegisterArea(def)
	}
}

type cmsWidgetServiceAdapter struct {
	svc CMSWidgetService
}

func (w cmsWidgetServiceAdapter) RegisterAreaDefinition(ctx context.Context, def dashinternal.WidgetAreaDefinition) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.RegisterAreaDefinition(ctx, def)
}

func (w cmsWidgetServiceAdapter) RegisterDefinition(ctx context.Context, def dashinternal.WidgetDefinition) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.RegisterDefinition(ctx, def)
}

func (w cmsWidgetServiceAdapter) SyncDefinition(ctx context.Context, def dashinternal.WidgetDefinition) (*dashinternal.WidgetDefinitionSyncResult, error) {
	if w.svc == nil {
		return nil, nil
	}
	return w.svc.SyncDefinition(ctx, def)
}

func (w cmsWidgetServiceAdapter) DeleteDefinition(ctx context.Context, code string) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.DeleteDefinition(ctx, code)
}

func (w cmsWidgetServiceAdapter) Areas() []dashinternal.WidgetAreaDefinition {
	if w.svc == nil {
		return nil
	}
	return w.svc.Areas()
}

func (w cmsWidgetServiceAdapter) Definitions() []dashinternal.WidgetDefinition {
	if w.svc == nil {
		return nil
	}
	return w.svc.Definitions()
}

func (w cmsWidgetServiceAdapter) SaveInstance(ctx context.Context, instance dashinternal.WidgetInstance) (*dashinternal.WidgetInstance, error) {
	if w.svc == nil {
		return nil, nil
	}
	return w.svc.SaveInstance(ctx, instance)
}

func (w cmsWidgetServiceAdapter) DeleteInstance(ctx context.Context, id string) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.DeleteInstance(ctx, id)
}

func (w cmsWidgetServiceAdapter) ListInstances(ctx context.Context, filter dashinternal.WidgetInstanceFilter) ([]dashinternal.WidgetInstance, error) {
	if w.svc == nil {
		return nil, nil
	}
	return w.svc.ListInstances(ctx, filter)
}

type widgetServiceBridge struct {
	svc dashinternal.WidgetService
}

func (w widgetServiceBridge) RegisterAreaDefinition(ctx context.Context, def WidgetAreaDefinition) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.RegisterAreaDefinition(ctx, def)
}

func (w widgetServiceBridge) RegisterDefinition(ctx context.Context, def WidgetDefinition) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.RegisterDefinition(ctx, def)
}

func (w widgetServiceBridge) SyncDefinition(ctx context.Context, def WidgetDefinition) (*WidgetDefinitionSyncResult, error) {
	if w.svc == nil {
		return nil, nil
	}
	return w.svc.SyncDefinition(ctx, def)
}

func (w widgetServiceBridge) DeleteDefinition(ctx context.Context, code string) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.DeleteDefinition(ctx, code)
}

func (w widgetServiceBridge) Areas() []WidgetAreaDefinition {
	if w.svc == nil {
		return nil
	}
	return w.svc.Areas()
}

func (w widgetServiceBridge) Definitions() []WidgetDefinition {
	if w.svc == nil {
		return nil
	}
	return w.svc.Definitions()
}

func (w widgetServiceBridge) SaveInstance(ctx context.Context, instance WidgetInstance) (*WidgetInstance, error) {
	if w.svc == nil {
		return nil, nil
	}
	inst, err := w.svc.SaveInstance(ctx, instance)
	if err != nil || inst == nil {
		return inst, err
	}
	return inst, nil
}

func (w widgetServiceBridge) DeleteInstance(ctx context.Context, id string) error {
	if w.svc == nil {
		return nil
	}
	return w.svc.DeleteInstance(ctx, id)
}

func (w widgetServiceBridge) ListInstances(ctx context.Context, filter WidgetInstanceFilter) ([]WidgetInstance, error) {
	if w.svc == nil {
		return nil, nil
	}
	return w.svc.ListInstances(ctx, filter)
}

type dashboardProviderHost struct {
	dash *Dashboard
}

func (d dashboardProviderHost) WithWidgetService(svc dashinternal.WidgetService) {
	if d.dash == nil || svc == nil {
		return
	}
	if cmsSvc, ok := svc.(CMSWidgetService); ok {
		d.dash.WithWidgetService(cmsSvc)
		return
	}
	d.dash.WithWidgetService(widgetServiceBridge{svc: svc})
}

func (d dashboardProviderHost) WithAuthorizer(auth dashinternal.Authorizer) {
	if d.dash == nil || auth == nil {
		return
	}
	if az, ok := auth.(Authorizer); ok {
		d.dash.WithAuthorizer(az)
	}
}
