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

const bootstrapDom = new JSDOM('<!doctype html><html><body></body></html>', { url: 'http://localhost' });
setGlobals(bootstrapDom.window);
Object.defineProperty(globalThis.document, 'readyState', { value: 'loading', configurable: true });

const { initBlockEditors, initBlockEditor, registerBlockTemplate } = await import('../dist/formgen/block_editor.js');

function setGlobals(win) {
  globalThis.window = win;
  globalThis.document = win.document;
  globalThis.HTMLElement = win.HTMLElement;
  globalThis.HTMLInputElement = win.HTMLInputElement;
  globalThis.HTMLSelectElement = win.HTMLSelectElement;
  globalThis.HTMLTextAreaElement = win.HTMLTextAreaElement;
  globalThis.HTMLTemplateElement = win.HTMLTemplateElement;
  globalThis.Event = win.Event;
  globalThis.MouseEvent = win.MouseEvent;
  globalThis.MutationObserver = win.MutationObserver;
  globalThis.requestAnimationFrame = win.requestAnimationFrame
    ? win.requestAnimationFrame.bind(win)
    : (cb) => setTimeout(cb, 0);
}

function setupEditor(html) {
  const dom = new JSDOM(html, { url: 'http://localhost' });
  setGlobals(dom.window);
  return dom;
}

function click(element) {
  element.dispatchEvent(new window.MouseEvent('click', { bubbles: true }));
}

function input(element) {
  element.dispatchEvent(new window.Event('input', { bubbles: true }));
}

function getOutputPayload(doc) {
  const output = doc.querySelector('input[data-block-output]');
  return JSON.parse(output.value || '[]');
}

const editorMarkup = (outputValue = '') => `
  <form>
    <div data-block-editor data-block-sortable="true">
      <div data-block-empty></div>
      <div data-block-list></div>
      <input type="hidden" name="blocks" data-block-output value='${outputValue}' />
      <select data-block-add-select></select>
      <button type="button" data-block-add>Add</button>
      <template data-block-template data-block-type="hero" data-block-label="Hero">
        <label>Title <input name="title" /></label>
      </template>
      <template data-block-template data-block-type="gallery" data-block-label="Gallery">
        <label>Caption <input name="caption" /></label>
      </template>
    </div>
  </form>
`;

test('block editor adds blocks and serializes values', () => {
  const dom = setupEditor(editorMarkup());
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'hero';
  click(addButton);

  const items = doc.querySelectorAll('[data-block-item]');
  assert.equal(items.length, 1);

  const titleInput = items[0].querySelector('[data-block-field-name="title"], input[name="title"], input[name^="blocks"]');
  titleInput.value = 'Hello';
  input(titleInput);

  const payload = getOutputPayload(doc);
  assert.equal(payload.length, 1);
  assert.equal(payload[0]._type, 'hero');
  assert.equal(payload[0].title, 'Hello');

  const typeInput = items[0].querySelector('input[data-block-type-input]');
  assert.ok(typeInput, 'expected hidden _type input');
  assert.equal(typeInput.readOnly, true);
});

test('block editor serializes media gallery hidden inputs as an ordered array', () => {
  const dom = setupEditor(`
    <form>
      <div data-block-editor data-block-sortable="true">
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
        <template data-block-template data-block-type="media_gallery" data-block-label="Media Gallery">
          <input type="hidden" name="images[]" value="/media/1.jpg" />
          <input type="hidden" name="images[]" value="/media/2.jpg" />
        </template>
      </div>
    </form>
  `);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'media_gallery';
  click(addButton);

  const payload = getOutputPayload(doc);
  assert.equal(payload.length, 1);
  assert.equal(payload[0]._type, 'media_gallery');
  assert.deepEqual(payload[0].images, ['/media/1.jpg', '/media/2.jpg']);
  assert.equal(payload[0]['images[]'], undefined);
});

test('block editor serializes an empty configured media gallery as an empty array', () => {
  const dom = setupEditor(`
    <form>
      <div data-block-editor data-block-sortable="true">
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
        <template data-block-template data-block-type="media_gallery" data-block-label="Media Gallery">
          <div data-component="media_picker" data-component-config='{"multiple":true}'>
            <input type="hidden" name="images" value="" />
          </div>
        </template>
      </div>
    </form>
  `);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'media_gallery';
  click(addButton);

  const payload = getOutputPayload(doc);
  assert.equal(payload.length, 1);
  assert.equal(payload[0]._type, 'media_gallery');
  assert.deepEqual(payload[0].images, []);
});

test('block editor cross-editor drag serializes checkbox arrays as selected values', () => {
  const dom = setupEditor(`
    <form>
      <div data-block-editor data-block-sortable="true" data-component-config='{"enableCrossEditor":true}'>
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
        <template data-block-template data-block-type="filters" data-block-label="Filters">
          <label><input type="checkbox" name="tags[]" value="featured" /> Featured</label>
          <label><input type="checkbox" name="tags[]" value="archived" /> Archived</label>
        </template>
      </div>
    </form>
  `);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');
  select.value = 'filters';
  click(addButton);

  const item = doc.querySelector('[data-block-item]');
  const checkboxes = item.querySelectorAll('input[type="checkbox"]');
  checkboxes[0].checked = true;
  checkboxes[1].checked = false;

  const dragData = new Map();
  const dataTransfer = {
    effectAllowed: '',
    setData(type, value) {
      dragData.set(type, value);
    },
    getData(type) {
      return dragData.get(type) || '';
    },
    setDragImage() {},
  };
  const dragEvent = new window.Event('dragstart', { bubbles: true, cancelable: true });
  Object.defineProperty(dragEvent, 'dataTransfer', { value: dataTransfer });
  item.querySelector('[data-block-drag-handle]').dispatchEvent(dragEvent);

  const dragged = JSON.parse(dragData.get('application/x-block'));
  assert.equal(dragged._type, 'filters');
  assert.deepEqual(dragged.tags, ['featured']);

  checkboxes[0].checked = false;
  const emptyDragData = new Map();
  dataTransfer.setData = (type, value) => emptyDragData.set(type, value);
  dataTransfer.getData = (type) => emptyDragData.get(type) || '';
  item.querySelector('[data-block-drag-handle]').dispatchEvent(dragEvent);
  const emptyDragged = JSON.parse(emptyDragData.get('application/x-block'));
  assert.deepEqual(emptyDragged.tags, []);
});

const cardEditor = `
  <div data-block-editor data-block-sortable="true" data-component-config='{"enableCrossEditor":true}'>
    <div data-block-list></div>
    <input type="hidden" name="blocks" data-block-output value="" />
    <select data-block-add-select></select>
    <button type="button" data-block-add>Add</button>
    <template data-block-template data-block-type="card" data-block-label="Card">
      <div data-json-editor="true">
        <textarea name="settings" data-json-editor-input="true">{}</textarea>
        <pre data-json-editor-preview>{}</pre>
      </div>
      <textarea name="layout.grid" data-json-editor-input="true">{}</textarea>
      <input type="number" name="columns" value="1" />
      <input name="legacy" />
    </template>
  </div>
`;

const storedCard = () => ({
  _type: 'card',
  _schema: 'card@v2.0.0',
  settings: { theme: 'dark', 'a.b': { sizes: [1, '2', null], html: '<b>' } },
  layout: { grid: [{ gap: 2 }] },
  columns: 3,
  legacy: { kept: true },
});

function openCards(blocks, editors = 1) {
  const doc = setupEditor(`<form>${cardEditor.repeat(editors)}</form>`).window.document;
  doc.querySelector('[data-block-output]').value = JSON.stringify(blocks);
  initBlockEditors(doc);
  return doc;
}

test('block editor shows stored objects as JSON and keeps untouched fields as they are', () => {
  const doc = openCards([storedCard()]);
  const settings = doc.querySelector('[data-block-field-name="settings"]');
  const legacy = doc.querySelector('[data-block-field-name="legacy"]');
  assert.deepEqual(JSON.parse(settings.value), storedCard().settings);
  assert.equal(doc.querySelector('[data-block-item] pre').textContent, settings.value);
  assert.equal(legacy.value, '{"kept":true}');
  assert.deepEqual(getOutputPayload(doc), [storedCard()]);

  settings.value = '{"theme":"light"}';
  legacy.value = 'text';
  input(settings);
  assert.deepEqual(getOutputPayload(doc), [{ ...storedCard(), settings: { theme: 'light' }, legacy: 'text' }]);

  settings.value = '{"theme":';
  input(settings);
  assert.equal(getOutputPayload(doc)[0].settings, '{"theme":');
});

test('block editor starts the JSON editors of new blocks and saves JSON', async () => {
  const doc = openCards([]);
  let started = 0;
  window.FormgenBehaviors = { initJSONEditors: () => { started += 1; } };
  doc.querySelector('[data-block-add-select]').value = 'card';
  click(doc.querySelector('[data-block-add]'));
  await new Promise((resolve) => setTimeout(resolve, 0));

  assert.ok(started > 0);
  const [card] = getOutputPayload(doc);
  assert.deepEqual([card.settings, card.layout], [{}, { grid: {} }]);
});

/**
 * Returns a function that sends the events of one drag, and tells whether the
 * browser may still do what it does by itself.
 */
function startDrag(data = {}) {
  const transfer = {
    setData: (type, value) => { data[type] = value; },
    getData: (type) => data[type] ?? '',
    setDragImage() {},
    get types() { return Object.keys(data); },
  };
  return (target, type, clientY = 0) => {
    const event = new window.MouseEvent(type, { bubbles: true, cancelable: true, clientY });
    Object.defineProperty(event, 'dataTransfer', { value: transfer });
    return target.dispatchEvent(event);
  };
}

/** Drags the first block into the second list of a page, and returns what that one saves. */
function dragToOtherList(doc) {
  const send = startDrag();
  send(doc.querySelector('[data-block-header]'), 'dragstart');
  send(doc.querySelectorAll('[data-block-list]')[1], 'dragover');
  send(doc.querySelectorAll('[data-block-list]')[1], 'drop');
  return JSON.parse(doc.querySelectorAll('[data-block-output]')[1].value);
}

/** Opens one block per title. Each of them is 100 high, with a gap of 20 below it. */
function openBlocks(titles, config = {}) {
  const doc = setupEditor(editorMarkup(JSON.stringify(Array.from(titles, (title) => ({ _type: 'hero', title }))))).window.document;
  doc.querySelector('[data-block-editor]').dataset.componentConfig = JSON.stringify(config);
  initBlockEditors(doc);
  const list = doc.querySelector('[data-block-list]');
  const blocks = () => Array.from(list.querySelectorAll('[data-block-item]'));
  const order = () => getOutputPayload(doc).map((entry) => entry.title).join('');
  blocks().forEach((block) => {
    block.animate = () => {};
    block.getBoundingClientRect = () => ({ top: 120 * blocks().indexOf(block), height: 100, left: 0 });
  });
  return {
    doc,
    list,
    order,
    block: (title) => blocks()[order().indexOf(title)],
    /** Returns the title of the block below the line, or nothing without a line. */
    line: () => {
      const lines = list.querySelectorAll('[data-block-drop-indicator]');
      assert.ok(lines.length < 2);
      return lines.length ? order()[blocks().indexOf(lines[0].nextElementSibling)] ?? 'end' : undefined;
    },
  };
}

test('a dragged block lands where the line is', () => {
  for (const [title, y, line, want] of [
    ['A', 171, 'C', 'BACD'], ['A', 230, 'C', 'BACD'], ['A', 411, 'end', 'BCDA'], ['A', 900, 'end', 'BCDA'],
    ['D', -5, 'A', 'DABC'], ['D', 49, 'A', 'DABC'], ['D', 51, 'B', 'ADBC'], ['D', 110, 'B', 'ADBC'],
    ['B', 289, undefined, 'ABCD'], ['B', 51, undefined, 'ABCD'], ['A', 169, undefined, 'ABCD'], ['D', 900, undefined, 'ABCD'],
  ]) {
    const page = openBlocks('ABCD');
    const block = page.block(title);
    const send = startDrag();
    send(block.querySelector('[data-block-header]'), 'dragstart');
    send(page.list, 'dragover', y);
    send(page.list, 'dragover', y);
    assert.equal(page.line(), line, `line for ${title} at ${y}`);
    assert.ok(block.classList.contains('block-item--dragging'));
    send(page.list, 'drop', y);
    assert.equal(page.order(), want, `${title} at ${y}`);
    assert.equal(page.line(), undefined);
    assert.equal(block.classList.contains('block-item--dragging'), false);
  }
});

test('a block can be dragged by its header only', () => {
  const grips = (config) => Array.from(openBlocks('A', config).list.querySelectorAll('[draggable="true"]'), (grip) => Object.keys(grip.dataset)[0]);
  assert.deepEqual(grips({}), ['blockHeader']);
  assert.deepEqual(grips({ dragFromHeader: false }), ['blockDragHandle']);
  for (const config of [{ allowDrag: false }, { sortable: false }, { sortable: false, allowDrag: true }]) {
    assert.deepEqual(grips(config), []);
    assert.equal(openBlocks('A', config).list.querySelector('[data-block-drag-handle]'), null);
  }

  const { block, list, line, order } = openBlocks('ABC');
  const header = block('A').querySelector('[data-block-header]');
  for (const [press, selector, starts] of [
    ['pointerdown', '[data-block-remove]', false], ['mousedown', '[data-block-drag-handle]', true],
    ['mousedown', '[data-block-remove]', false], ['pointerdown', '[data-block-field-name]', true],
  ]) {
    const send = startDrag();
    block('A').querySelector(selector).dispatchEvent(new window.Event(press, { bubbles: true }));
    assert.equal(send(header, 'dragstart'), starts, selector);
    send(list, 'dragover', 200);
    assert.equal(line(), starts ? 'C' : undefined, selector);
    send(header, 'dragend');
    assert.equal(line(), undefined);
  }
  assert.equal(order(), 'ABC');
});

test('fields of a block keep what the browser does with text and files', () => {
  const { block, list, line } = openBlocks('ABC');
  const field = block('A').querySelector('[data-block-field-name]');
  const header = block('B').querySelector('[data-block-header]');
  const upload = window.document.createElement('input');
  upload.type = 'file';
  const text = window.document.createElement('div');
  text.setAttribute('contenteditable', 'true');
  text.textContent = 'Words';
  const words = text.firstChild;
  block('A').append(upload, text);
  for (const [type, left] of [['text/plain', [field, upload, words]], ['Files', [upload]], ['application/x-block-type', [field, upload, words, header]]]) {
    for (const target of [field, upload, words, header]) {
      for (const event of ['dragenter', 'dragover', 'drop']) {
        assert.equal(startDrag({ [type]: 'x' })(target, event, 200), left.includes(target), `${event} of ${type}`);
        assert.equal(line(), undefined);
      }
    }
  }
  // Selected text is dragged as text.
  const send = startDrag();
  assert.ok(send(field, 'dragstart'));
  send(list, 'dragover', 200);
  assert.equal(line(), undefined);
});

test('the line stays while the mouse moves inside the list', () => {
  const { block, list, line } = openBlocks('ABC');
  const [first, second] = list.querySelectorAll('[data-block-header]');
  const send = startDrag();
  send(block('A').querySelector('[data-block-header]'), 'dragstart');
  send(first, 'dragenter');
  send(list, 'dragover', 200);
  send(second, 'dragenter');
  send(first, 'dragleave');
  assert.equal(line(), 'C');
  send(second, 'dragleave');
  assert.equal(line(), undefined);
});

test('block editor says which block moves', async () => {
  const { block, list } = openBlocks('ABC');
  const said = async () => {
    await new Promise((resolve) => setTimeout(resolve, 0));
    return window.document.getElementById('block-editor-live-region').textContent;
  };
  const send = startDrag();
  send(block('A').querySelector('[data-block-header]'), 'dragstart');
  assert.equal(await said(), 'Dragging Hero from position 1 of 3');
  send(list, 'drop', 900);
  assert.equal(await said(), 'Hero moved to position 3 of 3');
});

test('a finger moves a block too', (t) => {
  const { block, list, line, order } = openBlocks('ABC');
  t.after(() => list.ownerDocument.defaultView.close()); // Ends the timer that scrolls.
  const touch = (type, clientY = 0) => {
    const event = new window.Event(type, { bubbles: true, cancelable: true });
    event.touches = [{ target: block('A').querySelector('[data-block-header]'), clientY }];
    return event.touches[0].target.dispatchEvent(event);
  };
  touch('touchstart', 50);
  assert.ok(touch('touchmove', 55), 'a short way is no drag');
  assert.equal(touch('touchmove', 200), false);
  assert.equal(line(), 'C');
  touch('touchcancel');
  assert.deepEqual([line(), order()], [undefined, 'ABC']);

  touch('touchstart', 50);
  touch('touchmove', 200);
  touch('touchend');
  assert.deepEqual([line(), order()], [undefined, 'BAC']);
  assert.equal(window.document.querySelectorAll('[data-block-item]').length, 3);

  // After a long press, the browser drags the block itself and cancels the touch.
  const send = startDrag();
  touch('touchstart', 170);
  send(block('A').querySelector('[data-block-header]'), 'dragstart');
  touch('touchcancel');
  send(list, 'dragover', 900);
  send(list, 'drop', 900);
  assert.equal(order(), 'BCA');
});

test('block editor copies a block with its stored objects to another editor', () => {
  const doc = openCards([storedCard()], 2);
  assert.deepEqual(dragToOtherList(doc), [storedCard()]);
  assert.deepEqual(getOutputPayload(doc), [storedCard()]);
});

// Lists as go-formgen renders them for a block: one row per entry, made from a
// prototype whose controls are switched off.
const off = 'disabled data-formgen-prototype-disabled="true"';
const entries = (name, fields) => `
  <div>
    <div data-formgen-array-items="true" data-formgen-array-name="${name}">
      <template data-formgen-array-prototype="true">
        <div data-formgen-array-item="true" data-formgen-array-path="${name}[0]">
          ${fields}
          <button type="button" data-formgen-array-action="remove">Remove entry</button>
        </div>
      </template>
    </div>
    <button type="button" data-formgen-array-action="add">Add entry</button>
  </div>`;

const listEditor = `
  <form>
    <div data-block-editor data-block-sortable="true" data-component-config='{"enableCrossEditor":true}'>
      <div data-block-list></div>
      <input type="hidden" name="blocks" data-block-output value="" />
      <select data-block-add-select></select>
      <button type="button" data-block-add>Add</button>
      <template data-block-template data-block-type="card" data-block-label="Card">
        <label for="fg-title">Title</label>
        <input id="fg-title" name="title" />
        ${entries('points', `<input name="points[0]" ${off} />`)}
        ${entries('links', `
          <label for="fg-links-0-label">Label</label>
          <input id="fg-links-0-label" name="links[0].label" ${off} />
          <label for="fg-links-0-wide">Wide</label>
          <input id="fg-links-0-wide" type="checkbox" name="links[0].wide" ${off} />
          <div data-json-editor="true" data-json-editor-disabled="true">
            <button type="button" data-json-editor-format disabled>Pretty print</button>
            <textarea name="links[0].extra" data-json-editor-input="true" ${off}>{}</textarea>
          </div>
          ${entries('links[0].tones', `<input name="links[0].tones[0]" ${off} />`)}
        `)}
      </template>
    </div>
  </form>
`;

const storedLists = () => [
  {
    _type: 'card',
    _schema: 'card@v1.0.0',
    title: 'One',
    points: ['a', 7, null, { x: 1 }],
    links: [{ label: 'A', extra: { deep: [1, '2'] }, tones: ['x', 'y'], id: 12 }, { label: 'B' }],
  },
  { _type: 'card', _schema: 'card@v1.0.0', title: 'Two' },
];

function openLists(blocks) {
  const doc = setupEditor(listEditor).window.document;
  doc.querySelector('[data-block-output]').value = JSON.stringify(blocks);
  initBlockEditors(doc);
  return doc;
}

const field = (doc, name, block = 0) =>
  doc.querySelectorAll('[data-block-item]')[block].querySelector(`[data-block-field-name="${name}"]`);

function change(control, value) {
  control.value = value;
  input(control);
}

/** Clicks a button of a list, such as "add", or the one of its row. */
function press(doc, action, name, block = 0) {
  const scope = doc.querySelectorAll('[data-block-item]')[block];
  const row = scope.querySelector(`[data-formgen-array-path="${name}"]`);
  const list = scope.querySelector(`[data-formgen-array-name="${name}"]`);
  const buttons = Array.from((row ?? list.parentElement).children);
  click(buttons.find((button) => button.dataset.formgenArrayAction === action));
}

test('block editor shows one row per entry and keeps untouched lists as they are', () => {
  const doc = openLists(storedLists());
  assert.deepEqual(getOutputPayload(doc), storedLists());

  const shown = Array.from(doc.querySelector('[data-block-item]').querySelectorAll('[data-formgen-array-item] [name]'));
  assert.deepEqual(shown.slice(0, 9).map((control) => [control.name, control.value]), [
    ['blocks[0][points][0]', 'a'],
    ['blocks[0][points][1]', '7'],
    ['blocks[0][points][2]', ''],
    ['blocks[0][points][3]', '{"x":1}'],
    ['blocks[0][links][0][label]', 'A'],
    ['blocks[0][links][0][wide]', 'on'],
    ['blocks[0][links][0][extra]', '{\n  "deep": [\n    1,\n    "2"\n  ]\n}'],
    ['blocks[0][links][0][tones][0]', 'x'],
    ['blocks[0][links][0][tones][1]', 'y'],
  ]);
  assert.ok(Array.from(doc.querySelectorAll('[data-formgen-array-item] *')).every((control) => !control.disabled));
  assert.equal(doc.querySelector('[data-formgen-array-item] [data-json-editor-disabled="true"]'), null);
  // go-formgen's own script leaves these lists alone.
  assert.equal(doc.querySelectorAll('[data-block-item] [data-formgen-array-items]:not([data-formgen-array-initialized="true"])').length, 0);
});

test('block editor saves changed entries and keeps the others as they are', () => {
  const doc = openLists(storedLists());
  change(field(doc, 'points[1]'), '8');
  change(field(doc, 'links[0].label'), 'New');
  const [first] = storedLists();
  const changed = { ...first.links[0], label: 'New' };
  assert.deepEqual(getOutputPayload(doc)[0].points, ['a', '8', null, { x: 1 }]);
  assert.deepEqual(getOutputPayload(doc)[0].links, [changed, { label: 'B' }]);

  change(field(doc, 'links[0].tones[1]'), 'z');
  assert.deepEqual(getOutputPayload(doc)[0].links[0], { ...changed, tones: ['x', 'z'] });

  change(field(doc, 'points[1]'), '7');
  change(field(doc, 'links[0].label'), 'A');
  change(field(doc, 'links[0].tones[1]'), 'y');
  assert.deepEqual(getOutputPayload(doc), storedLists());
});

test('block editor adds and removes entries', () => {
  const doc = openLists(storedLists());
  press(doc, 'remove', 'points[0]');
  press(doc, 'add', 'points');
  change(field(doc, 'points[3]'), 'new');
  press(doc, 'remove', 'links[0]');
  press(doc, 'add', 'links');
  press(doc, 'add', 'links[1].tones');
  change(field(doc, 'links[1].tones[0]'), 'loud');
  assert.equal(field(doc, 'links[1].tones[0]').name, 'blocks[0][links][1][tones][0]');
  const [card] = getOutputPayload(doc);
  assert.deepEqual(card.points, [7, null, { x: 1 }, 'new']);
  assert.deepEqual(card.links, [{ label: 'B' }, { label: '', wide: false, extra: {}, tones: ['loud'] }]);

  press(doc, 'remove', 'links[0]');
  press(doc, 'remove', 'links[0]');
  press(doc, 'add', 'links', 1);
  press(doc, 'remove', 'links[0]', 1);
  const [emptied, untouched] = getOutputPayload(doc);
  assert.deepEqual(emptied.links, []);
  assert.deepEqual(untouched, storedLists()[1]);

  click(doc.querySelector('[data-block-move-down]'));
  assert.equal(field(doc, 'points[3]', 1).name, 'blocks[1][points][3]');
  assert.deepEqual(getOutputPayload(doc), [untouched, emptied]);
});

test('block editor saves the entries of new blocks and of moved blocks', () => {
  const doc = openLists([]);
  doc.querySelector('[data-block-add-select]').value = 'card';
  click(doc.querySelector('[data-block-add]'));
  assert.deepEqual(getOutputPayload(doc), [{ _type: 'card', _schema: 'card@v1.0.0', title: '' }]);
  press(doc, 'add', 'points');
  change(field(doc, 'points[0]'), 'first');
  assert.deepEqual(getOutputPayload(doc)[0].points, ['first']);

  // Values that are no list open as one entry.
  const single = { _type: 'card', _schema: 'card@v1.0.0', title: '', points: 'text', links: { label: 'A' } };
  const other = openLists([single]);
  assert.equal(field(other, 'points[0]').value, 'text');
  assert.equal(field(other, 'links[0].label').value, 'A');
  assert.deepEqual(getOutputPayload(other), [single]);
});

// The image picker of go-formgen takes one input per image when it starts. Then it
// writes the images under the full name of that moment, without an event.
function choose(picker, images, name) {
  picker.querySelectorAll('input').forEach((control, index) => { if (index > 0) control.remove(); });
  const first = picker.querySelector('input');
  first.type = 'hidden';
  [first.name, first.value] = [`${name}[]`, images[0]];
  const others = images.slice(1).map((image) => `<input type="hidden" name="${name}[]" value="${image}" />`).join('');
  first.insertAdjacentHTML('afterend', `<div data-media-picker-hidden="true">${others}</div>`);
}

test('block editor keeps every image of a gallery', () => {
  const picker = (name, state) => `
    <div data-component="media-picker" data-component-config='{"multiple":true}'><input id="fg-${name}" name="${name}" ${state} /></div>`;
  const doc = setupEditor(listEditor).window.document;
  doc.querySelector('[data-block-template]').innerHTML = picker('images', '') + entries('links', picker('links[0].images', off));
  const images = ['a.jpg', 'b.jpg', 'c.jpg'];
  const block = { _type: 'card', _schema: 'card@v1.0.0', images, links: [{ images }, { images: [] }] };
  const output = doc.querySelector('[data-block-output]');
  output.value = JSON.stringify([{ _type: 'card', _schema: 'card@v1.0.0' }, block]);
  initBlockEditors(doc);
  const cards = doc.querySelectorAll('[data-block-item]');
  const pickers = cards[1].querySelectorAll('[data-component]');
  const shown = () => Array.from(pickers[0].querySelectorAll('input'), (control) => control.value);
  assert.deepEqual(shown(), images);
  assert.equal(pickers[0].querySelectorAll('[id]').length, 1);
  assert.deepEqual(getOutputPayload(doc)[1], block);

  change(pickers[0].querySelectorAll('input')[1], '');
  assert.deepEqual(getOutputPayload(doc)[1], { ...block, images: ['a.jpg', 'c.jpg'] });
  change(pickers[0].querySelectorAll('input')[1], 'b.jpg');
  assert.deepEqual(getOutputPayload(doc)[1], block);

  const submit = () => doc.querySelector('form').dispatchEvent(new window.Event('submit'));
  choose(pickers[0], images, 'blocks[1][images]');
  choose(pickers[1], ['b.jpg', 'd.jpg'], 'blocks[1][links][0][images]');
  submit();
  const changed = { ...block, links: [{ images: ['b.jpg', 'd.jpg'] }, { images: [] }] };
  assert.deepEqual(getOutputPayload(doc)[1], changed);

  click(cards[0].querySelector('[data-block-remove]'));
  assert.deepEqual(getOutputPayload(doc), [changed]);
  choose(pickers[1], ['d.jpg', 'e.jpg', 'f.jpg'], 'blocks[1][links][0][images]');
  press(doc, 'remove', 'links[1]');
  submit();
  assert.deepEqual(getOutputPayload(doc), [{ ...block, links: [{ images: ['d.jpg', 'e.jpg', 'f.jpg'] }] }]);
});

test('block editor keeps the choices of radio buttons and relationships', () => {
  const doc = setupEditor(listEditor).window.document;
  // go-formgen copies what a relationship has selected into hidden inputs.
  doc.querySelector('[data-block-template]').innerHTML = `
    <input type="radio" name="tone" value="calm" /><input type="radio" name="tone" value="loud" />
    <select name="topics" multiple><option value="1">One</option><option value="2">Two</option></select>
    <div data-relationship-hidden="true"></div>`;
  const blocks = ['calm', 'loud', 'calm'].map((tone) => ({ _type: 'card', _schema: 'card@v1.0.0', tone, topics: ['1', '2'] }));
  doc.querySelector('[data-block-output]').value = JSON.stringify(blocks);
  initBlockEditors(doc);
  doc.querySelectorAll('[data-block-item] [data-relationship-hidden]').forEach((copies, index) => {
    copies.innerHTML = `<input type="hidden" name="blocks[${index}][topics][]" value="1" />`;
  });

  const cards = () => doc.querySelectorAll('[data-block-item]');
  click(cards()[0].querySelector('[data-block-move-down]'));
  click(cards()[2].querySelector('[data-block-move-up]'));
  assert.deepEqual(getOutputPayload(doc), [blocks[1], blocks[2], blocks[0]]);
  const option = cards()[1].querySelector('option[value="2"]');
  option.selected = false;
  input(option.parentElement);
  assert.deepEqual(getOutputPayload(doc)[1], { ...blocks[2], topics: ['1'] });
});

function openTemplate(template, blocks, editors = 1) {
  const doc = setupEditor(`<form>${cardEditor.repeat(editors)}</form>`).window.document;
  doc.querySelectorAll('[data-block-template]').forEach((element) => { element.innerHTML = template; });
  doc.querySelector('[data-block-output]').value = JSON.stringify(blocks.map((block) => ({ _type: 'card', _schema: 'card@v1.0.0', ...block })));
  initBlockEditors(doc);
  return doc;
}

const payload = (doc) => getOutputPayload(doc).map(({ _type, _schema, ...block }) => block);

test('block editor keeps the keys that no field shows', () => {
  const template = `<input name="title" /><input name="seo.title" />${entries('links', `<input name="links[0].label" ${off} />`)}`;
  const block = {
    id: 'b1', _cms: { position: 0 }, title: 'One', legacy: { deep: [1] },
    seo: { title: 'T', robots: null }, links: [{ id: 1, label: 'A' }, { id: 2, label: 'B', extra: [] }],
  };
  const doc = openTemplate(template, [block, { id: 'b2', title: 'Two' }]);
  assert.deepEqual(payload(doc), [block, { id: 'b2', title: 'Two' }]);

  change(field(doc, 'title'), 'New');
  change(field(doc, 'seo.title'), 'S');
  change(field(doc, 'links[1].label'), 'C');
  const changed = { ...block, title: 'New', seo: { title: 'S', robots: null }, links: [block.links[0], { id: 2, label: 'C', extra: [] }] };
  assert.deepEqual(payload(doc)[0], changed);

  press(doc, 'remove', 'links[0]');
  press(doc, 'add', 'links');
  change(field(doc, 'links[1].label'), 'D');
  click(doc.querySelector('[data-block-move-down]'));
  const moved = { ...changed, links: [changed.links[1], { label: 'D' }] };
  assert.deepEqual(payload(doc), [{ id: 'b2', title: 'Two' }, moved]);

  click(doc.querySelector('[data-block-remove]'));
  doc.querySelector('[data-block-add-select]').value = 'card';
  click(doc.querySelector('[data-block-add]'));
  assert.deepEqual(payload(doc), [moved, { title: '', seo: { title: '' } }]);
});

test('block editor leaves fields without a value alone until somebody fills them in', () => {
  const options = '<option value="low">Low</option><option value="high">High</option>';
  const template = `
    <input name="title" /><input name="wide" type="checkbox" /><input name="seo.title" />
    <select name="level">${options}</select><select name="tags" multiple>${options}</select><select name="must" required>${options}</select>
    <textarea name="extra" data-json-editor-input="true">{}</textarea>
    <input name="tone" type="radio" value="calm" /><input name="tone" type="radio" value="loud" />
    <input name="size" value="M" />`;
  const empty = { title: null, wide: null, seo: null, level: null, tags: null, must: null, extra: null, tone: null, size: null };
  const doc = openTemplate(template, [{}, empty]);
  // A required menu and a field with a default show a value, and that is stored.
  assert.deepEqual(payload(doc), [{ must: 'low', size: 'M' }, empty]);
  assert.deepEqual([field(doc, 'level').value, field(doc, 'level', 1).value, field(doc, 'must').value], ['', '', 'low']);

  change(field(doc, 'level'), 'low');
  change(field(doc, 'seo.title'), 'T');
  field(doc, 'wide').checked = true;
  change(field(doc, 'title', 1), 'New');
  assert.deepEqual(payload(doc), [{ must: 'low', size: 'M', level: 'low', seo: { title: 'T' }, wide: true }, { ...empty, title: 'New' }]);

  change(field(doc, 'level'), '');
  field(doc, 'wide').checked = false;
  change(field(doc, 'seo.title'), '');
  assert.deepEqual(payload(doc)[0], { must: 'low', size: 'M' });
});

test('block editor finds stored numbers among the options of a menu', () => {
  // This is how go-formgen writes the numbers 1, 2 and -1.5 as options.
  const [one, two, other] = ['eyJ0IjoibnVtYmVyIiwidiI6MX0', 'eyJ0IjoibnVtYmVyIiwidiI6Mn0', 'eyJ0IjoibnVtYmVyIiwidiI6LTEuNX0'].map((value) => `__fg_enum_v1:${value}`);
  const options = [one, two, other].map((value) => `<option value="${value}">${value}</option>`).join('');
  const template = `
    <select name="size">${options}</select><select name="sizes" multiple>${options}</select>
    <input name="level" type="radio" value="${one}" /><input name="level" type="radio" value="${two}" />
    <input name="levels[]" type="checkbox" value="${one}" /><input name="levels[]" type="checkbox" value="${two}" />`;
  const block = { size: 2, sizes: [-1.5, 1], level: 2, levels: [2] };
  const doc = openTemplate(template, [block]);
  assert.deepEqual(payload(doc), [block]);
  const chosen = (name) => Array.from(doc.querySelectorAll(`[data-block-item] [data-block-field-name="${name}"]`))
    .flatMap((control) => (control.checked ? [control.value] : Array.from(control.selectedOptions ?? [], (option) => option.value)));
  assert.deepEqual(['size', 'sizes', 'level', 'levels[]'].map(chosen), [[two], [one, other], [two], [two]]);

  change(field(doc, 'size'), one);
  assert.deepEqual(payload(doc), [{ ...block, size: one }]);
});

test('a stored time with seconds or a number with decimals does not stop the form', () => {
  const inputs = '<input name="at" type="time" /><input name="price" type="number" /><input name="count" type="number" />';
  const doc = openTemplate(inputs, [{ at: '10:20:30', price: 12.345, count: 3 }]);
  assert.ok(doc.querySelector('form').checkValidity());
  assert.deepEqual(['at', 'price', 'count'].map((name) => field(doc, name).step), ['any', 'any', '']);
  change(field(doc, 'price'), '12.5');
  assert.ok(doc.querySelector('form').checkValidity());
});

test('a stored value that browsers refuse does not stop the form', () => {
  const fields = `
    <input name="on" type="checkbox" required /><input name="link" type="url" required /><input name="at" type="datetime-local" required />
    <input name="size" type="number" max="5" required /><select name="kind" required><option value="a">A</option></select><input name="title" required />`;
  const block = { on: false, link: '/uploads/a.pdf', at: '2027-01-01T10:00:00Z', size: 7, kind: 'old', title: 'One' };
  const doc = openTemplate(fields, [block, {}]);
  const refused = () => Array.from(doc.querySelectorAll('[data-block-item]'), (item) => Array.from(item.querySelectorAll(':invalid'), (control) => control.dataset.blockFieldName));
  assert.deepEqual(refused(), [[], ['on', 'link', 'at', 'size', 'title']]);
  change(field(doc, 'link'), '/uploads/b.pdf');
  assert.deepEqual(payload(doc)[0], { ...block, link: '/uploads/b.pdf' });
  change(field(doc, 'title'), '');
  assert.deepEqual(refused()[0], ['title']);
});

// A control for a secret as go-admin renders it for a block. The page only gets
// the names of the secrets that are stored.
const secret = (name, control, removal = true) => `
  <div data-component="input">${control}
    <div data-stored-value hidden><p id="fg-${name}-stored" data-stored-value-note data-stored="Stored" data-stored-again="Enter again or keep" data-again="Enter again"></p>${removal ? `
      <div data-stored-value-removal hidden><input type="checkbox" id="fg-${name}-remove" data-block-ignore data-stored-value-remove /><label for="fg-${name}-remove">Remove</label></div>` : ''}
    </div>
  </div>`;

const secrets = `
  <input name="title" />
  ${secret('key', '<input id="fg-key" name="key" aria-describedby="fg-key-stored" />')}
  ${secret('must', '<input name="must" required data-validation-required="true" />', false)}
  ${secret('level', '<select name="level"><option value="low">Low</option><option value="high">High</option></select>')}
  ${secret('flag', '<input name="flag" type="checkbox" />')}
  ${secret('vault', '<textarea name="vault" data-json-editor-input="true">{}</textarea>')}
  ${secret('codes', entries('codes', `<input name="codes[0]" ${off} />`))}
  ${secret('pass', '<input name="login.pass" />')}<input name="login.user" />
  ${entries('rows', `<input name="rows[0].name" ${off} />${secret('pin', `<input name="rows[0].pin" ${off} />`)}`)}`;

const secretBlock = () => ({
  _hidden: { fields: ['codes', 'flag', 'key', 'level', 'must', 'vault'], row: 'block-1!' },
  title: 'One',
  login: { _hidden: { fields: ['pass'] }, user: 'ada' },
  rows: [
    { _hidden: { fields: ['pin'], row: 'row-1!' }, name: 'a' },
    { _hidden: { fields: ['pin'], row: 'row-2!' }, name: 'b' },
    { name: 'c' },
  ],
});

const note = (control) => {
  const part = control.closest('[data-component]').querySelector(':scope > [data-stored-value]');
  return part.hidden ? null : part.querySelector('p').textContent;
};
const removal = (control) => control.closest('[data-component]').querySelector('[data-stored-value-remove]');

test('block editor says which secrets are stored and keeps them', () => {
  const doc = openTemplate(secrets, [secretBlock(), { title: 'Two' }]);
  assert.deepEqual(payload(doc), [secretBlock(), { title: 'Two' }]);
  const names = ['key', 'must', 'level', 'flag', 'vault', 'login.pass', 'rows[0].pin', 'rows[1].pin'];
  names.forEach((name) => assert.equal(note(field(doc, name)), 'Stored', name));
  assert.equal(note(field(doc, 'rows[2].pin')), null);
  assert.equal(note(doc.querySelector('[data-block-item] [data-formgen-array-name="codes"]')), 'Stored');
  names.slice(0, 6).forEach((name) => assert.equal(note(field(doc, name, 1)), null, name));
  assert.equal(doc.querySelectorAll('[data-block-item]')[1].querySelector('p').textContent, '');
  assert.equal(field(doc, 'key').getAttribute('aria-describedby'), field(doc, 'key').closest('[data-component]').querySelector('p').id);

  // The stored value counts as filled in, and nothing looks like a choice.
  assert.ok(!field(doc, 'must').required && !field(doc, 'must').hasAttribute('data-validation-required') && field(doc, 'must', 1).required);
  assert.equal(field(doc, 'level').value, '');

  change(field(doc, 'title'), 'New');
  assert.deepEqual(payload(doc)[0], { ...secretBlock(), title: 'New' });
});

test('block editor sends new secrets, and the wish to remove stored ones', () => {
  const doc = openTemplate(secrets, [secretBlock()]);
  const { _hidden } = secretBlock();
  change(field(doc, 'key'), 'K');
  change(field(doc, 'level'), 'low');
  field(doc, 'flag').checked = true;
  change(field(doc, 'vault'), '{"a":1}');
  press(doc, 'add', 'codes');
  change(field(doc, 'codes[0]'), 'C');
  change(field(doc, 'login.pass'), 'P');
  change(field(doc, 'rows[1].pin'), '2');
  const [changed] = payload(doc);
  assert.deepEqual([changed.key, changed.level, changed.flag, changed.vault, changed.codes, changed.login.pass], ['K', 'low', true, { a: 1 }, ['C'], 'P']);
  assert.deepEqual(changed._hidden, { ..._hidden, removed: [] });
  assert.deepEqual(changed.rows.map((row) => [row.pin, row._hidden?.row]), [[undefined, 'row-1!'], ['2', 'row-2!'], [undefined, undefined]]);

  // Emptied again, the stored ones stay.
  change(field(doc, 'key'), '');
  change(field(doc, 'level'), '');
  field(doc, 'flag').checked = false;
  change(field(doc, 'vault'), '{}');
  press(doc, 'remove', 'codes[0]');
  change(field(doc, 'login.pass'), '');
  change(field(doc, 'rows[1].pin'), '');
  assert.deepEqual(payload(doc), [secretBlock()]);

  removal(field(doc, 'key')).click();
  removal(field(doc, 'login.pass')).click();
  removal(field(doc, 'rows[0].pin')).click();
  input(field(doc, 'key'));
  const [removed] = payload(doc);
  assert.deepEqual([removed._hidden.removed, removed.login._hidden.removed, removed.rows[0]._hidden], [['key'], ['pass'], { fields: ['pin'], row: 'row-1!', removed: ['pin'] }]);
  assert.ok(!('key' in removed) && !('pass' in removed.login));
  assert.equal(removal(field(doc, 'must')), null);

  removal(field(doc, 'key')).click();
  input(field(doc, 'key'));
  assert.deepEqual(payload(doc)[0]._hidden, _hidden);
});

test('block editor keeps each secret with its own row and block', () => {
  const doc = openTemplate(secrets, [secretBlock(), { title: 'Two' }]);
  press(doc, 'remove', 'rows[0]');
  press(doc, 'add', 'rows');
  change(field(doc, 'rows[2].name'), 'new');
  click(doc.querySelector('[data-block-move-down]'));
  const [first, second] = payload(doc);
  assert.deepEqual(first, { title: 'Two' });
  assert.deepEqual(second.rows, [secretBlock().rows[1], { name: 'c' }, { name: 'new' }]);
  assert.equal(second._hidden.row, 'block-1!');

  // Another list cannot keep them. The block says there what to enter again.
  const other = openTemplate(secrets, [secretBlock()], 2);
  const [{ _hidden, login, rows }] = dragToOtherList(other);
  assert.deepEqual([_hidden, login._hidden, rows[0]._hidden], [{ again: secretBlock()._hidden.fields }, { again: ['pass'] }, { again: ['pin'] }]);
  const dropped = other.querySelectorAll('[data-block-list]')[1].querySelector('[data-block-field-name="key"]');
  assert.equal(note(dropped), 'Enter again');
  assert.equal(removal(dropped).closest('[data-stored-value-removal]').hidden, true);
});

test('a menu asks again for a secret that was not saved', () => {
  const menu = '<select name="level" required><option value="low">Low</option><option value="high">High</option></select>';
  const doc = openTemplate(secret('level', menu, false), [{ _hidden: { again: ['level'] } }, {}]);
  // The browser stops the form until somebody chooses one.
  assert.deepEqual([field(doc, 'level').value, field(doc, 'level').checkValidity(), field(doc, 'level', 1).value], ['', false, 'low']);
  assert.ok(!('level' in payload(doc)[0]));
});

test('block editor asks again for secrets that were not saved', () => {
  const block = { ...secretBlock(), _hidden: { ...secretBlock()._hidden, again: ['key'], removed: ['vault'] }, login: { _hidden: { again: ['pass'] } } };
  const doc = openTemplate(secrets, [block]);
  assert.deepEqual(payload(doc), [block]);
  assert.deepEqual(['key', 'login.pass', 'vault'].map((name) => note(field(doc, name))), ['Enter again or keep', 'Enter again', 'Stored']);
  assert.ok(removal(field(doc, 'vault')).checked && !removal(field(doc, 'key')).checked);
  removal(field(doc, 'vault')).click();
  input(field(doc, 'key'));
  assert.deepEqual(payload(doc)[0]._hidden.removed, []);
});

test('block editor counts a stored secret as filled in', () => {
  const doc = openTemplate(secrets, []);
  const editor = doc.querySelector('[data-block-editor]');
  registerBlockTemplate(editor, { type: 'safe', label: 'Safe', requiredFields: ['must', 'title'], html: secrets });
  editor.querySelector('[data-block-output]').value = JSON.stringify([{ _type: 'safe', ...secretBlock() }, { _type: 'safe', title: 'Two' }]);
  initBlockEditor(editor);
  const problems = Array.from(doc.querySelectorAll('[data-block-item]'), (item) => item.querySelectorAll('[data-block-field-error]').length);
  assert.deepEqual(problems, [0, 1]);
});

test('every block and every entry has ids of its own', () => {
  const doc = openLists([storedLists()[0], storedLists()[0]]);
  press(doc, 'add', 'links', 1);
  const ids = Array.from(doc.querySelectorAll('[id]')).map((element) => element.id).filter((id) => id.startsWith('fg-'));
  assert.equal(new Set(ids).size, ids.length);
  const labels = Array.from(doc.querySelectorAll('[data-block-item] label'));
  assert.equal(labels.length, 12);
  labels.forEach((label) => {
    assert.ok(label.control);
    assert.equal(label.control.parentElement, label.parentElement);
  });
});

test('block editor keeps blocks that it cannot edit', () => {
  const blocks = [
    { _type: 'gone', items: [{ a: null }], 'x.y': 1 },
    { _type: 'hero', _schema: 'hero@v1.0.0', title: 'Hello' },
    { title: 'No type' },
    'text',
  ];
  const doc = setupEditor(editorMarkup(JSON.stringify([...blocks, null]))).window.document;
  initBlockEditors(doc);
  assert.deepEqual(getOutputPayload(doc), blocks);

  const cards = doc.querySelectorAll('[data-block-item]');
  assert.match(cards[0].textContent, /gone/);
  assert.match(cards[0].textContent, /cannot be edited here/);
  assert.equal(cards[0].querySelector('[data-block-schema-badge]'), null);
  input(cards[1].querySelector('[data-block-field-name="title"]'));
  click(cards[0].querySelector('[data-block-move-down]'));
  click(cards[2].querySelector('[data-block-remove]'));
  assert.deepEqual(getOutputPayload(doc), [blocks[1], blocks[0], blocks[3]]);
});

test('block editor finds the definition of a type with other separators', () => {
  const block = { _type: 'Rich_Text', _schema: 'rich-text@v1.0.0', body: 'Hello' };
  const doc = setupEditor(editorMarkup(JSON.stringify([block]))).window.document;
  registerBlockTemplate(doc.querySelector('[data-block-editor]'), {
    type: 'rich-text', label: 'Rich text', requiredFields: ['body'], html: '<input name="body" />',
  });
  initBlockEditors(doc);
  const body = doc.querySelector('[data-block-item] [data-block-field-name="body"]');
  assert.equal(body.value, 'Hello');
  assert.deepEqual(getOutputPayload(doc), [block]);
  change(body, '');
  assert.ok(doc.querySelector('[data-block-error-badge]'));
});

test('block editor starts once, also inside the element that go-formgen puts around it', () => {
  const doc = setupEditor(`<div data-component="block">${listEditor}</div>`).window.document;
  const block = { _type: 'card', _schema: 'card@v1.0.0', title: 'One' };
  doc.querySelector('[data-block-output]').value = JSON.stringify([block]);
  initBlockEditors(doc);
  initBlockEditors(doc);
  assert.equal(doc.querySelectorAll('[data-block-item]').length, 1);
  assert.deepEqual(getOutputPayload(doc), [block]);
});

test('block editor leaves a value alone that is no list of blocks', () => {
  const doc = setupEditor(editorMarkup('{"hero":{"title":"Hello"}}')).window.document;
  initBlockEditors(doc);
  doc.querySelector('form').dispatchEvent(new window.Event('submit'));
  assert.equal(doc.querySelector('[data-block-output]').value, '{"hero":{"title":"Hello"}}');

  doc.querySelector('[data-block-add-select]').value = 'hero';
  click(doc.querySelector('[data-block-add]'));
  assert.equal(getOutputPayload(doc).length, 1);
});

test('the type and the version of a block are not submitted with the form around it', () => {
  const doc = openLists(storedLists());
  const names = Array.from(new window.FormData(doc.querySelector('form')).keys());
  assert.ok(names.includes('blocks') && names.includes('blocks[0][title]'));
  assert.deepEqual(names.filter((name) => name.startsWith('_')), []);
});

test('block editor opens a collapsed block whose field stops the form', () => {
  const doc = setupEditor(editorMarkup('[{"_type":"hero","title":""}]')).window.document;
  initBlockEditors(doc);
  const item = doc.querySelector('[data-block-item]');
  click(item.querySelector('[data-block-collapse]'));
  item.querySelector('[data-block-field-name="title"]').dispatchEvent(new window.Event('invalid', { cancelable: true }));
  assert.ok(!item.querySelector('[data-block-body]').classList.contains('hidden'));
  assert.equal(item.querySelector('[data-block-collapse]').textContent, 'Collapse');
});

test('block editor supports collapse and removal', () => {
  const dom = setupEditor(editorMarkup());
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'hero';
  click(addButton);

  const item = doc.querySelector('[data-block-item]');
  const collapse = item.querySelector('[data-block-collapse]');
  const body = item.querySelector('[data-block-body]');

  click(collapse);
  assert.ok(body.classList.contains('hidden'));
  click(collapse);
  assert.ok(!body.classList.contains('hidden'));

  const remove = item.querySelector('[data-block-remove]');
  click(remove);

  assert.equal(doc.querySelectorAll('[data-block-item]').length, 0);
  assert.equal(getOutputPayload(doc).length, 0);
});

test('block editor reorders blocks with move controls', () => {
  const initial = JSON.stringify([
    { _type: 'hero', title: 'First' },
    { _type: 'gallery', caption: 'Second' },
  ]);
  const dom = setupEditor(editorMarkup(initial));
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const items = doc.querySelectorAll('[data-block-item]');
  assert.equal(items.length, 2);

  const moveDown = items[0].querySelector('[data-block-move-down]');
  click(moveDown);

  const payload = getOutputPayload(doc);
  assert.equal(payload[0]._type, 'gallery');
  assert.equal(payload[1]._type, 'hero');
});

test('block editor preserves existing _schema on edits', () => {
  const initial = JSON.stringify([
    { _type: 'hero', _schema: 'hero@v2.0.0', title: 'Old' },
  ]);
  const dom = setupEditor(editorMarkup(initial));
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const item = doc.querySelector('[data-block-item]');
  const titleInput = item.querySelector('[data-block-field-name="title"], input[name="title"], input[name^="blocks"]');
  titleInput.value = 'Updated';
  input(titleInput);

  const payload = getOutputPayload(doc);
  assert.equal(payload.length, 1);
  assert.equal(payload[0]._schema, 'hero@v2.0.0');
  assert.equal(payload[0].title, 'Updated');
});

// =============================================================================
// Phase 4: Manual Init Guard + Exported Functions
// =============================================================================

const manualInitMarkup = `
  <form>
    <div data-block-editor data-block-init="manual" data-block-sortable="true">
      <div data-block-empty></div>
      <div data-block-list></div>
      <input type="hidden" name="blocks" data-block-output value="" />
      <select data-block-add-select></select>
      <button type="button" data-block-add>Add</button>
      <template data-block-template data-block-type="hero" data-block-label="Hero">
        <label>Title <input name="title" /></label>
      </template>
    </div>
  </form>
`;

const libraryPickerMarkup = `
  <form>
    <div data-block-editor data-block-library-picker="true" data-block-sortable="true">
      <div data-block-empty></div>
      <div data-block-list></div>
      <input type="hidden" name="blocks" data-block-output value="" />
      <select data-block-add-select></select>
      <button type="button" data-block-add>Add</button>
    </div>
  </form>
`;

test('initBlockEditors skips elements with data-block-init="manual"', () => {
  const dom = setupEditor(manualInitMarkup);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  // The select should NOT have been populated with block type options
  // because initBlockEditor was never called
  const select = doc.querySelector('[data-block-add-select]');
  assert.equal(select.options.length, 0, 'manual init editor should not be auto-initialized');
});

test('initBlockEditors skips elements with data-block-library-picker="true"', () => {
  const dom = setupEditor(libraryPickerMarkup);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  assert.equal(select.options.length, 0, 'library picker editor should not be auto-initialized');
});

test('initBlockEditors still initializes normal editors alongside manual ones', () => {
  const mixed = `
    <form>
      <div id="auto" data-block-editor data-block-sortable="true">
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="auto_blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
        <template data-block-template data-block-type="hero" data-block-label="Hero">
          <label>Title <input name="title" /></label>
        </template>
      </div>
      <div id="manual" data-block-editor data-block-init="manual">
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="manual_blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
      </div>
    </form>
  `;
  const dom = setupEditor(mixed);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const autoSelect = doc.querySelector('#auto [data-block-add-select]');
  const manualSelect = doc.querySelector('#manual [data-block-add-select]');

  // Auto editor should be initialized (select populated with placeholder + hero)
  assert.ok(autoSelect.options.length > 0, 'auto editor should be initialized');
  // Manual editor should NOT be initialized
  assert.equal(manualSelect.options.length, 0, 'manual editor should not be initialized');
});

test('initBlockEditor can be called directly on a manual-init element', () => {
  const dom = setupEditor(manualInitMarkup);
  const doc = dom.window.document;

  // Directly call initBlockEditor bypassing the guard
  const root = doc.querySelector('[data-block-editor]');
  initBlockEditor(root);

  const select = doc.querySelector('[data-block-add-select]');
  // Should now have placeholder + hero option
  assert.ok(select.options.length > 0, 'direct initBlockEditor should initialize the editor');

  // Verify the editor is functional: add a block
  select.value = 'hero';
  click(doc.querySelector('[data-block-add]'));
  assert.equal(doc.querySelectorAll('[data-block-item]').length, 1);
});

test('registerBlockTemplate creates a template element with correct attributes', () => {
  const dom = setupEditor(`
    <form>
      <div data-block-editor data-block-init="manual">
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
      </div>
    </form>
  `);
  const doc = dom.window.document;
  const root = doc.querySelector('[data-block-editor]');

  registerBlockTemplate(root, {
    type: 'cta',
    label: 'Call to Action',
    icon: 'megaphone',
    schemaVersion: 'cta@v1.0.0',
    requiredFields: ['title', 'url'],
    html: '<label>Title <input name="title" /></label><label>URL <input name="url" /></label>',
  });

  const tpl = root.querySelector('template[data-block-template][data-block-type="cta"]');
  assert.ok(tpl, 'template element should exist');
  assert.equal(tpl.dataset.blockLabel, 'Call to Action');
  assert.equal(tpl.dataset.blockIcon, 'megaphone');
  assert.equal(tpl.dataset.blockSchemaVersion, 'cta@v1.0.0');
  assert.equal(tpl.dataset.blockRequiredFields, 'title,url');
});

test('registerBlockTemplate + initBlockEditor produces a working editor', () => {
  const dom = setupEditor(`
    <form>
      <div data-block-editor data-block-init="manual">
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
      </div>
    </form>
  `);
  const doc = dom.window.document;
  const root = doc.querySelector('[data-block-editor]');

  // Register templates dynamically
  registerBlockTemplate(root, {
    type: 'banner',
    label: 'Banner',
    html: '<label>Heading <input name="heading" /></label>',
  });

  registerBlockTemplate(root, {
    type: 'quote',
    label: 'Quote',
    icon: 'quote',
    html: '<label>Text <textarea name="text"></textarea></label>',
  });

  // Now initialize
  initBlockEditor(root);

  const select = doc.querySelector('[data-block-add-select]');
  // placeholder + banner + quote = 3 options
  assert.equal(select.options.length, 3, 'select should have placeholder + 2 block types');

  // Add a banner block
  select.value = 'banner';
  click(doc.querySelector('[data-block-add]'));

  const items = doc.querySelectorAll('[data-block-item]');
  assert.equal(items.length, 1);
  assert.equal(items[0].dataset.blockType, 'banner');

  // Fill in a value and check serialization
  const headingInput = items[0].querySelector('[data-block-field-name="heading"], input[name="heading"], input[name^="blocks"]');
  headingInput.value = 'Welcome';
  input(headingInput);

  const payload = getOutputPayload(doc);
  assert.equal(payload.length, 1);
  assert.equal(payload[0]._type, 'banner');
  assert.equal(payload[0].heading, 'Welcome');
});

// =============================================================================
// Phase 7: Block Instance Headers + Schema Badges
// =============================================================================

test('block header shows schema version badge (7.1)', () => {
  const dom = setupEditor(editorMarkup());
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'hero';
  click(addButton);

  const item = doc.querySelector('[data-block-item]');
  const schemaBadge = item.querySelector('[data-block-schema-badge]');
  assert.ok(schemaBadge, 'schema badge should exist');
  assert.ok(schemaBadge.textContent.includes('hero@'), 'badge should show schema version');
});

test('block header preserves schema version from existing data (7.1)', () => {
  const initial = JSON.stringify([
    { _type: 'hero', _schema: 'hero@v2.0.0', title: 'Test' },
  ]);
  const dom = setupEditor(editorMarkup(initial));
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const item = doc.querySelector('[data-block-item]');
  const schemaBadge = item.querySelector('[data-block-schema-badge]');
  assert.ok(schemaBadge, 'schema badge should exist');
  assert.equal(schemaBadge.textContent, 'hero@v2.0.0', 'badge should show preserved version');
});

const requiredFieldsMarkup = `
  <form>
    <div data-block-editor data-block-sortable="true">
      <div data-block-empty></div>
      <div data-block-list></div>
      <input type="hidden" name="blocks" data-block-output value="" />
      <select data-block-add-select></select>
      <button type="button" data-block-add>Add</button>
      <template data-block-template data-block-type="contact" data-block-label="Contact" data-block-required-fields="name,email">
        <div data-component="text"><label>Name <input name="name" /></label></div>
        <div data-component="text"><label>Email <input name="email" /></label></div>
        <div data-component="text"><label>Phone <input name="phone" /></label></div>
      </template>
    </div>
  </form>
`;

test('required fields show asterisk indicators (7.2)', () => {
  const dom = setupEditor(requiredFieldsMarkup);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'contact';
  click(addButton);

  const item = doc.querySelector('[data-block-item]');
  const requiredIndicators = item.querySelectorAll('[data-required-indicator]');
  assert.equal(requiredIndicators.length, 2, 'should have 2 required indicators (name and email)');

  // Phone should NOT have indicator
  const phoneField = item.querySelector('[name="phone"], [data-block-field-name="phone"]');
  assert.ok(phoneField, 'phone field should exist');
  assert.ok(!phoneField.hasAttribute('data-block-required'), 'phone should not be marked as required');
});

test('required fields are marked with data-block-required attribute (7.2)', () => {
  const dom = setupEditor(requiredFieldsMarkup);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'contact';
  click(addButton);

  const item = doc.querySelector('[data-block-item]');
  const requiredFields = item.querySelectorAll('[data-block-required]');
  assert.equal(requiredFields.length, 2, 'should have 2 required fields marked');
});

test('validation errors show error badge in header (7.3)', () => {
  const dom = setupEditor(requiredFieldsMarkup);
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  const select = doc.querySelector('[data-block-add-select]');
  const addButton = doc.querySelector('[data-block-add]');

  select.value = 'contact';
  click(addButton);

  // Block is added with empty required fields — should show validation errors
  const item = doc.querySelector('[data-block-item]');
  const errorBadge = item.querySelector('[data-block-error-badge]');
  assert.ok(errorBadge, 'error badge should exist in header');
  assert.ok(errorBadge.textContent.includes('2'), 'should show 2 errors');
  assert.ok(item.classList.contains('block-item--invalid'), 'block should be marked invalid');
});

test('enhanced headers do not break drag/drop controls (7.4)', () => {
  const initial = JSON.stringify([
    { _type: 'hero', title: 'First' },
    { _type: 'gallery', caption: 'Second' },
  ]);
  const dom = setupEditor(editorMarkup(initial));
  initBlockEditors(dom.window.document);

  const doc = dom.window.document;
  let items = doc.querySelectorAll('[data-block-item]');
  assert.equal(items.length, 2);

  // Schema badges exist
  assert.ok(items[0].querySelector('[data-block-schema-badge]'), 'first block should have schema badge');
  assert.ok(items[1].querySelector('[data-block-schema-badge]'), 'second block should have schema badge');

  // Move down still works
  const moveDown = items[0].querySelector('[data-block-move-down]');
  click(moveDown);

  const payload = getOutputPayload(doc);
  assert.equal(payload[0]._type, 'gallery', 'reorder should still work');
  assert.equal(payload[1]._type, 'hero');

  // Collapse still works
  items = doc.querySelectorAll('[data-block-item]');
  const collapseBtn = items[0].querySelector('[data-block-collapse]');
  const body = items[0].querySelector('[data-block-body]');
  click(collapseBtn);
  assert.ok(body.classList.contains('hidden'), 'collapse should still work');

  // Remove still works
  const removeBtn = items[0].querySelector('[data-block-remove]');
  click(removeBtn);
  assert.equal(doc.querySelectorAll('[data-block-item]').length, 1, 'remove should still work');
});

test('registerBlockTemplate omits optional attributes when not provided', () => {
  const dom = setupEditor(`
    <form>
      <div data-block-editor data-block-init="manual">
        <div data-block-empty></div>
        <div data-block-list></div>
        <input type="hidden" name="blocks" data-block-output value="" />
        <select data-block-add-select></select>
        <button type="button" data-block-add>Add</button>
      </div>
    </form>
  `);
  const doc = dom.window.document;
  const root = doc.querySelector('[data-block-editor]');

  registerBlockTemplate(root, {
    type: 'text',
    label: 'Text Block',
    html: '<label>Body <textarea name="body"></textarea></label>',
  });

  const tpl = root.querySelector('template[data-block-template][data-block-type="text"]');
  assert.ok(tpl, 'template element should exist');
  assert.equal(tpl.dataset.blockLabel, 'Text Block');
  assert.equal(tpl.dataset.blockIcon, undefined, 'icon should not be set');
  assert.equal(tpl.dataset.blockSchemaVersion, undefined, 'schemaVersion should not be set');
  assert.equal(tpl.dataset.blockRequiredFields, undefined, 'requiredFields should not be set');
});
