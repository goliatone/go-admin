import { deepCloneJSON } from '../shared/deep-clone.js';
import { onReady } from '../shared/dom-ready.js';
import { parseJSONArray, parseJSONValue } from '../shared/json-parse.js';

type BlockEditorConfig = {
  sortable?: boolean;
  addLabel?: string;
  emptyLabel?: string;
  allowDrag?: boolean;
  /** Allow dragging from entire header, not just drag handle */
  dragFromHeader?: boolean;
  /** Enable touch/mobile drag support */
  enableTouch?: boolean;
  /** Enable smooth reorder animations */
  enableAnimations?: boolean;
  /** Enable cross-editor drag/drop */
  enableCrossEditor?: boolean;
  /** Default schema version pattern: {type}@v1.0.0 */
  schemaVersionPattern?: string;
  /** Required fields per block type */
  requiredFields?: Record<string, string[]>;
  /** Enable validation on input */
  validateOnInput?: boolean;
  /** Legacy blocks for conflict detection */
  legacyBlocks?: any[];
  /** Show conflict detection UI when conflicts exist */
  showConflicts?: boolean;
};

type DragState = {
  dragging: HTMLElement | null;
  placeholder: HTMLElement | null;
  touchStartY: number;
  touchCurrentY: number;
  scrollInterval: number | null;
  originalIndex: number;
};

type BlockTemplate = {
  type: string;
  label: string;
  icon?: string;
  collapsed?: boolean;
  schemaVersion?: string;
  requiredFields?: string[];
  template: HTMLTemplateElement;
};

type ValidationError = {
  field: string;
  message: string;
};

type BlockConflict = {
  blockIndex: number;
  blockType: string;
  field: string;
  embeddedValue: any;
  legacyValue: any;
};

type ConflictReport = {
  hasConflicts: boolean;
  conflicts: BlockConflict[];
  embeddedCount: number;
  legacyCount: number;
};

type BlockEditorElements = {
  root: HTMLElement;
  list: HTMLElement;
  output: HTMLInputElement;
  addSelect?: HTMLSelectElement;
  addButton?: HTMLButtonElement;
  emptyState?: HTMLElement;
};

type FieldElement = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;

const templateRegistry = new WeakMap<HTMLElement, Map<string, BlockTemplate>>();

// Lets other scripts add a block to an editor that has started.
const startedEditors = new WeakMap<HTMLElement, (type: string) => void>();

// go-formgen renders a list in a block as rows, one per entry, and a prototype
// for new ones. They are saved with their block, so this editor adds, fills and
// reads them itself.
const ROWS = '[data-formgen-array-items]';
const ROW_NAMES = ['name', 'data-block-field-name', 'data-formgen-array-name', 'data-formgen-array-path'];

// The second part covers the copies that go-formgen keeps of a relationship.
const IGNORED_FIELDS = '[data-block-ignore], [data-relationship-hidden] *';

function parseConfig(raw: string | null): BlockEditorConfig {
  const parsed = parseJSONValue<unknown>(raw, null);
  if (parsed && typeof parsed === 'object') {
    return parsed as BlockEditorConfig;
  }
  return {};
}

function resolveConfig(root: HTMLElement): BlockEditorConfig {
  const configRoot = root.closest<HTMLElement>('[data-component-config]');
  return parseConfig(configRoot?.getAttribute('data-component-config') ?? null);
}

function parseBoolean(value?: string | null): boolean | undefined {
  if (value == null) return undefined;
  const normalized = value.trim().toLowerCase();
  if (normalized === 'true') return true;
  if (normalized === 'false') return false;
  return undefined;
}

function resolveElements(root: HTMLElement): BlockEditorElements | null {
  const list = root.querySelector<HTMLElement>('[data-block-list]');
  const output = root.querySelector<HTMLInputElement>('input[data-block-output]');
  if (!list || !output) return null;
  const addSelect = root.querySelector<HTMLSelectElement>('[data-block-add-select]');
  const addButton = root.querySelector<HTMLButtonElement>('[data-block-add]');
  const emptyState = root.querySelector<HTMLElement>('[data-block-empty]');
  return { root, list, output, addSelect: addSelect ?? undefined, addButton: addButton ?? undefined, emptyState: emptyState ?? undefined };
}

function toPathParts(raw: string): string[] {
  const cleaned = raw.replace(/\]/g, '');
  return cleaned.split(/\.|\[/).map((part) => part.trim()).filter((part) => part.length > 0);
}

function buildInputName(base: string, index: number, raw: string): string {
  if (!base) return raw;
  const parts = toPathParts(raw);
  let result = `${base}[${index}]`;
  for (const part of parts) {
    result += `[${part}]`;
  }
  return result;
}

function getByPath(data: any, rawPath: string): any {
  if (!data || !rawPath) return undefined;
  const parts = toPathParts(rawPath);
  let current = data;
  for (const part of parts) {
    if (current == null) return undefined;
    current = current[part];
  }
  return current;
}

function setByPath(target: Record<string, any>, rawPath: string, value: any): void {
  if (!rawPath) return;
  const parts = toPathParts(rawPath);
  if (parts.length === 0) return;
  let current: any = target;
  parts.forEach((part, idx) => {
    const isLast = idx === parts.length - 1;
    const nextPart = parts[idx + 1];
    const nextIsIndex = nextPart !== undefined && /^\d+$/.test(nextPart);
    if (isLast) {
      if (part === '') return;
      current[part] = value;
      return;
    }
    if (current[part] == null || typeof current[part] !== 'object') {
      current[part] = nextIsIndex ? [] : {};
    }
    current = current[part];
  });
}

function readFieldValue(elements: Array<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>): any {
  if (elements.length === 0) return undefined;
  const first = elements[0];
  if (first instanceof HTMLSelectElement && first.multiple) {
    return Array.from(first.selectedOptions).map((opt) => opt.value);
  }
  if (first instanceof HTMLInputElement) {
    if (first.type === 'radio') {
      const checked = elements.find((el) => (el as HTMLInputElement).checked) as HTMLInputElement | undefined;
      return checked ? checked.value : undefined;
    }
    if (first.type === 'checkbox') {
      if (elements.length > 1) {
        return elements.filter((el) => (el as HTMLInputElement).checked).map((el) => (el as HTMLInputElement).value);
      }
      return first.checked;
    }
  }
  if (first.hasAttribute('data-json-editor-input')) {
    return parseJSONValue(first.value, first.value);
  }
  return first.value;
}

function readArrayFieldValues(elements: Array<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>): any[] {
  const values: any[] = [];
  elements.forEach((element) => {
    if (element instanceof HTMLInputElement && element.type === 'checkbox') {
      if (element.checked) values.push(element.value);
      return;
    }
    if (element instanceof HTMLSelectElement && element.multiple) {
      values.push(...Array.from(element.selectedOptions).map((opt) => opt.value));
      return;
    }
    if (element.value.trim() !== '') values.push(element.value);
  });
  return values;
}

function stripArrayFieldSuffix(raw: string): string {
  return raw.endsWith('[]') ? raw.slice(0, -2) : raw;
}

function fieldComponentConfig(field: Element): Record<string, any> {
  const configRoot = field.closest<HTMLElement>('[data-component-config]');
  const parsed = parseConfig(configRoot?.getAttribute('data-component-config') ?? null);
  return parsed as Record<string, any>;
}

function isArrayFieldForCollection(field: HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement, key: string): boolean {
  if (key.endsWith('[]') || field.name.endsWith('[]')) return true;
  const config = fieldComponentConfig(field);
  return config.multiple === true || config.multiple === 'true';
}

/** Returns how options may write a choice. go-formgen encodes numbers, so that 1 and "1" stay apart. */
function optionValues(choice: any): string[] {
  if (typeof choice !== 'number' && typeof choice !== 'boolean') return [String(choice)];
  const encoded = btoa(JSON.stringify({ t: typeof choice, v: choice }));
  return [String(choice), `__fg_enum_v1:${encoded.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')}`];
}

function setFieldValue(element: HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement, value: any): void {
  if (value == null) return;
  const options = (Array.isArray(value) ? value : [value]).flatMap(optionValues);
  if (element instanceof HTMLInputElement) {
    if (element.type === 'checkbox') {
      element.checked = typeof value === 'boolean' ? value : options.includes(element.value);
      return;
    }
    if (element.type === 'radio') {
      element.checked = options.includes(element.value);
      return;
    }
  }
  if (element instanceof HTMLSelectElement) {
    const choices = Array.from(element.options).filter((option) => options.includes(option.value));
    element.selectedIndex = -1;
    choices.slice(0, element.multiple ? undefined : 1).forEach((option) => { option.selected = true; });
    return;
  }
  element.value = typeof value === 'object'
    ? JSON.stringify(value, null, element instanceof HTMLTextAreaElement ? 2 : 0)
    : String(value);
  // Browsers would not send a form with a stored time that has seconds, or with decimals.
  if (element.validity?.stepMismatch) element.setAttribute('step', 'any');
  const preview = element.closest('[data-json-editor]')?.querySelector('[data-json-editor-preview]');
  if (preview) preview.textContent = element.value;
}

const ID_ATTRIBUTES = ['id', 'for', 'list', 'aria-labelledby', 'aria-describedby', 'aria-controls'];
let copies = 0;

/** Copies the content of a template with ids of its own, so that each label finds the control next to it. */
function copyTemplate(template: HTMLTemplateElement): DocumentFragment {
  const copy = template.content.cloneNode(true) as DocumentFragment;
  const elements = Array.from(copy.querySelectorAll('*')).filter((element) => element instanceof HTMLElement);
  const ids = elements.map((element) => element.id).filter(Boolean);
  copies += 1;
  elements.forEach((element) => {
    ID_ATTRIBUTES.forEach((name) => {
      const value = element.getAttribute(name)?.split(' ');
      if (value) element.setAttribute(name, value.map((id) => (ids.includes(id) ? `${id}--${copies}` : id)).join(' '));
    });
    // Keeps go-formgen's own script away from the rows.
    if (element.matches(ROWS)) element.setAttribute('data-formgen-array-initialized', 'true');
  });
  return copy;
}

function rowsOf(list: HTMLElement): HTMLElement[] {
  return Array.from(list.querySelectorAll<HTMLElement>(':scope > [data-formgen-array-item]'));
}

function addRow(list: HTMLElement): HTMLElement {
  const prototype = list.querySelector<HTMLTemplateElement>(':scope > template')!;
  const row = copyTemplate(prototype).firstElementChild as HTMLElement;
  row.querySelectorAll<FieldElement>('[data-formgen-prototype-disabled]').forEach((field) => {
    field.disabled = false;
    const editor = field.closest('[data-json-editor-disabled]');
    editor?.removeAttribute('data-json-editor-disabled');
    editor?.querySelectorAll('button').forEach((button) => { button.disabled = false; });
  });
  renameRow(row, `${list.dataset.formgenArrayName}[${rowsOf(list).length}]`);
  list.insertBefore(row, prototype);
  return row;
}

function renameRow(row: HTMLElement, path: string): void {
  const before = row.dataset.formgenArrayPath ?? '';
  if (before === path) return;
  [row, ...Array.from(row.querySelectorAll('*'))].forEach((element) => {
    ROW_NAMES.forEach((attribute) => {
      const name = element.getAttribute(attribute);
      if (name?.startsWith(before)) element.setAttribute(attribute, path + name.slice(before.length));
    });
  });
}

/** Names the rows of a block after their position, outer lists first. */
function numberRows(item: HTMLElement): void {
  item.querySelectorAll<HTMLElement>(ROWS).forEach((list) => {
    rowsOf(list).forEach((row, index) => renameRow(row, `${list.dataset.formgenArrayName}[${index}]`));
  });
}

/** Adds or removes the row that a button stands for, and keeps the focus next to it. */
function changeRows(button: HTMLElement): void {
  if (button.dataset.formgenArrayAction === 'add') {
    const list = button.parentElement?.querySelector<HTMLElement>(`:scope > ${ROWS}`);
    if (list) addRow(list).querySelector<HTMLElement>('input, select, textarea')?.focus();
    return;
  }
  const row = button.closest('[data-formgen-array-item]');
  const add = row?.closest(ROWS)?.parentElement?.querySelector<HTMLElement>(':scope > [data-formgen-array-action="add"]');
  row?.remove();
  add?.focus();
}

/** Finds the fields and lists of a block or a row, without those in the rows of its lists. */
function ownElements<T extends HTMLElement>(scope: HTMLElement, selector: string): T[] {
  const list = scope.closest(ROWS);
  return Array.from(scope.querySelectorAll<T>(selector)).filter((element) => element.parentElement?.closest(ROWS) === list);
}

/**
 * Returns the name of a field in its block. go-formgen's image picker and uploader
 * keep further files in inputs of their own, right after the one of the field.
 */
function fieldName(element: HTMLElement): string | null {
  const picker = element.closest('[data-media-picker-hidden], [data-fg-uploader-hidden]')?.previousElementSibling;
  const field = picker ?? element;
  return field.getAttribute('data-block-field-name') || field.getAttribute('name');
}

/** Returns the path of a field or a list inside its block or row. It is empty where a row is the entry itself. */
function pathInside(scope: HTMLElement, element: HTMLElement): string | undefined {
  const row = scope.dataset.formgenArrayPath ?? '';
  const name = element.dataset.formgenArrayName || fieldName(element);
  return name?.startsWith(row) ? name.slice(row.length).replace(/^\./, '') : undefined;
}

/** Returns the fields of a block or a row by their path inside it. */
function fieldGroups(scope: HTMLElement): Map<string, FieldElement[]> {
  const groups = new Map<string, FieldElement[]>();
  ownElements<FieldElement>(scope, 'input, select, textarea').forEach((field) => {
    const path = field.matches(IGNORED_FIELDS) ? undefined : pathInside(scope, field);
    if (path === undefined) return;
    if (!groups.has(path)) groups.set(path, []);
    groups.get(path)!.push(field);
  });
  return groups;
}

// A secret that the page does not have is only named in its block or row, here.
const HIDDEN = '_hidden';

type HiddenNote = { fields?: string[]; again?: string[]; removed?: string[]; row?: string };

/** Returns the part of a secret field that tells about its stored value. */
function secretPart(control: HTMLElement): HTMLElement | null {
  return control.closest('[data-component]')?.querySelector<HTMLElement>(':scope > [data-stored-value]') ?? null;
}

function isHidden(part: HTMLElement | null): boolean {
  return part?.dataset.storedValue === 'true';
}

/** Returns what an object says about its hidden values, and the name that a field has in it. */
function hiddenNote(values: any, path: string): { note?: HiddenNote; name: string } {
  const parts = toPathParts(stripArrayFieldSuffix(path));
  const name = parts.pop() ?? '';
  return { note: (parts.length > 0 ? getByPath(values, parts.join('.')) : values)?.[HIDDEN], name };
}

/**
 * Says next to a secret field that there is a stored value, or that a new one was
 * not saved. Returns false if there is nothing to say.
 */
function tellStoredValue(controls: HTMLElement[], path: string | undefined, values: any): boolean {
  const part = secretPart(controls[0]);
  const { note, name } = hiddenNote(values, path ?? '');
  const has = (names?: string[]) => names?.includes(name) ?? false;
  const [stored, again] = [has(note?.fields), has(note?.again)];
  if (!part || !(stored || again)) return false;
  const text = part.querySelector<HTMLElement>('[data-stored-value-note]')!;
  text.textContent = text.dataset[stored ? (again ? 'storedAgain' : 'stored') : 'again'] ?? '';
  part.hidden = false;
  if (!stored) return true;
  part.dataset.storedValue = 'true';
  const removal = part.querySelector<HTMLElement>('[data-stored-value-removal]');
  if (removal) {
    removal.hidden = false;
    removal.querySelector('input')!.checked = has(note!.removed);
  }
  // The stored value counts as filled in.
  controls.forEach((control) => {
    ['required', 'aria-required', 'data-validation-required'].forEach((attribute) => control.removeAttribute(attribute));
  });
  return true;
}

/** Opens a menu without a choice where there is none. It would show its first option, and a save would store that. */
function openWithoutChoice(field: FieldElement): void {
  if (!(field instanceof HTMLSelectElement) || field.multiple || !field.options.length) return;
  if (!field.querySelector('option[value=""]')) field.prepend(document.createElement('option'));
  field.value = '';
}

/** Tells the server whether to remove a stored value that the page does not have. */
function setRemoved(target: Record<string, any>, path: string, removed: boolean): void {
  const { note, name } = hiddenNote(target, path);
  if (note) note.removed = (note.removed ?? []).filter((other) => other !== name).concat(removed ? name : []);
}

/** Forgets the secrets of a block that comes from another list. Only its own list can keep them. */
function forgetHidden(entry: any): any {
  if (!entry || typeof entry !== 'object') return entry;
  Object.values(entry).forEach(forgetHidden);
  const note: HiddenNote | undefined = entry[HIDDEN];
  if (note) entry[HIDDEN] = { again: [...(note.fields ?? []), ...(note.again ?? [])] };
  return entry;
}

function isBlank(content: any): boolean {
  return content == null || content === '' || (typeof content === 'object' && Object.keys(content).length === 0);
}

type FieldState = { shown: string | undefined; value: any; removed?: boolean };

// Controls hold text. What a block or a row has stored is kept next to what its
// controls show for it, so an untouched field keeps its objects, lists and numbers.
const storedFields = new WeakMap<HTMLElement, Map<string, FieldState>>();

/** Reads the fields of a block or a row: what they show, and the value to save for that. */
function readFields(scope: HTMLElement): Map<string, FieldState> {
  const stored = storedFields.get(scope);
  const fields = new Map<string, FieldState>();
  const add = (control: HTMLElement, path: string, content: any, value: any) => {
    const part = secretPart(control);
    const hidden = isHidden(part);
    const removed = hidden ? part!.querySelector<HTMLInputElement>('[data-stored-value-remove]')?.checked : undefined;
    const shown = JSON.stringify(removed ? [content, removed] : content);
    const before = stored?.get(path);
    // An empty secret is left out, and the server keeps what it has.
    const empty = part && before?.value === undefined && (isBlank(content) || (hidden && content === false));
    fields.set(path, before && before.shown === shown ? before : { shown, value: empty ? undefined : value, removed });
  };

  fieldGroups(scope).forEach((group, path) => {
    const arrayField = group.some((field) => isArrayFieldForCollection(field, path));
    const value = arrayField ? readArrayFieldValues(group) : readFieldValue(group);
    add(group[0], path, value, value);
  });

  ownElements(scope, ROWS).forEach((list) => {
    const path = pathInside(scope, list);
    if (path === undefined) return;
    const rows = rowsOf(list).map(readRow);
    // An empty list is saved only where the block had a value for it.
    const value = rows.length > 0 || stored?.get(path)?.value !== undefined ? rows.map((row) => row.value) : undefined;
    add(list, path, rows.map((row) => row.shown), value);
  });
  return fields;
}

/** Reads the entry of a row. */
function readRow(row: HTMLElement): FieldState {
  const fields = readFields(row);
  const entry = fields.get('');
  if (entry) return entry;
  const shown = JSON.stringify(Array.from(fields, ([path, field]) => [path, field.shown]));
  const stored = storedFields.get(row)?.get('');
  return stored?.shown === shown ? stored : { shown, value: changeEntry(row, fields) };
}

/** Puts the fields of a block or a row into its entry. What they do not show, such as an id, stays there. */
function changeEntry(scope: HTMLElement, fields: Map<string, FieldState>): Record<string, any> {
  const before = storedFields.get(scope)?.get('')?.value;
  const entry = before && typeof before === 'object' && !Array.isArray(before) ? deepCloneJSON(before) : {};
  fields.forEach(({ value, removed }, path) => {
    if (value !== undefined) setByPath(entry, stripArrayFieldSuffix(path), value);
    if (removed !== undefined) setRemoved(entry, path, removed);
  });
  return entry;
}

function collectBlockData(item: HTMLElement): Record<string, any> {
  return changeEntry(item, readFields(item));
}

/** Shows a stored value in the fields that have the same path. */
function fillGroup(group: FieldElement[], path: string, value: any): void {
  const choice = /^(select-multiple|checkbox|radio)$/.test(group[0].type);
  if (choice || !Array.isArray(value) || !isArrayFieldForCollection(group[0], path)) {
    group.forEach((field) => setFieldValue(field, value));
    return;
  }
  // One input per entry, which is also what go-formgen's image picker expects.
  for (let index = 0; index < Math.max(group.length, value.length); index += 1) {
    if (!group[index]) {
      const input = group[index - 1].cloneNode(true) as FieldElement;
      input.removeAttribute('id');
      group[index - 1].after(input);
      group.push(input);
    }
    setFieldValue(group[index], value[index] ?? '');
  }
}

/** Shows stored values in the fields of a block or a row, and remembers them. */
function fillFields(scope: HTMLElement, values: any): void {
  const valueOf = (path: string | undefined) => (path === '' ? values : path && getByPath(values, path));
  fieldGroups(scope).forEach((group, path) => {
    const value = valueOf(path);
    if (value != null) {
      fillGroup(group, path, value);
      return;
    }
    const isSecret = value === undefined && tellStoredValue(group, path, values);
    // A required menu and one with a default show their option, and it is saved.
    if (isSecret || !(group[0].required || group[0].querySelector('option[selected]'))) openWithoutChoice(group[0]);
  });
  ownElements(scope, ROWS).forEach((list) => {
    const path = pathInside(scope, list);
    const value = valueOf(path);
    if (value === undefined) {
      tellStoredValue([list], path, values);
      return;
    }
    rowsOf(list).forEach((row) => row.remove());
    // A value that is no list opens as its only entry.
    const entries = Array.isArray(value) ? value : value === null ? [] : [value];
    entries.forEach((entry) => fillFields(addRow(list), entry));
  });

  const stored = new Map<string, FieldState>();
  readFields(scope).forEach(({ shown, value: content }, path) => {
    const value = valueOf(path);
    // A field without a value stays like that until somebody fills it in.
    if (value !== undefined || content === false || isBlank(content)) stored.set(path, { shown, value });
  });
  storedFields.set(scope, stored);
  stored.set('', { shown: readRow(scope).shown, value: values });
}

function collectTemplates(root: HTMLElement, config: BlockEditorConfig): Map<string, BlockTemplate> {
  const templates = new Map<string, BlockTemplate>();
  root.querySelectorAll<HTMLTemplateElement>('template[data-block-template]').forEach((template) => {
    const type = template.dataset.blockType?.trim();
    if (!type) return;
    const label = template.dataset.blockLabel?.trim() || type;
    const icon = template.dataset.blockIcon?.trim();
    const collapsed = parseBoolean(template.dataset.blockCollapsed);
    const schemaVersion = template.dataset.blockSchemaVersion?.trim() || generateSchemaVersion(type, config.schemaVersionPattern);
    const requiredFieldsRaw = template.dataset.blockRequiredFields?.trim();
    const requiredFields = requiredFieldsRaw
      ? requiredFieldsRaw.split(',').map((f) => f.trim()).filter(Boolean)
      : config.requiredFields?.[type] || [];
    templates.set(type, {
      type,
      label,
      icon: icon || undefined,
      collapsed,
      schemaVersion,
      requiredFields,
      template,
    });
  });
  return templates;
}

/** Compares two block types. Like on the server, a hyphen is the same as an underscore. */
export function isSameBlockType(a: string, b: string): boolean {
  const normalize = (type: string) => type.trim().toLowerCase().replace(/_/g, '-');
  return normalize(a) === normalize(b);
}

function findTemplate(templates: Map<string, BlockTemplate>, type: string): BlockTemplate | undefined {
  return templates.get(type) ?? Array.from(templates.values()).find((template) => isSameBlockType(template.type, type));
}

/** Describes a block that has no definition. Its card shows no fields and its entry is saved as it is. */
function unknownTemplate(type: string): BlockTemplate {
  const template = document.createElement('template');
  template.innerHTML = '<p class="text-sm text-gray-500 dark:text-gray-400">This type of block cannot be edited here. The block stays as it is when you save.</p>';
  return { type, label: 'Unknown block', icon: '?', template };
}

function syncTemplateRegistry(root: HTMLElement, config: BlockEditorConfig): Map<string, BlockTemplate> {
  const existing = templateRegistry.get(root);
  const registry = existing ?? new Map<string, BlockTemplate>();
  const latest = collectTemplates(root, config);
  registry.clear();
  latest.forEach((value, key) => registry.set(key, value));
  templateRegistry.set(root, registry);
  return registry;
}

/**
 * Generate a schema version string for a block type
 */
function generateSchemaVersion(type: string, pattern?: string): string {
  if (pattern) {
    return pattern.replace('{type}', type);
  }
  return `${type}@v1.0.0`;
}

function resolveSchemaVersion(
  template: BlockTemplate,
  values?: Record<string, any>,
  pattern?: string
): string {
  const fromValues = values && typeof values._schema === 'string' ? values._schema.trim() : '';
  if (fromValues) return fromValues;
  if (template.schemaVersion) return template.schemaVersion;
  return generateSchemaVersion(template.type, pattern);
}

/**
 * Validate a block's required fields
 */
function validateBlock(
  item: HTMLElement,
  template: BlockTemplate
): ValidationError[] {
  const errors: ValidationError[] = [];
  const requiredFields = template.requiredFields || [];

  for (const fieldName of requiredFields) {
    const field = item.querySelector<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>(
      `[name="${fieldName}"], [data-block-field-name="${fieldName}"]`
    );

    if (!field || isHidden(secretPart(field))) continue;

    let isEmpty = false;
    if (field instanceof HTMLInputElement) {
      if (field.type === 'checkbox') {
        isEmpty = !field.checked;
      } else if (field.type === 'radio') {
        const radioGroup = item.querySelectorAll<HTMLInputElement>(`[name="${field.name}"]`);
        isEmpty = !Array.from(radioGroup).some((r) => r.checked);
      } else {
        isEmpty = !field.value.trim();
      }
    } else if (field instanceof HTMLSelectElement) {
      isEmpty = !field.value || field.value === '';
    } else {
      isEmpty = !field.value.trim();
    }

    if (isEmpty) {
      errors.push({
        field: fieldName,
        message: `${fieldName} is required`,
      });
    }
  }

  return errors;
}

/**
 * Show validation errors on a block item
 */
function showBlockErrors(item: HTMLElement, errors: ValidationError[]): void {
  // Clear previous errors
  clearBlockErrors(item);

  if (errors.length === 0) return;

  // Mark block as invalid
  item.classList.add('block-item--invalid');
  item.dataset.blockValid = 'false';

  // Add error indicator to header
  const header = item.querySelector('[data-block-header]');
  if (header) {
    const errorBadge = document.createElement('span');
    errorBadge.className = 'block-error-badge text-xs text-red-600 bg-red-50 px-2 py-0.5 rounded-full dark:bg-red-900/20 dark:text-red-400';
    errorBadge.textContent = `${errors.length} error${errors.length > 1 ? 's' : ''}`;
    errorBadge.setAttribute('data-block-error-badge', 'true');
    header.querySelector('.flex')?.appendChild(errorBadge);
  }

  // Mark individual fields
  for (const error of errors) {
    const field = item.querySelector<HTMLElement>(
      `[name="${error.field}"], [data-block-field-name="${error.field}"]`
    );
    if (field) {
      field.classList.add('border-red-500', 'focus:ring-red-500');
      const wrapper = field.closest('[data-component]');
      if (wrapper) {
        const errorMsg = document.createElement('p');
        errorMsg.className = 'block-field-error text-xs text-red-600 mt-1 dark:text-red-400';
        errorMsg.textContent = error.message;
        errorMsg.setAttribute('data-block-field-error', 'true');
        wrapper.appendChild(errorMsg);
      }
    }
  }
}

/**
 * Clear validation errors from a block item
 */
function clearBlockErrors(item: HTMLElement): void {
  item.classList.remove('block-item--invalid');
  item.dataset.blockValid = 'true';

  // Remove error badge
  item.querySelectorAll('[data-block-error-badge]').forEach((el) => el.remove());

  // Remove field error messages
  item.querySelectorAll('[data-block-field-error]').forEach((el) => el.remove());

  // Remove error styling from fields
  item.querySelectorAll('.border-red-500').forEach((el) => {
    el.classList.remove('border-red-500', 'focus:ring-red-500');
  });
}

/**
 * Mark required fields with visual indicators (asterisk on label).
 * Phase 7.2: Required field indicators for block instances.
 */
export function markRequiredFields(container: HTMLElement, requiredFields: string[]): void {
  for (const fieldName of requiredFields) {
    const field = container.querySelector<HTMLElement>(
      `[name="${fieldName}"], [data-block-field-name="${fieldName}"]`
    );
    if (!field) continue;

    field.setAttribute('data-block-required', 'true');

    const wrapper = field.closest('[data-component]');
    const label = wrapper?.querySelector('label') ?? field.closest('label');
    if (label && !label.querySelector('[data-required-indicator]')) {
      const indicator = document.createElement('span');
      indicator.className = 'block-required-indicator text-red-500 ml-0.5';
      indicator.textContent = ' *';
      indicator.setAttribute('data-required-indicator', 'true');
      indicator.setAttribute('aria-hidden', 'true');
      label.appendChild(indicator);
    }
  }
}

/**
 * Compare embedded blocks with legacy blocks to detect conflicts
 */
function detectBlockConflicts(embedded: any[], legacy: any[]): ConflictReport {
  const conflicts: BlockConflict[] = [];

  if (!Array.isArray(embedded) || !Array.isArray(legacy)) {
    return {
      hasConflicts: false,
      conflicts: [],
      embeddedCount: Array.isArray(embedded) ? embedded.length : 0,
      legacyCount: Array.isArray(legacy) ? legacy.length : 0,
    };
  }

  // Count mismatch is a conflict
  if (embedded.length !== legacy.length) {
    // Still compare what we can
  }

  const maxLen = Math.max(embedded.length, legacy.length);
  for (let i = 0; i < maxLen; i++) {
    const embBlock = embedded[i] || {};
    const legBlock = legacy[i] || {};
    const blockType = embBlock._type || legBlock._type || `block_${i}`;

    // Compare all fields
    const allKeys = new Set([...Object.keys(embBlock), ...Object.keys(legBlock)]);
    for (const key of allKeys) {
      if (key.startsWith('_')) continue; // Skip metadata fields for comparison
      const embVal = embBlock[key];
      const legVal = legBlock[key];

      if (!deepEqual(embVal, legVal)) {
        conflicts.push({
          blockIndex: i,
          blockType,
          field: key,
          embeddedValue: embVal,
          legacyValue: legVal,
        });
      }
    }
  }

  return {
    hasConflicts: conflicts.length > 0 || embedded.length !== legacy.length,
    conflicts,
    embeddedCount: embedded.length,
    legacyCount: legacy.length,
  };
}

/**
 * Deep equality check for conflict detection
 */
function deepEqual(a: any, b: any): boolean {
  if (a === b) return true;
  if (a == null || b == null) return a === b;
  if (typeof a !== typeof b) return false;

  if (Array.isArray(a) && Array.isArray(b)) {
    if (a.length !== b.length) return false;
    return a.every((val, idx) => deepEqual(val, b[idx]));
  }

  if (typeof a === 'object') {
    const keysA = Object.keys(a);
    const keysB = Object.keys(b);
    if (keysA.length !== keysB.length) return false;
    return keysA.every((key) => deepEqual(a[key], b[key]));
  }

  return false;
}

/**
 * Create conflict report UI element
 */
function createConflictReportUI(report: ConflictReport): HTMLElement {
  const container = document.createElement('div');
  container.className = 'block-conflict-report border border-amber-200 bg-amber-50 rounded-lg p-4 mb-4 dark:bg-amber-900/20 dark:border-amber-700';
  container.setAttribute('data-block-conflict-report', 'true');

  const header = document.createElement('div');
  header.className = 'flex items-center gap-2 mb-3';

  const icon = document.createElement('span');
  icon.className = 'text-amber-600 dark:text-amber-400';
  icon.innerHTML = `<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>`;

  const title = document.createElement('span');
  title.className = 'font-medium text-amber-800 dark:text-amber-200';
  title.textContent = 'Block Conflicts Detected';

  header.appendChild(icon);
  header.appendChild(title);
  container.appendChild(header);

  // Summary
  const summary = document.createElement('p');
  summary.className = 'text-sm text-amber-700 dark:text-amber-300 mb-3';
  summary.textContent = `Embedded blocks (${report.embeddedCount}) differ from legacy blocks (${report.legacyCount}). Embedded blocks are authoritative.`;
  container.appendChild(summary);

  if (report.conflicts.length > 0) {
    const details = document.createElement('details');
    details.className = 'text-sm';

    const summaryEl = document.createElement('summary');
    summaryEl.className = 'cursor-pointer text-amber-600 hover:text-amber-700 dark:text-amber-400 dark:hover:text-amber-300 font-medium';
    summaryEl.textContent = `View ${report.conflicts.length} field conflict${report.conflicts.length > 1 ? 's' : ''}`;
    details.appendChild(summaryEl);

    const list = document.createElement('ul');
    list.className = 'mt-2 space-y-1 pl-4';

    for (const conflict of report.conflicts.slice(0, 10)) {
      const item = document.createElement('li');
      item.className = 'text-amber-700 dark:text-amber-300';
      item.innerHTML = `<span class="font-mono text-xs">${conflict.blockType}[${conflict.blockIndex}].${conflict.field}</span>: <span class="text-green-600 dark:text-green-400">embedded</span> vs <span class="text-red-600 dark:text-red-400">legacy</span>`;
      list.appendChild(item);
    }

    if (report.conflicts.length > 10) {
      const more = document.createElement('li');
      more.className = 'text-amber-600 dark:text-amber-400 italic';
      more.textContent = `...and ${report.conflicts.length - 10} more`;
      list.appendChild(more);
    }

    details.appendChild(list);
    container.appendChild(details);
  }

  // Actions
  const actions = document.createElement('div');
  actions.className = 'mt-3 flex gap-2';

  const dismissBtn = document.createElement('button');
  dismissBtn.type = 'button';
  dismissBtn.className = 'text-xs px-3 py-1 rounded border border-amber-300 text-amber-700 hover:bg-amber-100 dark:border-amber-600 dark:text-amber-300 dark:hover:bg-amber-900/40';
  dismissBtn.textContent = 'Dismiss';
  dismissBtn.addEventListener('click', () => container.remove());

  actions.appendChild(dismissBtn);
  container.appendChild(actions);

  return container;
}

/**
 * Show conflict report in the block editor
 */
function showConflictReport(root: HTMLElement, report: ConflictReport): void {
  // Remove any existing report
  root.querySelector('[data-block-conflict-report]')?.remove();

  if (!report.hasConflicts) return;

  const reportUI = createConflictReportUI(report);
  const list = root.querySelector('[data-block-list]');
  if (list) {
    list.parentElement?.insertBefore(reportUI, list);
  } else {
    root.insertBefore(reportUI, root.firstChild);
  }
}

// =============================================================================
// DRAG & DROP HELPERS
// =============================================================================

/**
 * Create a drop indicator element
 */
function createDropIndicator(): HTMLElement {
  const indicator = document.createElement('div');
  indicator.className = 'block-drop-indicator';
  indicator.setAttribute('data-block-drop-indicator', 'true');
  indicator.setAttribute('aria-hidden', 'true');
  return indicator;
}

/**
 * Show drop indicator at a specific position
 */
function showDropIndicator(
  list: HTMLElement,
  target: HTMLElement | null,
  position: 'before' | 'after'
): HTMLElement {
  hideDropIndicators(list);
  const indicator = createDropIndicator();

  if (!target) {
    list.appendChild(indicator);
  } else if (position === 'before') {
    target.parentElement?.insertBefore(indicator, target);
  } else {
    target.parentElement?.insertBefore(indicator, target.nextSibling);
  }

  return indicator;
}

/**
 * Hide all drop indicators in the list
 */
function hideDropIndicators(list: HTMLElement): void {
  list.querySelectorAll('[data-block-drop-indicator]').forEach((el) => el.remove());
}

/**
 * Create a drag placeholder element
 */
function createDragPlaceholder(item: HTMLElement): HTMLElement {
  const placeholder = document.createElement('div');
  placeholder.className = 'block-drag-placeholder';
  placeholder.setAttribute('data-block-placeholder', 'true');
  placeholder.style.height = `${item.offsetHeight}px`;
  return placeholder;
}

/**
 * Get the block item at a specific Y coordinate
 */
function getBlockAtY(list: HTMLElement, y: number, exclude?: HTMLElement): { item: HTMLElement; position: 'before' | 'after' } | null {
  const items = Array.from(list.querySelectorAll<HTMLElement>('[data-block-item]'));
  for (const item of items) {
    if (item === exclude) continue;
    const rect = item.getBoundingClientRect();
    if (y >= rect.top && y <= rect.bottom) {
      const position = y < rect.top + rect.height / 2 ? 'before' : 'after';
      return { item, position };
    }
  }
  // Check if below all items
  if (items.length > 0) {
    const lastItem = items[items.length - 1];
    if (lastItem !== exclude) {
      const rect = lastItem.getBoundingClientRect();
      if (y > rect.bottom) {
        return { item: lastItem, position: 'after' };
      }
    }
  }
  return null;
}

/**
 * Animate reorder using FLIP technique
 */
function animateReorder(list: HTMLElement, movedItem: HTMLElement): void {
  const items = Array.from(list.querySelectorAll<HTMLElement>('[data-block-item]'));

  // Record initial positions
  const rects = new Map<HTMLElement, DOMRect>();
  items.forEach((item) => {
    rects.set(item, item.getBoundingClientRect());
  });

  // Force layout recalculation
  void list.offsetHeight;

  // Animate from old to new positions
  items.forEach((item) => {
    const oldRect = rects.get(item);
    if (!oldRect) return;

    const newRect = item.getBoundingClientRect();
    const deltaY = oldRect.top - newRect.top;

    if (Math.abs(deltaY) < 1) return;

    item.animate(
      [
        { transform: `translateY(${deltaY}px)` },
        { transform: 'translateY(0)' },
      ],
      {
        duration: 200,
        easing: 'ease-out',
      }
    );
  });

  // Special animation for the moved item
  movedItem.animate(
    [
      { transform: 'scale(1.02)', boxShadow: '0 4px 12px rgba(0, 0, 0, 0.15)' },
      { transform: 'scale(1)', boxShadow: 'none' },
    ],
    {
      duration: 200,
      easing: 'ease-out',
    }
  );
}

/**
 * Create live region for screen reader announcements
 */
function createLiveRegion(): HTMLElement {
  const existing = document.getElementById('block-editor-live-region');
  if (existing) return existing;

  const region = document.createElement('div');
  region.id = 'block-editor-live-region';
  region.setAttribute('aria-live', 'polite');
  region.setAttribute('aria-atomic', 'true');
  region.className = 'sr-only';
  region.style.cssText = 'position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0;';
  document.body.appendChild(region);
  return region;
}

/**
 * Announce a message to screen readers
 */
function announce(message: string): void {
  const region = createLiveRegion();
  region.textContent = '';
  // Force announcement by clearing and setting
  requestAnimationFrame(() => {
    region.textContent = message;
  });
}

/**
 * Get block position info for announcements
 */
function getBlockPositionInfo(list: HTMLElement, item: HTMLElement): { label: string; position: number; total: number } {
  const items = Array.from(list.querySelectorAll<HTMLElement>('[data-block-item]'));
  const position = items.indexOf(item) + 1;
  const total = items.length;
  const label = item.querySelector('[data-block-header] span')?.textContent || item.dataset.blockType || 'Block';
  return { label, position, total };
}

/**
 * Auto-scroll during drag when near edges
 */
function setupAutoScroll(
  list: HTMLElement,
  dragState: DragState,
  scrollThreshold: number = 50,
  scrollSpeed: number = 10
): void {
  const doScroll = () => {
    if (!dragState.dragging) {
      if (dragState.scrollInterval) {
        clearInterval(dragState.scrollInterval);
        dragState.scrollInterval = null;
      }
      return;
    }

    const listRect = list.getBoundingClientRect();
    const y = dragState.touchCurrentY;

    if (y < listRect.top + scrollThreshold) {
      // Scroll up
      list.scrollTop -= scrollSpeed;
    } else if (y > listRect.bottom - scrollThreshold) {
      // Scroll down
      list.scrollTop += scrollSpeed;
    }
  };

  if (!dragState.scrollInterval) {
    dragState.scrollInterval = window.setInterval(doScroll, 16);
  }
}

function ensureTypeField(item: HTMLElement, type: string): void {
  const inputs = item.querySelectorAll<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>('[name="_type"], [data-block-type-input]');
  if (inputs.length === 0) {
    const hidden = document.createElement('input');
    hidden.type = 'hidden';
    hidden.name = '_type';
    hidden.value = type;
    hidden.readOnly = true;
    hidden.disabled = true;
    hidden.setAttribute('data-block-type-input', 'true');
    hidden.setAttribute('data-block-ignore', 'true');
    item.appendChild(hidden);
    return;
  }
  inputs.forEach((input) => {
    input.setAttribute('data-block-type-input', 'true');
    input.setAttribute('data-block-ignore', 'true');
    input.disabled = true;
    if (input instanceof HTMLInputElement) {
      input.value = type;
      input.readOnly = true;
    } else if (input instanceof HTMLSelectElement) {
      Array.from(input.options).forEach((opt) => {
        opt.selected = opt.value === type;
      });
    } else {
      input.value = type;
      input.readOnly = true;
    }
    const wrapper = input.closest<HTMLElement>('[data-component]');
    if (wrapper) {
      wrapper.classList.add('hidden');
    }
  });
}

/**
 * Ensure _schema field exists on the block item. Like _type, it is part of the
 * block and not of the form around it.
 */
function ensureSchemaField(item: HTMLElement, schemaVersion: string): void {
  const inputs = item.querySelectorAll<HTMLInputElement>('[name="_schema"], [data-block-schema-input]');
  if (inputs.length === 0) {
    const hidden = document.createElement('input');
    hidden.type = 'hidden';
    hidden.name = '_schema';
    hidden.value = schemaVersion;
    hidden.disabled = true;
    hidden.setAttribute('data-block-schema-input', 'true');
    hidden.setAttribute('data-block-ignore', 'true');
    item.appendChild(hidden);
    return;
  }
  inputs.forEach((input) => {
    input.setAttribute('data-block-schema-input', 'true');
    input.setAttribute('data-block-ignore', 'true');
    input.value = schemaVersion;
    input.readOnly = true;
    input.disabled = true;
    const wrapper = input.closest<HTMLElement>('[data-component]');
    if (wrapper) {
      wrapper.classList.add('hidden');
    }
  });
}

export function initBlockEditor(root: HTMLElement): void {
  const elements = resolveElements(root);
  if (!elements) return;
  const config = resolveConfig(root);
  const templates = syncTemplateRegistry(root, config);
  const baseName = root.dataset.blockField || elements.output.name;
  const sortableHint = parseBoolean(root.dataset.blockSortable);
  const sortable = config.sortable ?? sortableHint ?? false;
  const allowDrag = config.allowDrag ?? sortable;
  const addLabel = config.addLabel || elements.addButton?.dataset.blockAddLabel || 'Add block';
  const emptyLabel = config.emptyLabel || elements.emptyState?.dataset.blockEmptyLabel || 'No blocks added yet.';
  const validateOnInput = config.validateOnInput ?? true;

  if (elements.addButton) {
    elements.addButton.textContent = addLabel;
  }
  if (elements.emptyState) {
    elements.emptyState.textContent = emptyLabel;
  }

  const list = elements.list;
  const output = elements.output;

  // Entries that are saved as they are, because no template covers them.
  const keptEntries = new WeakMap<HTMLElement, any>();

  // Without a block, a stored value that is no list of blocks stays as it is.
  const storedValue = parseJSONValue<unknown>(output.value, output.value.trim() || []);
  const emptyValue = storedValue === null || Array.isArray(storedValue) ? '[]' : output.value;

  const syncOutput = () => {
    const items = Array.from(list.querySelectorAll<HTMLElement>('[data-block-item]'));
    let hasValidationErrors = false;

    const payload = items.map((item) => {
      if (keptEntries.has(item)) return keptEntries.get(item);
      const data = collectBlockData(item);
      const blockType = item.dataset.blockType || data._type || '';
      if (blockType) data._type = blockType;

      // Add _schema version from template or item
      const schemaVersion = item.dataset.blockSchema || data._schema;
      if (schemaVersion) {
        data._schema = schemaVersion;
      } else {
        const template = findTemplate(templates, blockType);
        if (template?.schemaVersion) {
          data._schema = template.schemaVersion;
        }
      }

      // Validate block if enabled
      if (validateOnInput) {
        const template = findTemplate(templates, blockType);
        if (template) {
          const errors = validateBlock(item, template);
          showBlockErrors(item, errors);
          if (errors.length > 0) {
            hasValidationErrors = true;
          }
        }
      }

      return data;
    });
    output.value = items.length > 0 ? JSON.stringify(payload) : emptyValue;

    // Update root element validation state
    root.dataset.blockEditorValid = hasValidationErrors ? 'false' : 'true';
  };

  const updateNames = () => {
    const items = Array.from(list.querySelectorAll<HTMLElement>('[data-block-item]'));
    // A radio button switches others off that have its new name at that moment.
    const chosen = list.querySelectorAll<HTMLInputElement>('input[type="radio"]:checked');
    items.forEach((item, index) => {
      numberRows(item);
      item.querySelectorAll<FieldElement>('input, select, textarea').forEach((field) => {
        const original = field.matches(IGNORED_FIELDS) ? null : fieldName(field);
        if (!original) return;
        field.setAttribute('data-block-field-name', original);
        field.name = buildInputName(baseName, index, original);
      });
    });
    chosen.forEach((radio) => { radio.checked = true; });
  };

  const updateEmptyState = () => {
    if (!elements.emptyState) return;
    const hasItems = list.querySelector('[data-block-item]');
    elements.emptyState.classList.toggle('hidden', Boolean(hasItems));
  };

  const syncAll = () => {
    updateNames();
    syncOutput();
    updateEmptyState();
  };

  const form = root.closest('form');
  if (form) {
    form.addEventListener('submit', () => {
      syncOutput();
    });
  }

  const createBlockItem = (template: BlockTemplate, values?: Record<string, any>) => {
    const resolvedSchema = resolveSchemaVersion(template, values, config.schemaVersionPattern);
    const type = typeof values?._type === 'string' ? values._type : template.type;

    const wrapper = document.createElement('div');
    wrapper.className = 'border border-gray-200 rounded-lg bg-white shadow-sm dark:bg-slate-900 dark:border-gray-700';
    wrapper.setAttribute('data-block-item', 'true');
    wrapper.dataset.blockType = type;
    if (sortable) {
      wrapper.setAttribute('draggable', 'true');
    }

    const header = document.createElement('div');
    header.className = 'flex flex-wrap items-center justify-between gap-2 p-3 border-b border-gray-200 dark:border-gray-700';
    header.setAttribute('data-block-header', 'true');

    const titleWrap = document.createElement('div');
    titleWrap.className = 'flex items-center gap-2 text-sm font-medium text-gray-900 dark:text-white';

    const icon = document.createElement('span');
    icon.className = 'inline-flex items-center justify-center h-6 min-w-[1.5rem] px-2 text-xs font-semibold uppercase rounded-full bg-gray-100 text-gray-700 dark:bg-slate-800 dark:text-slate-200';
    icon.textContent = template.icon || template.label.slice(0, 1).toUpperCase();

    const label = document.createElement('span');
    label.textContent = template.label;

    const typeBadge = document.createElement('span');
    typeBadge.className = 'text-xs text-gray-500 dark:text-gray-400';
    typeBadge.textContent = template.type;

    // Schema version badge (Phase 7.1)
    const schemaBadge = document.createElement('span');
    schemaBadge.className = 'block-schema-badge inline-flex items-center text-xs font-mono text-blue-600 bg-blue-50 px-1.5 py-0.5 rounded dark:bg-blue-900/20 dark:text-blue-400';
    schemaBadge.textContent = resolvedSchema;
    schemaBadge.setAttribute('data-block-schema-badge', 'true');

    titleWrap.appendChild(icon);
    titleWrap.appendChild(label);
    titleWrap.appendChild(typeBadge);
    titleWrap.appendChild(schemaBadge);

    const actions = document.createElement('div');
    actions.className = 'flex items-center gap-2';

    if (sortable) {
      const moveUp = document.createElement('button');
      moveUp.type = 'button';
      moveUp.className = 'text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white';
      moveUp.textContent = 'Up';
      moveUp.setAttribute('data-block-move-up', 'true');

      const moveDown = document.createElement('button');
      moveDown.type = 'button';
      moveDown.className = 'text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white';
      moveDown.textContent = 'Down';
      moveDown.setAttribute('data-block-move-down', 'true');

      actions.appendChild(moveUp);
      actions.appendChild(moveDown);
    }

    const collapseBtn = document.createElement('button');
    collapseBtn.type = 'button';
    collapseBtn.className = 'text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white';
    collapseBtn.textContent = 'Collapse';
    collapseBtn.setAttribute('data-block-collapse', 'true');

    const removeBtn = document.createElement('button');
    removeBtn.type = 'button';
    removeBtn.className = 'text-xs text-red-600 hover:text-red-700';
    removeBtn.textContent = 'Remove';
    removeBtn.setAttribute('data-block-remove', 'true');

    actions.appendChild(collapseBtn);
    actions.appendChild(removeBtn);

    if (sortable) {
      const dragHandle = document.createElement('span');
      dragHandle.className = 'text-xs text-gray-400 cursor-move';
      dragHandle.textContent = 'Drag';
      dragHandle.setAttribute('data-block-drag-handle', 'true');
      actions.appendChild(dragHandle);
    }

    header.appendChild(titleWrap);
    header.appendChild(actions);

    const body = document.createElement('div');
    body.className = 'p-4 space-y-4';
    body.setAttribute('data-block-body', 'true');

    body.appendChild(copyTemplate(template.template));

    wrapper.appendChild(header);
    wrapper.appendChild(body);

    ensureTypeField(wrapper, type);
    ensureSchemaField(wrapper, resolvedSchema);
    wrapper.dataset.blockSchema = resolvedSchema;

    if (values) fillFields(wrapper, values);

    // Mark required fields with visual indicators (Phase 7.2)
    const requiredFields = template.requiredFields || [];
    if (requiredFields.length > 0) {
      markRequiredFields(body, requiredFields);
    }

    const shouldCollapse = template.collapsed ?? false;
    if (shouldCollapse) {
      body.classList.add('hidden');
      wrapper.dataset.blockCollapsed = 'true';
      collapseBtn.textContent = 'Expand';
    }

    return wrapper;
  };

  const addBlock = (type: string, values?: Record<string, any>) => {
    const template = findTemplate(templates, type);
    if (!template) return;
    const item = createBlockItem(template, values);
    list.appendChild(item);
    syncAll();
  };
  startedEditors.set(root, addBlock);

  const keepEntry = (type: string, entry: any) => {
    const item = createBlockItem(unknownTemplate(type), entry);
    if (!entry._schema) item.querySelector('[data-block-schema-badge]')?.remove();
    keptEntries.set(item, entry);
    list.appendChild(item);
    syncAll();
  };

  const addButton = elements.addButton;
  const addSelect = elements.addSelect;
  if (addButton && addSelect) {
    addButton.addEventListener('click', () => {
      const type = addSelect.value.trim();
      if (type) {
        addBlock(type);
        addSelect.value = '';
      }
    });
  }

  root.addEventListener('click', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement)) return;
    const item = target.closest<HTMLElement>('[data-block-item]');
    if (!item) return;
    const rowButton = target.closest<HTMLElement>('[data-formgen-array-action]');
    if (rowButton) {
      changeRows(rowButton);
      syncAll();
      return;
    }
    if (target.closest('[data-block-remove]')) {
      item.remove();
      syncAll();
      return;
    }
    if (target.closest('[data-block-collapse]')) {
      const body = item.querySelector<HTMLElement>('[data-block-body]');
      if (body) {
        const isCollapsed = body.classList.toggle('hidden');
        item.dataset.blockCollapsed = isCollapsed ? 'true' : 'false';
        const button = target.closest<HTMLButtonElement>('[data-block-collapse]');
        if (button) button.textContent = isCollapsed ? 'Expand' : 'Collapse';
      }
      return;
    }
    if (target.closest('[data-block-move-up]')) {
      const prev = item.previousElementSibling;
      if (prev) list.insertBefore(item, prev);
      syncAll();
      return;
    }
    if (target.closest('[data-block-move-down]')) {
      const next = item.nextElementSibling;
      if (next) list.insertBefore(next, item);
      syncAll();
      return;
    }
  });

  root.addEventListener('input', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement) || !target.closest('[data-block-item]')) return;
    syncAll();
  });
  root.addEventListener('change', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement) || !target.closest('[data-block-item]')) return;
    syncAll();
  });
  // A browser cannot show its message on a field of a collapsed block.
  root.addEventListener('invalid', (event) => {
    const item = (event.target as HTMLElement).closest('[data-block-collapsed="true"]');
    item?.querySelector<HTMLElement>('[data-block-collapse]')?.click();
  }, true);

  // =============================================================================
  // DRAG & DROP IMPLEMENTATION
  // =============================================================================
  if (sortable && allowDrag) {
    const dragFromHeader = config.dragFromHeader ?? true;
    const enableTouch = config.enableTouch ?? true;
    const enableAnimations = config.enableAnimations ?? true;
    const enableCrossEditor = config.enableCrossEditor ?? false;

    const dragState: DragState = {
      dragging: null,
      placeholder: null,
      touchStartY: 0,
      touchCurrentY: 0,
      scrollInterval: null,
      originalIndex: -1,
    };

    // Helper to check if drag should start
    const canStartDrag = (target: HTMLElement): boolean => {
      // Always allow from drag handle
      if (target.closest('[data-block-drag-handle]')) return true;
      // Allow from header if configured
      if (dragFromHeader && target.closest('[data-block-header]')) {
        // But not from buttons or inputs
        if (target.closest('button, input, select, textarea')) return false;
        return true;
      }
      return false;
    };

    // Get original index before drag
    const getItemIndex = (item: HTMLElement): number => {
      const items = Array.from(list.querySelectorAll<HTMLElement>('[data-block-item]'));
      return items.indexOf(item);
    };

    // HTML5 Drag Events
    list.addEventListener('dragstart', (event) => {
      const target = event.target;
      if (!(target instanceof HTMLElement)) return;

      if (!canStartDrag(target)) {
        event.preventDefault();
        return;
      }

      const item = target.closest<HTMLElement>('[data-block-item]');
      if (!item) return;

      dragState.dragging = item;
      dragState.originalIndex = getItemIndex(item);

      item.classList.add('block-item--dragging');

      // Set drag data for cross-editor support
      if (event.dataTransfer) {
        event.dataTransfer.effectAllowed = 'move';
        event.dataTransfer.setData('text/plain', 'block');

        if (enableCrossEditor) {
          const blockData = keptEntries.get(item) ?? {
            ...collectBlockData(item),
            _type: item.dataset.blockType || '',
            _schema: item.dataset.blockSchema || '',
          };
          event.dataTransfer.setData('application/x-block', JSON.stringify(blockData));
        }

        // Create custom drag image
        const dragImage = item.cloneNode(true) as HTMLElement;
        dragImage.style.cssText = 'position: absolute; top: -9999px; left: -9999px; opacity: 0.8; transform: rotate(2deg);';
        document.body.appendChild(dragImage);
        event.dataTransfer.setDragImage(dragImage, 20, 20);
        requestAnimationFrame(() => dragImage.remove());
      }

      const info = getBlockPositionInfo(list, item);
      announce(`Dragging ${info.label} from position ${info.position} of ${info.total}. Use arrow keys to move.`);
    });

    list.addEventListener('dragover', (event) => {
      event.preventDefault();
      if (event.dataTransfer) {
        event.dataTransfer.dropEffect = 'move';
      }

      const y = event.clientY;
      const result = getBlockAtY(list, y, dragState.dragging || undefined);

      if (result) {
        showDropIndicator(list, result.item, result.position);
      } else {
        hideDropIndicators(list);
      }
    });

    list.addEventListener('dragenter', (event) => {
      event.preventDefault();
    });

    list.addEventListener('dragleave', (event) => {
      // Only hide if leaving the list entirely
      const relatedTarget = event.relatedTarget as HTMLElement | null;
      if (!relatedTarget || !list.contains(relatedTarget)) {
        hideDropIndicators(list);
      }
    });

    list.addEventListener('drop', (event) => {
      event.preventDefault();
      hideDropIndicators(list);

      const y = event.clientY;
      const result = getBlockAtY(list, y, dragState.dragging || undefined);

      // Handle cross-editor drop
      if (!dragState.dragging && enableCrossEditor && event.dataTransfer) {
        const blockDataStr = event.dataTransfer.getData('application/x-block');
        if (blockDataStr) {
          try {
            const blockData = JSON.parse(blockDataStr);
            const type = blockData._type;
            const template = type && findTemplate(templates, type);
            if (template) {
              const newItem = createBlockItem(template, forgetHidden(blockData));
              if (result) {
                if (result.position === 'before') {
                  list.insertBefore(newItem, result.item);
                } else {
                  list.insertBefore(newItem, result.item.nextSibling);
                }
              } else {
                list.appendChild(newItem);
              }
              syncAll();
              announce(`Block ${type} added from another editor`);
            }
          } catch {
            // Ignore invalid data
          }
        }
        return;
      }

      if (!dragState.dragging) return;

      if (result) {
        if (result.position === 'before') {
          list.insertBefore(dragState.dragging, result.item);
        } else {
          list.insertBefore(dragState.dragging, result.item.nextSibling);
        }
      }

      if (enableAnimations) {
        animateReorder(list, dragState.dragging);
      }

      const newIndex = getItemIndex(dragState.dragging);
      if (newIndex !== dragState.originalIndex) {
        const info = getBlockPositionInfo(list, dragState.dragging);
        announce(`${info.label} moved to position ${info.position} of ${info.total}`);
      }
    });

    list.addEventListener('dragend', () => {
      hideDropIndicators(list);

      if (dragState.dragging) {
        dragState.dragging.classList.remove('block-item--dragging');
        dragState.dragging = null;
      }

      dragState.originalIndex = -1;
      syncAll();
    });

    // =============================================================================
    // TOUCH SUPPORT
    // =============================================================================
    if (enableTouch) {
      let touchItem: HTMLElement | null = null;
      let touchClone: HTMLElement | null = null;
      let touchStarted = false;
      const TOUCH_THRESHOLD = 10; // Minimum movement before drag starts

      list.addEventListener('touchstart', (event) => {
        const touch = event.touches[0];
        const target = touch.target as HTMLElement;

        if (!canStartDrag(target)) return;

        const item = target.closest<HTMLElement>('[data-block-item]');
        if (!item) return;

        dragState.touchStartY = touch.clientY;
        dragState.touchCurrentY = touch.clientY;
        touchItem = item;
        touchStarted = false;
      }, { passive: true });

      list.addEventListener('touchmove', (event) => {
        if (!touchItem) return;

        const touch = event.touches[0];
        dragState.touchCurrentY = touch.clientY;

        // Check if we've moved enough to start dragging
        if (!touchStarted) {
          const delta = Math.abs(touch.clientY - dragState.touchStartY);
          if (delta < TOUCH_THRESHOLD) return;
          touchStarted = true;

          // Create visual clone for dragging
          touchClone = touchItem.cloneNode(true) as HTMLElement;
          touchClone.className = 'block-item--touch-dragging';
          touchClone.style.cssText = `
            position: fixed;
            left: 0;
            right: 0;
            margin: 0 16px;
            z-index: 9999;
            pointer-events: none;
            opacity: 0.9;
            box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
            transform: scale(1.02);
          `;
          document.body.appendChild(touchClone);

          // Mark original as placeholder
          touchItem.classList.add('block-item--placeholder');
          dragState.dragging = touchItem;
          dragState.originalIndex = getItemIndex(touchItem);

          const info = getBlockPositionInfo(list, touchItem);
          announce(`Dragging ${info.label}. Move finger to reposition.`);
        }

        event.preventDefault();

        // Position clone at touch point
        if (touchClone) {
          touchClone.style.top = `${touch.clientY - touchClone.offsetHeight / 2}px`;
        }

        // Find drop target and show indicator
        const result = getBlockAtY(list, touch.clientY, touchItem || undefined);
        if (result) {
          showDropIndicator(list, result.item, result.position);
        } else {
          hideDropIndicators(list);
        }

        // Auto-scroll
        setupAutoScroll(list, dragState);
      }, { passive: false });

      list.addEventListener('touchend', () => {
        if (dragState.scrollInterval) {
          clearInterval(dragState.scrollInterval);
          dragState.scrollInterval = null;
        }

        hideDropIndicators(list);

        if (touchClone) {
          touchClone.remove();
          touchClone = null;
        }

        if (touchItem && touchStarted) {
          touchItem.classList.remove('block-item--placeholder');

          // Find final position
          const result = getBlockAtY(list, dragState.touchCurrentY, touchItem);
          if (result) {
            if (result.position === 'before') {
              list.insertBefore(touchItem, result.item);
            } else {
              list.insertBefore(touchItem, result.item.nextSibling);
            }
          }

          if (enableAnimations) {
            animateReorder(list, touchItem);
          }

          const newIndex = getItemIndex(touchItem);
          if (newIndex !== dragState.originalIndex) {
            const info = getBlockPositionInfo(list, touchItem);
            announce(`${info.label} moved to position ${info.position} of ${info.total}`);
          }

          syncAll();
        }

        touchItem = null;
        touchStarted = false;
        dragState.dragging = null;
        dragState.originalIndex = -1;
      });

      list.addEventListener('touchcancel', () => {
        if (dragState.scrollInterval) {
          clearInterval(dragState.scrollInterval);
          dragState.scrollInterval = null;
        }

        hideDropIndicators(list);

        if (touchClone) {
          touchClone.remove();
          touchClone = null;
        }

        if (touchItem) {
          touchItem.classList.remove('block-item--placeholder');
        }

        touchItem = null;
        touchStarted = false;
        dragState.dragging = null;
        dragState.originalIndex = -1;
      });
    }
  }

  if (elements.addSelect) {
    const placeholder = document.createElement('option');
    placeholder.value = '';
    placeholder.textContent = 'Select block type';
    elements.addSelect.appendChild(placeholder);
    templates.forEach((template) => {
      const option = document.createElement('option');
      option.value = template.type;
      option.textContent = template.label;
      elements.addSelect?.appendChild(option);
    });
    elements.addSelect.value = '';
  }

  // Keyboard accessibility
  root.addEventListener('keydown', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement)) return;
    const item = target.closest<HTMLElement>('[data-block-item]');
    if (!item) return;

    const isHeader = target.closest('[data-block-header]');
    if (!isHeader) return;

    switch (event.key) {
      case 'Delete':
      case 'Backspace':
        if (event.shiftKey) {
          event.preventDefault();
          item.remove();
          syncAll();
          // Focus next or previous item
          const next = list.querySelector<HTMLElement>('[data-block-item] [data-block-header]');
          next?.focus();
        }
        break;
      case 'ArrowUp':
        if (event.altKey && sortable) {
          event.preventDefault();
          const prev = item.previousElementSibling;
          if (prev) {
            list.insertBefore(item, prev);
            syncAll();
            (item.querySelector('[data-block-header]') as HTMLElement)?.focus();
            const info = getBlockPositionInfo(list, item);
            announce(`${info.label} moved to position ${info.position} of ${info.total}`);
          } else {
            announce('Already at the top');
          }
        } else if (!event.altKey) {
          event.preventDefault();
          const prevItem = item.previousElementSibling as HTMLElement;
          const prevHeader = prevItem?.querySelector<HTMLElement>('[data-block-header]');
          if (prevHeader) {
            prevHeader.focus();
          } else {
            announce('At the first block');
          }
        }
        break;
      case 'ArrowDown':
        if (event.altKey && sortable) {
          event.preventDefault();
          const next = item.nextElementSibling;
          if (next) {
            list.insertBefore(next, item);
            syncAll();
            (item.querySelector('[data-block-header]') as HTMLElement)?.focus();
            const info = getBlockPositionInfo(list, item);
            announce(`${info.label} moved to position ${info.position} of ${info.total}`);
          } else {
            announce('Already at the bottom');
          }
        } else if (!event.altKey) {
          event.preventDefault();
          const nextItem = item.nextElementSibling as HTMLElement;
          const nextHeader = nextItem?.querySelector<HTMLElement>('[data-block-header]');
          if (nextHeader) {
            nextHeader.focus();
          } else {
            announce('At the last block');
          }
        }
        break;
      case 'Enter':
      case ' ':
        if (target.matches('[data-block-collapse]')) {
          event.preventDefault();
          target.click();
        } else if (target.matches('[data-block-remove]')) {
          event.preventDefault();
          target.click();
        } else if (target.matches('[data-block-move-up]')) {
          event.preventDefault();
          target.click();
        } else if (target.matches('[data-block-move-down]')) {
          event.preventDefault();
          target.click();
        } else if (isHeader && !target.matches('button')) {
          // Toggle collapse when pressing Enter on header
          event.preventDefault();
          const collapseBtn = item.querySelector<HTMLButtonElement>('[data-block-collapse]');
          collapseBtn?.click();
        }
        break;
      case 'Escape':
        // Collapse the block
        const body = item.querySelector<HTMLElement>('[data-block-body]');
        if (body && !body.classList.contains('hidden')) {
          event.preventDefault();
          body.classList.add('hidden');
          item.dataset.blockCollapsed = 'true';
          const collapseBtn = item.querySelector<HTMLButtonElement>('[data-block-collapse]');
          if (collapseBtn) collapseBtn.textContent = 'Expand';
        }
        break;
    }
  });

  // Make block headers focusable for keyboard navigation
  const makeHeadersFocusable = () => {
    list.querySelectorAll<HTMLElement>('[data-block-header]').forEach((header) => {
      if (!header.hasAttribute('tabindex')) {
        header.setAttribute('tabindex', '0');
        header.setAttribute('role', 'button');
        header.setAttribute('aria-label', 'Block header - Press Enter to collapse/expand, Shift+Delete to remove');
      }
    });
  };

  // Observe for new blocks to make their headers focusable and start their JSON
  // editors. go-formgen starts only the editors that a page contains when it loads.
  const observer = new MutationObserver(() => {
    makeHeadersFocusable();
    (window as any).FormgenBehaviors?.initJSONEditors?.();
  });
  observer.observe(list, { childList: true, subtree: true });

  const embeddedBlocks = parseJSONArray<any>(output.value, []);
  embeddedBlocks.forEach((entry) => {
    if (entry === null) return;
    const type = typeof entry._type === 'string' ? entry._type : '';
    if (findTemplate(templates, type)) {
      addBlock(type, entry);
    } else {
      keepEntry(type, entry);
    }
  });

  // Conflict detection
  const showConflicts = config.showConflicts ?? true;
  if (showConflicts && config.legacyBlocks && Array.isArray(config.legacyBlocks)) {
    const report = detectBlockConflicts(embeddedBlocks, config.legacyBlocks);
    if (report.hasConflicts) {
      showConflictReport(root, report);
    }
  }

  // Also check for legacy blocks from data attribute
  const legacyBlocksAttr = root.dataset.blockLegacy;
  if (showConflicts && legacyBlocksAttr) {
    const legacyBlocks = parseJSONArray<any>(legacyBlocksAttr, []);
    if (legacyBlocks.length > 0) {
      const report = detectBlockConflicts(embeddedBlocks, legacyBlocks);
      if (report.hasConflicts) {
        showConflictReport(root, report);
      }
    }
  }

  syncAll();
}

/**
 * Dynamically register a block template on a block editor root element.
 * Call this before `initBlockEditor(root)` to make the template available,
 * or after if `collectTemplates` is re-invoked (it always queries live DOM).
 */
export function registerBlockTemplate(root: HTMLElement, meta: {
  type: string;
  label: string;
  icon?: string;
  schemaVersion?: string;
  requiredFields?: string[];
  html: string;
}): void {
  const tpl = document.createElement('template');
  tpl.setAttribute('data-block-template', '');
  tpl.dataset.blockType = meta.type;
  tpl.dataset.blockLabel = meta.label;
  if (meta.icon) {
    tpl.dataset.blockIcon = meta.icon;
  }
  if (meta.schemaVersion) {
    tpl.dataset.blockSchemaVersion = meta.schemaVersion;
  }
  if (meta.requiredFields && meta.requiredFields.length > 0) {
    tpl.dataset.blockRequiredFields = meta.requiredFields.join(',');
  }
  tpl.innerHTML = meta.html;
  root.appendChild(tpl);
}

export function refreshBlockTemplateRegistry(root: HTMLElement): void {
  if (!root) return;
  const config = resolveConfig(root);
  syncTemplateRegistry(root, config);
}

/** Adds an empty block of a registered type to an editor that has started. */
export function addEditorBlock(root: HTMLElement, type: string): void {
  startedEditors.get(root)?.(type);
}

export function initBlockEditors(scope: ParentNode = document): void {
  const roots = Array.from(scope.querySelectorAll<HTMLElement>('[data-component="block"], [data-block-editor]'));
  roots
    // go-formgen wraps each editor in an element with the name of its component.
    .filter((root) => !root.querySelector('[data-block-editor]') && !startedEditors.has(root))
    .filter((root) => root.dataset.blockLibraryPicker !== 'true' && root.dataset.blockInit !== 'manual')
    .forEach((root) => initBlockEditor(root));
}

onReady(() => initBlockEditors());
