package templateview

import (
	"errors"
	"maps"

	csrfmw "github.com/goliatone/go-auth/middleware/csrf"
	router "github.com/goliatone/go-router"
)

var errNilContext = errors.New("template view: router context is nil")

// RenderTemplateView normalizes numeric values in the provided view context
// before delegating to the active view renderer. The caller's view context
// and the maps/slices it references are never mutated, so they may hold data
// shared across concurrent requests.
func RenderTemplateView(c router.Context, template string, viewCtx router.ViewContext) error {
	if c == nil {
		return errNilContext
	}
	viewCtx = withRequestTemplateHelpers(c, viewCtx)
	if normalized, ok := NormalizeContextNumbers(viewCtx).(router.ViewContext); ok {
		viewCtx = normalized
	}
	return c.Render(template, viewCtx)
}

// withRequestTemplateHelpers returns a copy of viewCtx that includes the
// request template helpers; values already set on viewCtx win.
func withRequestTemplateHelpers(c router.Context, viewCtx router.ViewContext) router.ViewContext {
	helpers, ok := c.Locals(csrfmw.DefaultTemplateHelpersKey).(map[string]any)
	if !ok || helpers == nil {
		if viewCtx == nil {
			return router.ViewContext{}
		}
		return viewCtx
	}
	out := make(router.ViewContext, len(viewCtx)+len(helpers)+1)
	maps.Copy(out, viewCtx)
	out[csrfmw.DefaultTemplateHelpersKey] = helpers
	for key, value := range helpers {
		if _, exists := out[key]; !exists {
			out[key] = value
		}
	}
	return out
}
