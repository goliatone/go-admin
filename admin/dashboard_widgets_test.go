package admin

import (
	"context"
	"testing"

	router "github.com/goliatone/go-router"
)

func TestDashboardBootDefaultsDoNotOverrideExistingProviders(t *testing.T) {
	cfg := Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
	}
	adm := mustNewAdmin(t, cfg, Dependencies{
		FeatureGate: featureGateFromKeys(FeatureDashboard, FeatureCMS, FeatureSettings),
	})

	adm.Dashboard().RegisterProvider(DashboardProviderSpec{
		Code:        WidgetUserStats,
		Name:        "Custom User Stats",
		DefaultArea: "admin.dashboard.main",
		DefaultConfig: map[string]any{
			"title": "Launches",
		},
		Handler: func(ctx AdminContext, cfg map[string]any) (WidgetPayload, error) {
			_ = ctx
			_ = cfg
			return WidgetPayloadOf(UserStatsWidgetPayload{
				Title:  "Launches",
				Metric: "triage.launches",
				Value:  42,
			}), nil
		},
	})

	server := router.NewHTTPServer()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize: %v", err)
	}

	providers := adm.Dashboard().Providers()
	found := false
	for _, provider := range providers {
		if provider.Code != WidgetUserStats {
			continue
		}
		found = true
		if provider.Name != "Custom User Stats" {
			t.Fatalf("expected custom provider to remain registered, got %q", provider.Name)
		}
	}
	if !found {
		t.Fatalf("expected user stats provider to remain registered")
	}

	widgets, err := adm.Dashboard().Resolve(AdminContext{
		Context: context.Background(),
		Locale:  "en",
	})
	if err != nil {
		t.Fatalf("resolve dashboard: %v", err)
	}
	if len(widgets) == 0 {
		t.Fatalf("expected dashboard widgets to resolve")
	}

	for _, widget := range widgets {
		if widget["definition"] != WidgetUserStats {
			continue
		}
		data, ok := widget["data"].(map[string]any)
		if !ok {
			t.Fatalf("expected user stats widget data map, got %T", widget["data"])
		}
		if data["title"] != "Launches" {
			t.Fatalf("expected custom widget payload title, got %#v", data["title"])
		}
		return
	}

	t.Fatalf("expected resolved layout to include %s", WidgetUserStats)
}

func TestDashboardBootKeepsLegacyChartAvailableWithoutSeedingIt(t *testing.T) {
	cfg := Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
	}
	adm := mustNewAdmin(t, cfg, Dependencies{
		FeatureGate: featureGateFromKeys(FeatureDashboard),
	})

	server := router.NewHTTPServer()
	if err := adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize: %v", err)
	}

	found := false
	for _, provider := range adm.Dashboard().Providers() {
		if provider.Code != WidgetChartSample {
			continue
		}
		found = true
		if provider.DefaultArea != "" {
			t.Fatalf("legacy chart must not seed a default instance, got area %q", provider.DefaultArea)
		}
	}
	if !found {
		t.Fatalf("expected legacy chart provider to remain available for explicit compatibility")
	}

	widgets, err := adm.Dashboard().Resolve(AdminContext{
		Context: context.Background(),
		Locale:  "en",
	})
	if err != nil {
		t.Fatalf("resolve dashboard: %v", err)
	}
	for _, widget := range widgets {
		if widget["definition"] == WidgetChartSample {
			t.Fatalf("legacy chart must not appear in a fresh default dashboard: %+v", widget)
		}
	}
}

func TestDashboardInboxRequiresPermissionAndCountsBeyondPreview(t *testing.T) {
	a := mustNewAdmin(t, Config{BasePath: "/admin"}, Dependencies{FeatureGate: featureGateFromKeys(FeatureDashboard, FeatureNotifications, FeatureSettings)})
	a.notifications = NewInMemoryNotificationService()
	ctx := AdminContext{Context: context.Background()}
	for range 3 {
		if _, err := a.notifications.Add(ctx.Context, Notification{Title: "Notice"}); err != nil {
			t.Fatal(err)
		}
	}
	a.WithAuthorizer(denyAll{})
	if err := a.NotificationsWidget(); err != nil {
		t.Fatal(err)
	}
	_, specs := a.dashboard.providerSnapshot()
	spec := specs[WidgetNotifications]
	if spec.Permission == "" || spec.Permission != a.config.NotificationsPermission {
		t.Fatal("missing inbox permission")
	}
	cfg := map[string]any{"limit": 1}
	if _, err := spec.Handler(ctx, cfg); err == nil {
		t.Fatal("unprotected inbox")
	}
	for _, metric := range []string{"notifications", "activity", "setting"} {
		if _, err := a.dashboardUserStatValue(ctx, metric); err == nil {
			t.Fatalf("unprotected metric %s", metric)
		}
	}
	a.WithAuthorizer(allowAll{})
	payload, err := spec.Handler(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	got, valid := payload.value.(NotificationsWidgetPayload)
	if !valid {
		t.Fatalf("unexpected notifications payload %T", payload.value)
	}
	if len(got.Notifications) != 1 || got.Unread != 3 {
		t.Fatalf("preview %+v", got)
	}
}
