package templateview

import (
	"fmt"
	"reflect"
	"sync"
	"testing"

	csrfmw "github.com/goliatone/go-auth/middleware/csrf"
	router "github.com/goliatone/go-router"
	"github.com/stretchr/testify/mock"
)

func TestRenderTemplateViewMergesRequestTemplateHelpers(t *testing.T) {
	ctx := router.NewMockContext()
	ctx.LocalsMock[csrfmw.DefaultTemplateHelpersKey] = map[string]any{
		"csrf_field": `<input type="hidden" name="_token" value="token">`,
		"csrf_meta":  `<meta name="csrf-token" content="token">`,
	}

	var rendered any
	ctx.On("Render", "admin", mock.Anything).Run(func(args mock.Arguments) {
		rendered = args.Get(1)
	}).Return(nil)

	if err := RenderTemplateView(ctx, "admin", router.ViewContext{"title": "Admin"}); err != nil {
		t.Fatalf("RenderTemplateView error: %v", err)
	}

	viewCtx, ok := rendered.(router.ViewContext)
	if !ok {
		t.Fatalf("expected rendered view context, got %T", rendered)
	}
	if viewCtx["csrf_field"] == "" {
		t.Fatalf("expected csrf_field in rendered context")
	}
	if viewCtx["csrf_meta"] == "" {
		t.Fatalf("expected csrf_meta in rendered context")
	}
	if _, ok := viewCtx[csrfmw.DefaultTemplateHelpersKey].(map[string]any); !ok {
		t.Fatalf("expected template_helpers map in rendered context")
	}
}

func TestRenderTemplateViewDoesNotMutateCallerContext(t *testing.T) {
	ctx := router.NewMockContext()
	ctx.LocalsMock[csrfmw.DefaultTemplateHelpersKey] = map[string]any{"csrf_field": "field"}

	var rendered any
	ctx.On("Render", "admin", mock.Anything).Run(func(args mock.Arguments) {
		rendered = args.Get(1)
	}).Return(nil)

	viewCtx := router.ViewContext{"title": "Admin", "total": 2.0, "shared": map[string]any{"count": 3.0}}
	if err := RenderTemplateView(ctx, "admin", viewCtx); err != nil {
		t.Fatalf("RenderTemplateView error: %v", err)
	}

	wantCaller := router.ViewContext{"title": "Admin", "total": 2.0, "shared": map[string]any{"count": 3.0}}
	if !reflect.DeepEqual(viewCtx, wantCaller) {
		t.Fatalf("expected caller view context to remain untouched, got %#v", viewCtx)
	}
	wantRendered := router.ViewContext{
		"title":                          "Admin",
		"total":                          int64(2),
		"shared":                         map[string]any{"count": int64(3)},
		"csrf_field":                     "field",
		csrfmw.DefaultTemplateHelpersKey: map[string]any{"csrf_field": "field"},
	}
	if !reflect.DeepEqual(rendered, wantRendered) {
		t.Fatalf("expected rendered view context %#v, got %#v", wantRendered, rendered)
	}
}

// serializingRenderContext mirrors go-router renderers, which JSON-serialize
// the whole view context (reading every nested map and slice) before
// executing the template.
type serializingRenderContext struct {
	*router.MockContext
	rendered router.ViewContext
}

func (c *serializingRenderContext) Render(_ string, bind any, _ ...string) error {
	if _, err := router.SerializeAsContext(bind); err != nil {
		return err
	}
	viewCtx, ok := bind.(router.ViewContext)
	if !ok {
		return fmt.Errorf("expected router.ViewContext, got %T", bind)
	}
	c.rendered = viewCtx
	return nil
}

// sharedRenderData returns structures that every request's view context
// references, like host config maps and cached payloads.
func sharedRenderData() (map[string]string, map[string]any, []map[string]any) {
	labels := map[string]string{"created": "Created", "updated": "Updated"}
	contracts := map[string]any{
		"schema_version": 6.0,
		"queue":          map[string]any{"states": []any{"open", "review"}, "page_size": 25.0},
	}
	navItems := []map[string]any{
		{"label": "Users", "classes": []string{"nav-users"}, "badge": map[string]any{"count": 3.0}},
	}
	return labels, contracts, navItems
}

func TestRenderTemplateViewConcurrentRendersWithSharedContextData(t *testing.T) {
	labels, contracts, navItems := sharedRenderData()
	want := map[string]any{
		"total":                  int64(42),
		"activity_action_labels": map[string]string{"created": "Created", "updated": "Updated"},
		"translation_capabilities": map[string]any{"contracts": map[string]any{
			"schema_version": int64(6),
			"queue":          map[string]any{"states": []any{"open", "review"}, "page_size": int64(25)},
		}},
		"nav_items": []map[string]any{
			{"label": "Users", "classes": []string{"nav-users"}, "badge": map[string]any{"count": int64(3)}},
		},
		"csrf_field": "field",
	}

	const workers = 32
	const rendersPerWorker = 8
	errs := make(chan error, workers*rendersPerWorker)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range rendersPerWorker {
				ctx := &serializingRenderContext{MockContext: router.NewMockContext()}
				ctx.LocalsMock[csrfmw.DefaultTemplateHelpersKey] = map[string]any{"csrf_field": "field"}
				err := RenderTemplateView(ctx, "admin", router.ViewContext{
					"title":                    "Users",
					"total":                    42.0,
					"activity_action_labels":   labels,
					"translation_capabilities": map[string]any{"contracts": contracts},
					"nav_items":                navItems,
				})
				if err == nil {
					err = checkRenderedSubset(ctx.rendered, want)
				}
				if err != nil {
					errs <- err
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	wantLabels, wantContracts, wantNavItems := sharedRenderData()
	if !reflect.DeepEqual(labels, wantLabels) || !reflect.DeepEqual(contracts, wantContracts) || !reflect.DeepEqual(navItems, wantNavItems) {
		t.Fatalf("expected shared view data to remain untouched, got %#v %#v %#v", labels, contracts, navItems)
	}
}

func checkRenderedSubset(rendered router.ViewContext, want map[string]any) error {
	for key, value := range want {
		if !reflect.DeepEqual(rendered[key], value) {
			return fmt.Errorf("expected rendered %s %#v, got %#v", key, value, rendered[key])
		}
	}
	return nil
}
