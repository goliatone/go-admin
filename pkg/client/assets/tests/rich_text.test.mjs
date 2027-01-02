import test from 'node:test';
import assert from 'node:assert/strict';

async function loadJSDOM() {
  try {
    return await import('jsdom');
  } catch (error) {
    // Fallback for local monorepo where jsdom lives under go-formgen's client deps.
    return await import('../../../../../go-formgen/client/node_modules/jsdom/lib/api.js');
  }
}

const { JSDOM } = await loadJSDOM();

const firstPage = new JSDOM('<!doctype html><html><body></body></html>', { url: 'http://localhost' });
const firstLoad = loaded(firstPage.window);
setGlobals(firstPage.window);

const { startRichText } = await import('../dist/formgen/rich_text.js');
await firstLoad;

function setGlobals(win) {
  globalThis.window = win;
  globalThis.document = win.document;
  globalThis.Element = win.Element;
  globalThis.Event = win.Event;
  globalThis.MutationObserver = win.MutationObserver;
  globalThis.NodeFilter = win.NodeFilter;
  globalThis.Text = win.Text;
}

function loaded(win) {
  return new Promise((resolve) => win.addEventListener('load', resolve));
}

// What go-formgen draws for a rich text.
function field(id, stored = '', attributes = '') {
  const text = stored.replaceAll('&', '&amp;').replaceAll('<', '&lt;');
  return `
    <div data-component="wysiwyg">
      <label id="${id}-label" for="${id}">Body</label>
      <div data-fg-wysiwyg-wrapper>
        <textarea id="${id}" name="${id}" class="sr-only" data-fg-component="wysiwyg" ${attributes}>${text}</textarea>
        <div id="${id}-editor" class="wysiwyg-editor"></div>
      </div>
      <p data-relationship-error="true"></p>
    </div>`;
}

// Stands in for the editor in go-formgen's page script. Like that one, it puts its own
// HTML into the field with every change, and knows neither pictures nor tables.
const pageScript = {
  getThemeClasses: () => ({ wysiwyg: { wrapper: [], editor: ['box'], content: ['content'], toolbar: ['toolbar'] } }),
  renderWysiwyg(area, theme) {
    const editor = document.getElementById(`${area.id}-editor`);
    editor.innerHTML = `<div class="${theme.toolbar.join(' ')}"><button type="button">Bold</button></div><div class="${theme.content.join(' ')}" tabindex="0"></div>`;
    const dom = editor.lastElementChild;
    dom.innerHTML = inEditor(area.value);
    dom.addEventListener('input', () => {
      area.value = dom.innerHTML;
      area.dispatchEvent(new window.Event('change', { bubbles: true }));
      area.dispatchEvent(new window.Event('input', { bubbles: true }));
    });
    const setEditable = (editable, report = true) => {
      dom.contentEditable = String(editable);
      if (report) dom.dispatchEvent(new window.Event('input'));
    };
    if (area.disabled || area.readOnly) setEditable(false);
    return {
      editor,
      tiptap: {
        view: { dom },
        get isEmpty() { return !dom.textContent; },
        getHTML: () => dom.innerHTML,
        setEditable,
        destroy: () => editor.replaceChildren(),
      },
    };
  },
};

function inEditor(html) {
  const template = document.createElement('template');
  template.innerHTML = html;
  const { content } = template;
  content.querySelectorAll('img, table').forEach((element) => element.remove());
  content.querySelectorAll('b').forEach((element) => {
    const strong = document.createElement('strong');
    strong.append(...element.childNodes);
    element.replaceWith(strong);
  });
  content.querySelectorAll('a').forEach((link) => {
    link.className = `editor-link ${link.className}`.trim();
    link.target ||= '_blank';
    link.rel ||= 'nofollow';
  });
  [content, ...content.querySelectorAll('li')].forEach((parent) => {
    if (Array.from(parent.childNodes).every((node) => node.localName === 'p' || node.localName === 'ul')) return;
    const paragraph = document.createElement('p');
    paragraph.append(...parent.childNodes);
    parent.append(paragraph);
  });
  return template.innerHTML || '<p></p>';
}

function load(html, script = pageScript) {
  const dom = new JSDOM(`<!doctype html><html><body>${html}</body></html>`, { url: 'http://localhost' });
  setGlobals(dom.window);
  window.FormgenRelationships = script;
  return dom.window.document;
}

function open(html, script) {
  const page = load(html, script);
  startRichText();
  return page;
}

const editorOf = (area) => area.parentElement.querySelector('.content');

function write(area, html) {
  editorOf(area).innerHTML = inEditor(html);
  editorOf(area).dispatchEvent(new window.Event('input'));
}

test('a rich text that nobody changes stays as it is stored', () => {
  const stored = '<p>Some <b>bold</b> text\nin two lines</p><ul><li>One</li></ul>';
  const area = open(field('body', stored)).getElementById('body');
  const opened = editorOf(area).innerHTML;
  assert.match(opened, /<strong>bold<\/strong>/);
  assert.equal(area.value, stored);

  write(area, '<p>Something else</p>');
  assert.equal(area.value, '<p>Something else</p>');
  write(area, opened);
  assert.equal(area.value, stored, 'undoing every change');
});

test('a change leaves links, lists and plain text as they are written', () => {
  const links = '<p><a href="/a">A</a> and <a target="_self" class="button" href="/b">B</a></p>';
  const list = '<ul><li>One</li></ul>';
  const page = open(field('body', links + list) + field('words', 'Just words') + field('empty'));

  const body = page.getElementById('body');
  write(body, `<p>New <a href="/c">C</a></p>${editorOf(body).innerHTML}`);
  const added = '<p>New <a href="/c" class="editor-link" target="_blank" rel="nofollow">C</a></p>';
  const stored = page.createElement('template');
  stored.innerHTML = body.value;
  assert.equal(stored.content.children[0].outerHTML, added);
  const [first, second] = stored.content.children[1].children;
  assert.deepEqual(first.getAttributeNames(), ['href']);
  assert.deepEqual(Object.fromEntries(Array.from(second.attributes, ({ name, value }) => [name, value])), { href: '/b', class: 'button', target: '_self' });
  assert.equal(stored.content.children[2].outerHTML, list);

  const words = page.getElementById('words');
  write(words, '<p>Just more words</p>');
  assert.equal(words.value, 'Just more words');
  write(words, '<p>Just more words</p><p>And others</p>');
  assert.equal(words.value, '<p>Just more words</p><p>And others</p>');

  const empty = page.getElementById('empty');
  write(empty, '<p>First</p>');
  assert.equal(empty.value, '<p>First</p>');
  // Somebody has copied a link from another page of the admin.
  write(empty, '<p><a href="/d" class="stored-link-other-0">D</a></p>');
  assert.doesNotMatch(empty.value, /stored-link/);
});

test('a text that the editor would shorten opens as HTML', () => {
  for (const stored of ['<p>A</p><img src="/a.png">', '<table><tbody><tr><td>A</td></tr></tbody></table>', 'one\ntwo']) {
    const page = open(field('body', stored, 'aria-describedby="help"'));
    const area = page.getElementById('body');
    assert.equal(area.value, stored);
    assert.equal(page.querySelector('.wysiwyg-editor'), null);
    assert.ok(!area.classList.contains('sr-only') && !area.hasAttribute('aria-hidden'));
    assert.equal(area.getAttribute('aria-describedby'), 'help body-note');
    assert.match(page.getElementById('body-note').textContent, /^Shown as HTML\./);
  }
});

test('an emptied rich text is an empty text', () => {
  const area = open(field('body', '<p>A</p>', 'required')).getElementById('body');
  write(area, '');
  assert.equal(area.value, '');
  assert.ok(area.validity.valueMissing);
});

test('a locked rich text shows its text and sends nothing', () => {
  const page = load(field('one', '<b>A</b>', 'readonly') + field('two', '<b>A</b>', 'disabled'));
  let changes = 0;
  page.addEventListener('change', () => { changes += 1; });
  startRichText();
  for (const [id, readOnly] of [['one', true], ['two', false]]) {
    const area = page.getElementById(id);
    assert.equal(editorOf(area).textContent, 'A');
    assert.equal(editorOf(area).contentEditable, 'false');
    assert.equal(editorOf(area).getAttribute('aria-readonly'), 'true');
    assert.ok(area.parentElement.querySelector('button').disabled);
    assert.deepEqual([area.value, area.readOnly, area.disabled], ['<b>A</b>', readOnly, !readOnly]);
  }
  assert.equal(changes, 0);
});

test('labels and messages lead to the editor', () => {
  const page = open(`${field('body', '', 'required aria-describedby="help"')}
    <div data-component="block">${field('other', '', 'required').replace('<label', '<p data-block-field-error="other">Other is required</p><label')}</div>`);
  const area = page.getElementById('body');
  const editor = editorOf(area);
  assert.deepEqual(
    ['aria-labelledby', 'aria-describedby', 'aria-multiline', 'aria-required', 'aria-readonly'].map((name) => editor.getAttribute(name)),
    ['body-label', 'help', 'true', 'true', 'false'],
  );
  area.focus();
  assert.equal(page.activeElement, editor);

  // The browser cannot show its own message at a field that nobody can see.
  const messageOf = (id) => page.getElementById(id).closest('[data-component]').querySelector('[data-relationship-error]').textContent;
  for (const id of ['body', 'other']) {
    Object.defineProperty(page.getElementById(id), 'validationMessage', { value: 'Please fill out this field.' });
    assert.ok(!page.getElementById(id).checkValidity());
  }
  assert.equal(messageOf('body'), 'Please fill out this field.');
  assert.equal(messageOf('other'), '', 'this block already has a message');
  write(area, '<p>A</p>');
  assert.equal(messageOf('body'), '');
});

test('what other scripts put into a field stays there', () => {
  const area = open(field('body', '<p>A</p>')).getElementById('body');
  area.value = '<p>Translated</p>';
  area.dispatchEvent(new window.Event('change', { bubbles: true }));
  assert.equal(area.value, '<p>Translated</p>');
});

test('fields of rows and blocks that come later open too', async () => {
  setGlobals(firstPage.window);
  window.FormgenRelationships = pageScript;
  // A copy gets its number at the end of every ID.
  document.body.innerHTML = field('body', '<p>A</p>').replace('id="body"', 'id="body-1"').replace('id="body-editor"', 'id="body-editor-1"');
  await new Promise((resolve) => setTimeout(resolve));
  const area = document.getElementById('body-1');
  assert.equal(editorOf(area).innerHTML, '<p>A</p>');
  assert.equal(document.querySelectorAll('.toolbar').length, 1);
  startRichText();
  assert.equal(document.querySelectorAll('.toolbar').length, 1, 'an editor starts once');
});

test('without an editor the HTML can be changed', async (t) => {
  const page = open(field('body', '<p>A</p>'), null);
  const area = page.getElementById('body');
  assert.ok(area.classList.contains('sr-only'), 'the page script can still come');
  await loaded(window);
  startRichText();

  t.mock.method(console, 'error', () => {});
  const broken = { ...pageScript, renderWysiwyg() { throw new Error('no editor'); } };
  for (const shown of [area, open(field('body', '<p>A</p>'), broken).getElementById('body')]) {
    assert.ok(!shown.classList.contains('sr-only'));
    assert.equal(shown.value, '<p>A</p>');
  }
});
