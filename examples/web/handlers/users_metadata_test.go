package handlers

import (
	"context"
	"html"
	"os"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/pkg/admin"
	"github.com/goliatone/go-admin/quickstart"
	authlib "github.com/goliatone/go-auth"
	"github.com/goliatone/go-router"
	"github.com/stretchr/testify/mock"
)

func TestNormalizeMetadataObjectInput(t *testing.T) {
	t.Run("empty clears metadata", func(t *testing.T) {
		got, err := normalizeMetadataObjectInput("")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != "" {
			t.Fatalf("expected empty string, got %#v", got)
		}
	})

	t.Run("parses JSON object", func(t *testing.T) {
		got, err := normalizeMetadataObjectInput(`{"$meta":{"local":true}}`)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		obj, ok := got.(map[string]any)
		if !ok {
			t.Fatalf("expected map, got %#v", got)
		}
		meta, ok := obj["$meta"].(map[string]any)
		if !ok {
			t.Fatalf("expected $meta object, got %#v", obj["$meta"])
		}
		if meta["local"] != true {
			t.Fatalf("expected $meta.local=true, got %#v", meta["local"])
		}
	})

	t.Run("parses double-encoded JSON object", func(t *testing.T) {
		got, err := normalizeMetadataObjectInput(`"{\"$meta\":{\"local\":true}}"`)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		obj, ok := got.(map[string]any)
		if !ok {
			t.Fatalf("expected map, got %#v", got)
		}
		meta, ok := obj["$meta"].(map[string]any)
		if !ok {
			t.Fatalf("expected $meta object, got %#v", obj["$meta"])
		}
		if meta["local"] != true {
			t.Fatalf("expected $meta.local=true, got %#v", meta["local"])
		}
	})

	t.Run("rejects non-object JSON", func(t *testing.T) {
		_, err := normalizeMetadataObjectInput(`["nope"]`)
		if err == nil {
			t.Fatalf("expected error")
		}
	})

	t.Run("rejects plain string JSON", func(t *testing.T) {
		_, err := normalizeMetadataObjectInput(`"nope"`)
		if err == nil {
			t.Fatalf("expected error")
		}
	})
}

// The handler has no store here, so it must answer before it saves anything.
func TestUserHandlersShowTheFormAgainForBrokenMetadata(t *testing.T) {
	formGen, err := quickstart.NewFormGenerator(os.DirFS("../openapi"), nil)
	if err != nil {
		t.Fatalf("new form generator: %v", err)
	}
	handler := &UserHandlers{
		FormGenerator: formGen,
		Config:        admin.Config{BasePath: "/admin"},
		WithNav: func(ctx router.ViewContext, _ *admin.Admin, _ admin.Config, _ string, _ context.Context, _ router.Context) router.ViewContext {
			return ctx
		},
	}
	claims := authlib.WithClaimsContext(t.Context(), &authlib.JWTClaims{UID: "user-1", UserRole: "admin"})
	for name, save := range map[string]func(router.Context) error{"create": handler.Create, "update": handler.Update} {
		t.Run(name, func(t *testing.T) {
			form, typed := "", `{"team": "news"`
			ctx := router.NewMockContext()
			ctx.ParamsM["id"] = "user-2"
			ctx.On("Context").Return(claims)
			ctx.On("FormValue", "username").Return("reporter")
			ctx.On("FormValue", "metadata").Return(typed)
			ctx.On("FormValue", mock.Anything).Return("")
			ctx.On("Render", "resources/users/form", mock.Anything).Run(func(args mock.Arguments) {
				if view, ok := args.Get(1).(router.ViewContext); ok {
					form = anyToString(view["form_html"])
				}
			}).Return(nil).Once()
			if err := save(ctx); err != nil {
				t.Fatalf("save: %v", err)
			}
			ctx.AssertExpectations(t)
			for _, want := range []string{"metadata must be a valid JSON object", `value="reporter"`, typed} {
				if !strings.Contains(html.UnescapeString(form), want) {
					t.Errorf("expected the form to contain %q", want)
				}
			}
		})
	}
}
