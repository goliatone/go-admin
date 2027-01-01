import { onReady as pe } from "../shared/dom-ready.js";
import { parseJSONArray as W, parseJSONValue as ee } from "../shared/json-parse.js";
var K = /* @__PURE__ */ new WeakMap();
function te(t) {
  const e = ee(t, null);
  return e && typeof e == "object" ? e : {};
}
function ne(t) {
  return te(t.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function re(t) {
  if (t == null) return;
  const e = t.trim().toLowerCase();
  if (e === "true") return !0;
  if (e === "false") return !1;
}
function be(t) {
  const e = t.querySelector("[data-block-list]"), r = t.querySelector("input[data-block-output]");
  if (!e || !r) return null;
  const n = t.querySelector("[data-block-add-select]"), o = t.querySelector("[data-block-add]"), l = t.querySelector("[data-block-empty]");
  return {
    root: t,
    list: e,
    output: r,
    addSelect: n ?? void 0,
    addButton: o ?? void 0,
    emptyState: l ?? void 0
  };
}
function V(t) {
  return t.replace(/\]/g, "").split(/\.|\[/).map((e) => e.trim()).filter((e) => e.length > 0);
}
function ge(t, e, r) {
  if (!t) return r;
  const n = V(r);
  let o = `${t}[${e}]`;
  for (const l of n) o += `[${l}]`;
  return o;
}
function oe(t, e) {
  if (!t || !e) return;
  const r = V(e);
  let n = t;
  for (const o of r) {
    if (n == null) return;
    n = n[o];
  }
  return n;
}
function he(t, e, r) {
  if (!e) return;
  const n = V(e);
  if (n.length === 0) return;
  let o = t;
  n.forEach((l, m) => {
    const v = m === n.length - 1, E = n[m + 1], A = E !== void 0 && /^\d+$/.test(E);
    if (v) {
      if (l === "") return;
      o[l] = r;
      return;
    }
    (o[l] == null || typeof o[l] != "object") && (o[l] = A ? [] : {}), o = o[l];
  });
}
function ke(t) {
  if (t.length === 0) return;
  const e = t[0];
  if (e instanceof HTMLSelectElement && e.multiple) return Array.from(e.selectedOptions).map((r) => r.value);
  if (e instanceof HTMLInputElement) {
    if (e.type === "radio") {
      const r = t.find((n) => n.checked);
      return r ? r.value : void 0;
    }
    if (e.type === "checkbox")
      return t.length > 1 ? t.filter((r) => r.checked).map((r) => r.value) : e.checked;
  }
  return e.hasAttribute("data-json-editor-input") ? ee(e.value, e.value) : e.value;
}
function ye(t) {
  const e = [];
  return t.forEach((r) => {
    if (r instanceof HTMLInputElement && r.type === "checkbox") {
      r.checked && e.push(r.value);
      return;
    }
    if (r instanceof HTMLSelectElement && r.multiple) {
      e.push(...Array.from(r.selectedOptions).map((n) => n.value));
      return;
    }
    r instanceof HTMLInputElement && r.type === "hidden" && r.value.trim() === "" || e.push(r.value);
  }), e;
}
function xe(t) {
  return t.endsWith("[]") ? t.slice(0, -2) : t;
}
function ve(t) {
  return te(t.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function ae(t, e) {
  if (e.endsWith("[]") || t.name.endsWith("[]")) return !0;
  const r = ve(t);
  return r.multiple === !0 || r.multiple === "true";
}
function Ee(t, e) {
  if (e == null) return;
  if (t instanceof HTMLInputElement) {
    if (t.type === "checkbox") {
      Array.isArray(e) ? t.checked = e.map(String).includes(t.value) : typeof e == "boolean" ? t.checked = e : t.checked = String(e) === t.value || e === !0;
      return;
    }
    if (t.type === "radio") {
      t.checked = String(e) === t.value;
      return;
    }
  }
  if (t instanceof HTMLSelectElement && t.multiple) {
    const n = Array.isArray(e) ? e.map(String) : [String(e)];
    Array.from(t.options).forEach((o) => {
      o.selected = n.includes(o.value);
    });
    return;
  }
  t.value = typeof e == "object" && !ae(t, t.name) ? JSON.stringify(e, null, t instanceof HTMLTextAreaElement ? 2 : 0) : String(e);
  const r = t.closest("[data-json-editor]")?.querySelector("[data-json-editor-preview]");
  r && (r.textContent = t.value);
}
var le = /* @__PURE__ */ new WeakMap();
function ce(t) {
  const e = /* @__PURE__ */ new Map();
  t.querySelectorAll("input, select, textarea").forEach((n) => {
    if (n.dataset.blockIgnore === "true" || n.hasAttribute("data-block-ignore")) return;
    const o = n.getAttribute("data-block-field-name") || n.name || "";
    o && (e.has(o) || e.set(o, []), e.get(o).push(n));
  });
  const r = /* @__PURE__ */ new Map();
  return e.forEach((n, o) => {
    const l = n.some((m) => ae(m, o));
    r.set(o, l ? ye(n) : ke(n));
  }), r;
}
function Ae(t, e) {
  const r = /* @__PURE__ */ new Map();
  ce(t).forEach((n, o) => {
    const l = oe(e, o);
    l !== void 0 && r.set(o, {
      shown: JSON.stringify(n),
      value: l
    });
  }), le.set(t, r);
}
function z(t) {
  const e = {}, r = le.get(t);
  return ce(t).forEach((n, o) => {
    const l = r?.get(o), m = l && l.shown === JSON.stringify(n) ? l.value : n;
    m !== void 0 && he(e, xe(o), m);
  }), e;
}
function Ce(t, e) {
  const r = /* @__PURE__ */ new Map();
  return t.querySelectorAll("template[data-block-template]").forEach((n) => {
    const o = n.dataset.blockType?.trim();
    if (!o) return;
    const l = n.dataset.blockLabel?.trim() || o, m = n.dataset.blockIcon?.trim(), v = re(n.dataset.blockCollapsed), E = n.dataset.blockSchemaVersion?.trim() || ie(o, e.schemaVersionPattern), A = n.dataset.blockRequiredFields?.trim(), L = A ? A.split(",").map((c) => c.trim()).filter(Boolean) : e.requiredFields?.[o] || [];
    r.set(o, {
      type: o,
      label: l,
      icon: m || void 0,
      collapsed: v,
      schemaVersion: E,
      requiredFields: L,
      template: n
    });
  }), r;
}
function se(t, e) {
  const r = K.get(t) ?? /* @__PURE__ */ new Map(), n = Ce(t, e);
  return r.clear(), n.forEach((o, l) => r.set(l, o)), K.set(t, r), r;
}
function ie(t, e) {
  return e ? e.replace("{type}", t) : `${t}@v1.0.0`;
}
function Se(t, e, r) {
  const n = e && typeof e._schema == "string" ? e._schema.trim() : "";
  return n || (t.schemaVersion ? t.schemaVersion : ie(t.type, r));
}
function Le(t, e) {
  const r = [], n = e.requiredFields || [];
  for (const o of n) {
    const l = t.querySelector(`[name="${o}"], [data-block-field-name="${o}"]`);
    if (!l) continue;
    let m = !1;
    if (l instanceof HTMLInputElement)
      if (l.type === "checkbox") m = !l.checked;
      else if (l.type === "radio") {
        const v = t.querySelectorAll(`[name="${l.name}"]`);
        m = !Array.from(v).some((E) => E.checked);
      } else m = !l.value.trim();
    else l instanceof HTMLSelectElement ? m = !l.value || l.value === "" : m = !l.value.trim();
    m && r.push({
      field: o,
      message: `${o} is required`
    });
  }
  return r;
}
function Be(t, e) {
  if (qe(t), e.length === 0) return;
  t.classList.add("block-item--invalid"), t.dataset.blockValid = "false";
  const r = t.querySelector("[data-block-header]");
  if (r) {
    const n = document.createElement("span");
    n.className = "block-error-badge text-xs text-red-600 bg-red-50 px-2 py-0.5 rounded-full dark:bg-red-900/20 dark:text-red-400", n.textContent = `${e.length} error${e.length > 1 ? "s" : ""}`, n.setAttribute("data-block-error-badge", "true"), r.querySelector(".flex")?.appendChild(n);
  }
  for (const n of e) {
    const o = t.querySelector(`[name="${n.field}"], [data-block-field-name="${n.field}"]`);
    if (o) {
      o.classList.add("border-red-500", "focus:ring-red-500");
      const l = o.closest("[data-component]");
      if (l) {
        const m = document.createElement("p");
        m.className = "block-field-error text-xs text-red-600 mt-1 dark:text-red-400", m.textContent = n.message, m.setAttribute("data-block-field-error", "true"), l.appendChild(m);
      }
    }
  }
}
function qe(t) {
  t.classList.remove("block-item--invalid"), t.dataset.blockValid = "true", t.querySelectorAll("[data-block-error-badge]").forEach((e) => e.remove()), t.querySelectorAll("[data-block-field-error]").forEach((e) => e.remove()), t.querySelectorAll(".border-red-500").forEach((e) => {
    e.classList.remove("border-red-500", "focus:ring-red-500");
  });
}
function we(t, e) {
  for (const r of e) {
    const n = t.querySelector(`[name="${r}"], [data-block-field-name="${r}"]`);
    if (!n) continue;
    n.setAttribute("data-block-required", "true");
    const o = n.closest("[data-component]")?.querySelector("label") ?? n.closest("label");
    if (o && !o.querySelector("[data-required-indicator]")) {
      const l = document.createElement("span");
      l.className = "block-required-indicator text-red-500 ml-0.5", l.textContent = " *", l.setAttribute("data-required-indicator", "true"), l.setAttribute("aria-hidden", "true"), o.appendChild(l);
    }
  }
}
function G(t, e) {
  const r = [];
  if (!Array.isArray(t) || !Array.isArray(e)) return {
    hasConflicts: !1,
    conflicts: [],
    embeddedCount: Array.isArray(t) ? t.length : 0,
    legacyCount: Array.isArray(e) ? e.length : 0
  };
  t.length, e.length;
  const n = Math.max(t.length, e.length);
  for (let o = 0; o < n; o++) {
    const l = t[o] || {}, m = e[o] || {}, v = l._type || m._type || `block_${o}`, E = /* @__PURE__ */ new Set([...Object.keys(l), ...Object.keys(m)]);
    for (const A of E) {
      if (A.startsWith("_")) continue;
      const L = l[A], c = m[A];
      F(L, c) || r.push({
        blockIndex: o,
        blockType: v,
        field: A,
        embeddedValue: L,
        legacyValue: c
      });
    }
  }
  return {
    hasConflicts: r.length > 0 || t.length !== e.length,
    conflicts: r,
    embeddedCount: t.length,
    legacyCount: e.length
  };
}
function F(t, e) {
  if (t === e) return !0;
  if (t == null || e == null) return t === e;
  if (typeof t != typeof e) return !1;
  if (Array.isArray(t) && Array.isArray(e))
    return t.length !== e.length ? !1 : t.every((r, n) => F(r, e[n]));
  if (typeof t == "object") {
    const r = Object.keys(t), n = Object.keys(e);
    return r.length !== n.length ? !1 : r.every((o) => F(t[o], e[o]));
  }
  return !1;
}
function Ie(t) {
  const e = document.createElement("div");
  e.className = "block-conflict-report border border-amber-200 bg-amber-50 rounded-lg p-4 mb-4 dark:bg-amber-900/20 dark:border-amber-700", e.setAttribute("data-block-conflict-report", "true");
  const r = document.createElement("div");
  r.className = "flex items-center gap-2 mb-3";
  const n = document.createElement("span");
  n.className = "text-amber-600 dark:text-amber-400", n.innerHTML = '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>';
  const o = document.createElement("span");
  o.className = "font-medium text-amber-800 dark:text-amber-200", o.textContent = "Block Conflicts Detected", r.appendChild(n), r.appendChild(o), e.appendChild(r);
  const l = document.createElement("p");
  if (l.className = "text-sm text-amber-700 dark:text-amber-300 mb-3", l.textContent = `Embedded blocks (${t.embeddedCount}) differ from legacy blocks (${t.legacyCount}). Embedded blocks are authoritative.`, e.appendChild(l), t.conflicts.length > 0) {
    const E = document.createElement("details");
    E.className = "text-sm";
    const A = document.createElement("summary");
    A.className = "cursor-pointer text-amber-600 hover:text-amber-700 dark:text-amber-400 dark:hover:text-amber-300 font-medium", A.textContent = `View ${t.conflicts.length} field conflict${t.conflicts.length > 1 ? "s" : ""}`, E.appendChild(A);
    const L = document.createElement("ul");
    L.className = "mt-2 space-y-1 pl-4";
    for (const c of t.conflicts.slice(0, 10)) {
      const T = document.createElement("li");
      T.className = "text-amber-700 dark:text-amber-300", T.innerHTML = `<span class="font-mono text-xs">${c.blockType}[${c.blockIndex}].${c.field}</span>: <span class="text-green-600 dark:text-green-400">embedded</span> vs <span class="text-red-600 dark:text-red-400">legacy</span>`, L.appendChild(T);
    }
    if (t.conflicts.length > 10) {
      const c = document.createElement("li");
      c.className = "text-amber-600 dark:text-amber-400 italic", c.textContent = `...and ${t.conflicts.length - 10} more`, L.appendChild(c);
    }
    E.appendChild(L), e.appendChild(E);
  }
  const m = document.createElement("div");
  m.className = "mt-3 flex gap-2";
  const v = document.createElement("button");
  return v.type = "button", v.className = "text-xs px-3 py-1 rounded border border-amber-300 text-amber-700 hover:bg-amber-100 dark:border-amber-600 dark:text-amber-300 dark:hover:bg-amber-900/40", v.textContent = "Dismiss", v.addEventListener("click", () => e.remove()), m.appendChild(v), e.appendChild(m), e;
}
function Q(t, e) {
  if (t.querySelector("[data-block-conflict-report]")?.remove(), !e.hasConflicts) return;
  const r = Ie(e), n = t.querySelector("[data-block-list]");
  n ? n.parentElement?.insertBefore(r, n) : t.insertBefore(r, t.firstChild);
}
function Te() {
  const t = document.createElement("div");
  return t.className = "block-drop-indicator", t.setAttribute("data-block-drop-indicator", "true"), t.setAttribute("aria-hidden", "true"), t;
}
function X(t, e, r) {
  I(t);
  const n = Te();
  return e ? r === "before" ? e.parentElement?.insertBefore(n, e) : e.parentElement?.insertBefore(n, e.nextSibling) : t.appendChild(n), n;
}
function I(t) {
  t.querySelectorAll("[data-block-drop-indicator]").forEach((e) => e.remove());
}
function D(t, e, r) {
  const n = Array.from(t.querySelectorAll("[data-block-item]"));
  for (const o of n) {
    if (o === r) continue;
    const l = o.getBoundingClientRect();
    if (e >= l.top && e <= l.bottom) return {
      item: o,
      position: e < l.top + l.height / 2 ? "before" : "after"
    };
  }
  if (n.length > 0) {
    const o = n[n.length - 1];
    if (o !== r && e > o.getBoundingClientRect().bottom)
      return {
        item: o,
        position: "after"
      };
  }
  return null;
}
function Z(t, e) {
  const r = Array.from(t.querySelectorAll("[data-block-item]")), n = /* @__PURE__ */ new Map();
  r.forEach((o) => {
    n.set(o, o.getBoundingClientRect());
  }), t.offsetHeight, r.forEach((o) => {
    const l = n.get(o);
    if (!l) return;
    const m = o.getBoundingClientRect(), v = l.top - m.top;
    Math.abs(v) < 1 || o.animate([{ transform: `translateY(${v}px)` }, { transform: "translateY(0)" }], {
      duration: 200,
      easing: "ease-out"
    });
  }), e.animate([{
    transform: "scale(1.02)",
    boxShadow: "0 4px 12px rgba(0, 0, 0, 0.15)"
  }, {
    transform: "scale(1)",
    boxShadow: "none"
  }], {
    duration: 200,
    easing: "ease-out"
  });
}
function Ne() {
  const t = document.getElementById("block-editor-live-region");
  if (t) return t;
  const e = document.createElement("div");
  return e.id = "block-editor-live-region", e.setAttribute("aria-live", "polite"), e.setAttribute("aria-atomic", "true"), e.className = "sr-only", e.style.cssText = "position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0;", document.body.appendChild(e), e;
}
function B(t) {
  const e = Ne();
  e.textContent = "", requestAnimationFrame(() => {
    e.textContent = t;
  });
}
function N(t, e) {
  const r = Array.from(t.querySelectorAll("[data-block-item]")), n = r.indexOf(e) + 1, o = r.length;
  return {
    label: e.querySelector("[data-block-header] span")?.textContent || e.dataset.blockType || "Block",
    position: n,
    total: o
  };
}
function $e(t, e, r = 50, n = 10) {
  const o = () => {
    if (!e.dragging) {
      e.scrollInterval && (clearInterval(e.scrollInterval), e.scrollInterval = null);
      return;
    }
    const l = t.getBoundingClientRect(), m = e.touchCurrentY;
    m < l.top + r ? t.scrollTop -= n : m > l.bottom - r && (t.scrollTop += n);
  };
  e.scrollInterval || (e.scrollInterval = window.setInterval(o, 16));
}
function De(t, e) {
  const r = t.querySelectorAll('[name="_type"], [data-block-type-input]');
  if (r.length === 0) {
    const n = document.createElement("input");
    n.type = "hidden", n.name = "_type", n.value = e, n.readOnly = !0, n.setAttribute("data-block-type-input", "true"), n.setAttribute("data-block-ignore", "true"), t.appendChild(n);
    return;
  }
  r.forEach((n) => {
    n.setAttribute("data-block-type-input", "true"), n.setAttribute("data-block-ignore", "true"), n instanceof HTMLInputElement ? (n.value = e, n.readOnly = !0) : n instanceof HTMLSelectElement ? (Array.from(n.options).forEach((l) => {
      l.selected = l.value === e;
    }), n.disabled = !0) : (n.value = e, n.readOnly = !0);
    const o = n.closest("[data-component]");
    o && o.classList.add("hidden");
  });
}
function Me(t, e) {
  const r = t.querySelectorAll('[name="_schema"], [data-block-schema-input]');
  if (r.length === 0) {
    const n = document.createElement("input");
    n.type = "hidden", n.name = "_schema", n.value = e, n.setAttribute("data-block-schema-input", "true"), n.setAttribute("data-block-ignore", "true"), t.appendChild(n);
    return;
  }
  r.forEach((n) => {
    n.setAttribute("data-block-schema-input", "true"), n.setAttribute("data-block-ignore", "true"), n.value = e, n.readOnly = !0;
    const o = n.closest("[data-component]");
    o && o.classList.add("hidden");
  });
}
function He(t) {
  const e = be(t);
  if (!e) return;
  const r = ne(t), n = se(t, r), o = t.dataset.blockField || e.output.name, l = re(t.dataset.blockSortable), m = r.sortable ?? l ?? !1, v = r.allowDrag ?? m, E = r.addLabel || e.addButton?.dataset.blockAddLabel || "Add block", A = r.emptyLabel || e.emptyState?.dataset.blockEmptyLabel || "No blocks added yet.", L = r.validateOnInput ?? !0;
  e.addButton && (e.addButton.textContent = E), e.emptyState && (e.emptyState.textContent = A);
  const c = e.list, T = e.output, O = () => {
    const a = Array.from(c.querySelectorAll("[data-block-item]"));
    let u = !1;
    const d = a.map((f) => {
      const s = z(f), b = f.dataset.blockType || s._type || "";
      b && (s._type = b);
      const x = f.dataset.blockSchema || s._schema;
      if (x) s._schema = x;
      else {
        const i = n.get(b);
        i?.schemaVersion && (s._schema = i.schemaVersion);
      }
      if (L) {
        const i = n.get(b);
        if (i) {
          const g = Le(f, i);
          Be(f, g), g.length > 0 && (u = !0);
        }
      }
      return s;
    });
    T.value = JSON.stringify(d), t.dataset.blockEditorValid = u ? "false" : "true";
  }, de = () => {
    Array.from(c.querySelectorAll("[data-block-item]")).forEach((a, u) => {
      a.querySelectorAll("input, select, textarea").forEach((d) => {
        if (d.dataset.blockIgnore === "true" || d.hasAttribute("data-block-ignore")) return;
        const f = d.getAttribute("data-block-field-name") || d.name;
        f && (d.hasAttribute("data-block-field-name") || d.setAttribute("data-block-field-name", f), d.name = ge(o, u, f));
      });
    });
  }, ue = () => {
    if (!e.emptyState) return;
    const a = c.querySelector("[data-block-item]");
    e.emptyState.classList.toggle("hidden", !!a);
  }, S = () => {
    de(), O(), ue();
  }, R = t.closest("form");
  R && R.addEventListener("submit", () => {
    O();
  });
  const fe = (a, u) => {
    a.querySelectorAll("input, select, textarea").forEach((d) => {
      const f = d.getAttribute("data-block-field-name") || d.name;
      if (!f) return;
      const s = oe(u, f);
      s !== void 0 && Ee(d, s);
    });
  }, Y = (a, u) => {
    const d = Se(a, u, r.schemaVersionPattern), f = document.createElement("div");
    f.className = "border border-gray-200 rounded-lg bg-white shadow-sm dark:bg-slate-900 dark:border-gray-700", f.setAttribute("data-block-item", "true"), f.dataset.blockType = a.type, m && f.setAttribute("draggable", "true");
    const s = document.createElement("div");
    s.className = "flex flex-wrap items-center justify-between gap-2 p-3 border-b border-gray-200 dark:border-gray-700", s.setAttribute("data-block-header", "true");
    const b = document.createElement("div");
    b.className = "flex items-center gap-2 text-sm font-medium text-gray-900 dark:text-white";
    const x = document.createElement("span");
    x.className = "inline-flex items-center justify-center h-6 min-w-[1.5rem] px-2 text-xs font-semibold uppercase rounded-full bg-gray-100 text-gray-700 dark:bg-slate-800 dark:text-slate-200", x.textContent = a.icon || a.label.slice(0, 1).toUpperCase();
    const i = document.createElement("span");
    i.textContent = a.label;
    const g = document.createElement("span");
    g.className = "text-xs text-gray-500 dark:text-gray-400", g.textContent = a.type;
    const p = document.createElement("span");
    p.className = "block-schema-badge inline-flex items-center text-xs font-mono text-blue-600 bg-blue-50 px-1.5 py-0.5 rounded dark:bg-blue-900/20 dark:text-blue-400", p.textContent = d, p.setAttribute("data-block-schema-badge", "true"), b.appendChild(x), b.appendChild(i), b.appendChild(g), b.appendChild(p);
    const y = document.createElement("div");
    if (y.className = "flex items-center gap-2", m) {
      const q = document.createElement("button");
      q.type = "button", q.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", q.textContent = "Up", q.setAttribute("data-block-move-up", "true");
      const $ = document.createElement("button");
      $.type = "button", $.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", $.textContent = "Down", $.setAttribute("data-block-move-down", "true"), y.appendChild(q), y.appendChild($);
    }
    const k = document.createElement("button");
    k.type = "button", k.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", k.textContent = "Collapse", k.setAttribute("data-block-collapse", "true");
    const h = document.createElement("button");
    if (h.type = "button", h.className = "text-xs text-red-600 hover:text-red-700", h.textContent = "Remove", h.setAttribute("data-block-remove", "true"), y.appendChild(k), y.appendChild(h), m) {
      const q = document.createElement("span");
      q.className = "text-xs text-gray-400 cursor-move", q.textContent = "Drag", q.setAttribute("data-block-drag-handle", "true"), y.appendChild(q);
    }
    s.appendChild(b), s.appendChild(y);
    const C = document.createElement("div");
    C.className = "p-4 space-y-4", C.setAttribute("data-block-body", "true");
    const w = a.template.content.cloneNode(!0);
    C.appendChild(w), f.appendChild(s), f.appendChild(C), De(f, a.type), Me(f, d), f.dataset.blockSchema = d, u && (fe(f, u), Ae(f, u));
    const U = a.requiredFields || [];
    return U.length > 0 && we(C, U), (a.collapsed ?? !1) && (C.classList.add("hidden"), f.dataset.blockCollapsed = "true", k.textContent = "Expand"), f;
  }, _ = (a, u) => {
    const d = n.get(a);
    if (!d) return;
    const f = Y(d, u);
    c.appendChild(f), S();
  }, j = e.addButton, M = e.addSelect;
  if (j && M && j.addEventListener("click", () => {
    const a = M.value.trim();
    a && (_(a), M.value = "");
  }), t.addEventListener("click", (a) => {
    const u = a.target;
    if (!(u instanceof HTMLElement)) return;
    const d = u.closest("[data-block-item]");
    if (d) {
      if (u.closest("[data-block-remove]")) {
        d.remove(), S();
        return;
      }
      if (u.closest("[data-block-collapse]")) {
        const f = d.querySelector("[data-block-body]");
        if (f) {
          const s = f.classList.toggle("hidden");
          d.dataset.blockCollapsed = s ? "true" : "false";
          const b = u.closest("[data-block-collapse]");
          b && (b.textContent = s ? "Expand" : "Collapse");
        }
        return;
      }
      if (u.closest("[data-block-move-up]")) {
        const f = d.previousElementSibling;
        f && c.insertBefore(d, f), S();
        return;
      }
      if (u.closest("[data-block-move-down]")) {
        const f = d.nextElementSibling;
        f && c.insertBefore(f, d), S();
        return;
      }
    }
  }), t.addEventListener("input", (a) => {
    const u = a.target;
    !(u instanceof HTMLElement) || !u.closest("[data-block-item]") || S();
  }), t.addEventListener("change", (a) => {
    const u = a.target;
    !(u instanceof HTMLElement) || !u.closest("[data-block-item]") || S();
  }), m && v) {
    const a = r.dragFromHeader ?? !0, u = r.enableTouch ?? !0, d = r.enableAnimations ?? !0, f = r.enableCrossEditor ?? !1, s = {
      dragging: null,
      placeholder: null,
      touchStartY: 0,
      touchCurrentY: 0,
      scrollInterval: null,
      originalIndex: -1
    }, b = (i) => i.closest("[data-block-drag-handle]") ? !0 : a && i.closest("[data-block-header]") ? !i.closest("button, input, select, textarea") : !1, x = (i) => Array.from(c.querySelectorAll("[data-block-item]")).indexOf(i);
    if (c.addEventListener("dragstart", (i) => {
      const g = i.target;
      if (!(g instanceof HTMLElement)) return;
      if (!b(g)) {
        i.preventDefault();
        return;
      }
      const p = g.closest("[data-block-item]");
      if (!p) return;
      if (s.dragging = p, s.originalIndex = x(p), p.classList.add("block-item--dragging"), i.dataTransfer) {
        if (i.dataTransfer.effectAllowed = "move", i.dataTransfer.setData("text/plain", "block"), f) {
          const h = {
            ...z(p),
            _type: p.dataset.blockType || "",
            _schema: p.dataset.blockSchema || ""
          };
          i.dataTransfer.setData("application/x-block", JSON.stringify(h));
        }
        const k = p.cloneNode(!0);
        k.style.cssText = "position: absolute; top: -9999px; left: -9999px; opacity: 0.8; transform: rotate(2deg);", document.body.appendChild(k), i.dataTransfer.setDragImage(k, 20, 20), requestAnimationFrame(() => k.remove());
      }
      const y = N(c, p);
      B(`Dragging ${y.label} from position ${y.position} of ${y.total}. Use arrow keys to move.`);
    }), c.addEventListener("dragover", (i) => {
      i.preventDefault(), i.dataTransfer && (i.dataTransfer.dropEffect = "move");
      const g = i.clientY, p = D(c, g, s.dragging || void 0);
      p ? X(c, p.item, p.position) : I(c);
    }), c.addEventListener("dragenter", (i) => {
      i.preventDefault();
    }), c.addEventListener("dragleave", (i) => {
      const g = i.relatedTarget;
      (!g || !c.contains(g)) && I(c);
    }), c.addEventListener("drop", (i) => {
      i.preventDefault(), I(c);
      const g = i.clientY, p = D(c, g, s.dragging || void 0);
      if (!s.dragging && f && i.dataTransfer) {
        const y = i.dataTransfer.getData("application/x-block");
        if (y) try {
          const k = JSON.parse(y), h = k._type;
          if (h && n.has(h)) {
            const C = n.get(h), w = Y(C, k);
            p ? p.position === "before" ? c.insertBefore(w, p.item) : c.insertBefore(w, p.item.nextSibling) : c.appendChild(w), S(), B(`Block ${h} added from another editor`);
          }
        } catch {
        }
        return;
      }
      if (s.dragging && (p && (p.position === "before" ? c.insertBefore(s.dragging, p.item) : c.insertBefore(s.dragging, p.item.nextSibling)), d && Z(c, s.dragging), x(s.dragging) !== s.originalIndex)) {
        const y = N(c, s.dragging);
        B(`${y.label} moved to position ${y.position} of ${y.total}`);
      }
    }), c.addEventListener("dragend", () => {
      I(c), s.dragging && (s.dragging.classList.remove("block-item--dragging"), s.dragging = null), s.originalIndex = -1, S();
    }), u) {
      let i = null, g = null, p = !1;
      const y = 10;
      c.addEventListener("touchstart", (k) => {
        const h = k.touches[0], C = h.target;
        if (!b(C)) return;
        const w = C.closest("[data-block-item]");
        w && (s.touchStartY = h.clientY, s.touchCurrentY = h.clientY, i = w, p = !1);
      }, { passive: !0 }), c.addEventListener("touchmove", (k) => {
        if (!i) return;
        const h = k.touches[0];
        if (s.touchCurrentY = h.clientY, !p) {
          if (Math.abs(h.clientY - s.touchStartY) < y) return;
          p = !0, g = i.cloneNode(!0), g.className = "block-item--touch-dragging", g.style.cssText = `
            position: fixed;
            left: 0;
            right: 0;
            margin: 0 16px;
            z-index: 9999;
            pointer-events: none;
            opacity: 0.9;
            box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
            transform: scale(1.02);
          `, document.body.appendChild(g), i.classList.add("block-item--placeholder"), s.dragging = i, s.originalIndex = x(i), B(`Dragging ${N(c, i).label}. Move finger to reposition.`);
        }
        k.preventDefault(), g && (g.style.top = `${h.clientY - g.offsetHeight / 2}px`);
        const C = D(c, h.clientY, i || void 0);
        C ? X(c, C.item, C.position) : I(c), $e(c, s);
      }, { passive: !1 }), c.addEventListener("touchend", () => {
        if (s.scrollInterval && (clearInterval(s.scrollInterval), s.scrollInterval = null), I(c), g && (g.remove(), g = null), i && p) {
          i.classList.remove("block-item--placeholder");
          const k = D(c, s.touchCurrentY, i);
          if (k && (k.position === "before" ? c.insertBefore(i, k.item) : c.insertBefore(i, k.item.nextSibling)), d && Z(c, i), x(i) !== s.originalIndex) {
            const h = N(c, i);
            B(`${h.label} moved to position ${h.position} of ${h.total}`);
          }
          S();
        }
        i = null, p = !1, s.dragging = null, s.originalIndex = -1;
      }), c.addEventListener("touchcancel", () => {
        s.scrollInterval && (clearInterval(s.scrollInterval), s.scrollInterval = null), I(c), g && (g.remove(), g = null), i && i.classList.remove("block-item--placeholder"), i = null, p = !1, s.dragging = null, s.originalIndex = -1;
      });
    }
  }
  if (e.addSelect) {
    const a = document.createElement("option");
    a.value = "", a.textContent = "Select block type", e.addSelect.appendChild(a), n.forEach((u) => {
      const d = document.createElement("option");
      d.value = u.type, d.textContent = u.label, e.addSelect?.appendChild(d);
    }), e.addSelect.value = "";
  }
  t.addEventListener("keydown", (a) => {
    const u = a.target;
    if (!(u instanceof HTMLElement)) return;
    const d = u.closest("[data-block-item]");
    if (!d) return;
    const f = u.closest("[data-block-header]");
    if (f)
      switch (a.key) {
        case "Delete":
        case "Backspace":
          a.shiftKey && (a.preventDefault(), d.remove(), S(), c.querySelector("[data-block-item] [data-block-header]")?.focus());
          break;
        case "ArrowUp":
          if (a.altKey && m) {
            a.preventDefault();
            const b = d.previousElementSibling;
            if (b) {
              c.insertBefore(d, b), S(), d.querySelector("[data-block-header]")?.focus();
              const x = N(c, d);
              B(`${x.label} moved to position ${x.position} of ${x.total}`);
            } else B("Already at the top");
          } else if (!a.altKey) {
            a.preventDefault();
            const b = d.previousElementSibling?.querySelector("[data-block-header]");
            b ? b.focus() : B("At the first block");
          }
          break;
        case "ArrowDown":
          if (a.altKey && m) {
            a.preventDefault();
            const b = d.nextElementSibling;
            if (b) {
              c.insertBefore(b, d), S(), d.querySelector("[data-block-header]")?.focus();
              const x = N(c, d);
              B(`${x.label} moved to position ${x.position} of ${x.total}`);
            } else B("Already at the bottom");
          } else if (!a.altKey) {
            a.preventDefault();
            const b = d.nextElementSibling?.querySelector("[data-block-header]");
            b ? b.focus() : B("At the last block");
          }
          break;
        case "Enter":
        case " ":
          u.matches("[data-block-collapse]") || u.matches("[data-block-remove]") || u.matches("[data-block-move-up]") || u.matches("[data-block-move-down]") ? (a.preventDefault(), u.click()) : f && !u.matches("button") && (a.preventDefault(), d.querySelector("[data-block-collapse]")?.click());
          break;
        case "Escape":
          const s = d.querySelector("[data-block-body]");
          if (s && !s.classList.contains("hidden")) {
            a.preventDefault(), s.classList.add("hidden"), d.dataset.blockCollapsed = "true";
            const b = d.querySelector("[data-block-collapse]");
            b && (b.textContent = "Expand");
          }
      }
  });
  const me = () => {
    c.querySelectorAll("[data-block-header]").forEach((a) => {
      a.hasAttribute("tabindex") || (a.setAttribute("tabindex", "0"), a.setAttribute("role", "button"), a.setAttribute("aria-label", "Block header - Press Enter to collapse/expand, Shift+Delete to remove"));
    });
  };
  new MutationObserver(() => {
    me(), window.FormgenBehaviors?.initJSONEditors?.();
  }).observe(c, {
    childList: !0,
    subtree: !0
  });
  const H = W(T.value, []);
  H.forEach((a) => {
    const u = typeof a == "object" && a ? a._type : "";
    u && n.has(u) && _(u, a);
  });
  const J = r.showConflicts ?? !0;
  if (J && r.legacyBlocks && Array.isArray(r.legacyBlocks)) {
    const a = G(H, r.legacyBlocks);
    a.hasConflicts && Q(t, a);
  }
  const P = t.dataset.blockLegacy;
  if (J && P) {
    const a = W(P, []);
    if (a.length > 0) {
      const u = G(H, a);
      u.hasConflicts && Q(t, u);
    }
  }
  S();
}
function Re(t, e) {
  const r = document.createElement("template");
  r.setAttribute("data-block-template", ""), r.dataset.blockType = e.type, r.dataset.blockLabel = e.label, e.icon && (r.dataset.blockIcon = e.icon), e.schemaVersion && (r.dataset.blockSchemaVersion = e.schemaVersion), e.requiredFields && e.requiredFields.length > 0 && (r.dataset.blockRequiredFields = e.requiredFields.join(",")), r.innerHTML = e.html, t.appendChild(r);
}
function Ye(t) {
  t && se(t, ne(t));
}
function Fe(t = document) {
  Array.from(t.querySelectorAll('[data-component="block"], [data-block-editor]')).filter((e) => e.dataset.blockLibraryPicker !== "true" && e.dataset.blockInit !== "manual").forEach((e) => He(e));
}
pe(() => Fe());
export {
  He as initBlockEditor,
  Fe as initBlockEditors,
  we as markRequiredFields,
  Ye as refreshBlockTemplateRegistry,
  Re as registerBlockTemplate
};

//# sourceMappingURL=block_editor.js.map