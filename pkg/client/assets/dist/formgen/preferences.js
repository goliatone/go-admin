import { parseJSONValue as b } from "../shared/json-parse.js";
(() => {
  const d = "[data-preferences-form]", c = 'textarea[name="raw_ui"]', f = '[data-json-editor="true"]', m = "data-json-editor-type", i = "raw_ui must be valid JSON", E = "raw_ui must be a JSON object", S = (e) => !!e && typeof e == "object" && !Array.isArray(e), o = (e) => {
    const r = e.trim();
    if (!r) return {
      value: null,
      empty: !0
    };
    let t = null;
    const a = b(r, null, { onError: (n) => {
      t = n;
    } });
    return t ? {
      value: null,
      empty: !1,
      error: t instanceof Error ? t.message : i
    } : {
      value: a,
      empty: !1
    };
  }, v = (e, r, t) => {
    if (e.setCustomValidity(t), t) {
      e.setAttribute("aria-invalid", "true"), r && r.setAttribute("data-json-editor-state", "invalid");
      return;
    }
    e.removeAttribute("aria-invalid"), r && r.setAttribute("data-json-editor-state", "valid");
  }, l = (e, r) => {
    const t = o(e.value || "");
    if (t.error && r?.hasAttribute(m))
      return e.setCustomValidity(""), !0;
    let a = "";
    return t.error ? a = i : !t.empty && !S(t.value) && (a = E), v(e, r, a), !a;
  }, y = (e) => {
    const r = o(e.value || "");
    !r.empty && !r.error && (e.value = JSON.stringify(r.value, null, 2));
  }, O = (e) => {
    const r = e.querySelector("form"), t = e.querySelector(c);
    if (!r || !t) return;
    const a = e.dataset.jsonEditorStrict?.toLowerCase() === "true", n = t.closest(f);
    if (a) {
      const s = () => l(t, n);
      t.addEventListener("input", s), t.addEventListener("blur", s), s();
    }
    r.addEventListener("submit", (s) => {
      if (a && !l(t, n)) {
        s.preventDefault(), t.reportValidity();
        return;
      }
      y(t);
    });
  }, u = () => {
    document.querySelectorAll(d).forEach(O);
  };
  document.readyState === "loading" ? document.addEventListener("DOMContentLoaded", u) : u();
})();

//# sourceMappingURL=preferences.js.map