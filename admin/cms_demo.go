package admin

import (
	"context"
	"errors"
	"github.com/goliatone/go-admin/internal/primitives"
	uiplacement "github.com/goliatone/go-admin/ui/placement"
	"net/url"
	"path"
	"sort"
	"strings"

	router "github.com/goliatone/go-router"
	urlkit "github.com/goliatone/go-urlkit"
)

// RegisterCMSDemoPanels seeds CMS-backed panels (content/tree/blocks/widgets/menus) using the configured CMS services.
// It provides tree/blocks/SEO metadata needed for the CMS management UI and demo block editor routes.
func (a *Admin) RegisterCMSDemoPanels() error {
	if a.contentSvc == nil || a.menuSvc == nil || a.widgetSvc == nil || a.contentTypeSvc == nil {
		return serviceUnavailableDomainError("cms services not configured", map[string]any{
			"service": "cms",
		})
	}
	ctx := a.ctx()
	a.seedCMSDemoData(ctx)
	contentTypeOptions, err := a.contentTypeOptions(ctx)
	if err != nil {
		return err
	}
	workflow, workflowActions := resolveCMSDemoWorkflow(a)
	if err := a.registerCMSDemoCorePanels(contentTypeOptions, workflow, workflowActions); err != nil {
		return err
	}
	if err := a.registerCMSDemoBlockPanels(); err != nil {
		return err
	}
	if err := a.registerCMSDemoWidgetPanels(); err != nil {
		return err
	}
	if err := a.registerCMSDemoMenuPanel(); err != nil {
		return err
	}

	a.registerCMSRoutesFromService()
	a.registerDemoSearchAdapters(NewCMSContentRepository(a.contentSvc), NewCMSPageRepository(a.contentSvc))
	return nil
}

func (a *Admin) registerCMSDemoCorePanels(contentTypeOptions []Option, workflow WorkflowEngine, workflowActions []Action) error {
	if err := a.registerCMSDemoPanel("content_types", a.cmsDemoContentTypesPanel()); err != nil {
		return err
	}
	if err := a.registerCMSDemoPanel("content", a.cmsDemoContentPanel(contentTypeOptions, workflow, workflowActions)); err != nil {
		return err
	}
	return a.registerCMSDemoPanel("content_tree", a.cmsDemoTreePanel(workflow, workflowActions))
}

func (a *Admin) registerCMSDemoBlockPanels() error {
	if err := a.registerCMSDemoPanel("block_definitions", a.cmsDemoBlockDefinitionsPanel()); err != nil {
		return err
	}
	if err := a.registerCMSDemoPanel("block_conflicts", a.cmsDemoBlockConflictsPanel()); err != nil {
		return err
	}
	return a.registerCMSDemoPanel("blocks", a.cmsDemoBlocksPanel())
}

func (a *Admin) registerCMSDemoWidgetPanels() error {
	if err := a.registerCMSDemoPanel("widget_definitions", a.cmsDemoWidgetDefinitionsPanel()); err != nil {
		return err
	}
	return a.registerCMSDemoPanel("widget_instances", a.cmsDemoWidgetInstancesPanel())
}

func (a *Admin) registerCMSDemoMenuPanel() error {
	return a.registerCMSDemoPanel("menus", a.cmsDemoMenusPanel())
}

func (a *Admin) registerCMSDemoPanel(name string, panel *PanelBuilder) error {
	_, err := a.RegisterPanel(name, panel)
	return err
}

func (a *Admin) cmsDemoContentTypesPanel() *PanelBuilder {
	return (&PanelBuilder{}).
		WithRepository(NewCMSContentTypeRepository(a.contentTypeSvc)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
		).
		FormFields(
			Field{Name: "name", Label: "Name", Type: "text", Required: true},
			Field{Name: "slug", Label: "Slug", Type: "text", Required: true},
			Field{Name: "description", Label: "Description", Type: "textarea"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
			Field{Name: "schema", Label: "Schema", Type: "textarea", Required: true},
			Field{Name: "capabilities", Label: "Capabilities", Type: "textarea"},
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "description", Label: "Description", Type: "text"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
		)
}

func (a *Admin) cmsDemoContentPanel(contentTypeOptions []Option, workflow WorkflowEngine, workflowActions []Action) *PanelBuilder {
	panel := (&PanelBuilder{}).
		WithRepository(NewCMSContentRepository(a.contentSvc)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "title", Label: "Title", Type: "text"},
			Field{Name: "content_type", Label: "Type", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "select"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
		).
		FormFields(
			Field{Name: "title", Label: "Title", Type: "text", Required: true},
			Field{Name: "slug", Label: "Slug", Type: "text", Required: true},
			Field{Name: "content_type", Label: "Type", Type: "select", Required: true, Options: contentTypeOptions},
			Field{Name: "status", Label: "Status", Type: "select", Required: true, Options: cmsDemoContentStatusOptions()},
			Field{Name: "locale", Label: "Locale", Type: "text", Required: true},
			hiddenRouteKeyField(),
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "title", Label: "Title", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "content_type", Label: "Type", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
		).
		Filters(
			Filter{Name: "locale", Type: "text"},
			Filter{Name: "status", Type: "select"},
		).
		UseBlocks(true)
	if workflow != nil {
		panel.WithWorkflow(workflow).Actions(workflowActions...)
	}
	return panel
}

func (a *Admin) cmsDemoTreePanel(workflow WorkflowEngine, workflowActions []Action) *PanelBuilder {
	panel := (&PanelBuilder{}).
		WithRepository(NewCMSPageRepository(a.contentSvc)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "title", Label: "Title", Type: "text"},
			Field{Name: "path", Label: "Path", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "select"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "preview_url", Label: "Preview", Type: "text"},
		).
		FormFields(
			Field{Name: "title", Label: "Title", Type: "text", Required: true},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "path", Label: "Path", Type: "text", Required: true},
			Field{Name: "template_id", Label: "Template", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "select", Required: true, Options: cmsDemoContentStatusOptions()},
			Field{Name: "locale", Label: "Locale", Type: "text", Required: true},
			Field{Name: "parent_id", Label: "Parent", Type: "text"},
			hiddenRouteKeyField(),
			Field{Name: "preview_url", Label: "Preview URL", Type: "text", ReadOnly: true},
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "title", Label: "Title", Type: "text"},
			Field{Name: "slug", Label: "Slug", Type: "text"},
			Field{Name: "path", Label: "Path", Type: "text"},
			Field{Name: "template_id", Label: "Template", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "preview_url", Label: "Preview URL", Type: "text"},
			Field{Name: "parent_id", Label: "Parent", Type: "text"},
		).
		Filters(
			Filter{Name: "locale", Type: "text"},
			Filter{Name: "status", Type: "select"},
		).
		UseBlocks(true).
		UseSEO(true).
		TreeView(true)
	if workflow == nil {
		return panel
	}
	if checker, ok := workflow.(WorkflowDefinitionChecker); ok && !checker.HasWorkflow("content_tree") {
		return panel
	}
	return panel.WithWorkflow(workflow).Actions(workflowActions...)
}

func (a *Admin) cmsDemoBlockDefinitionsPanel() *PanelBuilder {
	return (&PanelBuilder{}).
		WithRepository(NewCMSBlockDefinitionRepository(a.contentSvc, a.contentTypeSvc)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "type", Label: "Type", Type: "text"},
			Field{Name: "schema_version", Label: "Schema Version", Type: "text"},
			Field{Name: "migration_status", Label: "Migration Status", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
		).
		FormFields(
			Field{Name: "name", Label: "Name", Type: "text", Required: true},
			Field{Name: "type", Label: "Type", Type: "text", Required: true},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "schema", Label: "Schema", Type: "jsonschema"},
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
			Field{Name: "type", Label: "Type", Type: "text"},
			Field{Name: "schema_version", Label: "Schema Version", Type: "text"},
			Field{Name: "migration_status", Label: "Migration Status", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
		).
		Filters(
			Filter{Name: "locale", Type: "text"},
			Filter{Name: "content_type", Type: "text"},
		)
}

func (a *Admin) cmsDemoBlockConflictsPanel() *PanelBuilder {
	return (&PanelBuilder{}).
		WithRepository(NewCMSBlockConflictRepository(a.contentSvc)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "entity_type", Label: "Type", Type: "text"},
			Field{Name: "title", Label: "Title", Type: "text"},
			Field{Name: "content_type", Label: "Content Type", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "embedded_count", Label: "Embedded Count", Type: "number"},
			Field{Name: "legacy_count", Label: "Legacy Count", Type: "number"},
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "entity_type", Label: "Type", Type: "text"},
			Field{Name: "entity_id", Label: "Entity ID", Type: "text"},
			Field{Name: "title", Label: "Title", Type: "text"},
			Field{Name: "content_type", Label: "Content Type", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "embedded_types", Label: "Embedded Types", Type: "text"},
			Field{Name: "legacy_types", Label: "Legacy Types", Type: "text"},
			Field{Name: "embedded_blocks", Label: "Embedded Blocks", Type: "textarea"},
			Field{Name: "legacy_blocks", Label: "Legacy Blocks", Type: "textarea"},
		).
		Filters(
			Filter{Name: "locale", Type: "text"},
			Filter{Name: "content_type", Type: "text"},
			Filter{Name: "entity_type", Type: "text"},
		)
}

func (a *Admin) cmsDemoBlocksPanel() *PanelBuilder {
	return (&PanelBuilder{}).
		WithRepository(NewCMSBlockRepository(a.contentSvc)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "definition_id", Label: "Definition", Type: "text"},
			Field{Name: "content_id", Label: "Content/Page", Type: "text"},
			Field{Name: "region", Label: "Region", Type: "text"},
			Field{Name: "position", Label: "Position", Type: "number"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
		).
		FormFields(
			Field{Name: "definition_id", Label: "Definition", Type: "text", Required: true},
			Field{Name: "content_id", Label: "Content/Page", Type: "text", Required: true},
			Field{Name: "region", Label: "Region", Type: "text"},
			Field{Name: "position", Label: "Position", Type: "number"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "status", Label: "Status", Type: "select", Options: []Option{
				{Value: "draft", Label: "Draft"},
				{Value: "published", Label: "Published"},
			}},
			Field{Name: "data", Label: "Data", Type: "textarea"},
		).
		Filters(
			Filter{Name: "locale", Type: "text"},
			Filter{Name: "content_id", Type: "text"},
		)
}

func (a *Admin) cmsDemoWidgetDefinitionsPanel() *PanelBuilder {
	return (&PanelBuilder{}).
		WithRepository(NewWidgetDefinitionRepository(a.widgetSvc)).
		ListFields(
			Field{Name: "code", Label: "Code", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
		).
		FormFields(
			Field{Name: "code", Label: "Code", Type: "text", Required: true},
			Field{Name: "name", Label: "Name", Type: "text", Required: true},
			Field{Name: "schema", Label: "Schema", Type: "textarea"},
		).
		DetailFields(
			Field{Name: "code", Label: "Code", Type: "text"},
			Field{Name: "name", Label: "Name", Type: "text"},
		)
}

func (a *Admin) cmsDemoWidgetInstancesPanel() *PanelBuilder {
	return (&PanelBuilder{}).
		WithRepository(NewWidgetInstanceRepository(a.widgetSvc)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "definition_code", Label: "Definition", Type: "text"},
			Field{Name: "area", Label: "Area", Type: "text"},
			Field{Name: "page_id", Label: "Page", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "position", Label: "Position", Type: "number"},
		).
		FormFields(
			Field{Name: "definition_code", Label: "Definition", Type: "text", Required: true},
			Field{Name: "area", Label: "Area", Type: "text", Required: true},
			Field{Name: "page_id", Label: "Page", Type: "text"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "position", Label: "Position", Type: "number"},
			Field{Name: "config", Label: "Config", Type: "textarea"},
		).
		Filters(
			Filter{Name: "area", Type: "text"},
			Filter{Name: "locale", Type: "text"},
		)
}

func (a *Admin) cmsDemoMenusPanel() *PanelBuilder {
	return (&PanelBuilder{}).
		WithRepository(NewCMSMenuRepository(a.menuSvc, a.navMenuCode)).
		ListFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "label", Label: "Label", Type: "text"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
			Field{Name: "position", Label: "Position", Type: "number"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "parent_id", Label: "Parent", Type: "text"},
		).
		FormFields(
			Field{Name: "label", Label: "Label", Type: "text", Required: true},
			Field{Name: "icon", Label: "Icon", Type: "text"},
			Field{Name: "position", Label: "Position", Type: "number"},
			Field{Name: "locale", Label: "Locale", Type: "text", Required: true},
			Field{Name: "parent_id", Label: "Parent", Type: "text"},
			Field{Name: "menu", Label: "Menu", Type: "text"},
			Field{Name: "badge", Label: "Badge", Type: "textarea"},
		).
		DetailFields(
			Field{Name: "id", Label: "ID", Type: "text"},
			Field{Name: "label", Label: "Label", Type: "text"},
			Field{Name: "icon", Label: "Icon", Type: "text"},
			Field{Name: "position", Label: "Position", Type: "number"},
			Field{Name: "locale", Label: "Locale", Type: "text"},
			Field{Name: "parent_id", Label: "Parent", Type: "text"},
		).
		Filters(
			Filter{Name: "locale", Type: "text"},
			Filter{Name: "menu", Type: "text"},
		).
		TreeView(true)
}

func cmsDemoContentStatusOptions() []Option {
	return []Option{
		{Value: "draft", Label: "Draft"},
		{Value: "approval", Label: "Approval"},
		{Value: "published", Label: "Published"},
	}
}

func resolveCMSDemoWorkflow(a *Admin) (WorkflowEngine, []Action) {
	workflow := resolveCMSWorkflowEngine(a)
	if workflow == nil {
		return nil, nil
	}
	return workflow, resolveCMSWorkflowActions(a)
}

func (a *Admin) registerCMSRoutesFromService() {
	if a == nil || a.router == nil || a.contentSvc == nil || a.cmsRoutesRegistered {
		return
	}
	a.cmsRoutesRegistered = true
	a.registerContentNavigationOverrideRoute()
	routes := a.ProtectedRouter()
	// Page tree endpoint
	routes.Get(adminAPIRoutePath(a, "cms.content_tree"), a.handleContentTree)
	// Content blocks endpoint for block editor
	routes.Get(adminAPIRoutePath(a, "cms.content.blocks"), a.handleContentBlocks)
}

// handleContentTree lists the pages for people who may see them in their panel.
func (a *Admin) handleContentTree(c router.Context) error {
	locale := c.Query("locale")
	ctx := a.adminContextFromRequest(c, locale)
	panel, err := a.contentReadPanel(ctx.Context, CMSPageContentTypeSlug, CMSPagePolicyEntity, "content_tree")
	if err != nil {
		return writeError(c, err)
	}
	if err = requirePermissionWithAuthorizer(panel.authorizer, ctx.Context, panel.permissions.View, panel.name); err != nil {
		return writeError(c, err)
	}
	records, err := a.contentSvc.Pages(ctx.Context, locale)
	if err != nil {
		return writeError(c, err)
	}
	return writeJSON(c, buildPageTree(records))
}

// handleContentBlocks returns the blocks of an entry to people who may read it.
func (a *Admin) handleContentBlocks(c router.Context) error {
	id := strings.TrimSpace(c.Param("id", ""))
	if id == "" {
		return writeError(c, validationDomainError("missing id", map[string]any{
			"field": "id",
		}))
	}
	locale := c.Query("locale")
	ctx := a.adminContextFromRequest(c, locale)
	contentTypes, err := a.requireContentRead(ctx, id)
	if err != nil {
		return writeError(c, err)
	}
	blocks, err := a.contentSvc.BlocksForContent(ctx.Context, id, locale)
	if err != nil {
		return writeError(c, err)
	}
	entries := newPublicEntries(ctx.Context, a.registry, a.contentSvc, a.contentTypeSvc)
	entries.show, entries.notes = a.config.ShowSensitiveValues, true
	for _, contentType := range contentTypes {
		if blocks, err = entries.blocks(contentType, blocks); err != nil {
			return writeError(c, err)
		}
	}
	return writeJSON(c, map[string]any{"blocks": blocks})
}

// requireContentRead asks the panel of an entry's content type, which knows the
// needed permission, whether the person may read the entry in any language. In
// memory a page and another entry can share an id, and then both have to agree. It
// returns the content types of what it has found.
func (a *Admin) requireContentRead(ctx AdminContext, id string) (contentTypes []string, err error) {
	ctx.Context = WithLocaleFallback(ctx.Context, true)
	content, err := a.contentSvc.Content(ctx.Context, id, "")
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	page, err := a.contentSvc.Page(ctx.Context, id, "")
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	if content == nil && page == nil {
		return nil, ErrNotFound
	}
	if page != nil {
		contentTypes = append(contentTypes, CMSPageContentTypeSlug)
		if err = a.requireContentPanelRead(ctx, id, CMSPageContentTypeSlug, CMSPagePolicyEntity, "content_tree", "content"); err != nil {
			return nil, err
		}
	}
	if content == nil || page != nil && IsCMSPageContentRecord(content.ContentType, content.ContentTypeSlug) {
		return contentTypes, nil
	}
	contentType := primitives.FirstNonEmptyRaw(content.ContentTypeSlug, content.ContentType)
	return append(contentTypes, contentType), a.requireContentPanelRead(ctx, id, contentType, "content")
}

func (a *Admin) requireContentPanelRead(ctx AdminContext, id string, typeKeys ...string) error {
	panel, err := a.contentReadPanel(ctx.Context, typeKeys...)
	if err != nil {
		return err
	}
	_, err = panel.Get(ctx, id)
	return err
}

// contentReadPanel returns the first registered panel for these content types.
// A panel with an editorial binding has its own way to read entries.
func (a *Admin) contentReadPanel(ctx context.Context, typeKeys ...string) (*Panel, error) {
	for _, typeKey := range typeKeys {
		_, panel, err := a.resolveContentNavigationPanel(ctx, typeKey)
		if err != nil {
			continue
		}
		if panel.HasEditorialBinding() {
			return nil, ErrForbidden
		}
		return panel, nil
	}
	return nil, notFoundDomainError("content panel not found", map[string]any{"type": typeKeys[0]})
}

// buildPageTree converts a flat page slice into a nested tree, preserving locale data.
func buildPageTree(records []CMSPage) []map[string]any {
	byID := map[string]map[string]any{}
	for _, page := range records {
		id := page.ID
		node := map[string]any{
			"id":       id,
			"title":    page.Title,
			"slug":     page.Slug,
			"locale":   page.Locale,
			"status":   page.Status,
			"children": []map[string]any{},
			"parent":   page.ParentID,
		}
		byID[id] = node
	}
	var roots []map[string]any
	for _, node := range byID {
		parent := toString(node["parent"])
		if parent == "" {
			roots = append(roots, node)
			continue
		}
		if pnode, ok := byID[parent]; ok {
			pnode["children"] = append(pnode["children"].([]map[string]any), node) //nolint:errcheck // legacy dynamic payload keeps existing zero-value fallback behavior.
		} else {
			roots = append(roots, node)
		}
	}
	sort.SliceStable(roots, func(i, j int) bool {
		return toString(roots[i]["title"]) < toString(roots[j]["title"])
	})
	return roots
}

// seedCMSDemoData primes the in-memory CMS services with translatable content/tree/menus/widgets.
func (a *Admin) seedCMSDemoData(ctx context.Context) {
	if svc, ok := a.contentTypeSvc.(*InMemoryContentService); ok {
		if len(svc.types) == 0 {
			_, _ = svc.CreateContentType(ctx, CMSContentType{ //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
				Name: "Article",
				Slug: "article",
				Schema: map[string]any{
					"fields": []map[string]any{
						{"name": "title", "type": "string", "required": true},
						{"name": "body", "type": "text"},
					},
				},
			})
			_, _ = svc.CreateContentType(ctx, CMSContentType{ //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
				Name: "Page",
				Slug: "page",
				Schema: map[string]any{
					"fields": []map[string]any{
						{"name": "title", "type": "string", "required": true},
						{"name": "body", "type": "text"},
					},
				},
			})
		}
	}
	if svc, ok := a.contentSvc.(*InMemoryContentService); ok {
		if len(svc.contents) == 0 {
			_, _ = svc.CreateContent(ctx, CMSContent{Title: "Welcome", Slug: "welcome", Locale: "en", Status: "published", ContentType: "article", ContentTypeSlug: "article"})   //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
			_, _ = svc.CreateContent(ctx, CMSContent{Title: "Bienvenido", Slug: "bienvenido", Locale: "es", Status: "draft", ContentType: "article", ContentTypeSlug: "article"}) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
		}
		if len(svc.pages) == 0 {
			home, _ := svc.CreatePage(ctx, CMSPage{Title: "Home", Slug: "/", //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
				Locale: "en", Status: "published", PreviewURL: "/preview/home"})
			_, _ = svc.CreatePage(ctx, CMSPage{Title: "About", Slug: "/about", Locale: "en", Status: "published", ParentID: home.ID})        //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
			esHome, _ := svc.CreatePage(ctx, CMSPage{Title: "Inicio", Slug: "/es", Locale: "es", Status: "draft"})                           //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
			_, _ = svc.SaveBlock(ctx, CMSBlock{DefinitionID: "hero", ContentID: home.ID, Locale: "en", Region: "main", Status: "published"}) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
			_, _ = svc.SaveBlock(ctx, CMSBlock{DefinitionID: "hero", ContentID: esHome.ID, Locale: "es", Region: "main", Status: "draft"})   //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
		}
		if len(svc.blockDefs) == 0 {
			_, _ = svc.CreateBlockDefinition(ctx, CMSBlockDefinition{ID: "hero", Name: "Hero", Type: "text", Schema: map[string]any{"fields": []string{"title", "subtitle"}}}) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
		}
	}
	if svc, ok := a.widgetSvc.(*InMemoryWidgetService); ok {
		if len(svc.definitions) == 0 {
			_ = svc.RegisterDefinition(ctx, WidgetDefinition{Code: "stats", Name: "Stats", Schema: map[string]any{"type": "stats"}}) //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
			_ = svc.RegisterAreaDefinition(ctx, WidgetAreaDefinition{                                                                //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
				Code:  uiplacement.DashboardAreaCodeForPlacement(uiplacement.DashboardPlacementMain, ""),
				Name:  "Dashboard",
				Scope: "admin",
			})
		}
		if len(svc.instances) == 0 {
			_, _ = svc.SaveInstance(ctx, WidgetInstance{ //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
				DefinitionCode: "stats",
				Area:           uiplacement.DashboardAreaCodeForPlacement(uiplacement.DashboardPlacementMain, ""),
				PageID:         "",
				Locale:         "en",
				Position:       1,
			})
		}
	}
	if svc, ok := a.menuSvc.(*InMemoryMenuService); ok {
		if len(svc.menus) == 0 {
			_, _ = svc.CreateMenu(ctx, a.navMenuCode) //nolint:errcheck // legacy best-effort call intentionally does not affect the primary result.
			dashboardTarget := map[string]any{"type": "url", "path": resolveURLWith(a.urlManager, "admin", "dashboard", nil, nil)}
			contentTarget := map[string]any{"type": "url", "path": resolveURLWith(a.urlManager, "admin", "content", nil, nil)}
			treeTarget := map[string]any{"type": "url", "path": resolveURLWith(a.urlManager, "admin", "content.panel", map[string]string{"panel": "content_tree"}, nil)}
			conflictsTarget := map[string]any{"type": "url", "path": resolveURLWith(a.urlManager, "admin", "block_conflicts", nil, nil)}
			_ = svc.AddMenuItem(ctx, a.navMenuCode, MenuItem{Label: "Dashboard", Icon: "dashboard", Position: new(1), Locale: "en", Target: dashboardTarget})                  //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
			_ = svc.AddMenuItem(ctx, a.navMenuCode, MenuItem{Label: "Content", Icon: "file", Position: new(2), Locale: "en", Target: contentTarget})                           //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
			_ = svc.AddMenuItem(ctx, a.navMenuCode, MenuItem{Label: "Content Tree", Icon: "file-text", Position: new(3), Locale: "en", Target: treeTarget})                    //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
			_ = svc.AddMenuItem(ctx, a.navMenuCode, MenuItem{Label: "Block Conflicts", Icon: "alert-triangle", Position: new(4), Locale: "en", Target: conflictsTarget})       //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
			_ = svc.AddMenuItem(ctx, a.navMenuCode, MenuItem{Label: "Contenido", Icon: "file", Position: new(2), Locale: "es", Target: contentTarget})                         //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
			_ = svc.AddMenuItem(ctx, a.navMenuCode, MenuItem{Label: "Arbol de Contenido", Icon: "file-text", Position: new(3), Locale: "es", Target: treeTarget})              //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
			_ = svc.AddMenuItem(ctx, a.navMenuCode, MenuItem{Label: "Conflictos de Bloques", Icon: "alert-triangle", Position: new(4), Locale: "es", Target: conflictsTarget}) //nolint:errcheck // registration happens during optional bootstrap and remains best-effort here.
		}
	}
}

// search adapter using generic repository for content/tree items.
type repoSearchAdapter struct {
	repo             Repository
	resource         string
	permission       string
	basePath         string
	panelSlug        string
	environment      string
	titleField       string
	descriptionField string
	urls             urlkit.Resolver
}

func (r *repoSearchAdapter) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if r == nil || r.repo == nil {
		return nil, nil
	}
	filters := map[string]any{"_search": query}
	if status := strings.TrimSpace(firstQueryValue(queryParamsFromContext(ctx), "status", "filter_status", "status_filter")); status != "" {
		filters["status"] = status
	}
	records, _, err := r.repo.List(ctx, ListOptions{
		Filters: filters,
		PerPage: limit,
		Search:  query,
	})
	if err != nil {
		return nil, err
	}
	out := []SearchResult{}
	for _, rec := range records {
		id := toString(rec["id"])
		if id == "" {
			continue
		}
		resource := strings.TrimSpace(r.resource)
		if resource == "" {
			resource = strings.TrimSpace(r.panelSlug)
		}
		out = append(out, SearchResult{
			Type:        resource,
			ID:          id,
			Title:       r.resolveTitle(rec, id),
			Description: r.resolveDescription(rec),
			URL:         r.resolveURL(id),
			Icon:        "file-text",
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (r *repoSearchAdapter) Permission() string {
	return r.permission
}

func (r *repoSearchAdapter) resolveTitle(record map[string]any, fallback string) string {
	if record == nil {
		return strings.TrimSpace(fallback)
	}
	if field := strings.TrimSpace(r.titleField); field != "" {
		if title := strings.TrimSpace(toString(record[field])); title != "" {
			return title
		}
	}
	return strings.TrimSpace(primitives.FirstNonEmptyRaw(
		toString(record["title"]),
		toString(record["name"]),
		toString(record["label"]),
		toString(record["slug"]),
		fallback,
	))
}

func (r *repoSearchAdapter) resolveDescription(record map[string]any) string {
	if record == nil {
		return ""
	}
	if field := strings.TrimSpace(r.descriptionField); field != "" {
		return strings.TrimSpace(toString(record[field]))
	}
	return strings.TrimSpace(primitives.FirstNonEmptyRaw(
		toString(record["status"]),
		toString(record["summary"]),
	))
}

func (r *repoSearchAdapter) resolveURL(id string) string {
	if id == "" {
		return ""
	}
	panelSlug := strings.TrimSpace(r.panelSlug)
	if panelSlug == "" {
		return ""
	}
	params := map[string]string{"panel": panelSlug, "id": id}
	query := map[string]string{}
	if env := strings.TrimSpace(r.environment); env != "" {
		query["channel"] = env
	}
	resolved := resolveURLWith(r.urls, "admin", "content.panel.id", params, query)
	if resolved != "" {
		return resolved
	}
	base := joinBasePath(r.basePath, path.Join("content", panelSlug, id))
	if env := strings.TrimSpace(r.environment); env != "" {
		separator := "?"
		if strings.Contains(base, "?") {
			separator = "&"
		}
		base = base + separator + "channel=" + url.QueryEscape(env)
	}
	return base
}

func (a *Admin) registerDemoSearchAdapters(contentRepo, treeRepo Repository) {
	if a.search == nil {
		a.search = NewSearchEngine(a.authorizer)
	}
	if contentRepo != nil {
		a.search.Register("content", &repoSearchAdapter{repo: contentRepo, resource: "content", urls: a.urlManager})
	}
	if treeRepo != nil {
		a.search.Register("content_tree", &repoSearchAdapter{repo: treeRepo, resource: "content_tree_item", urls: a.urlManager})
	}
}

func (a *Admin) ctx() context.Context {
	return context.Background()
}

func (a *Admin) contentTypeOptions(ctx context.Context) ([]Option, error) {
	if a == nil || a.contentTypeSvc == nil {
		return nil, nil
	}
	types, err := a.contentTypeSvc.ContentTypes(ctx)
	if err != nil {
		return nil, err
	}
	options := make([]Option, 0, len(types))
	seen := map[string]bool{}
	for _, ct := range types {
		value := strings.TrimSpace(primitives.FirstNonEmptyRaw(ct.Slug, ct.Name, ct.ID))
		if value == "" || seen[value] {
			continue
		}
		label := strings.TrimSpace(primitives.FirstNonEmptyRaw(ct.Name, ct.Slug, value))
		options = append(options, Option{Value: value, Label: label})
		seen[value] = true
	}
	sort.SliceStable(options, func(i, j int) bool {
		return strings.ToLower(options[i].Label) < strings.ToLower(options[j].Label)
	})
	return options, nil
}
