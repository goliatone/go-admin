package quickstart

import (
	"context"
	"html"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/admin"
	csrfmw "github.com/goliatone/go-auth/middleware/csrf"
	formgenrender "github.com/goliatone/go-formgen/pkg/render"
	router "github.com/goliatone/go-router"
	"github.com/stretchr/testify/mock"
)

func TestRoleHandlersListInjectsDataGridConfig(t *testing.T) {
	cfg := admin.Config{
		BasePath: "/admin",
		Title:    "Admin",
	}
	adm, err := admin.New(cfg, admin.Dependencies{
		Authorizer: allowAllNav{},
	})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}

	if _, err := adm.UserService().SaveRole(context.Background(), admin.RoleRecord{
		Name:    "Editor",
		RoleKey: "editor",
	}); err != nil {
		t.Fatalf("save role: %v", err)
	}

	handler := newRoleHandlersWithRoutes(
		adm,
		cfg,
		nil,
		nil,
		"resources/roles/form",
		"resources/roles/list",
		"resources/roles/detail",
		"/admin",
		adm.URLs(),
	)

	ctx := router.NewMockContext()
	ctx.On("Context").Return(context.Background())
	ctx.On("Render", "resources/roles/list", mock.MatchedBy(func(arg any) bool {
		viewCtx, ok := arg.(router.ViewContext)
		if !ok {
			return false
		}

		legacyTableID := strings.TrimSpace(anyToString(viewCtx["datatable_id"]))
		legacyListAPI := strings.TrimSpace(anyToString(viewCtx["list_api"]))
		legacyActionBase := strings.TrimSpace(anyToString(viewCtx["action_base"]))
		if legacyTableID != "roles" || legacyListAPI != "/admin/api/panels/roles" || legacyActionBase != "/admin/roles" {
			return false
		}

		if _, exists := viewCtx["export_config"]; exists {
			return false
		}

		dataGridCfg, ok := viewCtx["datagrid_config"].(map[string]any)
		if !ok {
			return false
		}
		if strings.TrimSpace(anyToString(dataGridCfg["table_id"])) != "roles" {
			return false
		}
		if strings.TrimSpace(anyToString(dataGridCfg["api_endpoint"])) != "/admin/api/panels/roles" {
			return false
		}
		if strings.TrimSpace(anyToString(dataGridCfg["action_base"])) != "/admin/roles" {
			return false
		}
		if strings.TrimSpace(anyToString(dataGridCfg["column_storage_key"])) != "roles_datatable_columns" {
			return false
		}

		if _, exists := dataGridCfg["export_config"]; exists {
			return false
		}
		capabilities, ok := dataGridCfg["capabilities"].(map[string]any)
		return ok && capabilities["selection"] == false && capabilities["bulk"] == false && capabilities["export"] == false
	})).Return(nil).Once()

	if err := handler.list(ctx); err != nil {
		t.Fatalf("list: %v", err)
	}
	ctx.AssertExpectations(t)
}

func TestRoleHandlersRenderFormInjectsCSRFField(t *testing.T) {
	cfg := admin.Config{
		BasePath: "/admin",
		Title:    "Admin",
		Theme:    "test-theme",
	}
	adm, err := admin.New(cfg, admin.Dependencies{})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	adm.WithThemeProvider(func(_ context.Context, selector admin.ThemeSelector) (*admin.ThemeSelection, error) {
		width := "48rem"
		if selector.Name == "wide-theme" {
			width = "100%"
		}
		return &admin.ThemeSelection{
			Name: selector.Name,
			Tokens: map[string]string{
				formgenrender.FormContainerMaxWidthToken: width,
			},
		}, nil
	})
	formGen, err := admin.NewRoleFormGenerator(cfg)
	if err != nil {
		t.Fatalf("new role form generator: %v", err)
	}
	handler := newRoleHandlersWithRoutes(
		adm,
		cfg,
		formGen,
		nil,
		"resources/roles/form",
		"resources/roles/list",
		"resources/roles/detail",
		"/admin",
		nil,
	)

	ctx := router.NewMockContext()
	ctx.QueriesM["theme"] = "wide-theme"
	ctx.On("Context").Return(context.Background())
	ctx.LocalsMock[csrfmw.DefaultTemplateHelpersKey] = map[string]any{
		"csrf_field": `<input type="hidden" name="_token" value="csrf-token">`,
	}
	ctx.On("Render", "resources/roles/form", mock.MatchedBy(func(arg any) bool {
		viewCtx, ok := arg.(router.ViewContext)
		if !ok {
			return false
		}
		html := strings.TrimSpace(anyToString(viewCtx["form_html"]))
		return strings.Contains(html, `name="_token" value="csrf-token"`) &&
			strings.Contains(html, `<form`) &&
			strings.Contains(html, `data-formgen-theme="wide-theme"`) &&
			strings.Contains(html, `data-formgen-semantic="true"`) &&
			strings.Contains(html, `max-width:var(--form-container-max-width)`) &&
			strings.Contains(html, `--form-container-max-width:100%;`)
	})).Return(nil).Once()

	if err := handler.renderForm(ctx, map[string]any{"name": "Editor", "key": "editor"}, false, "resources/roles/form"); err != nil {
		t.Fatalf("render form: %v", err)
	}
	ctx.AssertExpectations(t)
}

// The browser refuses broken JSON too. This is for forms that are sent without it.
func TestRoleHandlersRefuseBrokenMetadata(t *testing.T) {
	cfg := admin.Config{BasePath: "/admin", DefaultLocale: "en"}
	invalid, object := "Not saved: this isn't valid JSON.", "Not saved: this needs an object in { }."
	for name, test := range map[string]struct{ typed, message string }{
		"missing bracket": {"{\r\n  \"team\": \"news\"", invalid + " Look at line 2."},
		"no JSON at all":  {"news", invalid},
		"list":            {`["news"]`, object},
		"number":          {"5", object},
	} {
		t.Run(name, func(t *testing.T) {
			adm, err := admin.New(cfg, admin.Dependencies{Authorizer: allowAllNav{}})
			if err != nil {
				t.Fatalf("new admin: %v", err)
			}
			roles := adm.UserService()
			editor, err := roles.SaveRole(t.Context(), admin.RoleRecord{Name: "Editor", RoleKey: "editor", Metadata: map[string]any{"team": "sport"}})
			if err != nil {
				t.Fatalf("save role: %v", err)
			}
			_, before, err := roles.ListRoles(t.Context(), admin.ListOptions{})
			if err != nil {
				t.Fatalf("list roles: %v", err)
			}
			formGen, err := admin.NewRoleFormGenerator(cfg)
			if err != nil {
				t.Fatalf("new role form generator: %v", err)
			}
			handler := newRoleHandlersWithRoutes(adm, cfg, formGen, nil, "resources/roles/form", "", "", "/admin", nil)

			for id, save := range map[string]func(router.Context) error{"": handler.create, editor.ID: handler.update} {
				answer := jsonAnswer{}
				ctx := router.NewMockContext()
				ctx.ParamsM["id"] = id
				ctx.On("Context").Return(t.Context())
				for field, value := range map[string]string{
					"name": "Reporter", "role_key": "reporter", "description": "Writes", "permissions": "admin.users.view", "metadata": test.typed,
				} {
					ctx.On("FormValue", field).Return(value)
				}
				ctx.On("FormValue", mock.Anything).Return("")
				ctx.On("Render", "resources/roles/form", mock.Anything).Run(func(args mock.Arguments) {
					view := requireTestValue[router.ViewContext](t, args.Get(1), "view")
					answer.form = requireTestValue[string](t, view["form_html"], "form")
				}).Return(nil)
				if err := save(ctx); err != nil {
					t.Fatalf("expected the form again, got %v", err)
				}
				if ctx.StatusCodeM != http.StatusUnprocessableEntity {
					t.Errorf("expected status 422, got %d", ctx.StatusCodeM)
				}
				if want, got := []string{"Metadata – " + test.message}, answer.problems(t); !slices.Equal(got, want) {
					t.Errorf("expected %q, got %q", want, got)
				}
				if !strings.Contains(answer.form, `data-validation-message="`+html.EscapeString(test.message)+`"`) {
					t.Errorf("expected the message also at the field")
				}
				sends := submittedByForm(t, answer.form)
				for field, want := range map[string]string{
					"name": "Reporter", "role_key": "reporter", "description": "Writes", "permissions": "admin.users.view", "metadata": test.typed, "id": id,
				} {
					// Valid JSON comes back with its own indentation.
					if got := sends.Get(field); strings.Join(strings.Fields(got), "") != strings.Join(strings.Fields(want), "") {
						t.Errorf("expected the form to keep %s %q, got %q", field, want, got)
					}
				}
			}

			if _, after, err := roles.ListRoles(t.Context(), admin.ListOptions{}); err != nil || after != before {
				t.Errorf("expected %d roles, got %d and error %v", before, after, err)
			}
			if got, err := roles.GetRole(t.Context(), editor.ID); err != nil || got.Name != "Editor" || got.Metadata["team"] != "sport" {
				t.Errorf("expected the role to stay as it was, got %+v and error %v", got, err)
			}
		})
	}
}

func TestRegisterRolesUIRoutesWiresCustomRolesSurface(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		Title:         "Admin",
		DefaultLocale: "en",
	}
	adm, err := admin.New(cfg, admin.Dependencies{})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}

	r := newContentEntryRouteCaptureRouter()
	if err := RegisterRolesUIRoutes(r, cfg, adm); err != nil {
		t.Fatalf("RegisterRolesUIRoutes: %v", err)
	}

	for _, routePath := range []string{
		"/admin/roles",
		"/admin/roles/new",
		"/admin/roles/:id",
		"/admin/roles/:id/edit",
		"/admin/roles/:id/delete",
	} {
		if !r.paths[routePath] {
			t.Fatalf("expected roles UI route %q, got %+v", routePath, r.paths)
		}
	}
}
