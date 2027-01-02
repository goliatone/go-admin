package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/goliatone/go-admin/admin/internal/cmsadapter"
	"github.com/goliatone/go-admin/internal/primitives"
	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
)

// entryDefinitions finds out which fields and blocks the entries of a panel have,
// and which of them are secret. It is for one request.
type entryDefinitions struct {
	admin *Admin
	panel *Panel
	// allPanels is set if every panel with such entries counts, not only this one.
	allPanels bool
	// channels are where to look for definitions.
	channels []context.Context
	// blocks returns all blocks of the library in each channel.
	blocks func() ([][]map[string]any, error)
}

// entryDefinition is a schema with its display hints.
type entryDefinition struct{ schema, hints map[string]any }

// entryDefinitions looks in the channel that the panel is for, or else in the one
// of the request, and always in the default one. Entries are found in any channel,
// so naming another one in a request must never show more of them. Without a panel,
// only the form of an entry says what is secret.
func (a *Admin) entryDefinitions(ctx context.Context, panel *Panel) entryDefinitions {
	if panel == nil {
		panel = &Panel{}
	}
	_, channel, _ := strings.Cut(panel.name, "@")
	if repository, ok := panel.repo.(*CMSContentTypeEntryRepository); ok && channel == "" {
		channel = cmsadapter.ContentTypeChannel(repository.contentType)
	}
	ctx = WithContentChannel(ctx, channel)
	channels := []context.Context{ctx}
	if contentChannelFromContext(ctx) != "" {
		ctx = context.WithValue(ctx, contentChannelContextKey, "")
		ctx = context.WithValue(ctx, environmentContextKey, "")
		channels = append(channels, ctx)
	}
	if _, ok := a.contentTypeSvc.(*InMemoryContentService); ok { // It keeps those that name the default channel apart.
		channels = append(channels, WithContentChannel(ctx, cmsadapter.DefaultChannelKey))
	}
	return entryDefinitions{admin: a, panel: panel, channels: channels, blocks: sync.OnceValues(func() ([][]map[string]any, error) {
		return a.blocksOf(channels)
	})}
}

// blocksOf returns all blocks of the library in each channel that has an answer.
func (a *Admin) blocksOf(channels []context.Context) (blocks [][]map[string]any, err error) {
	if a.contentSvc == nil {
		return nil, nil
	}
	for _, ctx := range channels {
		definitions, _, failed := NewCMSBlockDefinitionRepository(a.contentSvc, a.contentTypeSvc).List(ctx, ListOptions{PerPage: 10000})
		switch {
		case failed == nil:
			blocks = append(blocks, definitions)
		case !errors.Is(failed, ErrNotFound): // That is the answer of a CMS without blocks.
			err = fmt.Errorf("load block definitions: %w", failed)
		}
	}
	if len(blocks) > 0 {
		err = nil
	}
	return blocks, err
}

// fields returns what is known about the values of an entry. They look as the form
// of the entry says, or else its content type, or else its panel. They are secret if
// any of these says so. All entries of a kind have the same fields unless nobody
// knows their content type.
func (d entryDefinitions) fields(form entryDefinition, record map[string]any, view entryView) (fields entryFields, unknown bool, err error) {
	contentTypes, unknown, err := d.contentTypes(record)
	if err != nil {
		return fields, false, err
	}
	definitions := []entryDefinition{form}
	for _, contentType := range contentTypes {
		definitions = append(definitions, entryDefinition{contentType.Schema, contentType.UISchema})
	}
	for _, panel := range d.panels(record, contentTypes) {
		definitions = append(definitions, entryDefinition{schema: panel.Schema().FormSchema})
	}
	hasBlocks := embedsBlocks(record)
	fields = entryFields{view: view, show: d.admin.config.ShowSensitiveValues, hasSecrets: unknown || view != entryAPI}
	if !fields.hasSecrets {
		if fields.hasSecrets, err = d.anyHasSecrets(definitions, hasBlocks); err != nil {
			return fields, false, err
		}
	}
	if !fields.hasSecrets {
		return fields, unknown, nil
	}
	fields.root = d.object(definitions)
	if unknown {
		hideOthers(&fields.root, record)
	}
	if hasBlocks {
		markEntryBlocks(&fields.root, view)
	}
	if hasBlocks || slices.ContainsFunc(fields.root.Nested, hasBlockLists) {
		fields.library, err = d.library()
	}
	return fields, unknown, err
}

// anyHasSecrets reports whether one of the definitions of an entry has secrets, or
// the library if the entry has blocks.
func (d entryDefinitions) anyHasSecrets(definitions []entryDefinition, hasBlocks bool) (bool, error) {
	for _, definition := range definitions {
		if found, err := d.hasSecrets(definition); found || err != nil {
			return found, err
		}
	}
	if !hasBlocks {
		return false, nil
	}
	return d.libraryHasSecrets()
}

// panels returns the panels whose fields count for an entry. Those with only its
// content type come first, because they describe it best.
func (d entryDefinitions) panels(record map[string]any, contentTypes []CMSContentType) []*Panel {
	if !d.allPanels {
		return []*Panel{d.panel}
	}
	if d.admin.registry == nil {
		return nil
	}
	names := []string{d.kind(record)}
	for i := range contentTypes {
		contentType := &contentTypes[i]
		names = append(names, contentType.Slug, contentType.ID, contentType.Name, panelSlugForContentType(contentType))
	}
	var own, shared []*Panel
	registered := d.admin.registry.Panels()
	for _, name := range slices.Sorted(maps.Keys(registered)) {
		other := entryDefinitions{panel: registered[name]}
		switch {
		case other.isShared():
			shared = append(shared, other.panel)
		case slices.ContainsFunc(names, func(name string) bool {
			return name != "" && matchesContentType(CMSContent{ContentTypeSlug: name}, other.kind(nil))
		}):
			own = append(own, other.panel)
		}
	}
	return append(own, shared...)
}

// kind returns the key of the content type that an entry may belong to. Most panels
// have the name of theirs, like in the forms of quickstart.
func (d entryDefinitions) kind(record map[string]any) string {
	if d.isShared() {
		return detailContentTypeKey("content", record)
	}
	switch repository := d.panel.repo.(type) {
	case *CMSContentTypeEntryRepository:
		return primitives.FirstNonEmptyRaw(repository.contentType.Slug, repository.contentType.ID)
	case *CMSPageRepository:
		return CMSPageContentTypeSlug
	}
	name, _, _ := strings.Cut(d.panel.name, "@")
	return name
}

// isShared reports whether the entries of a panel can have any content type.
func (d entryDefinitions) isShared() bool {
	_, shared := d.panel.repo.(*CMSContentRepository)
	return shared || d.panel.name == "content"
}

// contentTypes returns the content type of an entry, as each channel defines it. It
// is unknown if the CMS has others, but not the one that the entry names.
func (d entryDefinitions) contentTypes(record map[string]any) (found []CMSContentType, unknown bool, err error) {
	kind := d.kind(record)
	for _, ctx := range d.channels {
		contentType, others, failed := d.contentType(ctx, kind)
		if failed != nil && !errors.Is(failed, ErrNotFound) {
			err = failed
		}
		if contentType != nil {
			found = append(found, *contentType)
		}
		unknown = unknown || others
	}
	inCMS := false
	switch repository := d.panel.repo.(type) {
	case *CMSContentTypeEntryRepository:
		inCMS = true
		if len(repository.contentType.Schema) > 0 {
			found = append(found, repository.contentType)
		}
	case *CMSContentRepository, *CMSPageRepository:
		inCMS = true
	}
	switch {
	case len(found) > 0:
		return found, false, nil
	case unknown:
		return nil, inCMS || kind != "", nil
	case inCMS:
		return nil, false, err
	default:
		return nil, false, nil // Other panels do not need the CMS.
	}
}

// contentType looks for a content type in one channel. Entries that can have any
// type may name theirs by its ID as well. For them, it also says whether the channel
// has other types.
func (d entryDefinitions) contentType(ctx context.Context, kind string) (found *CMSContentType, others bool, err error) {
	service := d.admin.contentTypeSvc
	switch {
	case service == nil, kind == "" && !d.isShared():
		return nil, false, nil
	case !d.isShared():
		found, err = service.ContentTypeBySlug(ctx, kind)
		return found, false, err
	}
	types, err := service.ContentTypes(ctx)
	for _, name := range []func(CMSContentType) string{
		func(contentType CMSContentType) string { return contentType.Slug },
		func(contentType CMSContentType) string { return contentType.ID },
		func(contentType CMSContentType) string { return contentType.Name },
	} {
		i := slices.IndexFunc(types, func(contentType CMSContentType) bool {
			return kind != "" && strings.EqualFold(strings.TrimSpace(name(contentType)), kind)
		})
		if i >= 0 {
			return &types[i], true, err
		}
	}
	return nil, len(types) > 0, err
}

// object returns an object with the fields of the first definition that has some,
// and with the secrets of all.
func (d entryDefinitions) object(definitions []entryDefinition) formgenmodel.Field {
	object := formgenmodel.Field{Type: formgenmodel.FieldTypeObject}
	for _, definition := range definitions {
		described := d.describe(definition)
		if len(object.Nested) == 0 {
			object = described
		} else {
			addSecrets(&object, described)
		}
	}
	return object
}

// describe returns an object with the fields of the form that a definition describes.
// If nobody can draw that, the API may still answer, so then any sign of a secret
// makes a whole field one.
func (d entryDefinitions) describe(definition entryDefinition) formgenmodel.Field {
	schema := entrySchema(definition.schema)
	d.admin.ApplyMediaSchemaHints(schema)
	object, err := formgenEntry(d.channels[0], schema, SchemaValidationOptions{Slug: "entry", UISchema: definition.hints})
	if err != nil {
		object.Nested = nil
		marked := map[string]bool{}
		for _, override := range formgenRows(definition.hints["overrides"]) {
			hints := primitives.MapFromAnyEmpty(override)
			for name := range strings.SplitSeq(toString(hints["path"]), "/") {
				marked[name] = marked[name] || mentionsSecret(hints)
			}
		}
		for name, property := range primitives.MapFromAnyEmpty(schema["properties"]) {
			secret, err := d.hasSecrets(entryDefinition{schema: primitives.MapFromAnyEmpty(property)})
			secret = secret || err != nil || marked[strings.NewReplacer("~", "~0", "/", "~1").Replace(name)]
			object.Nested = append(object.Nested, formgenmodel.Field{Name: name, Sensitive: secret})
		}
	}
	// The display hints of a content type can also name its fields like this, which
	// go-formgen does not read.
	hints := primitives.MapFromAnyEmpty(definition.hints["fields"])
	for i := range object.Nested {
		field := &object.Nested[i]
		field.Sensitive = field.Sensitive || mentionsSecret(hints[field.Name])
	}
	if allowsNoOtherKeys(schema) {
		object.Metadata = map[string]string{closedObjectHint: "true"}
	}
	return object
}

// addSecrets calls everything secret in a field that another definition of it does,
// and adds the secrets that only the other one has.
func addSecrets(field *formgenmodel.Field, other formgenmodel.Field) {
	field.Sensitive = field.Sensitive || other.Sensitive
	if field.Sensitive || !formgenSensitive(other) {
		return
	}
	compared := false
	for _, parts := range []struct {
		own    *[]formgenmodel.Field
		others []formgenmodel.Field
	}{{&field.Nested, other.Nested}, {&field.OneOf, other.OneOf}} {
		if len(*parts.own) == 0 || len(parts.others) == 0 {
			continue
		}
		compared = true
		own := slices.Clone(*parts.own)
		for _, part := range parts.others {
			i := slices.IndexFunc(own, func(known formgenmodel.Field) bool { return partName(known) == partName(part) })
			if i >= 0 {
				addSecrets(&own[i], part)
			} else if formgenSensitive(part) {
				own = append(own, part)
			}
		}
		*parts.own = own
	}
	if field.Items != nil && other.Items != nil {
		compared = true
		entry := *field.Items
		addSecrets(&entry, *other.Items)
		field.Items = &entry
	}
	// Nobody can tell which part is secret if the two have different parts.
	field.Sensitive = !compared && !formgenSensitive(*field)
}

// partName returns the name of a field, or the type of a block.
func partName(part formgenmodel.Field) string {
	return primitives.FirstNonEmptyRaw(blockTypeFromNested(part.Nested), part.Name)
}

// markEntryBlocks says which field has the blocks of an entry. The CMS reads them
// from "blocks", whatever the definitions say about that key. Without any, it is a
// field all the same, except in a form, which does not show it then.
func markEntryBlocks(object *formgenmodel.Field, view entryView) {
	object.Nested = slices.Clone(object.Nested)
	i := slices.IndexFunc(object.Nested, func(field formgenmodel.Field) bool { return field.Name == "blocks" })
	if i < 0 {
		if view == entryForm {
			return
		}
		i, object.Nested = len(object.Nested), append(object.Nested, formgenmodel.Field{Name: "blocks"})
	}
	field := &object.Nested[i]
	if listsBlocks(*field) {
		return
	}
	field.Metadata = maps.Clone(field.Metadata)
	if field.Metadata == nil {
		field.Metadata = map[string]string{}
	}
	field.Metadata[entryBlocksHint] = "true"
	if field.Items == nil && view == entryAPI {
		field.Type, field.Items = formgenmodel.FieldTypeArray, &formgenmodel.Field{Type: formgenmodel.FieldTypeObject}
	}
}

// embedsBlocks reports whether an entry of the CMS contains blocks, not only their IDs.
func embedsBlocks(record map[string]any) bool {
	for _, values := range []map[string]any{record, primitives.MapFromAnyEmpty(record["data"])} {
		if blocks, _ := extractEmbeddedBlocks(values["blocks"]); len(blocks) > 0 {
			return true
		}
	}
	return false
}

// hideOthers calls everything in an entry secret that nobody describes, except what
// all entries of the CMS have, and the path, which is their address on a website.
func hideOthers(object *formgenmodel.Field, record map[string]any) {
	values, ok := record["data"].(map[string]any)
	if !ok {
		values = record
	}
	for _, name := range append(otherKeys(*object, values), "blocks") {
		if _, shared := cmsContentReservedKeys[name]; (!shared && name != "path" || name == "blocks") && isContainer(*object, name) {
			object.Nested = append(object.Nested, formgenmodel.Field{Name: name, Type: formgenmodel.FieldTypeString, Sensitive: true})
		}
	}
}

// hasSecrets reports whether entries can have secrets, without building their form.
func (d entryDefinitions) hasSecrets(definition entryDefinition) (bool, error) {
	if mentionsSecret(definition.schema) || mentionsSecret(definition.hints) {
		return true, nil
	}
	if !mentionsBlocks(definition.schema) && !mentionsBlocks(definition.hints) {
		return false, nil
	}
	return d.libraryHasSecrets()
}

func (d entryDefinitions) libraryHasSecrets() (bool, error) {
	channels, err := d.blocks()
	return slices.ContainsFunc(channels, hasSecretBlocks), err
}

func hasSecretBlocks(definitions []map[string]any) bool {
	return slices.ContainsFunc(definitions, func(definition map[string]any) bool {
		return mentionsSecret(definition["schema"]) || mentionsSecret(definition["ui_schema"])
	})
}

// library returns a function that finds the fields of a block by its type.
func (d entryDefinitions) library() (func(kind string) (block formgenmodel.Field, known, hasSecrets bool), error) {
	channels, err := d.blocks()
	if err != nil {
		return nil, err
	}
	named := map[string][]map[string]any{}
	for _, definitions := range channels {
		blocks := map[string]map[string]any{}
		for _, key := range []string{"id", "type", "slug"} { // The slug counts most.
			for _, definition := range definitions {
				for _, name := range blockTypeAliasCandidates(strings.ToLower(toString(definition[key]))) {
					blocks[name] = definition
				}
			}
		}
		for name, definition := range blocks {
			named[name] = append(named[name], definition)
		}
	}
	described, hasSecrets := map[string]formgenmodel.Field{}, slices.ContainsFunc(channels, hasSecretBlocks)
	return func(kind string) (formgenmodel.Field, bool, bool) {
		kind = strings.ToLower(strings.TrimSpace(kind))
		if len(named[kind]) == 0 {
			return formgenmodel.Field{}, false, hasSecrets
		}
		if _, ok := described[kind]; !ok {
			definitions := make([]entryDefinition, len(named[kind]))
			for i, definition := range named[kind] {
				definitions[i] = entryDefinition{primitives.MapFromAnyEmpty(definition["schema"]), primitives.MapFromAnyEmpty(definition["ui_schema"])}
			}
			block := d.object(definitions)
			block.Label = primitives.FirstNonEmptyRaw(toString(named[kind][0]["name"]), toString(named[kind][0]["slug"]))
			described[kind] = block
		}
		return described[kind], true, hasSecrets
	}, nil
}

// hasBlockLists reports whether a field or anything inside it lists blocks.
func hasBlockLists(field formgenmodel.Field) bool {
	if field.Items != nil {
		return listsBlocks(field) || hasBlockLists(*field.Items)
	}
	return slices.ContainsFunc(field.Nested, hasBlockLists)
}

// entrySchema returns a copy of a definition as plain JSON. If it lists its fields
// like go-cms allows it, the copy describes them as a JSON schema does.
func entrySchema(definition map[string]any) map[string]any {
	schema := deepCloneAnyMap(definition)
	if text, err := json.Marshal(definition); err == nil {
		var plain map[string]any // Definitions in Go can have lists and maps of any type.
		if json.Unmarshal(text, &plain) == nil {
			schema = plain
		}
	}
	listed := formgenRows(schema["fields"])
	if len(listed) == 0 {
		return schema
	}
	if _, set := schema["additionalProperties"].(bool); !set && !isJSONSchema(schema) {
		schema["additionalProperties"] = false
	}
	schema = ensureObjectSchema(schema)
	delete(schema, "fields")
	properties := primitives.MapFromAnyEmpty(schema["properties"])
	for _, entry := range listed {
		field, ok := entry.(map[string]any)
		if !ok {
			field = map[string]any{"name": entry}
		}
		name := strings.TrimSpace(primitives.FirstNonEmptyRaw(toString(field["name"]), toString(field["id"]), toString(field["key"])))
		if _, known := properties[name]; name != "" && !known {
			properties[name] = listedProperty(field)
		}
	}
	return schema
}

// isJSONSchema reports whether go-cms reads a definition as a JSON schema. It would
// not look at a list of fields then.
func isJSONSchema(definition map[string]any) bool {
	return slices.ContainsFunc([]string{"$schema", "type", "properties", "oneOf", "anyOf", "allOf"}, func(key string) bool {
		_, ok := definition[key]
		return ok
	})
}

// listedProperty describes a field that a definition lists. Any sign of a secret
// that the schema of the field lacks makes the whole field one.
func listedProperty(field map[string]any) map[string]any {
	property := deepCloneAnyMap(primitives.MapFromAnyEmpty(field["schema"]))
	if len(property) == 0 {
		kind := strings.ToLower(strings.TrimSpace(toString(field["type"])))
		if !slices.Contains([]string{"number", "integer", "boolean", "object", "array"}, kind) {
			kind = "string"
		}
		property["type"] = kind
	}
	if mentionsSecret(field) && !mentionsSecret(property) {
		ensureExtensionObject(property, "x-formgen")["sensitive"] = true
	}
	return property
}

// mentionsBlocks reports whether a schema may have blocks from the library.
func mentionsBlocks(schema any) bool {
	return hasHint(schema, func(key string, value any) bool {
		text, isText := value.(string)
		return strings.Contains(key, "block") || isText && strings.Contains(strings.ToLower(text), "block")
	})
}

// mentionsSecret reports whether a schema has any sign of a secret.
func mentionsSecret(schema any) bool {
	return hasHint(schema, func(key string, value any) bool {
		text := strings.ToLower(strings.TrimSpace(toString(value)))
		switch {
		case strings.Contains(key, "secret"), strings.Contains(key, "sensitive"):
			schema := reflect.Indirect(reflect.ValueOf(value)).Kind() == reflect.Map // The field has this name.
			return !schema && !slices.Contains([]string{"", "false", "0", "no"}, text)
		case key == "format", key == "type", strings.HasSuffix(key, "inputtype"), strings.HasSuffix(key, "widget"):
			return text == "password"
		default:
			return false
		}
	})
}

// hasHint reports whether a value anywhere in a schema counts. Entries of a list
// have an empty key. Definitions in Go can have lists and maps of any type.
func hasHint(schema any, counts func(key string, value any) bool) bool {
	node := reflect.Indirect(reflect.ValueOf(schema))
	found := func(key string, value reflect.Value) bool {
		return counts(strings.ToLower(key), value.Interface()) || hasHint(value.Interface(), counts)
	}
	switch node.Kind() {
	case reflect.Slice, reflect.Array:
		for i := range node.Len() {
			if found("", node.Index(i)) {
				return true
			}
		}
	case reflect.Map:
		for _, key := range node.MapKeys() {
			if found(key.String(), node.MapIndex(key)) {
				return true
			}
		}
	default:
	}
	return false
}
