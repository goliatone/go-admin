package admin

import (
	"bytes"
	"encoding/json"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/goliatone/go-admin/internal/primitives"
	"github.com/goliatone/go-formgen/pkg/model"
	"github.com/goliatone/go-formgen/pkg/renderers/vanilla/components"
)

const (
	blockEditorTemplate = "templates/components/block.tmpl"
	blockEditorPartial  = "forms.block"
)

type blockDefinition struct {
	Type           string   `json:"type"`
	Label          string   `json:"label"`
	Icon           string   `json:"icon"`
	Collapsed      bool     `json:"collapsed"`
	Schema         string   `json:"schema"`
	RequiredFields []string `json:"required_fields"`
	Category       string   `json:"category"`
	Status         string   `json:"status"`
	HTML           string   `json:"html"`
}

func blockEditorRenderer(buf *bytes.Buffer, field model.Field, data components.ComponentData) error {
	if data.Template == nil {
		return serviceNotConfiguredDomainError("block editor template renderer", map[string]any{"component": "block_editor"})
	}

	templateName := blockEditorTemplate
	if data.ThemePartials != nil {
		if candidate := strings.TrimSpace(data.ThemePartials[blockEditorPartial]); candidate != "" {
			templateName = candidate
		}
	}

	blocks, err := blockDefinitionsFromField(field, data.RenderChild)
	if err != nil {
		return err
	}

	serialized := serializeBlockDefaults(field.Default)

	sortable := resolveBlockBool(data.Config, field.UIHints, "sortable", false)
	addLabel := resolveBlockString(data.Config, field.UIHints, "addLabel", "")
	emptyLabel := resolveBlockString(data.Config, field.UIHints, "emptyLabel", "")

	configJSON := ""
	if len(data.Config) > 0 {
		if raw, marshalErr := json.Marshal(data.Config); marshalErr == nil {
			configJSON = string(raw)
		}
	}

	payload := map[string]any{
		"field":       field,
		"config":      data.Config,
		"config_json": configJSON,
		"blocks":      blocks,
		"serialized":  serialized,
		"sortable":    sortable,
		"add_label":   addLabel,
		"empty_label": emptyLabel,
	}

	rendered, err := data.Template.RenderTemplate(templateName, payload)
	if err != nil {
		return serviceUnavailableDomainError("block editor render template failed", map[string]any{"component": "block_editor", "template": templateName, "error": err.Error()})
	}
	buf.WriteString(rendered)
	return nil
}

func serializeBlockDefaults(value any) string {
	if value == nil {
		return ""
	}
	if raw, ok := value.(string); ok {
		return strings.TrimSpace(raw)
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(payload)
}

func resolveBlockBool(config map[string]any, hints map[string]string, key string, fallback bool) bool {
	if value, ok := blockBoolConfigValue(config, key); ok {
		return value
	}
	if hints == nil {
		return fallback
	}
	if raw, ok := hints[key]; ok {
		normalized := strings.TrimSpace(strings.ToLower(raw))
		if normalized == "true" {
			return true
		}
		if normalized == "false" {
			return false
		}
	}
	return fallback
}

func resolveBlockString(config map[string]any, hints map[string]string, key string, fallback string) string {
	if normalized, ok := blockStringConfigValue(config, key); ok {
		return normalized
	}
	if hints != nil {
		if normalized, ok := normalizeBlockStringValue(hints[key]); ok {
			return normalized
		}
	}
	return fallback
}

func blockBoolConfigValue(config map[string]any, key string) (bool, bool) {
	if config == nil {
		return false, false
	}
	raw, ok := config[key]
	if !ok {
		return false, false
	}
	value, ok := raw.(bool)
	return value, ok
}

func blockStringConfigValue(config map[string]any, key string) (string, bool) {
	if config == nil {
		return "", false
	}
	raw, ok := config[key]
	if !ok {
		return "", false
	}
	value, ok := raw.(string)
	if !ok {
		return "", false
	}
	return normalizeBlockStringValue(value)
}

func normalizeBlockStringValue(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", false
	}
	switch strings.ToLower(value) {
	case "true", "false":
		return "", false
	default:
		return value, true
	}
}

func blockDefinitionsFromField(field model.Field, renderChild func(any) (string, error)) ([]blockDefinition, error) {
	if renderChild == nil {
		return nil, nil
	}

	candidates := blockDefinitionCandidates(field)
	definitions := make([]blockDefinition, 0, len(candidates))
	for _, candidate := range candidates {
		blockType := blockTypeFromField(candidate)
		if blockType == "" {
			continue
		}

		label := strings.TrimSpace(candidate.Label)
		if label == "" {
			label = blockType
		}
		if candidate.UIHints != nil {
			if hintLabel := strings.TrimSpace(candidate.UIHints["label"]); hintLabel != "" {
				label = hintLabel
			}
		}

		// go-formgen keeps the hints that it does not know itself as metadata.
		icon := strings.TrimSpace(primitives.FirstNonEmptyRaw(candidate.UIHints["icon"], candidate.Metadata["icon"]))
		collapsed := parseHintBool(primitives.FirstNonEmptyRaw(candidate.UIHints["collapsed"], candidate.Metadata["collapsed"]))

		schemaVersion := blockSchemaVersionFromField(candidate)

		html, err := renderBlockFields(candidate, renderChild)
		if err != nil {
			return nil, err
		}

		definitions = append(definitions, blockDefinition{
			Type:      blockType,
			Label:     label,
			Icon:      icon,
			Collapsed: collapsed,
			Schema:    schemaVersion,
			HTML:      html,
		})
	}

	return definitions, nil
}

func blockDefinitionCandidates(field model.Field) []model.Field {
	candidates := blockDefinitionCandidatesWithDiscriminator(field, false)
	if len(candidates) > 0 || field.Items == nil {
		return candidates
	}
	if candidates = blockDefinitionCandidatesWithDiscriminator(*field.Items, true); len(candidates) > 0 {
		return candidates
	}
	return field.Items.OneOf
}

func blockDefinitionCandidatesWithDiscriminator(field model.Field, requireDiscriminator bool) []model.Field {
	if len(field.Nested) == 0 {
		return nil
	}
	if !requireDiscriminator {
		return field.Nested
	}
	candidates := make([]model.Field, 0, len(field.Nested))
	for _, nested := range field.Nested {
		if nested.Type != model.FieldTypeObject && len(nested.Nested) == 0 {
			continue
		}
		if blockTypeFromNested(nested.Nested) == "" {
			if nested.UIHints == nil || strings.TrimSpace(nested.UIHints["blockType"]) == "" {
				continue
			}
		}
		candidates = append(candidates, nested)
	}
	return candidates
}

func renderBlockFields(block model.Field, renderChild func(any) (string, error)) (string, error) {
	fields := block.Nested
	if len(fields) == 0 {
		fields = []model.Field{block}
	}
	var builder strings.Builder
	for _, field := range nameBlockFields(blockRows(fields), "") {
		html, err := renderChild(field)
		if err != nil {
			return "", err
		}
		builder.WriteString(html)
	}
	return builder.String(), nil
}

// nameBlockFields returns copies of the fields of a block with names inside the
// block, such as "layout.align". go-formgen puts the name of the list in front.
func nameBlockFields(fields []model.Field, parent string) []model.Field {
	named := slices.Clone(fields)
	for i := range named {
		field := &named[i]
		path := formgenFieldPath(parent, field.Name)
		metadata := map[string]string{}
		maps.Copy(metadata, field.Metadata)
		metadata["control.name"], metadata["control.path"] = path, path
		field.Metadata = metadata
		field.Nested = nameBlockFields(field.Nested, path)
	}
	return named
}

// blockRows returns copies of the fields of a block. Their lists show one row per
// entry, with buttons to add and remove rows, which the block editor handles.
func blockRows(fields []model.Field) []model.Field {
	prepared := slices.Clone(fields)
	for i := range prepared {
		field := &prepared[i]
		field.Nested = blockRows(field.Nested)
		if field.Type != model.FieldTypeArray || field.Items == nil {
			continue
		}
		hints, metadata := map[string]string{"repeaterLabel": "entry"}, map[string]string{}
		maps.Copy(hints, field.UIHints)
		maps.Copy(metadata, field.Metadata)
		hints["cardinality"], hints["removable"] = "many", "true"
		// Markers for partial updates would become values of the block.
		for _, key := range []string{"updateIntent", "update_intent", "updateIntent.enabled", "update_intent.enabled"} {
			delete(hints, key)
			delete(metadata, key)
		}
		entry := blockRows([]model.Field{*field.Items})[0]
		if listsBlocks(*field) {
			// The blocks inside a block open as JSON, without an editor of their own.
			entry = model.Field{Name: entry.Name, Label: entry.Label, Type: model.FieldTypeObject, UIHints: map[string]string{"editorMode": "hybrid", "editorActiveView": "gui"}}
			hints["component"] = components.NameArray
		}
		field.Items, field.UIHints, field.Metadata = &entry, hints, metadata
		if lockedField(*field) && showsRows(*field) {
			// Rows come with buttons that change the list.
			hints["component"] = components.NameJSONEditor
			if field.Default == nil {
				field.Default = []any{}
			}
		}
	}
	return prepared
}

// listsBlocks reports whether a list asks for an editor of blocks.
func listsBlocks(list model.Field) bool {
	return slices.ContainsFunc([]string{formgenOwnComponent(list), formgenWidget(list)}, func(name string) bool {
		return normalizeFieldTypeKey(name) == "block" || isBlockLibraryWidget(name)
	})
}

// showsRows reports whether go-formgen shows the entries of a list one by one.
func showsRows(list model.Field) bool {
	component := formgenOwnComponent(list)
	return component == components.NameArray || component == "" && formgenWidget(list) == "" && list.Relationship == nil
}

// lockedField reports whether nobody can change a field in its form.
func lockedField(field model.Field) bool {
	return field.Readonly || field.Disabled || slices.ContainsFunc([]string{"readonly", "disabled"}, func(key string) bool {
		return parseHintBool(field.UIHints[key]) || parseHintBool(field.Metadata[key])
	})
}

// openBlockLists connects every list of blocks with an editor that knows their
// fields. go-formgen would open a plain list, and saving the form would empty
// what is stored.
func openBlockLists(fields []model.Field) {
	for i := range fields {
		field := &fields[i]
		openBlockLists(field.Nested)
		if field.Items == nil {
			continue
		}
		openBlockLists(field.Items.Nested)
		component := blockListComponent(*field)
		if component == "" {
			continue
		}
		metadata := map[string]string{"component.name": component}
		maps.Copy(metadata, field.Metadata)
		if config, err := json.Marshal(blockListConfig(*field)); err == nil {
			metadata["component.config"] = string(config)
		}
		field.Metadata = metadata
	}
}

// blockListComponent returns the block editor if the schema describes the blocks
// of a list, the block picker if it has at most the names of blocks in the
// library, and nothing for any other list.
func blockListComponent(list model.Field) string {
	if normalizeFieldTypeKey(formgenWidget(list)) != "block" || formgenOwnComponent(list) != "" {
		return ""
	}
	blocks := blockDefinitionCandidates(list)
	switch {
	case slices.ContainsFunc(blocks, describesBlock):
		return "block"
	case len(blocks) > 0, len(list.Items.Nested) > 0 && !describesBlock(*list.Items):
		return "block-library-picker"
	default:
		return ""
	}
}

// blockListConfig returns what a list says about its blocks as the configuration
// of an editor. The configuration that the list itself has comes first.
func blockListConfig(list model.Field) map[string]any {
	config := map[string]any{"includeInactive": true}
	if allowed := list.Items.OneOf; len(allowed) > 0 {
		names := make([]string, len(allowed))
		for i := range allowed {
			names[i] = blockTypeFromField(allowed[i])
		}
		config["allowedBlocks"] = names
	}
	hints := map[string]string{}
	for _, key := range []string{"sortable", "allowedBlocks", "deniedBlocks"} {
		hints[key] = list.Metadata[key]
	}
	for _, rule := range list.Validations {
		if rule.Kind == model.ValidationRuleMaxItems {
			hints["maxBlocks"] = rule.Params["value"]
		}
	}
	for key, hint := range hints {
		var value any
		if json.Unmarshal([]byte(hint), &value) == nil {
			config[key] = value
		}
	}
	maps.Copy(config, ensureComponentConfigObject(map[string]any{"component.config": list.Metadata["component.config"]}))
	return config
}

// describesBlock reports whether a schema has more of a block than its type.
func describesBlock(block model.Field) bool {
	return slices.ContainsFunc(block.Nested, func(field model.Field) bool {
		return field.Name != "_type" && field.Name != "_schema"
	})
}

func blockTypeFromField(field model.Field) string {
	if field.UIHints != nil {
		if value := strings.TrimSpace(field.UIHints["blockType"]); value != "" {
			return value
		}
		if value := strings.TrimSpace(field.UIHints["type"]); value != "" {
			return value
		}
	}
	if field.Metadata != nil {
		if value := strings.TrimSpace(field.Metadata["block.type"]); value != "" {
			return value
		}
	}

	if nestedType := blockTypeFromNested(field.Nested); nestedType != "" {
		return nestedType
	}

	return strings.TrimSpace(field.Name)
}

func blockTypeFromNested(fields []model.Field) string {
	for _, nested := range fields {
		if nested.Name != "_type" {
			continue
		}
		if value, ok := nested.Default.(string); ok {
			if trimmed := strings.TrimSpace(value); trimmed != "" {
				return trimmed
			}
		}
		if len(nested.Enum) == 1 {
			if value, ok := nested.Enum[0].(string); ok {
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					return trimmed
				}
			}
		}
	}
	return ""
}

func blockSchemaVersionFromField(field model.Field) string {
	if field.Metadata != nil {
		for _, key := range []string{
			"schema_version",
			"schema.version",
			"schemaVersion",
			"metadata.schema_version",
			"metadata.schemaVersion",
		} {
			if value := strings.TrimSpace(field.Metadata[key]); value != "" {
				return value
			}
		}
	}
	if field.UIHints != nil {
		for _, key := range []string{
			"schemaVersion",
			"schema_version",
		} {
			if value := strings.TrimSpace(field.UIHints[key]); value != "" {
				return value
			}
		}
	}
	if nested := schemaVersionFromNested(field.Nested); nested != "" {
		return nested
	}
	return ""
}

func schemaVersionFromNested(fields []model.Field) string {
	for _, nested := range fields {
		if nested.Name != "_schema" {
			continue
		}
		if value, ok := nested.Default.(string); ok {
			if trimmed := strings.TrimSpace(value); trimmed != "" {
				return trimmed
			}
		}
		if len(nested.Enum) == 1 {
			if value, ok := nested.Enum[0].(string); ok {
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					return trimmed
				}
			}
		}
	}
	return ""
}

func parseHintBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes":
		return true
	default:
		return false
	}
}

func blockEditorScript(basePath string) string {
	assetsPrefix := path.Join(strings.TrimSuffix(strings.TrimSpace(basePath), "/"), "assets")
	if assetsPrefix == "" || assetsPrefix == "assets" {
		assetsPrefix = "/assets"
	}
	if !strings.HasPrefix(assetsPrefix, "/") {
		assetsPrefix = "/" + assetsPrefix
	}
	return path.Join(assetsPrefix, "dist/formgen/block_editor.js")
}

// BlockEditorDescriptor returns the component descriptor for registration.
func BlockEditorDescriptor(basePath string) components.Descriptor {
	return components.Descriptor{
		Renderer: blockEditorRenderer,
		Scripts: []components.Script{
			{Src: blockEditorScript(basePath), Defer: true, Module: true},
		},
	}
}
