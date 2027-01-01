package admin

import (
	"github.com/goliatone/go-admin/internal/primitives"
)

// panelEntries hides the secrets in what the API answers about the entries of a
// panel, and puts them back when a client sends an entry. It is for one request.
type panelEntries struct {
	admin       *Admin
	panel       *Panel
	ctx         AdminContext
	definitions entryDefinitions
	// known has the fields of each content type.
	known map[string]entryFields
}

func (a *Admin) panelEntries(ctx AdminContext, panel *Panel) panelEntries {
	return panelEntries{admin: a, panel: panel, ctx: ctx, definitions: a.entryDefinitions(ctx.Context, panel), known: map[string]entryFields{}}
}

// fields returns the fields of an entry.
func (e panelEntries) fields(record map[string]any) (entryFields, error) {
	kind := e.definitions.kind(record)
	if embedsBlocks(record) {
		kind += " with blocks"
	}
	if fields, ok := e.known[kind]; ok {
		return fields, nil
	}
	fields, unknown, err := e.definitions.fields(entryDefinition{}, record, entryAPI)
	if err == nil && !unknown {
		e.known[kind] = fields
	}
	return fields, err
}

// hide returns an entry without its secrets.
func (e panelEntries) hide(record map[string]any) (map[string]any, error) {
	if record == nil || e.admin.config.ShowSensitiveValues {
		return record, nil
	}
	fields, err := e.fields(record)
	if err != nil {
		return nil, err
	}
	if !fields.hasSecrets {
		return record, nil
	}
	return entryHider{entryFields: fields}.entry(record), nil
}

// hideAll does so for a list. Its rows can also be families of translations, which
// have their entries inside.
func (e panelEntries) hideAll(records []map[string]any) ([]map[string]any, error) {
	hidden := make([]map[string]any, len(records))
	for i, record := range records {
		shown, err := e.hide(record)
		if err != nil {
			return nil, err
		}
		if toString(primitives.MapFromAnyEmpty(record["_group"])["row_type"]) == "group" {
			if shown, err = e.hideFamily(primitives.CloneAnyMap(shown)); err != nil {
				return nil, err
			}
		}
		hidden[i] = shown
	}
	return hidden, nil
}

func (e panelEntries) hideFamily(family map[string]any) (map[string]any, error) {
	if parent, ok := family["parent"].(map[string]any); ok {
		shown, err := e.hide(parent)
		if err != nil {
			return nil, err
		}
		family["parent"] = shown
	}
	for _, name := range []string{"children", "records"} {
		if entries, ok := family[name].([]map[string]any); ok {
			shown, err := e.hideAll(entries)
			if err != nil {
				return nil, err
			}
			family[name] = shown
		}
	}
	return family, nil
}

// complete puts back the stored secrets that a client has left out of an entry. A
// new entry has no ID.
func (e panelEntries) complete(id string, sent map[string]any) (map[string]any, error) {
	if id == "" || !e.definitions.isShared() {
		fields, err := e.fields(sent)
		if err != nil || !fields.hasSecrets {
			return sent, err
		}
		if id == "" {
			return completeEntryJSON(fields, nil, sent)
		}
	}
	if err := requirePermissionWithAuthorizer(e.panel.authorizer, e.ctx.Context, e.panel.permissions.Edit, e.panel.name); err != nil {
		return nil, err
	}
	stored, err := e.panel.stored(e.ctx, id)
	if err != nil {
		return nil, err
	}
	fields, err := e.fields(stored)
	if err != nil || !fields.hasSecrets {
		return sent, err
	}
	return completeEntryJSON(fields, stored, sent)
}
