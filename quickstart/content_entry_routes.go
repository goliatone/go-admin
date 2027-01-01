package quickstart

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/goliatone/go-admin/admin"
	router "github.com/goliatone/go-router"
	urlkit "github.com/goliatone/go-urlkit"
)

// ContentEntryUIOption customizes content entry UI routes.
type ContentEntryUIOption func(*contentEntryUIOptions)

type templateExistsFunc func(string) bool
type ContentEntryEditGuard func(c router.Context, panelName string, record map[string]any) (bool, error)

type ContentEntryPostCreateDestination string

const (
	ContentEntryPostCreateEdit   ContentEntryPostCreateDestination = "edit"
	ContentEntryPostCreateDetail ContentEntryPostCreateDestination = "detail"
	ContentEntryPostCreateIndex  ContentEntryPostCreateDestination = "index"
)

type ContentEntryPostCreateContext struct {
	PanelName string
	CreatedID string
	Channel   string
}

type ContentEntryPostCreateDecision struct {
	Destination ContentEntryPostCreateDestination
	Query       map[string]string
}

type ContentEntryPostCreatePolicy func(ContentEntryPostCreateContext) ContentEntryPostCreateDecision

type contentEntryUIOptions struct {
	basePath           string
	listTemplate       string
	formTemplate       string
	detailTemplate     string
	viewContext        UIViewContextBuilder
	permission         string
	authResource       string
	formRenderer       *admin.FormgenSchemaValidator
	templateExists     templateExistsFunc
	defaultRenderers   map[string]string
	translationUX      bool
	dataGridStateStore PanelDataGridStateStoreOptions
	dataGridURLState   PanelDataGridURLStateOptions
	editGuard          ContentEntryEditGuard
	updateIntent       ContentEntryUpdateIntentPolicy
	postCreate         ContentEntryPostCreatePolicy
}

const textCodeTranslationFallbackEditBlocked = "TRANSLATION_FALLBACK_EDIT_BLOCKED"

var recommendedContentEntryDefaultRenderers = map[string]string{
	"blocks":               "blocks_chips",
	"block-library-picker": "blocks_chips",
}

// RecommendedContentEntryDefaultRenderers returns a copy of the recommended
// default renderer map used by WithContentEntryRecommendedDefaults.
func RecommendedContentEntryDefaultRenderers() map[string]string {
	return cloneStringMap(recommendedContentEntryDefaultRenderers)
}

// WithContentEntryUIBasePath overrides the base path used to build content entry routes.
func WithContentEntryUIBasePath(basePath string) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil {
			opts.basePath = strings.TrimSpace(basePath)
		}
	}
}

// WithContentEntryUITemplates overrides template names for content entry routes.
func WithContentEntryUITemplates(listTemplate, formTemplate, detailTemplate string) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts == nil {
			return
		}
		if strings.TrimSpace(listTemplate) != "" {
			opts.listTemplate = strings.TrimSpace(listTemplate)
		}
		if strings.TrimSpace(formTemplate) != "" {
			opts.formTemplate = strings.TrimSpace(formTemplate)
		}
		if strings.TrimSpace(detailTemplate) != "" {
			opts.detailTemplate = strings.TrimSpace(detailTemplate)
		}
	}
}

// WithContentEntryUIViewContext overrides the view context builder for content entry routes.
func WithContentEntryUIViewContext(builder UIViewContextBuilder) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil && builder != nil {
			opts.viewContext = builder
		}
	}
}

// WithContentEntryUIPermission sets the permission used for authz checks.
func WithContentEntryUIPermission(permission string) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil {
			opts.permission = strings.TrimSpace(permission)
		}
	}
}

// WithContentEntryUIAuthResource overrides the go-auth resource used for checks.
func WithContentEntryUIAuthResource(resource string) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil {
			opts.authResource = strings.TrimSpace(resource)
		}
	}
}

// WithContentEntryUIEditGuard configures a pre-render guard for edit routes.
// Returning handled=true stops normal edit rendering.
func WithContentEntryUIEditGuard(guard ContentEntryEditGuard) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil && guard != nil {
			opts.editGuard = guard
		}
	}
}

// WithContentEntryFormRenderer overrides the form renderer used for content entry forms.
func WithContentEntryFormRenderer(renderer *admin.FormgenSchemaValidator) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil && renderer != nil {
			opts.formRenderer = renderer
		}
	}
}

// WithContentEntryUITemplateExists sets a template existence checker used to resolve panel template fallbacks.
func WithContentEntryUITemplateExists(checker func(name string) bool) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts == nil || checker == nil {
			return
		}
		opts.templateExists = checker
	}
}

// WithContentEntryUITemplateFS configures deterministic template fallback resolution from filesystem sources.
func WithContentEntryUITemplateFS(fsys ...fs.FS) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts == nil || len(fsys) == 0 {
			return
		}
		if checker := templateExistsFromFS(fsys...); checker != nil {
			opts.templateExists = checker
		}
	}
}

// WithContentEntryDefaultRenderers replaces the configured default renderer map.
// Values are used when ui_schema does not specify a renderer.
func WithContentEntryDefaultRenderers(renderers map[string]string) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts == nil {
			return
		}
		opts.defaultRenderers = contentEntryNormalizeDefaultRenderers(renderers)
	}
}

// WithContentEntryMergeDefaultRenderers merges renderer defaults into the existing map.
// Keys in renderers override existing configured values.
func WithContentEntryMergeDefaultRenderers(renderers map[string]string) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts == nil {
			return
		}
		opts.defaultRenderers = contentEntryMergeDefaultRenderers(opts.defaultRenderers, renderers)
	}
}

// WithContentEntryRecommendedDefaults merges recommended content-entry defaults.
func WithContentEntryRecommendedDefaults() ContentEntryUIOption {
	return WithContentEntryMergeDefaultRenderers(RecommendedContentEntryDefaultRenderers())
}

// WithContentEntryUpdateIntentPolicy adds programmatic nested-array update
// intent policy for content entry updates. Schema and content type metadata can
// also define policy; this option overrides matching array paths.
func WithContentEntryUpdateIntentPolicy(policy ContentEntryUpdateIntentPolicy) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil {
			opts.updateIntent = normalizeContentEntryUpdateIntentPolicy(policy)
		}
	}
}

// WithContentEntryPostCreatePolicy controls the destination and query values
// used after a content entry is created. The default destination is the edit
// page. For canonical current-user detail panels, the canonical destination is
// authoritative while non-reserved policy query values are preserved.
func WithContentEntryPostCreatePolicy(policy ContentEntryPostCreatePolicy) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil {
			opts.postCreate = policy
		}
	}
}

// WithContentEntryTranslationUX enables translation list UX enhancements
// (grouped/matrix view mode wiring and grouped URL sync) for translation-enabled panels.
func WithContentEntryTranslationUX(enabled bool) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts != nil {
			opts.translationUX = enabled
		}
	}
}

// WithContentEntryDataGridStateStore configures DataGrid persisted-state storage for content list templates.
func WithContentEntryDataGridStateStore(cfg PanelDataGridStateStoreOptions) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts == nil {
			return
		}
		opts.dataGridStateStore = cfg
	}
}

// WithContentEntryDataGridURLState configures DataGrid URL-state limits for content list templates.
func WithContentEntryDataGridURLState(cfg PanelDataGridURLStateOptions) ContentEntryUIOption {
	return func(opts *contentEntryUIOptions) {
		if opts == nil {
			return
		}
		opts.dataGridURLState = cfg
	}
}

// RegisterContentEntryUIRoutes registers HTML routes for content entries.
func RegisterContentEntryUIRoutes[T any](
	r router.Router[T],
	cfg admin.Config,
	adm *admin.Admin,
	auth admin.HandlerAuthenticator,
	opts ...ContentEntryUIOption,
) error {
	if r == nil {
		return fmt.Errorf("router is required")
	}
	options := contentEntryUIOptions{
		basePath:       strings.TrimSpace(cfg.BasePath),
		listTemplate:   "resources/content/list",
		formTemplate:   "resources/content/form",
		detailTemplate: "resources/content/detail",
		authResource:   "admin",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	options.basePath = normalizeQuickstartRouteBasePath(options.basePath)
	options.viewContext = resolveQuickstartUIViewContextBuilder(adm, cfg, options.viewContext)
	if options.formRenderer == nil {
		apiBase := ""
		if adm != nil {
			apiBase = adm.AdminAPIBasePath()
		}
		renderer, err := admin.NewFormgenSchemaValidatorWithAPIBase(cfg.BasePath, apiBase)
		if err != nil {
			return err
		}
		options.formRenderer = renderer
	}

	wrap := wrapQuickstartRouteAuth(auth)

	handlers := newContentEntryHandlers(adm, cfg, options.viewContext, options)
	// Register concrete canonical panel routes before the generic /content/:name/* routes.
	// If the generic routes are registered first, paths like /admin/content/documents/new
	// can be captured as /:name/:id with id="new", which bypasses the intended new-entry
	// handler and breaks browser flows that rely on the canonical content URLs.
	registerCanonicalContentEntryPanelRoutes(r, adm, wrap, handlers)
	var urls urlkit.Resolver
	if adm != nil {
		urls = adm.URLs()
	}
	base := resolveAdminContentEntryBasePath(urls, options.basePath)
	contentRoutes := r.Group(base)
	contentRoutes.Get("/:name", wrap(handlers.List))
	contentRoutes.Get("/:name/new", wrap(handlers.New))
	contentRoutes.Post("/:name", wrap(handlers.Create))
	contentRoutes.Get("/:name/:id/preview", wrap(handlers.Preview))
	contentRoutes.Get("/:name/:id", wrap(handlers.Detail))
	contentRoutes.Get("/:name/:id/edit", wrap(handlers.Edit))
	contentRoutes.Post("/:name/:id", wrap(handlers.Update))
	contentRoutes.Post("/:name/:id/delete", wrap(handlers.Delete))
	return nil
}

type contentEntryHandlers struct {
	admin              *admin.Admin
	cfg                admin.Config
	viewContext        UIViewContextBuilder
	listTemplate       string
	formTemplate       string
	detailTemplate     string
	permission         string
	authResource       string
	contentTypes       admin.CMSContentTypeService
	formRenderer       contentEntryFormRenderer
	templateExists     templateExistsFunc
	defaultRenderers   map[string]string
	translationUX      bool
	dataGridStateStore PanelDataGridStateStoreOptions
	dataGridURLState   PanelDataGridURLStateOptions
	editGuard          ContentEntryEditGuard
	updateIntent       ContentEntryUpdateIntentPolicy
	postCreate         ContentEntryPostCreatePolicy
}

func newContentEntryHandlers(adm *admin.Admin, cfg admin.Config, viewCtx UIViewContextBuilder, opts contentEntryUIOptions) *contentEntryHandlers {
	var contentTypes admin.CMSContentTypeService
	if adm != nil {
		contentTypes = adm.ContentTypeService()
	}
	var formRenderer contentEntryFormRenderer
	if opts.formRenderer != nil {
		formRenderer = opts.formRenderer
	}
	return &contentEntryHandlers{
		admin:              adm,
		cfg:                cfg,
		viewContext:        viewCtx,
		listTemplate:       opts.listTemplate,
		formTemplate:       opts.formTemplate,
		detailTemplate:     opts.detailTemplate,
		permission:         strings.TrimSpace(opts.permission),
		authResource:       strings.TrimSpace(opts.authResource),
		contentTypes:       contentTypes,
		formRenderer:       formRenderer,
		templateExists:     opts.templateExists,
		defaultRenderers:   cloneStringMap(opts.defaultRenderers),
		translationUX:      opts.translationUX,
		dataGridStateStore: opts.dataGridStateStore,
		dataGridURLState:   opts.dataGridURLState,
		editGuard:          opts.editGuard,
		updateIntent:       normalizeContentEntryUpdateIntentPolicy(opts.updateIntent),
		postCreate:         opts.postCreate,
	}
}

func (h *contentEntryHandlers) adminURLs() urlkit.Resolver {
	if h == nil || h.admin == nil {
		return nil
	}
	return h.admin.URLs()
}
