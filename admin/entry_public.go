package admin

import (
	"context"
	"maps"

	"github.com/goliatone/go-admin/internal/primitives"
)

// HideContentValues returns copies of entries without their sensitive values, for
// answers that people can read without signing in. Nothing in them says where a
// value is missing, and Config.ShowSensitiveValues does not change them.
//
// The services are those that the entries come from. They know the content types and
// the blocks, and the panels of the admin can call more fields sensitive. It works
// without an admin as well. The website looks for this method by name and signature,
// because quickstart also builds against releases without it.
func (a *Admin) HideContentValues(ctx context.Context, content CMSContentService, contentTypes CMSContentTypeService, entries []CMSContent) ([]CMSContent, error) {
	var registry *Registry
	if a != nil {
		registry = a.registry
	}
	public := newPublicEntries(ctx, registry, content, contentTypes)
	shown := make([]CMSContent, len(entries))
	for i, entry := range entries {
		var err error
		if shown[i], err = public.content(entry); err != nil {
			return nil, err
		}
	}
	return shown, nil
}

// publicEntries hides the secrets of entries outside of their panels. It is for one
// request.
type publicEntries struct {
	entries panelEntries
	// show is set if the answer may contain secrets.
	show bool
	// notes is set if the answer says what it leaves out, as in the panels.
	notes bool
}

// newPublicEntries knows the definitions of these services, and the panels if there is
// a registry.
func newPublicEntries(ctx context.Context, registry *Registry, content CMSContentService, contentTypes CMSContentTypeService) publicEntries {
	services := &Admin{registry: registry, contentSvc: content, contentTypeSvc: contentTypeServiceFromServices(content, contentTypes)}
	// An entry says itself which content type it has, as in the panel for all of them.
	entries := services.panelEntries(AdminContext{Context: ctx}, &Panel{repo: NewCMSContentRepository(content)})
	entries.definitions.allPanels = true
	return publicEntries{entries: entries}
}

// siteEntries hides the secrets in the answers of the public API. If only people who
// have signed in can read it, Config.ShowSensitiveValues counts as in the admin.
func (a *Admin) siteEntries(ctx context.Context) publicEntries {
	entries := newPublicEntries(ctx, a.registry, a.contentSvc, a.contentTypeSvc)
	entries.show = a.config.ShowSensitiveValues && siteReadRequiresAuth(a)
	return entries
}

func (e publicEntries) content(entry CMSContent) (CMSContent, error) {
	own := map[string]any{"title": entry.Title, "slug": entry.Slug}
	err := e.hide(primitives.FirstNonEmptyRaw(entry.ContentTypeSlug, entry.ContentType), &entry.EmbeddedBlocks, &entry.Data, &entry.Metadata, &own)
	entry.Title, entry.Slug = toString(own["title"]), toString(own["slug"])
	return entry, err
}

func (e publicEntries) page(page CMSPage) (CMSPage, error) {
	own := map[string]any{"title": page.Title, "slug": page.Slug}
	if page.SEO != nil {
		own["seo"] = page.SEO
	}
	err := e.hide(CMSPageContentTypeSlug, &page.EmbeddedBlocks, &page.Data, &page.Metadata, &own)
	page.Title, page.Slug = toString(own["title"]), toString(own["slug"])
	if page.SEO != nil {
		page.SEO = primitives.MapFromAnyEmpty(own["seo"])
	}
	return page, err
}

// blocks returns copies of the blocks that belong to an entry of a content type.
func (e publicEntries) blocks(contentType string, blocks []CMSBlock) ([]CMSBlock, error) {
	rows := make([]map[string]any, len(blocks))
	for i, block := range blocks {
		rows[i] = map[string]any{"_type": primitives.FirstNonEmptyRaw(block.BlockType, block.DefinitionID)}
		maps.Copy(rows[i], block.Data)
	}
	if err := e.hide(contentType, &rows); err != nil {
		return nil, err
	}
	shown := make([]CMSBlock, len(blocks))
	for i, block := range blocks {
		data := map[string]any{}
		if i < len(rows) { // There are none if the whole list is secret.
			data = rows[i]
		}
		if _, ok := block.Data["_type"]; !ok {
			delete(data, "_type")
		}
		block.Data = data
		shown[i] = block
	}
	return shown, nil
}

// hide replaces the parts of an entry with copies that have no secrets.
func (e publicEntries) hide(contentType string, blocks *[]map[string]any, parts ...*map[string]any) error {
	if e.show {
		return nil
	}
	values := map[string]any{}
	for _, part := range parts {
		maps.Copy(values, *part)
	}
	fields, err := e.entries.fields(map[string]any{"content_type": contentType, "data": values, "blocks": *blocks})
	if err != nil || !fields.hasSecrets {
		return err
	}
	hider := entryHider{entryFields: fields, silent: !e.notes}
	for _, part := range parts {
		if *part != nil {
			*part = hider.object(fields.root, *part, *part, true, "")
		}
	}
	if *blocks != nil {
		list := map[string]any{"blocks": *blocks}
		*blocks, _ = extractEmbeddedBlocks(hider.object(fields.root, list, list, true, "")["blocks"])
	}
	return nil
}
