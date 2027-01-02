package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"sort"
	"strings"

	cmsadapter "github.com/goliatone/go-admin/admin/internal/cmsadapter"
	"github.com/goliatone/go-admin/admin/routing"
	"github.com/goliatone/go-admin/internal/primitives"

	"github.com/goliatone/go-admin/pkg/client"
	goerrors "github.com/goliatone/go-errors"
	formgenjsonschema "github.com/goliatone/go-formgen/pkg/jsonschema"
	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
	formgenorchestrator "github.com/goliatone/go-formgen/pkg/orchestrator"
	formgenrender "github.com/goliatone/go-formgen/pkg/render"
	formgenvanilla "github.com/goliatone/go-formgen/pkg/renderers/vanilla"
	"github.com/goliatone/go-formgen/pkg/renderers/vanilla/components"
	formgenschema "github.com/goliatone/go-formgen/pkg/schema"
	router "github.com/goliatone/go-router"
	urlkit "github.com/goliatone/go-urlkit"
)

const (
	contentTypeBuilderModuleID       = "content_type_builder"
	contentTypePanelID               = "content_types"
	blockDefinitionsPanelID          = "block_definitions"
	contentTypeCreateCommandName     = "content_types.create"
	contentTypeUpdateCommandName     = "content_types.update"
	contentTypePublishCommandName    = "content_types.publish"
	contentTypeDeleteCommandName     = "content_types.delete"
	contentTypeBuilderMenuGroupID    = "content_modeling"
	contentTypeBuilderBlocksMenuID   = "block_library"
	defaultFormIDOperationSuffix     = ".edit"
	contentTypeSearchAdapterKey      = "content_types"
	contentTypeBuilderPermissions    = "content_types"
	defaultContentChannelKey         = "default"
	contentTypeBuilderTypesRouteKey  = "content_type_builder.types"
	contentTypeBuilderBlocksRouteKey = "content_type_builder.block_library"
)

// SchemaValidationOptions captures schema validation/preview context.
type SchemaValidationOptions struct {
	Slug     string         `json:"slug"`
	FormID   string         `json:"form_id"`
	UISchema map[string]any `json:"ui_schema"`
}

// SchemaValidator validates JSON schema input for content types.
type SchemaValidator interface {
	Validate(ctx context.Context, schema map[string]any, opts SchemaValidationOptions) error
}

// SchemaPreviewer renders preview output for a schema.
type SchemaPreviewer interface {
	Preview(ctx context.Context, schema map[string]any, opts SchemaValidationOptions) ([]byte, error)
}

// SchemaPreviewFallback renders preview HTML when preview generation fails.
type SchemaPreviewFallback func(ctx AdminContext, schema map[string]any, opts SchemaValidationOptions, err error) (html string, handled bool)

// ContentTypeBuilderModule wires the content type builder UI and dynamic panels.
type ContentTypeBuilderModule struct {
	basePath         string
	menuCode         string
	menuParent       string
	entryMenuParent  string
	menuGroupID      string
	defaultLocale    string
	permission       string
	contentTypeSvc   CMSContentTypeService
	contentSvc       CMSContentService
	panelFactory     *DynamicPanelFactory
	schemaValidator  SchemaValidator
	schemaGuardrails *SchemaGuardrails
	rateLimiter      *RateLimiter
	previewFallback  SchemaPreviewFallback
	activity         ActivitySink
	workflow         WorkflowEngine
	workflowAuth     WorkflowAuthorizer
	uiGroupPath      string
	urls             urlkit.Resolver
}

// ContentTypeBuilderOption configures the content type builder module.
type ContentTypeBuilderOption func(*ContentTypeBuilderModule)

// NewContentTypeBuilderModule constructs a content type builder module.
func NewContentTypeBuilderModule(opts ...ContentTypeBuilderOption) *ContentTypeBuilderModule {
	module := &ContentTypeBuilderModule{}
	for _, opt := range opts {
		if opt != nil {
			opt(module)
		}
	}
	return module
}

// WithContentTypeBuilderBasePath configures the module base path.
func WithContentTypeBuilderBasePath(path string) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.basePath = path
	}
}

// WithContentTypeBuilderMenu configures the menu code + parent.
func WithContentTypeBuilderMenu(menuCode, menuParent string) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.menuCode = menuCode
		module.menuParent = menuParent
	}
}

// WithContentTypeBuilderEntryMenuParent configures the menu parent for content type entry panels.
func WithContentTypeBuilderEntryMenuParent(menuParent string) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.entryMenuParent = menuParent
	}
}

// WithContentTypeBuilderPermission sets the module permission guard.
func WithContentTypeBuilderPermission(permission string) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.permission = permission
	}
}

// WithContentTypeBuilderSchemaValidator injects a schema validator.
func WithContentTypeBuilderSchemaValidator(validator SchemaValidator) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.schemaValidator = validator
	}
}

// WithContentTypeBuilderPanelFactory injects a custom panel factory.
func WithContentTypeBuilderPanelFactory(factory *DynamicPanelFactory) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.panelFactory = factory
	}
}

// WithContentTypeBuilderGuardrails sets custom schema guardrails.
func WithContentTypeBuilderGuardrails(guardrails *SchemaGuardrails) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.schemaGuardrails = guardrails
	}
}

// WithContentTypeBuilderRateLimiter sets a custom rate limiter.
func WithContentTypeBuilderRateLimiter(limiter *RateLimiter) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.rateLimiter = limiter
	}
}

// WithContentTypeBuilderPreviewFallback sets a fallback renderer for preview errors.
func WithContentTypeBuilderPreviewFallback(fallback SchemaPreviewFallback) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.previewFallback = fallback
	}
}

// WithContentTypeBuilderWorkflow sets a workflow engine for content type builder panels.
func WithContentTypeBuilderWorkflow(workflow WorkflowEngine) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.workflow = workflow
	}
}

// WithContentTypeBuilderWorkflowAuthorizer sets a workflow authorizer for builder panels.
func WithContentTypeBuilderWorkflowAuthorizer(authorizer WorkflowAuthorizer) ContentTypeBuilderOption {
	return func(module *ContentTypeBuilderModule) {
		module.workflowAuth = authorizer
	}
}

// Manifest describes the module metadata.
func (m *ContentTypeBuilderModule) Manifest() ModuleManifest {
	return ModuleManifest{
		ID:             contentTypeBuilderModuleID,
		NameKey:        "modules.content_type_builder.name",
		DescriptionKey: "modules.content_type_builder.description",
		FeatureFlags:   []string{string(FeatureCMS), string(FeatureCommands)},
	}
}

// Register wires the module panels, commands, and dynamic panel registration.
func (m *ContentTypeBuilderModule) Register(ctx ModuleContext) error {
	if ctx.Admin == nil {
		return serviceUnavailableDomainError("admin is nil", map[string]any{
			"service": "admin",
		})
	}
	if ctx.Admin.contentTypeSvc == nil || ctx.Admin.contentSvc == nil {
		return FeatureDisabledError{Feature: string(FeatureCMS)}
	}
	if err := m.initializeModule(ctx); err != nil {
		return err
	}
	if err := m.registerPanelsAndCommands(ctx); err != nil {
		return err
	}
	m.registerBuilderRoutes(ctx.Admin)
	return nil
}

func (m *ContentTypeBuilderModule) initializeModule(ctx ModuleContext) error {
	if m.basePath == "" {
		m.basePath = ctx.Admin.config.BasePath
	}
	if m.menuCode == "" {
		m.menuCode = ctx.Admin.navMenuCode
	}
	if m.urls == nil {
		m.urls = ctx.Admin.URLs()
	}
	if strings.TrimSpace(ctx.Routing.Resolved.UIGroupPath) != "" {
		m.uiGroupPath = strings.TrimSpace(ctx.Routing.Resolved.UIGroupPath)
	}
	if m.defaultLocale == "" {
		m.defaultLocale = ctx.Admin.config.DefaultLocale
	}
	if m.menuGroupID == "" {
		m.menuGroupID = m.resolveMenuGroupID()
	}
	if m.entryMenuParent == "" {
		m.entryMenuParent = m.menuGroupID
	}
	if m.contentTypeSvc == nil {
		m.contentTypeSvc = ctx.Admin.contentTypeSvc
	}
	if m.contentSvc == nil {
		m.contentSvc = ctx.Admin.contentSvc
	}
	if err := m.ensureSchemaRuntime(ctx.Admin); err != nil {
		return err
	}
	if m.panelFactory == nil {
		m.panelFactory = NewDynamicPanelFactory(ctx.Admin,
			WithDynamicPanelSchemaConverter(NewSchemaToFieldsConverter()),
			WithDynamicPanelSchemaValidator(m.schemaValidator),
			WithDynamicPanelMenu(m.basePath, m.menuCode, m.entryMenuParent, m.defaultLocale),
		)
	}
	if m.activity == nil {
		m.activity = ctx.Admin.ActivityFeed()
	}
	return nil
}

func (m *ContentTypeBuilderModule) ensureSchemaRuntime(admin *Admin) error {
	if m.schemaGuardrails == nil {
		m.schemaGuardrails = NewSchemaGuardrails()
	}
	if m.rateLimiter == nil {
		m.rateLimiter = DefaultSchemaRateLimiter()
	}
	if m.schemaValidator != nil {
		return nil
	}
	apiBase := ""
	if admin != nil {
		apiBase = admin.AdminAPIBasePath()
	}
	validator, err := NewFormgenSchemaValidatorWithAPIBase(m.basePath, apiBase)
	if err != nil {
		return err
	}
	m.schemaValidator = NewGuardrailedSchemaValidator(validator, m.schemaGuardrails)
	return nil
}

func (m *ContentTypeBuilderModule) registerPanelsAndCommands(ctx ModuleContext) error {
	if err := m.registerContentTypePanel(ctx); err != nil {
		return err
	}
	if err := m.registerBlockDefinitionsPanel(ctx); err != nil {
		return err
	}
	return m.registerCommands(ctx.Admin)
}

func (m *ContentTypeBuilderModule) registerBuilderRoutes(admin *Admin) {
	m.registerSearchAdapter(admin)
	m.registerSchemaRoutes(admin)
	m.registerBlockDefinitionCategoriesRoute(admin)
	m.registerBlockDefinitionDiagnosticsRoute(admin)
	m.registerBlockDefinitionFieldTypesRoute(admin)
	m.registerBlockDefinitionTemplateRoutes(admin)
}

func (m *ContentTypeBuilderModule) RouteContract() routing.ModuleContract {
	return routing.ModuleContract{
		Slug: contentTypeBuilderModuleID,
		UIRoutes: map[string]string{
			contentTypeBuilderTypesRouteKey:  "/types",
			contentTypeBuilderBlocksRouteKey: "/block-library",
		},
		UIRouteDeclarations: map[string]routing.RouteDeclaration{
			contentTypeBuilderTypesRouteKey:  {Method: router.GET, Path: "/types"},
			contentTypeBuilderBlocksRouteKey: {Method: router.GET, Path: "/block-library"},
		},
	}
}

// MenuItems contributes navigation for content modeling.
// TODO: we should be able to configure menu icons
func (m *ContentTypeBuilderModule) MenuItems(locale string) []MenuItem {
	if locale == "" {
		locale = m.defaultLocale
	}
	group := strings.TrimSpace(m.uiGroupPath)
	if group == "" {
		group = routing.DefaultUIGroupPath()
	}
	contentTypesPath := resolveURLWith(m.urls, group, contentTypeBuilderTypesRouteKey, nil, nil)
	if contentTypesPath == "" {
		contentTypesPath = joinBasePath(m.basePath, path.Join("content", "types"))
	}
	blocksPath := resolveURLWith(m.urls, group, contentTypeBuilderBlocksRouteKey, nil, nil)
	if blocksPath == "" {
		blocksPath = joinBasePath(m.basePath, path.Join("content", "block-library"))
	}
	contentModeling := MenuItem{
		ID:       contentTypeBuilderMenuGroupID,
		Label:    "Content Types",
		Icon:     "cube",
		Target:   map[string]any{"type": "url", "path": contentTypesPath, "key": contentTypePanelID},
		Locale:   locale,
		Menu:     m.menuCode,
		ParentID: m.menuParent,
		Position: new(4),
	}
	blocks := MenuItem{
		// An explicit, stable ID is required so the admin-core and quickstart
		// menu-seeding paths derive the same canonical identity for this item.
		// Without it, one path keys the ID off the label slug ("block-library")
		// and the other off the target key ("block_definitions"), producing two
		// un-deduplicated "Block Library" entries in the sidebar. The sibling
		// "Content Modeling" item avoids this precisely because it sets an ID.
		ID:       contentTypeBuilderBlocksMenuID,
		Label:    "Block Library",
		Icon:     "view-grid",
		Target:   map[string]any{"type": "url", "path": blocksPath, "key": blockDefinitionsPanelID},
		Locale:   locale,
		Menu:     m.menuCode,
		ParentID: m.menuParent,
		Position: new(5),
	}
	return []MenuItem{contentModeling, blocks}
}

func (m *ContentTypeBuilderModule) resolveMenuGroupID() string {
	menuCode := strings.TrimSpace(m.menuCode)
	item := MenuItem{
		ID:       contentTypeBuilderMenuGroupID,
		Menu:     menuCode,
		ParentID: m.menuParent,
		Locale:   m.defaultLocale,
	}
	normalized := normalizeMenuItem(item, menuCode)
	if normalized.ID != "" {
		return normalized.ID
	}
	return contentTypeBuilderMenuGroupID
}

func (m *ContentTypeBuilderModule) registerContentTypePanel(ctx ModuleContext) error {
	if ctx.Admin == nil {
		return serviceUnavailableDomainError("admin is nil", map[string]any{
			"service": "admin",
		})
	}
	if ctx.Admin.registry != nil {
		if _, exists := ctx.Admin.registry.Panel(contentTypePanelID); exists {
			return nil
		}
	}
	hooks := PanelHooks{
		AfterCreate: func(adminCtx AdminContext, record map[string]any) error {
			contentType, err := m.resolveContentType(adminCtx.Context, record)
			if err != nil || contentType == nil {
				return err
			}
			_, err = m.panelFactory.CreatePanelFromContentType(adminCtx.Context, contentType)
			return err
		},
		AfterUpdate: func(adminCtx AdminContext, record map[string]any) error {
			contentType, err := m.resolveContentType(adminCtx.Context, record)
			if err != nil || contentType == nil {
				return err
			}
			return m.panelFactory.RefreshPanel(adminCtx.Context, contentType)
		},
		BeforeDelete: func(adminCtx AdminContext, id string) error {
			return m.panelFactory.RemovePanel(adminCtx.Context, id)
		},
	}

	builder := ctx.Admin.Panel(contentTypePanelID).
		WithRepository(NewCMSContentTypeRepository(m.contentTypeSvc)).
		ListFields(
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
		).
		FormFields(
			Field{Name: "name", Label: "Name", Type: "text", Required: true},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "description", Label: "Description", Type: "textarea"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
			Field{Name: "schema", Label: "Schema", Type: "jsonschema", Required: true},
			Field{Name: "ui_schema", Label: "UI Schema", Type: "jsonschema"},
			Field{Name: "capabilities", Label: "Capabilities", Type: "textarea"},
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "description", Label: "Description", Type: "text"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
		).
		Hooks(hooks)

	if perm := strings.TrimSpace(m.permission); perm != "" {
		builder.Permissions(PanelPermissions{
			View:   perm,
			Create: perm,
			Edit:   perm,
			Delete: perm,
		})
	}

	_, err := ctx.Admin.RegisterPanel(contentTypePanelID, builder)
	return err
}

func (m *ContentTypeBuilderModule) registerBlockDefinitionsPanel(ctx ModuleContext) error {
	if ctx.Admin == nil {
		return serviceUnavailableDomainError("admin is nil", map[string]any{
			"service": "admin",
		})
	}
	if ctx.Admin.registry != nil {
		if _, exists := ctx.Admin.registry.Panel(blockDefinitionsPanelID); exists {
			return nil
		}
	}
	builder := ctx.Admin.Panel(blockDefinitionsPanelID).
		WithRepository(NewCMSBlockDefinitionRepository(m.contentSvc, m.contentTypeSvc)).
		ListFields(
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "category", Label: "Category", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "text"},
			Field{Name: "type", Label: "Type", Type: "text"},
			Field{Name: "schema_version", Label: "Schema Version", Type: "text"},
			Field{Name: "migration_status", Label: "Migration Status", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
		).
		FormFields(
			Field{Name: "name", Label: "Name", Type: "text", Required: true},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "description", Label: "Description", Type: "textarea"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
			Field{Name: "category", Label: "Category", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "text"},
			Field{Name: "type", Label: "Type", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "schema", Label: "Schema", Type: "jsonschema"},
			Field{Name: "ui_schema", Label: "UI Schema", Type: "jsonschema"},
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "description", Label: "Description", Type: "text"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
			Field{Name: "category", Label: "Category", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "text"},
			Field{Name: "type", Label: "Type", Type: "text"},
			Field{Name: "schema_version", Label: "Schema Version", Type: "text"},
			Field{Name: "migration_status", Label: "Migration Status", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
		)

	workflow := m.workflow
	if workflow == nil && ctx.Admin != nil {
		workflow = ctx.Admin.workflow
	}
	if workflow == nil {
		workflow = resolveCMSWorkflowEngine(ctx.Admin)
	}
	if workflow != nil {
		builder.WithWorkflow(workflow)
		if m.workflowAuth != nil {
			builder.WithWorkflowAuthorizer(m.workflowAuth)
		}
	}

	if perm := strings.TrimSpace(m.permission); perm != "" {
		builder.Permissions(PanelPermissions{
			View:   perm,
			Create: perm,
			Edit:   perm,
			Delete: perm,
		})
	}

	_, err := ctx.Admin.RegisterPanel(blockDefinitionsPanelID, builder)
	return err
}

func (m *ContentTypeBuilderModule) loadExistingContentTypes(ctx context.Context, admin *Admin) error {
	if admin == nil || admin.contentTypeSvc == nil || m.panelFactory == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	types, err := admin.contentTypeSvc.ContentTypes(ctx)
	if err != nil {
		return err
	}
	sort.SliceStable(types, func(i, j int) bool {
		left := strings.ToLower(strings.TrimSpace(types[i].Slug))
		right := strings.ToLower(strings.TrimSpace(types[j].Slug))
		if left == "" {
			left = strings.ToLower(strings.TrimSpace(types[i].Name))
		}
		if right == "" {
			right = strings.ToLower(strings.TrimSpace(types[j].Name))
		}
		if left == "" {
			left = strings.TrimSpace(types[i].ID)
		}
		if right == "" {
			right = strings.TrimSpace(types[j].ID)
		}
		if left == right {
			return strings.TrimSpace(types[i].ID) < strings.TrimSpace(types[j].ID)
		}
		return left < right
	})
	for _, ct := range types {
		contentType := ct
		if err := m.panelFactory.RefreshPanel(ctx, &contentType); err != nil {
			return err
		}
	}
	return nil
}

// AfterMenuSeed refreshes panels/navigation after menu seeding.
func (m *ContentTypeBuilderModule) AfterMenuSeed(ctx context.Context, admin *Admin) error {
	return m.loadExistingContentTypes(ctx, admin)
}

func (m *ContentTypeBuilderModule) reconcileDynamicCMS(ctx context.Context, admin *Admin) error {
	return m.loadExistingContentTypes(ctx, admin)
}

func (m *ContentTypeBuilderModule) resolveContentType(ctx context.Context, record map[string]any) (*CMSContentType, error) {
	if m.contentTypeSvc == nil {
		return nil, ErrNotFound
	}
	if record == nil {
		return nil, ErrNotFound
	}
	if slug := strings.TrimSpace(toString(record["slug"])); slug != "" {
		if ct, err := m.contentTypeSvc.ContentTypeBySlug(ctx, slug); err == nil && ct != nil {
			return ct, nil
		}
	}
	if id := strings.TrimSpace(primitives.FirstNonEmptyRaw(toString(record["content_type_id"]), toString(record["id"]))); id != "" {
		return m.contentTypeSvc.ContentType(ctx, id)
	}
	return nil, ErrNotFound
}

func (m *ContentTypeBuilderModule) registerCommands(admin *Admin) error {
	if admin == nil || admin.commandBus == nil {
		return nil
	}
	if err := RegisterMessageFactory(admin.commandBus, contentTypeCreateCommandName, buildContentTypeCreateMsg); err != nil {
		return fmt.Errorf("register content type command factory %q: %w", contentTypeCreateCommandName, err)
	}
	if err := RegisterMessageFactory(admin.commandBus, contentTypeUpdateCommandName, buildContentTypeUpdateMsg); err != nil {
		return fmt.Errorf("register content type command factory %q: %w", contentTypeUpdateCommandName, err)
	}
	if err := RegisterMessageFactory(admin.commandBus, contentTypePublishCommandName, buildContentTypePublishMsg); err != nil {
		return fmt.Errorf("register content type command factory %q: %w", contentTypePublishCommandName, err)
	}
	if err := RegisterMessageFactory(admin.commandBus, contentTypeDeleteCommandName, buildContentTypeDeleteMsg); err != nil {
		return fmt.Errorf("register content type command factory %q: %w", contentTypeDeleteCommandName, err)
	}

	if _, err := RegisterCommand(admin.commandBus, &contentTypeCreateCommand{service: m.contentTypeSvc, panels: m.panelFactory, activity: m.activity}); err != nil {
		return fmt.Errorf("register content type command %q: %w", contentTypeCreateCommandName, err)
	}
	if _, err := RegisterCommand(admin.commandBus, &contentTypeUpdateCommand{service: m.contentTypeSvc, panels: m.panelFactory, activity: m.activity}); err != nil {
		return fmt.Errorf("register content type command %q: %w", contentTypeUpdateCommandName, err)
	}
	if _, err := RegisterCommand(admin.commandBus, &contentTypePublishCommand{service: m.contentTypeSvc, panels: m.panelFactory, activity: m.activity}); err != nil {
		return fmt.Errorf("register content type command %q: %w", contentTypePublishCommandName, err)
	}
	if _, err := RegisterCommand(admin.commandBus, &contentTypeDeleteCommand{service: m.contentTypeSvc, panels: m.panelFactory, activity: m.activity}); err != nil {
		return fmt.Errorf("register content type command %q: %w", contentTypeDeleteCommandName, err)
	}
	return nil
}

func (m *ContentTypeBuilderModule) registerSearchAdapter(admin *Admin) {
	if admin == nil || admin.search == nil || m.contentTypeSvc == nil {
		return
	}
	group := strings.TrimSpace(m.uiGroupPath)
	if group == "" {
		group = routing.DefaultUIGroupPath()
	}
	contentTypesPath := resolveURLWith(m.urls, group, contentTypeBuilderTypesRouteKey, nil, nil)
	if contentTypesPath == "" {
		contentTypesPath = joinBasePath(m.basePath, path.Join("content", "types"))
	}
	admin.search.Register(contentTypeSearchAdapterKey, &contentTypeSearchAdapter{
		svc:      m.contentTypeSvc,
		basePath: contentTypesPath,
		perm:     m.permission,
	})
}

func (m *ContentTypeBuilderModule) registerSchemaRoutes(admin *Admin) {
	if admin == nil || admin.router == nil {
		return
	}
	validatePath := adminAPIRoutePath(admin, "content_types.validate")
	previewPath := adminAPIRoutePath(admin, "content_types.preview")
	admin.router.Post(validatePath, m.wrapSchemaRoute(admin, m.handleSchemaValidate))
	admin.router.Post(previewPath, m.wrapSchemaRoute(admin, m.handleSchemaPreview))
}

func (m *ContentTypeBuilderModule) wrapSchemaRoute(admin *Admin, handler func(router.Context, AdminContext, map[string]any, SchemaValidationOptions) error) router.HandlerFunc {
	wrapped := func(c router.Context) error {
		if err := m.enforceSchemaRateLimit(c); err != nil {
			return writeError(c, err)
		}
		adminCtx := admin.adminContextFromRequest(c, admin.config.DefaultLocale)
		if err := m.authorize(adminCtx, admin.authorizer); err != nil {
			return writeError(c, err)
		}
		body, err := parseJSONBody(c)
		if err != nil {
			return writeError(c, err)
		}
		schema, uiSchema, opts, err := parseSchemaPayload(body)
		if err != nil {
			return writeError(c, err)
		}
		opts.UISchema = uiSchema
		return handler(c, adminCtx, schema, opts)
	}
	if authWrap := admin.authWrapper(); authWrap != nil {
		return authWrap(wrapped)
	}
	return wrapped
}

func (m *ContentTypeBuilderModule) enforceSchemaRateLimit(c router.Context) error {
	if m.rateLimiter == nil {
		return nil
	}
	clientKey := rateLimitKeyFromRequest(c)
	if m.rateLimiter.Allow(clientKey) {
		return nil
	}
	return RateLimitError()
}

func (m *ContentTypeBuilderModule) handleSchemaValidate(c router.Context, adminCtx AdminContext, schema map[string]any, opts SchemaValidationOptions) error {
	if m.schemaValidator == nil {
		return writeError(c, serviceUnavailableDomainError("schema validator not configured", map[string]any{"service": "schema_validator"}))
	}
	if err := m.schemaValidator.Validate(adminCtx.Context, schema, opts); err != nil {
		return writeError(c, err)
	}
	return writeJSON(c, map[string]any{"valid": true})
}

func (m *ContentTypeBuilderModule) handleSchemaPreview(c router.Context, adminCtx AdminContext, schema map[string]any, opts SchemaValidationOptions) error {
	if !schemaHasPreviewableFields(schema) {
		return writeJSON(c, map[string]any{
			"html": `<p class="text-sm text-gray-500">Add fields to preview the form.</p>`,
		})
	}
	previewer, ok := m.schemaValidator.(SchemaPreviewer)
	if !ok {
		return writeError(c, serviceUnavailableDomainError("schema preview not configured", map[string]any{
			"service": "schema_preview",
		}))
	}
	html, err := previewer.Preview(adminCtx.Context, schema, opts)
	if err != nil {
		return m.handleSchemaPreviewError(c, adminCtx, schema, opts, err)
	}
	return writeJSON(c, map[string]any{"html": string(html)})
}

func (m *ContentTypeBuilderModule) handleSchemaPreviewError(c router.Context, adminCtx AdminContext, schema map[string]any, opts SchemaValidationOptions, previewErr error) error {
	if m.previewFallback != nil {
		if fallback, handled := m.previewFallback(adminCtx, schema, opts, previewErr); handled {
			return writeJSON(c, map[string]any{"html": fallback})
		}
	}
	return writeError(c, previewErr)
}

func (m *ContentTypeBuilderModule) registerBlockDefinitionCategoriesRoute(admin *Admin) {
	if admin == nil || admin.router == nil || m.contentSvc == nil {
		return
	}
	categoriesPath := adminAPIRoutePath(admin, "block_definitions_meta.categories")

	handler := func(c router.Context) error {
		adminCtx := admin.adminContextFromRequest(c, admin.config.DefaultLocale)
		if err := m.authorize(adminCtx, admin.authorizer); err != nil {
			return writeError(c, err)
		}
		defs, err := m.contentSvc.BlockDefinitions(adminCtx.Context)
		if err != nil {
			return writeJSON(c, map[string]any{"categories": []string{}})
		}
		seen := map[string]struct{}{}
		categories := []string{}
		for _, def := range defs {
			cat := strings.ToLower(strings.TrimSpace(def.Category))
			if cat == "" {
				cat = strings.ToLower(strings.TrimSpace(schemaCategoryFromSchema(def.Schema)))
			}
			if cat == "" {
				cat = "custom"
			}
			if cat == "" {
				continue
			}
			if _, ok := seen[cat]; ok {
				continue
			}
			seen[cat] = struct{}{}
			categories = append(categories, cat)
		}
		return writeJSON(c, map[string]any{"categories": categories})
	}

	if authWrap := admin.authWrapper(); authWrap != nil {
		handler = authWrap(handler)
	}
	admin.router.Get(categoriesPath, handler)
}

func (m *ContentTypeBuilderModule) registerBlockDefinitionDiagnosticsRoute(admin *Admin) {
	if admin == nil || admin.router == nil || m.contentSvc == nil {
		return
	}
	diagnosticsPath := adminAPIRoutePath(admin, "block_definitions_meta.diagnostics")

	handler := func(c router.Context) error {
		adminCtx := admin.adminContextFromRequest(c, admin.config.DefaultLocale)
		if err := m.authorize(adminCtx, admin.authorizer); err != nil {
			return writeError(c, err)
		}
		return writeJSON(c, m.blockDefinitionDiagnostics(resolveContentChannelFromRouter(c)))
	}

	if authWrap := admin.authWrapper(); authWrap != nil {
		handler = authWrap(handler)
	}
	admin.router.Get(diagnosticsPath, handler)
}

func (m *ContentTypeBuilderModule) blockDefinitionDiagnostics(channel string) map[string]any {
	requestedChannel := strings.ToLower(strings.TrimSpace(channel))
	effectiveChannel := requestedChannel
	if effectiveChannel == "" {
		effectiveChannel = defaultContentChannelKey
	}
	defaultDefs, defaultErr := m.contentSvc.BlockDefinitions(WithContentChannel(context.Background(), defaultContentChannelKey))
	effectiveDefs, effectiveErr := m.blockDefinitionsForChannel(effectiveChannel, defaultDefs, defaultErr)
	if defaultErr != nil || effectiveErr != nil {
		return map[string]any{
			"effective_channel":  effectiveChannel,
			"requested_channel":  requestedChannel,
			"total_effective":    0,
			"total_default":      0,
			"available_channels": []string{defaultContentChannelKey},
		}
	}
	return map[string]any{
		"effective_channel":  effectiveChannel,
		"requested_channel":  requestedChannel,
		"total_effective":    len(effectiveDefs),
		"total_default":      len(defaultDefs),
		"available_channels": m.blockDefinitionChannels(defaultDefs, effectiveDefs, effectiveChannel),
	}
}

func (m *ContentTypeBuilderModule) blockDefinitionsForChannel(effectiveChannel string, defaultDefs []CMSBlockDefinition, defaultErr error) ([]CMSBlockDefinition, error) {
	if effectiveChannel == defaultContentChannelKey {
		return defaultDefs, defaultErr
	}
	return m.contentSvc.BlockDefinitions(WithContentChannel(context.Background(), effectiveChannel))
}

func (m *ContentTypeBuilderModule) blockDefinitionChannels(defaultDefs, effectiveDefs []CMSBlockDefinition, effectiveChannel string) []string {
	envSet := map[string]struct{}{
		defaultContentChannelKey: {},
		effectiveChannel:         {},
	}
	addEnvFromDefs := func(defs []CMSBlockDefinition, fallback string) {
		for _, def := range defs {
			env := strings.ToLower(strings.TrimSpace(cmsadapter.BlockDefinitionChannel(def)))
			if env == "" {
				env = fallback
			}
			if env == "" {
				env = defaultContentChannelKey
			}
			envSet[env] = struct{}{}
		}
	}
	addEnvFromDefs(defaultDefs, defaultContentChannelKey)
	addEnvFromDefs(effectiveDefs, effectiveChannel)
	available := make([]string, 0, len(envSet))
	for env := range envSet {
		available = append(available, env)
	}
	sort.Strings(available)
	defaultIndex := -1
	for idx, env := range available {
		if env == defaultContentChannelKey {
			defaultIndex = idx
			break
		}
	}
	if defaultIndex > 0 {
		available[0], available[defaultIndex] = available[defaultIndex], available[0]
	}
	return available
}

func (m *ContentTypeBuilderModule) registerBlockDefinitionFieldTypesRoute(admin *Admin) {
	if admin == nil || admin.router == nil {
		return
	}
	fieldTypesPath := adminAPIRoutePath(admin, "block_definitions_meta.field_types")

	handler := func(c router.Context) error {
		adminCtx := admin.adminContextFromRequest(c, admin.config.DefaultLocale)
		if err := m.authorize(adminCtx, admin.authorizer); err != nil {
			return writeError(c, err)
		}
		reg := DefaultBlockFieldTypeRegistry()
		return writeJSON(c, map[string]any{
			"categories":  reg.Groups(),
			"field_types": reg.FieldTypes(),
		})
	}

	if authWrap := admin.authWrapper(); authWrap != nil {
		handler = authWrap(handler)
	}
	admin.router.Get(fieldTypesPath, handler)
}

func (m *ContentTypeBuilderModule) authorize(ctx AdminContext, authorizer Authorizer) error {
	return requirePermissionWithAuthorizer(authorizer, ctx.Context, m.permission, contentTypeBuilderPermissions)
}

type contentTypeSearchAdapter struct {
	svc      CMSContentTypeService
	basePath string
	perm     string
}

func (a *contentTypeSearchAdapter) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if a == nil || a.svc == nil {
		return nil, ErrNotFound
	}
	types, err := a.svc.ContentTypes(ctx)
	if err != nil {
		return nil, err
	}
	query = strings.ToLower(strings.TrimSpace(query))
	results := []SearchResult{}
	for _, ct := range types {
		if query != "" && !strings.Contains(strings.ToLower(ct.Name), query) &&
			!strings.Contains(strings.ToLower(ct.Slug), query) &&
			!strings.Contains(strings.ToLower(ct.Description), query) {
			continue
		}
		results = append(results, SearchResult{
			Type:        "content_type",
			ID:          primitives.FirstNonEmptyRaw(ct.ID, ct.Slug),
			Title:       primitives.FirstNonEmptyRaw(ct.Name, ct.Slug),
			Description: ct.Description,
			URL:         a.basePath,
			Icon:        primitives.FirstNonEmptyRaw(ct.Icon, "puzzle"),
		})
		if len(results) >= limit {
			break
		}
	}
	return results, nil
}

func (a *contentTypeSearchAdapter) Permission() string {
	return a.perm
}

// recordContentTypeActivity records an activity event for content type operations.
func recordContentTypeActivity(ctx context.Context, sink ActivitySink, action string, ct *CMSContentType, extra map[string]any) {
	if sink == nil {
		return
	}
	actor := actorFromContext(ctx)
	if actor == "" {
		actor = ActivityActorTypeSystem
	}

	metadata := map[string]any{
		"channel": "cms",
	}
	if ct != nil {
		metadata["content_type_id"] = primitives.FirstNonEmptyRaw(ct.ID, ct.Slug)
		metadata["content_type_slug"] = ct.Slug
		metadata["content_type_name"] = ct.Name
		if ct.Status != "" {
			metadata["status"] = ct.Status
		}
	}
	maps.Copy(metadata, extra)

	object := "content_type"
	if ct != nil && ct.Slug != "" {
		object = "content_type:" + ct.Slug
	} else if ct != nil && ct.ID != "" {
		object = "content_type:" + ct.ID
	}

	entry := ActivityEntry{
		Actor:    actor,
		Action:   action,
		Object:   object,
		Channel:  "cms",
		Metadata: metadata,
	}
	_ = sink.Record(ctx, entry) //nolint:errcheck // best-effort telemetry must not fail the primary operation.
}

type contentTypeCreateCommand struct {
	service  CMSContentTypeService
	panels   *DynamicPanelFactory
	activity ActivitySink
}

func (c *contentTypeCreateCommand) Execute(ctx context.Context, msg ContentTypeCreateMsg) error {
	if c == nil || c.service == nil {
		return serviceUnavailableDomainError("content type service not configured", map[string]any{
			"service": "content_type",
		})
	}
	created, err := c.service.CreateContentType(ctx, msg.ContentType)
	if err != nil {
		return err
	}
	if c.panels != nil && created != nil {
		_, _ = c.panels.CreatePanelFromContentType(ctx, created) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
	}
	recordContentTypeActivity(ctx, c.activity, "created", created, nil)
	return nil
}

type contentTypeUpdateCommand struct {
	service  CMSContentTypeService
	panels   *DynamicPanelFactory
	activity ActivitySink
}

func (c *contentTypeUpdateCommand) Execute(ctx context.Context, msg ContentTypeUpdateMsg) error {
	if c == nil || c.service == nil {
		return serviceUnavailableDomainError("content type service not configured", map[string]any{
			"service": "content_type",
		})
	}
	updated, err := c.service.UpdateContentType(ctx, msg.ContentType)
	if err != nil {
		return err
	}
	if c.panels != nil && updated != nil {
		_ = c.panels.RefreshPanel(ctx, updated) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
	}
	recordContentTypeActivity(ctx, c.activity, "updated", updated, nil)
	return nil
}

type contentTypeDeleteCommand struct {
	service  CMSContentTypeService
	panels   *DynamicPanelFactory
	activity ActivitySink
}

func (c *contentTypeDeleteCommand) Execute(ctx context.Context, msg ContentTypeDeleteMsg) error {
	if c == nil || c.service == nil {
		return serviceUnavailableDomainError("content type service not configured", map[string]any{
			"service": "content_type",
		})
	}
	id := strings.TrimSpace(msg.ID)
	if id == "" {
		return validationDomainError("content type id required", map[string]any{
			"field": "id",
		})
	}
	var deletedCT *CMSContentType
	if ct, err := c.service.ContentTypeBySlug(ctx, id); err == nil && ct != nil && ct.ID != "" {
		deletedCT = ct
		id = ct.ID
	}
	if err := c.service.DeleteContentType(ctx, id); err != nil {
		return err
	}
	if c.panels != nil {
		_ = c.panels.RemovePanel(ctx, id) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
	}
	if deletedCT == nil {
		deletedCT = &CMSContentType{ID: id}
	}
	recordContentTypeActivity(ctx, c.activity, "deleted", deletedCT, nil)
	return nil
}

type contentTypePublishCommand struct {
	service  CMSContentTypeService
	panels   *DynamicPanelFactory
	activity ActivitySink
}

func (c *contentTypePublishCommand) Execute(ctx context.Context, msg ContentTypePublishMsg) error {
	if c == nil || c.service == nil {
		return serviceUnavailableDomainError("content type service not configured", map[string]any{
			"service": "content_type",
		})
	}
	id := strings.TrimSpace(msg.ID)
	if id == "" {
		return validationDomainError("content type id required", map[string]any{
			"field": "id",
		})
	}
	status := strings.TrimSpace(msg.Status)
	if status == "" {
		status = "active"
	}
	ct := CMSContentType{ID: id, Status: status, AllowBreakingChanges: msg.AllowBreakingChanges}
	var previousStatus string
	if existing, err := c.service.ContentTypeBySlug(ctx, id); err == nil && existing != nil && existing.ID != "" {
		ct.ID = existing.ID
		ct.Slug = existing.Slug
		previousStatus = existing.Status
	}
	updated, err := c.service.UpdateContentType(ctx, ct)
	if err != nil {
		return err
	}
	if c.panels != nil && updated != nil {
		_ = c.panels.RefreshPanel(ctx, updated) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
	}
	extra := map[string]any{
		"from_status": previousStatus,
		"to_status":   status,
	}
	recordContentTypeActivity(ctx, c.activity, "published", updated, extra)
	return nil
}

// ContentTypeCreateMsg is a command payload for creating content types.
type ContentTypeCreateMsg struct {
	ContentType CMSContentType `json:"content_type"`
}

func (ContentTypeCreateMsg) Type() string { return contentTypeCreateCommandName }

func (m ContentTypeCreateMsg) Validate() error {
	if strings.TrimSpace(m.ContentType.Name) == "" {
		return validationDomainError("name required", map[string]any{
			"field": "name",
		})
	}
	if len(m.ContentType.Schema) == 0 {
		return validationDomainError("schema required", map[string]any{
			"field": "schema",
		})
	}
	return nil
}

// ContentTypeUpdateMsg is a command payload for updating content types.
type ContentTypeUpdateMsg struct {
	ContentType CMSContentType `json:"content_type"`
}

func (ContentTypeUpdateMsg) Type() string { return contentTypeUpdateCommandName }

func (m ContentTypeUpdateMsg) Validate() error {
	if strings.TrimSpace(primitives.FirstNonEmptyRaw(m.ContentType.ID, m.ContentType.Slug)) == "" {
		return validationDomainError("content type id required", map[string]any{
			"field": "id",
		})
	}
	return nil
}

// ContentTypeDeleteMsg is a command payload for deleting content types.
type ContentTypeDeleteMsg struct {
	ID string `json:"id"`
}

func (ContentTypeDeleteMsg) Type() string { return contentTypeDeleteCommandName }

func (m ContentTypeDeleteMsg) Validate() error {
	if strings.TrimSpace(m.ID) == "" {
		return validationDomainError("content type id required", map[string]any{
			"field": "id",
		})
	}
	return nil
}

// ContentTypePublishMsg is a command payload for publishing content types.
type ContentTypePublishMsg struct {
	ID                   string `json:"id"`
	Status               string `json:"status"`
	AllowBreakingChanges bool   `json:"allow_breaking_changes"`
}

func (ContentTypePublishMsg) Type() string { return contentTypePublishCommandName }

func (m ContentTypePublishMsg) Validate() error {
	if strings.TrimSpace(m.ID) == "" {
		return validationDomainError("content type id required", map[string]any{
			"field": "id",
		})
	}
	return nil
}

func buildContentTypeCreateMsg(payload map[string]any, _ []string) (ContentTypeCreateMsg, error) {
	if payload == nil {
		return ContentTypeCreateMsg{}, validationDomainError("payload required", map[string]any{
			"field": "payload",
		})
	}
	ct := mapToCMSContentType(payload)
	return ContentTypeCreateMsg{ContentType: ct}, nil
}

func buildContentTypeUpdateMsg(payload map[string]any, ids []string) (ContentTypeUpdateMsg, error) {
	if payload == nil {
		payload = map[string]any{}
	}
	ct := mapToCMSContentType(payload)
	if ct.ID == "" {
		ct.ID = primitives.FirstNonEmptyRaw(firstString(ids...), toString(payload["id"]))
	}
	if ct.ID == "" && ct.Slug == "" {
		ct.Slug = toString(payload["slug"])
	}
	return ContentTypeUpdateMsg{ContentType: ct}, nil
}

func buildContentTypePublishMsg(payload map[string]any, ids []string) (ContentTypePublishMsg, error) {
	if payload == nil {
		payload = map[string]any{}
	}
	id := primitives.FirstNonEmptyRaw(firstString(ids...), toString(payload["id"]), toString(payload["slug"]))
	if id == "" {
		return ContentTypePublishMsg{}, validationDomainError("content type id required", map[string]any{
			"field": "id",
		})
	}
	status := strings.TrimSpace(toString(payload["status"]))
	allowBreaking := toBool(payload["allow_breaking_changes"]) || toBool(payload["allow_breaking"]) || toBool(payload["force"])
	return ContentTypePublishMsg{ID: id, Status: status, AllowBreakingChanges: allowBreaking}, nil
}

func buildContentTypeDeleteMsg(payload map[string]any, ids []string) (ContentTypeDeleteMsg, error) {
	id := primitives.FirstNonEmptyRaw(firstString(ids...), toString(payload["id"]))
	if id == "" && payload != nil {
		id = toString(payload["slug"])
	}
	if id == "" {
		return ContentTypeDeleteMsg{}, validationDomainError("content type id required", map[string]any{
			"field": "id",
		})
	}
	return ContentTypeDeleteMsg{ID: id}, nil
}

type FormgenSchemaValidator struct {
	orchestrator *formgenorchestrator.Orchestrator
	renderer     string
}

// NewFormgenSchemaValidator builds a formgen-backed schema validator/previewer.
func NewFormgenSchemaValidator(basePath string) (*FormgenSchemaValidator, error) {
	return NewFormgenSchemaValidatorWithAPIBase(basePath, "")
}

// NewFormgenSchemaValidatorWithAPIBase builds a formgen-backed schema validator/previewer with an explicit API base.
func NewFormgenSchemaValidatorWithAPIBase(basePath, apiBase string) (*FormgenSchemaValidator, error) {
	templatesFS, err := fs.Sub(client.Templates(), "formgen/vanilla")
	if err != nil {
		return nil, serviceUnavailableDomainError("init form templates failed", map[string]any{"component": "content_type_builder", "error": err.Error()})
	}
	templateBundle := formgenvanilla.TemplatesFS()
	if templatesFS != nil {
		templateBundle = withFallbackFS(templatesFS, templateBundle)
	}
	componentRegistry := components.NewDefaultRegistry()
	componentRegistry.MustRegister("schema-editor", SchemaEditorDescriptor(basePath))
	componentRegistry.MustRegister("block", BlockEditorDescriptor(basePath))
	componentRegistry.MustRegister("block-library-picker", BlockLibraryPickerDescriptorWithAPIBase(basePath, apiBase))
	componentRegistry.MustRegister("permission-matrix", PermissionMatrixDescriptor(basePath))
	prepareFormgenControls(componentRegistry, basePath)

	registry := formgenrender.NewRegistry()
	renderer, err := formgenvanilla.New(
		formgenvanilla.WithoutStyles(),
		formgenvanilla.WithTemplatesFS(templateBundle),
		formgenvanilla.WithComponentRegistry(componentRegistry),
	)
	if err != nil {
		return nil, serviceUnavailableDomainError("init form renderer failed", map[string]any{"component": "content_type_builder", "error": err.Error()})
	}
	registry.MustRegister(renderer)

	orch := formgenorchestrator.New(
		formgenorchestrator.WithRegistry(registry),
		formgenorchestrator.WithDefaultRenderer(renderer.Name()),
		formgenorchestrator.WithSchemaTransformer(formgenFieldTransformer()),
		WithFormgenJSONValues(),
	)
	return &FormgenSchemaValidator{orchestrator: orch, renderer: renderer.Name()}, nil
}

// Validate verifies that a schema can be normalized by go-formgen.
func (v *FormgenSchemaValidator) Validate(ctx context.Context, schema map[string]any, opts SchemaValidationOptions) error {
	_, err := v.generate(ctx, schema, opts, false)
	if err != nil {
		return schemaValidationError(err)
	}
	return nil
}

// Preview renders a form preview from a schema.
func (v *FormgenSchemaValidator) Preview(ctx context.Context, schema map[string]any, opts SchemaValidationOptions) ([]byte, error) {
	return v.generate(ctx, schema, opts, true)
}

// RenderForm renders HTML for a schema using formgen with custom render options.
func (v *FormgenSchemaValidator) RenderForm(ctx context.Context, schema map[string]any, opts SchemaValidationOptions, renderOpts formgenrender.RenderOptions) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if v == nil || v.orchestrator == nil {
		return "", serviceUnavailableDomainError("schema validator not configured", map[string]any{
			"service": "schema_validator",
		})
	}
	if schema == nil {
		return "", validationDomainError("schema required", map[string]any{
			"field": "schema",
		})
	}

	formID, err := resolveFormID(schema, opts)
	if err != nil {
		slug := strings.TrimSpace(opts.Slug)
		if slug == "" {
			return "", err
		}
		formID = slug + defaultFormIDOperationSuffix
	}
	doc, err := schemaDocumentFromMap(prepareSchemaForFormgen(schema))
	if err != nil {
		return "", err
	}
	normalizeOptions := formgenschema.NormalizeOptions{
		ContentTypeSlug:   strings.TrimSpace(opts.Slug),
		DefaultFormSuffix: defaultFormIDOperationSuffix,
		FormID:            formID,
	}
	if len(opts.UISchema) > 0 {
		overlayDoc := primitives.CloneAnyMap(opts.UISchema)
		if overlayDoc != nil {
			if _, ok := overlayDoc["$schema"]; !ok {
				overlayDoc["$schema"] = "x-ui-overlay/v1"
			}
		}
		if overlay, marshalErr := json.Marshal(overlayDoc); marshalErr == nil {
			normalizeOptions.Overlay = overlay
		}
	}

	request := formgenorchestrator.Request{
		SchemaDocument:   &doc,
		Format:           SchemaFormatJSONSchema,
		OperationID:      formID,
		NormalizeOptions: normalizeOptions,
		Renderer:         v.renderer,
		RenderOptions:    renderOpts,
	}
	html, err := v.orchestrator.Generate(ctx, request)
	if err != nil {
		return "", err
	}
	return string(html), nil
}

func (v *FormgenSchemaValidator) generate(ctx context.Context, schema map[string]any, opts SchemaValidationOptions, includeHTML bool) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if v == nil || v.orchestrator == nil {
		return nil, serviceUnavailableDomainError("schema validator not configured", map[string]any{
			"service": "schema_validator",
		})
	}
	if schema == nil {
		return nil, validationDomainError("schema required", map[string]any{
			"field": "schema",
		})
	}
	formID, err := resolveFormID(schema, opts)
	if err != nil {
		return nil, err
	}
	doc, err := schemaDocumentFromMap(prepareSchemaForFormgen(schema))
	if err != nil {
		return nil, err
	}
	normalizeOptions := formgenschema.NormalizeOptions{
		ContentTypeSlug:   strings.TrimSpace(opts.Slug),
		DefaultFormSuffix: defaultFormIDOperationSuffix,
		FormID:            formID,
	}
	if len(opts.UISchema) > 0 {
		overlayDoc := primitives.CloneAnyMap(opts.UISchema)
		if overlayDoc != nil {
			if _, ok := overlayDoc["$schema"]; !ok {
				overlayDoc["$schema"] = "x-ui-overlay/v1"
			}
		}
		if overlay, marshalErr := json.Marshal(overlayDoc); marshalErr == nil {
			normalizeOptions.Overlay = overlay
		}
	}
	request := formgenorchestrator.Request{
		SchemaDocument:   &doc,
		Format:           SchemaFormatJSONSchema,
		OperationID:      formID,
		NormalizeOptions: normalizeOptions,
		Renderer:         v.renderer,
		RenderOptions: formgenrender.RenderOptions{
			ChromeClasses: &formgenrender.ChromeClasses{
				Form:     "space-y-6",
				Header:   "space-y-1",
				Section:  "space-y-4",
				Fieldset: "space-y-4",
				Actions:  "hidden",
				Grid:     "grid gap-6",
			},
		},
	}
	html, err := v.orchestrator.Generate(ctx, request)
	if err != nil {
		return nil, err
	}
	if !includeHTML {
		return nil, nil
	}
	return html, nil
}

func resolveFormID(schema map[string]any, opts SchemaValidationOptions) (string, error) {
	if opts.FormID != "" {
		return opts.FormID, nil
	}
	refs, err := formgenjsonschema.DiscoverFormsFromMap(schema, formgenjsonschema.FormDiscoveryOptions{
		Slug:         strings.TrimSpace(opts.Slug),
		FormIDSuffix: defaultFormIDOperationSuffix,
	})
	if err != nil {
		return "", err
	}
	if len(refs) == 0 || strings.TrimSpace(refs[0].ID) == "" {
		return "", notFoundDomainError("form id not found", map[string]any{
			"field": "form_id",
		})
	}
	return refs[0].ID, nil
}

func schemaDocumentFromMap(schema map[string]any) (formgenschema.Document, error) {
	raw, err := json.Marshal(schema)
	if err != nil {
		return formgenschema.Document{}, err
	}
	source := formgenschema.SourceFromFile("inline.schema.json")
	return formgenschema.NewDocument(source, raw)
}

func schemaHasPreviewableFields(schema map[string]any) bool {
	if schema == nil {
		return false
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || len(props) == 0 {
		return false
	}
	return true
}

func stripUnsupportedSchemaKeywords(schema map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	value := stripUnsupportedSchemaValue(schema, false)
	if out, ok := value.(map[string]any); ok {
		return out
	}
	return schema
}

func prepareSchemaForFormgen(schema map[string]any) map[string]any {
	return stripUnsupportedSchemaKeywords(normalizeFormgenSchemaCompatibility(schema))
}

func normalizeFormgenSchemaCompatibility(schema map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	out := deepCloneAnyMap(schema)
	normalizeFormgenSchemaValue(out)
	completeFormgenFields(out)
	return out
}

// completeFormgenFields adds what go-formgen needs from every field of a form,
// nested ones included: its label, what a list contains, and whether a text has
// several lines. It also notes which objects may have no other keys.
func completeFormgenFields(value any) {
	switch schema := value.(type) {
	case []any:
		for _, branch := range schema {
			// Only the title of a block is a label. The hints of any other branch
			// would replace those of its field.
			if block := primitives.MapFromAnyEmpty(branch); isFormgenBlock(block) {
				labelFormgenField(block)
				closeFormgenObject(block)
			}
			completeFormgenFields(branch)
		}
	case map[string]any:
		for _, key := range []string{"oneOf", "anyOf"} {
			completeFormgenFields(schema[key])
		}
		for _, definition := range primitives.MapFromAnyEmpty(schema["$defs"]) {
			completeFormgenList(primitives.MapFromAnyEmpty(definition))
			closeFormgenObject(primitives.MapFromAnyEmpty(definition))
			completeFormgenFields(definition)
		}
		fields := []any{schema["items"]}
		for _, field := range primitives.MapFromAnyEmpty(schema["properties"]) {
			fields = append(fields, field)
		}
		for _, field := range fields {
			labelFormgenField(primitives.MapFromAnyEmpty(field))
			completeFormgenList(primitives.MapFromAnyEmpty(field))
			completeFormgenText(primitives.MapFromAnyEmpty(field))
			closeFormgenObject(primitives.MapFromAnyEmpty(field))
			completeFormgenFields(field)
		}
	}
}

func isFormgenBlock(schema map[string]any) bool {
	return primitives.MapFromAnyEmpty(schema["properties"])["_type"] != nil
}

// closedObjectHint notes that an object may have no other keys than its fields.
// go-formgen refuses the keyword for it, and prints no hint that it does not know.
const closedObjectHint = "closedObject"

func closeFormgenObject(object map[string]any) {
	if object["$ref"] == nil && allowsNoOtherKeys(object) {
		ensureExtensionObject(object, "x-formgen")[closedObjectHint] = true
	}
}

// allowsNoOtherKeys looks into the branches of an object that can be null as well.
func allowsNoOtherKeys(schema map[string]any) bool {
	if schema["additionalProperties"] == false {
		return true
	}
	for _, key := range []string{"anyOf", "oneOf"} {
		branches, _ := schema[key].([]any) //nolint:errcheck // Anything else has no branches.
		if slices.ContainsFunc(branches, func(branch any) bool {
			object := primitives.MapFromAnyEmpty(branch)
			return !isFormgenBlock(object) && allowsNoOtherKeys(object)
		}) {
			return true
		}
	}
	return false
}

// completeFormgenText opens a control with several lines, or for a secret, for a
// text that asks for it as panel fields do. go-formgen does not read this spelling
// of the hint, and its control with one line would remove the line breaks.
func completeFormgenText(field map[string]any) {
	widget := strings.ToLower(strings.TrimSpace(toString(field["x-formgen:widget"])))
	if schemaFieldType(field) != "string" || field["$ref"] != nil || widget != components.NameTextarea && widget != "password" {
		return
	}
	if hints := ensureExtensionObject(field, "x-formgen"); strings.TrimSpace(toString(hints["widget"])) == "" {
		hints["widget"] = widget
	}
}

// completeFormgenList says what a list contains where the schema does not, as in
// the schemas of panel fields. go-formgen rejects the whole form otherwise. The
// list opens in the media picker, the block picker or the JSON editor. With any
// other widget, or as a relationship, it has to declare its items itself.
func completeFormgenList(field map[string]any) {
	if schemaFieldType(field) != "array" || field["items"] != nil || field["$ref"] != nil {
		return
	}
	hints := ensureExtensionObject(field, "x-formgen")
	widget := toString(hints["widget"])
	// Only entries declared as objects keep their type.
	items := map[string]any{"type": "object"}
	switch {
	case normalizeFieldTypeKey(widget) == "media-picker":
		items["type"] = "string"
	case hasBlockLibraryWidgetHint(field), isBlockLibraryWidget(field["x-formgen:widget"]):
		ensureBlockPickerComponentHints(field, nil)
	case widget != "", toString(hints["component.name"]) != "", field["x-relationships"] != nil:
		return
	default:
		config := map[string]any{"mode": "hybrid", "activeView": "gui"}
		if toString(field["description"]) == "" {
			config["schemaHint"] = "One row per entry."
		}
		hints["component.name"] = components.NameJSONEditor
		hints["component.config"] = config
		if field["default"] == nil {
			field["default"] = []any{}
		}
	}
	field["items"] = items
}

// labelFormgenField turns the title of a field into its label. go-formgen reads
// labels only from its own extension and otherwise builds them from the name of
// the field. A field that refers to a definition stays as it is, because hints
// next to a reference would replace those of the definition.
func labelFormgenField(field map[string]any) {
	title, ok := field["title"].(string)
	if !ok || strings.TrimSpace(title) == "" || field["$ref"] != nil {
		return
	}
	if field["x-formgen"] == nil {
		field["x-formgen"] = map[string]any{}
	}
	hints, ok := field["x-formgen"].(map[string]any)
	if ok && strings.TrimSpace(toString(hints["label"])) == "" {
		hints["label"] = strings.TrimSpace(title)
	}
}

func deepCloneAnyMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = deepCloneAnyValue(value)
	}
	return out
}

func deepCloneAnyValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return deepCloneAnyMap(typed)
	case []any:
		out := make([]any, len(typed))
		for i := range typed {
			out[i] = deepCloneAnyValue(typed[i])
		}
		return out
	default:
		return value
	}
}

func normalizeFormgenSchemaValue(value any) {
	switch typed := value.(type) {
	case map[string]any:
		if isOneOfArraySchema(typed) {
			normalizeBlockPickerWidgetHints(typed)
		}
		for _, child := range typed {
			normalizeFormgenSchemaValue(child)
		}
	case []any:
		for _, child := range typed {
			normalizeFormgenSchemaValue(child)
		}
	}
}

func isOneOfArraySchema(node map[string]any) bool {
	if node == nil {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(toString(node["type"])), "array") {
		return false
	}
	items, ok := node["items"].(map[string]any)
	if !ok || items == nil {
		return false
	}
	oneOf, ok := items["oneOf"].([]any)
	return ok && len(oneOf) > 0
}

func normalizeBlockPickerWidgetHints(node map[string]any) {
	if node == nil {
		return
	}
	if !hasBlockLibraryWidgetHint(node) {
		return
	}
	items, _ := node["items"].(map[string]any) //nolint:errcheck // legacy dynamic payload keeps existing zero-value fallback behavior.
	if items == nil {
		return
	}
	oneOf, _ := items["oneOf"].([]any) //nolint:errcheck // legacy dynamic payload keeps existing zero-value fallback behavior.
	allowed := extractAllowedBlockTypes(oneOf)
	if len(oneOf) > 0 {
		delete(items, "oneOf")
		if strings.TrimSpace(toString(items["type"])) == "" {
			items["type"] = "object"
		}
	}
	ensureAllowedBlocksConfig(node, allowed)
	ensureBlockPickerComponentHints(node, allowed)
}

func hasBlockLibraryWidgetHint(node map[string]any) bool {
	if node == nil {
		return false
	}
	if hasWidgetInMap(node, "x-formgen") || hasWidgetInMap(node, "x-admin") {
		return true
	}
	return isBlockLibraryWidget(node["x-formgen-widget"]) || isBlockLibraryWidget(node["x-admin-widget"])
}

func hasWidgetInMap(node map[string]any, key string) bool {
	raw, ok := node[key]
	if !ok || raw == nil {
		return false
	}
	mapped, ok := raw.(map[string]any)
	if !ok || mapped == nil {
		return false
	}
	return isBlockLibraryWidget(mapped["widget"])
}

func ensureAllowedBlocksConfig(node map[string]any, allowed []string) {
	if len(allowed) == 0 || node == nil {
		return
	}
	for _, key := range []string{"x-formgen", "x-admin"} {
		raw, ok := node[key]
		if !ok || raw == nil {
			continue
		}
		mapped, ok := raw.(map[string]any)
		if !ok || mapped == nil || !isBlockLibraryWidget(mapped["widget"]) {
			continue
		}
		if _, exists := mapped["allowedBlocks"]; !exists {
			mapped["allowedBlocks"] = append([]string{}, allowed...)
		}
	}
}

func ensureBlockPickerComponentHints(node map[string]any, allowed []string) {
	if node == nil {
		return
	}
	formgen := ensureExtensionObject(node, "x-formgen")
	if formgen == nil {
		return
	}
	if _, ok := formgen["widget"]; !ok {
		formgen["widget"] = "block-library-picker"
	}
	if strings.TrimSpace(toString(formgen["component.name"])) == "" {
		formgen["component.name"] = "block-library-picker"
	}
	config := ensureComponentConfigObject(formgen)
	if len(allowed) > 0 {
		if _, exists := config["allowedBlocks"]; !exists {
			config["allowedBlocks"] = append([]string{}, allowed...)
		}
	}
	if _, exists := config["includeInactive"]; !exists {
		config["includeInactive"] = true
	}
	if len(config) > 0 {
		formgen["component.config"] = config
	}
}

func ensureExtensionObject(node map[string]any, key string) map[string]any {
	if node == nil {
		return nil
	}
	if raw, ok := node[key]; ok {
		if mapped, ok := raw.(map[string]any); ok && mapped != nil {
			return mapped
		}
	}
	mapped := map[string]any{}
	node[key] = mapped
	return mapped
}

func ensureComponentConfigObject(ext map[string]any) map[string]any {
	if ext == nil {
		return map[string]any{}
	}
	if raw, ok := ext["component.config"]; ok {
		switch value := raw.(type) {
		case map[string]any:
			if value != nil {
				return value
			}
		case string:
			parsed := map[string]any{}
			if strings.TrimSpace(value) != "" && json.Unmarshal([]byte(value), &parsed) == nil {
				return parsed
			}
		}
	}
	return map[string]any{}
}

func extractAllowedBlockTypes(oneOf []any) []string {
	if len(oneOf) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(oneOf))
	add := func(value string) {
		trimmed := strings.TrimSpace(value)
		for _, candidate := range blockTypeAliasCandidates(trimmed) {
			if candidate == "" || seen[candidate] {
				continue
			}
			seen[candidate] = true
			out = append(out, candidate)
		}
	}
	for _, entry := range oneOf {
		item, ok := entry.(map[string]any)
		if !ok || item == nil {
			continue
		}
		if ref := strings.TrimSpace(toString(item["$ref"])); ref != "" {
			parts := strings.Split(ref, "/")
			add(parts[len(parts)-1])
			continue
		}
		props, _ := item["properties"].(map[string]any) //nolint:errcheck // legacy dynamic payload keeps existing zero-value fallback behavior.
		if props == nil {
			continue
		}
		typeProp, _ := props["_type"].(map[string]any) //nolint:errcheck // legacy dynamic payload keeps existing zero-value fallback behavior.
		if typeProp == nil {
			continue
		}
		add(toString(typeProp["const"]))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func blockTypeAliasCandidates(value string) []string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	seen := map[string]bool{}
	out := []string{}
	add := func(candidate string) {
		key := strings.TrimSpace(candidate)
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, key)
	}
	add(trimmed)
	add(strings.ReplaceAll(trimmed, "-", "_"))
	add(strings.ReplaceAll(trimmed, "_", "-"))
	return out
}

func isBlockLibraryWidget(raw any) bool {
	widget := strings.TrimSpace(strings.ToLower(toString(raw)))
	return widget == "block-library-picker" || widget == "block-library"
}

func stripUnsupportedSchemaValue(value any, inProperties bool) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			if !inProperties && (k == "additionalProperties" || k == "metadata") {
				continue
			}
			if !inProperties && k == "properties" {
				out[k] = stripUnsupportedSchemaValue(item, true)
				continue
			}
			out[k] = stripUnsupportedSchemaValue(item, false)
		}
		return out
	case []any:
		out := make([]any, 0, len(v))
		for _, item := range v {
			out = append(out, stripUnsupportedSchemaValue(item, false))
		}
		return out
	default:
		return value
	}
}

func schemaValidationError(err error) error {
	if err == nil {
		return nil
	}
	fields := map[string]string{"schema": strings.TrimSpace(err.Error())}
	return goerrors.NewValidationFromMap("validation failed", fields)
}

func parseSchemaPayload(body map[string]any) (map[string]any, map[string]any, SchemaValidationOptions, error) {
	opts := SchemaValidationOptions{}
	if body == nil {
		return nil, nil, opts, validationDomainError("payload required", map[string]any{
			"field": "payload",
		})
	}
	opts.Slug = strings.TrimSpace(primitives.FirstNonEmptyRaw(toString(body["slug"]), toString(body["content_type"]), toString(body["name"])))
	opts.FormID = strings.TrimSpace(primitives.FirstNonEmptyRaw(toString(body["form_id"]), toString(body["operation_id"])))

	schema := map[string]any{}
	if raw, ok := body["schema"]; ok {
		switch value := raw.(type) {
		case map[string]any:
			schema = primitives.CloneAnyMap(value)
		case string:
			if strings.TrimSpace(value) != "" {
				if err := json.Unmarshal([]byte(value), &schema); err != nil {
					return nil, nil, opts, err
				}
			}
		}
	} else if _, ok := body["$schema"]; ok {
		schema = primitives.CloneAnyMap(body)
	}
	if len(schema) == 0 {
		return nil, nil, opts, validationDomainError("schema required", map[string]any{
			"field": "schema",
		})
	}

	var uiSchema map[string]any
	if raw, ok := body["ui_schema"]; ok {
		if m, ok := raw.(map[string]any); ok {
			uiSchema = primitives.CloneAnyMap(m)
		} else if rawStr, ok := raw.(string); ok && strings.TrimSpace(rawStr) != "" {
			if err := json.Unmarshal([]byte(rawStr), &uiSchema); err != nil {
				return nil, nil, opts, err
			}
		}
	}
	return schema, uiSchema, opts, nil
}

// formgenFieldTransformer returns a transformer that connects lists of blocks
// with their editor and sets editorMode to "hybrid" on schemaless object fields
// so the JSON editor renders with both the GUI key-value editor and the raw
// textarea. Every field also gets what its control has to know about stored
// values that the form does not show.
func formgenFieldTransformer() formgenorchestrator.TransformerFunc {
	return func(ctx context.Context, form *formgenmodel.FormModel) error {
		markPasswords(form.Fields)
		stored, hides := ctx.Value(storedControlsContextKey{}).(storedControls)
		if ctx.Value(blockTemplateContextKey{}) != nil {
			form.Fields = blockRows(form.Fields)
			acceptBlockValues(form.Fields)
			if hides {
				stored.attachTemplate(form.Fields, form.Fields)
			}
		} else {
			openBlockLists(form.Fields)
			if hides {
				stored.attach(form.Fields)
			}
		}
		setHybridMode(form.Fields)
		return nil
	}
}

func setHybridMode(fields []formgenmodel.Field) {
	for idx := range fields {
		field := &fields[idx]
		if field.Type == formgenmodel.FieldTypeObject && field.Relationship == nil && len(field.Nested) == 0 {
			if field.UIHints == nil {
				field.UIHints = make(map[string]string)
			}
			field.UIHints["editorMode"] = "hybrid"
			field.UIHints["editorActiveView"] = "gui"
		}
		setHybridMode(field.Nested)
		setHybridMode(field.OneOf)
		if field.Items != nil {
			entry := []formgenmodel.Field{*field.Items}
			setHybridMode(entry)
			field.Items = &entry[0]
		}
	}
}

func firstString(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
