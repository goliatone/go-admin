/**
 * Starts the editor for rich text in forms and blocks.
 *
 * go-formgen draws a hidden text area for such a field and has the editor in its page
 * script. Nothing there starts it, so people would only see the label.
 *
 * The editor knows little more than what its buttons offer. With the first change, it
 * drops the rest of the stored text. A text that would lose something, such as a
 * picture or a table, therefore opens as HTML.
 */

import { createLogger } from '../shared/logger.js';

const log = createLogger('RichText');

type Theme = Record<'wrapper' | 'editor' | 'content' | 'toolbar', string[]>;

/** What is used here of go-formgen's page script and its editor. */
interface PageScript {
  getThemeClasses: () => { wysiwyg: Theme };
  renderWysiwyg: (field: HTMLTextAreaElement, theme: Theme) => { tiptap: Editor; editor: HTMLElement };
}

interface Editor {
  view: { dom: HTMLElement };
  isEmpty: boolean;
  getHTML: () => string;
  setEditable: (editable: boolean, emitUpdate: boolean) => void;
  destroy: () => void;
}

const FIELDS = 'textarea[data-fg-component="wysiwyg"]:not([data-wysiwyg-initialized])';
const BOX = '.wysiwyg-editor';

// The look of the other text areas in a form.
const SOURCE_CLASSES = 'py-3 px-4 block w-full border border-gray-200 rounded-lg font-mono text-sm focus:border-blue-500 focus:ring-blue-500 disabled:opacity-50 disabled:pointer-events-none dark:bg-slate-900 dark:text-gray-400 dark:border-gray-700';
const SOURCE_NOTE = 'Shown as HTML. The editor would lose parts of this text, such as line breaks, pictures or tables.';

/** Formats of a text, by the names that the editor gives them. */
const FORMATS: Record<string, string> = { a: 'a', b: 'strong', strong: 'strong', i: 'em', em: 'em', s: 's', strike: 's', del: 's', u: 'u', code: 'code' };

/** What the editor puts around text that stands right in its container, as in <li>text</li>. */
const IMPLIED: Record<string, string> = { li: 'p', blockquote: 'p', pre: 'code' };

/** Reads HTML without loading its pictures or running its scripts. */
function parse(html: string): HTMLTemplateElement {
  const template = document.createElement('template');
  template.innerHTML = html;
  return template;
}

/**
 * Describes a text as its readers see it. Two texts with the same outline differ only
 * in the way their HTML is written.
 */
function outline(html: string): string {
  const { content } = parse(html);
  let out = '';
  let format = '';
  let space = '';
  let started = false;

  const addBreak = (tag = ''): void => {
    out += `\n${tag}\n`;
    format = '';
    space = '';
    started = false;
  };
  const addText = (words: string, formats: string[]): void => {
    const next = Array.from(new Set(formats)).sort().join(' ');
    // Browsers show white space only between words.
    if (started) out += space;
    if (next !== format) out += `{${next}}`;
    out += words;
    format = next;
    space = '';
    started = true;
  };
  const visit = (parent: Node, formats: string[], inCode: boolean): void => {
    parent.childNodes.forEach((node) => {
      if (node instanceof Text) {
        if (inCode) {
          addText(node.data.replace(/\n/g, '\\n'), formats);
          return;
        }
        (node.data.match(/[ \t\r\n\f]+|[^ \t\r\n\f]+/g) ?? []).forEach((part) => {
          if (!/^[ \t\r\n\f]/.test(part)) addText(part, formats);
          // The lines of a text without paragraphs can be meant, as in Markdown.
          else space ||= parent === content && part.includes('\n') ? '\\n' : ' ';
        });
        return;
      }
      if (!(node instanceof Element)) {
        addBreak(`<!--${node.nodeValue ?? ''}-->`);
        return;
      }
      const name = node.localName;
      const attributes = Array.from(node.attributes, (attribute) => ` ${attribute.name}="${attribute.value}"`).sort().join('');
      const isEmpty = !node.childElementCount && !node.textContent?.trim();
      if (name === 'br') {
        addText(`<br${attributes}>`, formats);
        started = false;
        return;
      }
      if (FORMATS[name] && !inCode) {
        // An empty link can be a place to jump to.
        if (isEmpty && attributes) addText(`<${name}${attributes}>`, formats);
        visit(node, [...formats, FORMATS[name] + attributes], false);
        return;
      }
      const isImplied = !attributes && (name === 'p' || (name === 'code' && inCode));
      addBreak(isImplied ? '' : `<${name}${attributes}>`);
      if (name === 'p' && isEmpty) out += '<p>';
      visit(node, formats, inCode || name === 'pre');
      addBreak(isImplied ? '' : `</${name}>`);
    });
  };
  visit(content, [], false);
  return out.replace(/\n+/g, '\n').trim();
}

// The editor gives every link a class, a target and a rel. A mark in the class tells
// which links were there before, and this is what they had.
const LINK_ATTRIBUTES = ['class', 'target', 'rel'];
const LINK_MARK = 'stored-link-';
const storedLinks = new Map<string, (string | null)[]>();
const page = Math.random().toString(36).slice(2);

/** Returns a text as the editor gets it, and what turns the HTML of the editor into the text to store. */
function prepare(stored: string): { html: string; read: (html: string) => string } {
  const before = parse(stored);
  const { content } = before;
  const bare = Object.entries(IMPLIED).filter(([outer, inner]) => content.querySelector(outer) && !content.querySelector(`${outer} > ${inner}`));
  const isLine = stored.trim() !== '' && Array.from(content.children).every((child) => FORMATS[child.localName] || child.localName === 'br');

  content.querySelectorAll('a').forEach((link) => {
    const mark = `${LINK_MARK}${page}-${storedLinks.size}`;
    storedLinks.set(mark, LINK_ATTRIBUTES.map((name) => link.getAttribute(name)));
    link.className = mark;
  });
  // The editor would join words that only a line break in the HTML keeps apart.
  const texts = document.createTreeWalker(content, NodeFilter.SHOW_TEXT);
  while (texts.nextNode()) {
    const text = texts.currentNode as Text;
    if (!text.parentElement?.closest('pre')) text.data = text.data.replace(/[ \t\r\n\f]+/g, ' ');
  }

  const unwrap = (element: Element): void => element.replaceWith(...Array.from(element.childNodes));
  const read = (html: string): string => {
    const after = parse(html);
    after.content.querySelectorAll(`a[class*="${LINK_MARK}"]`).forEach((link) => {
      const mark = Array.from(link.classList).find((name) => name.startsWith(LINK_MARK)) ?? '';
      link.classList.remove(mark);
      if (!link.classList.length) link.removeAttribute('class');
      // A link that was copied from another page has a mark that nobody knows here.
      storedLinks.get(mark)?.forEach((value, i) => {
        if (value === null) link.removeAttribute(LINK_ATTRIBUTES[i]);
        else link.setAttribute(LINK_ATTRIBUTES[i], value);
      });
    });
    bare.forEach(([outer, inner]) => after.content.querySelectorAll(`${outer} > ${inner}:only-of-type`).forEach((element) => {
      // Browsers leave out a line break right after <pre>.
      if (!element.textContent?.startsWith('\n')) unwrap(element);
    }));
    const [first, ...others] = Array.from(after.content.children);
    if (isLine && first?.localName === 'p' && others.length === 0) unwrap(first);
    return after.innerHTML;
  };
  return { html: before.innerHTML, read };
}

/** Shows the text area itself, with the HTML of the text. */
function showSource(field: HTMLTextAreaElement, reason = ''): void {
  field.parentElement?.querySelector(BOX)?.remove();
  field.classList.remove('sr-only');
  field.classList.add(...SOURCE_CLASSES.split(' '));
  field.removeAttribute('aria-hidden');
  field.rows = 10;
  if (!reason) return;
  const note = document.createElement('p');
  note.id = `${field.id}-note`;
  note.className = 'mt-2 text-sm text-gray-500';
  note.textContent = reason;
  field.after(note);
  field.setAttribute('aria-describedby', `${field.getAttribute('aria-describedby') ?? ''} ${note.id}`.trim());
}

function openEditor(field: HTMLTextAreaElement, script: PageScript): void {
  const { value: stored, disabled, readOnly } = field;
  const isLocked = readOnly || field.matches(':disabled');
  const text = prepare(stored);
  // In copies of a block or a row, both IDs have a number at their end.
  const box = field.parentElement?.querySelector(BOX);
  if (box) box.id = `${field.id}-editor`;

  const theme = script.getThemeClasses().wysiwyg;
  let started: ReturnType<PageScript['renderWysiwyg']>;
  try {
    // With a locked field, the editor would report a change and send its own HTML.
    Object.assign(field, { value: text.html, disabled: false, readOnly: false });
    // The stylesheet of go-admin has other dark colors than go-formgen.
    started = script.renderWysiwyg(field, {
      wrapper: theme.wrapper,
      editor: [...theme.editor, 'dark:border-gray-700'],
      content: ['prose', 'prose-sm', 'dark:prose-invert', ...theme.content, 'dark:text-gray-300'],
      toolbar: [...theme.toolbar, 'flex-wrap', 'dark:border-gray-700', 'dark:bg-slate-800'],
    });
  } finally {
    Object.assign(field, { value: stored, disabled, readOnly });
  }
  const { tiptap, editor } = started;
  const opened = tiptap.getHTML();
  if (stored.trim() && outline(text.read(opened)) !== outline(stored)) {
    tiptap.destroy();
    showSource(field, SOURCE_NOTE);
    return;
  }
  editor.querySelectorAll('button').forEach((button) => {
    button.disabled = isLocked;
    button.classList.add('dark:bg-slate-800', 'dark:hover:bg-slate-700');
  });
  if (isLocked) {
    tiptap.setEditable(false, false);
    editor.classList.toggle('opacity-50', !readOnly);
  }

  const part = field.closest('[data-component]');
  const message = part?.querySelector<HTMLElement>('[data-relationship-error]');
  let refused = false;
  // The editor puts its HTML into the field and reports that, here first.
  field.addEventListener('change', () => {
    const html = tiptap.getHTML();
    // Other scripts can fill the field too.
    if (field.value !== html) return;
    const changed = html === opened ? stored : text.read(html);
    field.value = tiptap.isEmpty ? '' : changed;
    if (message && refused && field.validity.valid) {
      refused = false;
      message.textContent = '';
    }
  });

  // Labels and the browser's own checks lead to the field, which nobody can see.
  const { dom } = tiptap.view;
  const attributes = {
    'aria-labelledby': field.labels?.[0]?.id, 'aria-describedby': field.getAttribute('aria-describedby'),
    'aria-multiline': 'true', 'aria-required': String(field.required), 'aria-readonly': String(isLocked),
  };
  Object.entries(attributes).forEach(([name, content]) => { if (content) dom.setAttribute(name, content); });
  field.tabIndex = -1;
  field.addEventListener('focus', () => dom.focus());
  if (document.activeElement === field) dom.focus();
  field.addEventListener('invalid', () => {
    // Some blocks have a message of their own.
    if (!message || part?.querySelector('[data-block-field-error]')) return;
    refused = true;
    message.textContent = field.validationMessage;
  });
}

/** Opens every rich text of the page that is not open yet. */
export function startRichText(): void {
  const script = (window as { FormgenRelationships?: PageScript }).FormgenRelationships;
  // Until the page is complete, the script with the editor can still come.
  if (!script && document.readyState !== 'complete') return;
  document.querySelectorAll<HTMLTextAreaElement>(FIELDS).forEach((field) => {
    field.setAttribute('data-wysiwyg-initialized', 'true');
    try {
      if (script) openEditor(field, script);
      else showSource(field);
    } catch (error) {
      log.error('could not start the editor', error);
      showSource(field);
    }
  });
}

// Rows and blocks come later, and the script with the editor can too.
new MutationObserver(startRichText).observe(document, { childList: true, subtree: true });
window.addEventListener('DOMContentLoaded', startRichText);
window.addEventListener('load', startRichText);
startRichText();
