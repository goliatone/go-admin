import test from 'node:test';
import assert from 'node:assert/strict';
import { JSDOM } from 'jsdom';

const BROKEN = '{"ui.theme": "dark"';

// Each page gets its own copy of the script, because it starts by itself.
let pages = 0;

/** The page's template writes true and false like this. */
const asInPage = (value) => (value ? 'True' : 'False');

async function openPreferences(text, { strict = false, checksItself = true } = {}) {
  const dom = new JSDOM(
    `<div data-preferences-form data-json-editor-strict="${asInPage(strict)}">
      <form>
        <div data-json-editor="true" ${checksItself ? 'data-json-editor-type="string"' : ''} data-json-editor-state="invalid">
          <textarea name="raw_ui" data-json-editor-input="true" aria-invalid="true"></textarea>
        </div>
      </form>
    </div>`,
    { url: 'http://localhost' }
  );
  globalThis.document = dom.window.document;
  const field = document.querySelector('textarea');
  field.value = text;
  await import(`../dist/formgen/preferences.js?page=${++pages}`);

  const send = (target, type) => {
    const event = new dom.window.Event(type, { bubbles: type !== 'blur', cancelable: type === 'submit' });
    target.dispatchEvent(event);
    return event;
  };
  return {
    field,
    editor: field.closest('[data-json-editor]'),
    type(value) {
      field.value = value;
      send(field, 'input');
      send(field, 'blur');
    },
    /** Reports whether the script lets the form go. */
    submit: () => !send(field.form, 'submit').defaultPrevented,
  };
}

test('preferences leave the error state of the JSON editor alone', async () => {
  for (const strict of [false, true]) {
    const { field, editor, type } = await openPreferences(BROKEN, { strict });
    type(`${BROKEN},`);
    assert.equal(field.getAttribute('aria-invalid'), 'true');
    assert.equal(editor.getAttribute('data-json-editor-state'), 'invalid');
    assert.equal(field.validationMessage, '', 'expected only the message of the editor');
  }
});

test('strict preferences take nothing but an object', async () => {
  const { field, type, submit } = await openPreferences('{}', { strict: true });
  for (const text of ['["ui.theme"]', '5', 'null']) {
    type(text);
    assert.equal(field.validationMessage, 'raw_ui must be a JSON object');
    assert.equal(submit(), false);
    assert.equal(field.value, text);
  }
  for (const text of ['', '{"ui.theme":"dark"}']) {
    type(text);
    assert.equal(field.validationMessage, '');
    assert.equal(submit(), true);
  }
});

test('strict preferences refuse broken JSON where the JSON editor does not', async () => {
  const { field, submit } = await openPreferences(BROKEN, { strict: true, checksItself: false });
  assert.equal(field.validationMessage, 'raw_ui must be valid JSON');
  assert.equal(submit(), false);
  assert.equal(field.value, BROKEN);
});

test('preferences that are not strict leave the rest to the server and indent valid JSON', async () => {
  for (const [text, sent] of [['{"ui.theme":"dark"}', '{\n  "ui.theme": "dark"\n}'], ['[1]', '[\n  1\n]'], [BROKEN, BROKEN], ['', '']]) {
    const { field, type, submit } = await openPreferences('{}');
    type(text);
    assert.equal(submit(), true);
    assert.equal(field.value, sent);
  }
});
