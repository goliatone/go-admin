import { parseJSONValue } from '../shared/json-parse.js';

(() => {
  const ROOT_SELECTOR = '[data-preferences-form]';
  const INPUT_SELECTOR = 'textarea[name="raw_ui"]';
  const JSON_EDITOR_SELECTOR = '[data-json-editor="true"]';
  // An editor with this attribute refuses broken JSON itself and says what is
  // wrong. go-formgen v0.35.1 does not have it yet.
  const CHECKS_ITSELF_ATTR = 'data-json-editor-type';
  const INVALID_JSON_MESSAGE = 'raw_ui must be valid JSON';
  const INVALID_TYPE_MESSAGE = 'raw_ui must be a JSON object';

  const isObject = (value: unknown): value is Record<string, unknown> => {
    return !!value && typeof value === 'object' && !Array.isArray(value);
  };

  const parseJSON = (raw: string): { value: unknown; empty: boolean; error?: string } => {
    const trimmed = raw.trim();
    if (!trimmed) {
      return { value: null, empty: true };
    }
    let parseError: unknown = null;
    const value = parseJSONValue<unknown>(trimmed, null, {
      onError: (error) => {
        parseError = error;
      },
    });
    if (parseError) {
      const message = parseError instanceof Error ? parseError.message : INVALID_JSON_MESSAGE;
      return { value: null, empty: false, error: message };
    }
    return { value, empty: false };
  };

  const setValidity = (input: HTMLTextAreaElement, root: HTMLElement | null, message: string) => {
    input.setCustomValidity(message);
    if (message) {
      input.setAttribute('aria-invalid', 'true');
      if (root) {
        root.setAttribute('data-json-editor-state', 'invalid');
      }
      return;
    }
    input.removeAttribute('aria-invalid');
    if (root) {
      root.setAttribute('data-json-editor-state', 'valid');
    }
  };

  const validateRawUI = (input: HTMLTextAreaElement, root: HTMLElement | null): boolean => {
    const parsed = parseJSON(input.value || '');
    if (parsed.error && root?.hasAttribute(CHECKS_ITSELF_ATTR)) {
      input.setCustomValidity('');
      return true;
    }

    let message = '';
    if (parsed.error) {
      message = INVALID_JSON_MESSAGE;
    } else if (!parsed.empty && !isObject(parsed.value)) {
      message = INVALID_TYPE_MESSAGE;
    }
    setValidity(input, root, message);
    return !message;
  };

  const normalizeRawUI = (input: HTMLTextAreaElement) => {
    const parsed = parseJSON(input.value || '');
    if (!parsed.empty && !parsed.error) {
      input.value = JSON.stringify(parsed.value, null, 2);
    }
  };

  const initContainer = (container: HTMLElement) => {
    const form = container.querySelector<HTMLFormElement>('form');
    const input = container.querySelector<HTMLTextAreaElement>(INPUT_SELECTOR);
    if (!form || !input) {
      return;
    }

    // The template writes True or False.
    const strict = container.dataset.jsonEditorStrict?.toLowerCase() === 'true';
    const root = input.closest<HTMLElement>(JSON_EDITOR_SELECTOR);

    if (strict) {
      const handleLiveValidation = () => validateRawUI(input, root);
      input.addEventListener('input', handleLiveValidation);
      input.addEventListener('blur', handleLiveValidation);
      handleLiveValidation();
    }

    form.addEventListener('submit', (event) => {
      if (strict && !validateRawUI(input, root)) {
        event.preventDefault();
        input.reportValidity();
        return;
      }
      normalizeRawUI(input);
    });
  };

  const boot = () => {
    document.querySelectorAll<HTMLElement>(ROOT_SELECTOR).forEach(initContainer);
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot);
  } else {
    boot();
  }
})();
