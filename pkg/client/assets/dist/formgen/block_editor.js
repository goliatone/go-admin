import { deepCloneJSON as je } from "../shared/deep-clone.js";
import { onReady as Ye } from "../shared/dom-ready.js";
import { parseJSONArray as ie, parseJSONValue as V } from "../shared/json-parse.js";
var de = /* @__PURE__ */ new WeakMap(), Q = /* @__PURE__ */ new WeakMap(), N = "[data-formgen-array-items]", We = [
  "name",
  "data-block-field-name",
  "data-formgen-array-name",
  "data-formgen-array-path"
], ye = "[data-block-ignore], [data-relationship-hidden] *";
function ge(e) {
  const t = V(e, null);
  return t && typeof t == "object" ? t : {};
}
function ke(e) {
  return ge(e.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function ve(e) {
  if (e == null) return;
  const t = e.trim().toLowerCase();
  if (t === "true") return !0;
  if (t === "false") return !1;
}
function Pe(e) {
  const t = e.querySelector("[data-block-list]"), n = e.querySelector("input[data-block-output]");
  if (!t || !n) return null;
  const r = e.querySelector("[data-block-add-select]"), a = e.querySelector("[data-block-add]"), o = e.querySelector("[data-block-empty]");
  return {
    root: e,
    list: t,
    output: n,
    addSelect: r ?? void 0,
    addButton: a ?? void 0,
    emptyState: o ?? void 0
  };
}
function F(e) {
  return e.replace(/\]/g, "").split(/\.|\[/).map((t) => t.trim()).filter((t) => t.length > 0);
}
function Je(e, t, n) {
  if (!e) return n;
  const r = F(n);
  let a = `${e}[${t}]`;
  for (const o of r) a += `[${o}]`;
  return a;
}
function xe(e, t) {
  if (!e || !t) return;
  const n = F(t);
  let r = e;
  for (const a of n) {
    if (r == null) return;
    r = r[a];
  }
  return r;
}
function Ue(e, t, n) {
  if (!t) return;
  const r = F(t);
  if (r.length === 0) return;
  let a = e;
  r.forEach((o, c) => {
    const f = c === r.length - 1, y = r[c + 1], x = y !== void 0 && /^\d+$/.test(y);
    if (f) {
      if (o === "") return;
      a[o] = n;
      return;
    }
    (a[o] == null || typeof a[o] != "object") && (a[o] = x ? [] : {}), a = a[o];
  });
}
function Ke(e) {
  if (e.length === 0) return;
  const t = e[0];
  if (t instanceof HTMLSelectElement && t.multiple) return Array.from(t.selectedOptions).map((n) => n.value);
  if (t instanceof HTMLInputElement) {
    if (t.type === "radio") {
      const n = e.find((r) => r.checked);
      return n ? n.value : void 0;
    }
    if (t.type === "checkbox")
      return e.length > 1 ? e.filter((n) => n.checked).map((n) => n.value) : t.checked;
  }
  return t.hasAttribute("data-json-editor-input") ? V(t.value, t.value) : t.value;
}
function ze(e) {
  const t = [];
  return e.forEach((n) => {
    if (n instanceof HTMLInputElement && n.type === "checkbox") {
      n.checked && t.push(n.value);
      return;
    }
    if (n instanceof HTMLSelectElement && n.multiple) {
      t.push(...Array.from(n.selectedOptions).map((r) => r.value));
      return;
    }
    n.value.trim() !== "" && t.push(n.value);
  }), t;
}
function Ee(e) {
  return e.endsWith("[]") ? e.slice(0, -2) : e;
}
function Ge(e) {
  return ge(e.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function Ae(e, t) {
  if (t.endsWith("[]") || e.name.endsWith("[]")) return !0;
  const n = Ge(e);
  return n.multiple === !0 || n.multiple === "true";
}
function Xe(e) {
  if (typeof e != "number" && typeof e != "boolean") return [String(e)];
  const t = btoa(JSON.stringify({
    t: typeof e,
    v: e
  }));
  return [String(e), `__fg_enum_v1:${t.replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "")}`];
}
function ue(e, t) {
  if (t == null) return;
  const n = (Array.isArray(t) ? t : [t]).flatMap(Xe);
  if (e instanceof HTMLInputElement) {
    if (e.type === "checkbox") {
      e.checked = typeof t == "boolean" ? t : n.includes(e.value);
      return;
    }
    if (e.type === "radio") {
      e.checked = n.includes(e.value);
      return;
    }
  }
  if (e instanceof HTMLSelectElement) {
    const a = Array.from(e.options).filter((o) => n.includes(o.value));
    e.selectedIndex = -1, a.slice(0, e.multiple ? void 0 : 1).forEach((o) => {
      o.selected = !0;
    });
    return;
  }
  e.value = typeof t == "object" ? JSON.stringify(t, null, e instanceof HTMLTextAreaElement ? 2 : 0) : String(t), e.validity?.stepMismatch && e.setAttribute("step", "any");
  const r = e.closest("[data-json-editor]")?.querySelector("[data-json-editor-preview]");
  r && (r.textContent = e.value);
}
var Qe = [
  "id",
  "for",
  "list",
  "aria-labelledby",
  "aria-describedby",
  "aria-controls"
], fe = 0;
function Se(e) {
  const t = e.content.cloneNode(!0), n = Array.from(t.querySelectorAll("*")).filter((a) => a instanceof HTMLElement), r = n.map((a) => a.id).filter(Boolean);
  return fe += 1, n.forEach((a) => {
    Qe.forEach((o) => {
      const c = a.getAttribute(o)?.split(" ");
      c && a.setAttribute(o, c.map((f) => r.includes(f) ? `${f}--${fe}` : f).join(" "));
    }), a.matches(N) && a.setAttribute("data-formgen-array-initialized", "true");
  }), t;
}
function R(e) {
  return Array.from(e.querySelectorAll(":scope > [data-formgen-array-item]"));
}
function Ce(e) {
  const t = e.querySelector(":scope > template"), n = Se(t).firstElementChild;
  return n.querySelectorAll("[data-formgen-prototype-disabled]").forEach((r) => {
    r.disabled = !1;
    const a = r.closest("[data-json-editor-disabled]");
    a?.removeAttribute("data-json-editor-disabled"), a?.querySelectorAll("button").forEach((o) => {
      o.disabled = !1;
    });
  }), qe(n, `${e.dataset.formgenArrayName}[${R(e).length}]`), e.insertBefore(n, t), n;
}
function qe(e, t) {
  const n = e.dataset.formgenArrayPath ?? "";
  n !== t && [e, ...Array.from(e.querySelectorAll("*"))].forEach((r) => {
    We.forEach((a) => {
      const o = r.getAttribute(a);
      o?.startsWith(n) && r.setAttribute(a, t + o.slice(n.length));
    });
  });
}
function Ze(e) {
  e.querySelectorAll(N).forEach((t) => {
    R(t).forEach((n, r) => qe(n, `${t.dataset.formgenArrayName}[${r}]`));
  });
}
function et(e) {
  if (e.dataset.formgenArrayAction === "add") {
    const r = e.parentElement?.querySelector(`:scope > ${N}`);
    r && Ce(r).querySelector("input, select, textarea")?.focus();
    return;
  }
  const t = e.closest("[data-formgen-array-item]"), n = t?.closest(N)?.parentElement?.querySelector(':scope > [data-formgen-array-action="add"]');
  t?.remove(), n?.focus();
}
function Z(e, t) {
  const n = e.closest(N);
  return Array.from(e.querySelectorAll(t)).filter((r) => r.parentElement?.closest(N) === n);
}
function we(e) {
  const t = e.closest("[data-media-picker-hidden], [data-fg-uploader-hidden]")?.previousElementSibling ?? e;
  return t.getAttribute("data-block-field-name") || t.getAttribute("name");
}
function ee(e, t) {
  const n = e.dataset.formgenArrayPath ?? "", r = t.dataset.formgenArrayName || we(t);
  return r?.startsWith(n) ? r.slice(n.length).replace(/^\./, "") : void 0;
}
function Le(e) {
  const t = /* @__PURE__ */ new Map();
  return Z(e, "input, select, textarea").forEach((n) => {
    const r = n.matches(ye) ? void 0 : ee(e, n);
    r !== void 0 && (t.has(r) || t.set(r, []), t.get(r).push(n));
  }), t;
}
var K = "_hidden";
function te(e) {
  return e.closest("[data-component]")?.querySelector(":scope > [data-stored-value]") ?? null;
}
function Be(e) {
  return e?.dataset.storedValue === "true";
}
function Te(e, t) {
  const n = F(Ee(t)), r = n.pop() ?? "";
  return {
    note: (n.length > 0 ? xe(e, n.join(".")) : e)?.[K],
    name: r
  };
}
function pe(e, t, n) {
  const r = te(e[0]), { note: a, name: o } = Te(n, t ?? ""), c = (E) => E?.includes(o) ?? !1, [f, y] = [c(a?.fields), c(a?.again)];
  if (!r || !(f || y)) return !1;
  const x = r.querySelector("[data-stored-value-note]");
  if (x.textContent = x.dataset[f ? y ? "storedAgain" : "stored" : "again"] ?? "", r.hidden = !1, !f) return !0;
  r.dataset.storedValue = "true";
  const A = r.querySelector("[data-stored-value-removal]");
  return A && (A.hidden = !1, A.querySelector("input").checked = c(a.removed)), e.forEach((E) => {
    [
      "required",
      "aria-required",
      "data-validation-required"
    ].forEach((d) => E.removeAttribute(d));
  }), !0;
}
function tt(e) {
  !(e instanceof HTMLSelectElement) || e.multiple || !e.options.length || (e.querySelector('option[value=""]') || e.prepend(document.createElement("option")), e.value = "");
}
function rt(e, t, n) {
  const { note: r, name: a } = Te(e, t);
  r && (r.removed = (r.removed ?? []).filter((o) => o !== a).concat(n ? a : []));
}
function Ne(e) {
  if (!e || typeof e != "object") return e;
  Object.values(e).forEach(Ne);
  const t = e[K];
  return t && (e[K] = { again: [...t.fields ?? [], ...t.again ?? []] }), e;
}
function z(e) {
  return e == null || e === "" || typeof e == "object" && Object.keys(e).length === 0;
}
var j = /* @__PURE__ */ new WeakMap();
function re(e) {
  const t = j.get(e), n = /* @__PURE__ */ new Map(), r = (a, o, c, f) => {
    const y = te(a), x = Be(y), A = x ? y.querySelector("[data-stored-value-remove]")?.checked : void 0, E = JSON.stringify(A ? [c, A] : c), d = t?.get(o), $ = y && d?.value === void 0 && (z(c) || x && c === !1);
    n.set(o, d && d.shown === E ? d : {
      shown: E,
      value: $ ? void 0 : f,
      removed: A
    });
  };
  return Le(e).forEach((a, o) => {
    const c = a.some((f) => Ae(f, o)) ? ze(a) : Ke(a);
    r(a[0], o, c, c);
  }), Z(e, N).forEach((a) => {
    const o = ee(e, a);
    if (o === void 0) return;
    const c = R(a).map($e), f = c.length > 0 || t?.get(o)?.value !== void 0 ? c.map((y) => y.value) : void 0;
    r(a, o, c.map((y) => y.shown), f);
  }), n;
}
function $e(e) {
  const t = re(e), n = t.get("");
  if (n) return n;
  const r = JSON.stringify(Array.from(t, ([o, c]) => [o, c.shown])), a = j.get(e)?.get("");
  return a?.shown === r ? a : {
    shown: r,
    value: Ie(e, t)
  };
}
function Ie(e, t) {
  const n = j.get(e)?.get("")?.value, r = n && typeof n == "object" && !Array.isArray(n) ? je(n) : {};
  return t.forEach(({ value: a, removed: o }, c) => {
    a !== void 0 && Ue(r, Ee(c), a), o !== void 0 && rt(r, c, o);
  }), r;
}
function me(e) {
  return Ie(e, re(e));
}
function nt(e, t, n) {
  if (/^(select-multiple|checkbox|radio)$/.test(e[0].type) || !Array.isArray(n) || !Ae(e[0], t)) {
    e.forEach((r) => ue(r, n));
    return;
  }
  for (let r = 0; r < Math.max(e.length, n.length); r += 1) {
    if (!e[r]) {
      const a = e[r - 1].cloneNode(!0);
      a.removeAttribute("id"), e[r - 1].after(a), e.push(a);
    }
    ue(e[r], n[r] ?? "");
  }
}
function at(e) {
  (e.validity?.valid ?? !0) || ([
    "required",
    "min",
    "max",
    "pattern"
  ].forEach((t) => e.removeAttribute(t)), e.validity.typeMismatch && e.setAttribute("type", "text"));
}
function Me(e, t) {
  const n = (a) => a === "" ? t : a && xe(t, a);
  Le(e).forEach((a, o) => {
    const c = n(o);
    if (c != null) {
      nt(a, o, c), z(c) || a.forEach(at);
      return;
    }
    (c === void 0 && pe(a, o, t) || !(a[0].required || a[0].querySelector("option[selected]"))) && tt(a[0]);
  }), Z(e, N).forEach((a) => {
    const o = ee(e, a), c = n(o);
    if (c === void 0) {
      pe([a], o, t);
      return;
    }
    R(a).forEach((f) => f.remove()), (Array.isArray(c) ? c : c === null ? [] : [c]).forEach((f) => Me(Ce(a), f));
  });
  const r = /* @__PURE__ */ new Map();
  re(e).forEach(({ shown: a, value: o }, c) => {
    const f = n(c);
    (f !== void 0 || o === !1 || z(o)) && r.set(c, {
      shown: a,
      value: f
    });
  }), j.set(e, r), r.set("", {
    shown: $e(e).shown,
    value: t
  });
}
function ot(e, t) {
  const n = /* @__PURE__ */ new Map();
  return e.querySelectorAll("template[data-block-template]").forEach((r) => {
    const a = r.dataset.blockType?.trim();
    if (!a) return;
    const o = r.dataset.blockLabel?.trim() || a, c = r.dataset.blockIcon?.trim(), f = ve(r.dataset.blockCollapsed), y = r.dataset.blockSchemaVersion?.trim() || He(a, t.schemaVersionPattern), x = r.dataset.blockRequiredFields?.trim(), A = x ? x.split(",").map((E) => E.trim()).filter(Boolean) : t.requiredFields?.[a] || [];
    n.set(a, {
      type: a,
      label: o,
      icon: c || void 0,
      collapsed: f,
      schemaVersion: y,
      requiredFields: A,
      template: r
    });
  }), n;
}
function ct(e, t) {
  const n = (r) => r.trim().toLowerCase().replace(/_/g, "-");
  return n(e) === n(t);
}
function D(e, t) {
  return e.get(t) ?? Array.from(e.values()).find((n) => ct(n.type, t));
}
function lt(e) {
  const t = document.createElement("template");
  return t.innerHTML = '<p class="text-sm text-gray-500 dark:text-gray-400">This type of block cannot be edited here. The block stays as it is when you save.</p>', {
    type: e,
    label: "Unknown block",
    icon: "?",
    template: t
  };
}
function De(e, t) {
  const n = de.get(e) ?? /* @__PURE__ */ new Map(), r = ot(e, t);
  return n.clear(), r.forEach((a, o) => n.set(o, a)), de.set(e, n), n;
}
function He(e, t) {
  return t ? t.replace("{type}", e) : `${e}@v1.0.0`;
}
function st(e, t, n) {
  const r = t && typeof t._schema == "string" ? t._schema.trim() : "";
  return r || (e.schemaVersion ? e.schemaVersion : He(e.type, n));
}
function it(e, t) {
  const n = [], r = t.requiredFields || [];
  for (const a of r) {
    const o = e.querySelector(`[name="${a}"], [data-block-field-name="${a}"]`);
    if (!o || Be(te(o))) continue;
    let c = !1;
    if (o instanceof HTMLInputElement)
      if (o.type === "checkbox") c = !o.checked;
      else if (o.type === "radio") {
        const f = e.querySelectorAll(`[name="${o.name}"]`);
        c = !Array.from(f).some((y) => y.checked);
      } else c = !o.value.trim();
    else o instanceof HTMLSelectElement ? c = !o.value || o.value === "" : c = !o.value.trim();
    c && n.push({
      field: a,
      message: `${a} is required`
    });
  }
  return n;
}
function dt(e, t) {
  if (ut(e), t.length === 0) return;
  e.classList.add("block-item--invalid"), e.dataset.blockValid = "false";
  const n = e.querySelector("[data-block-header]");
  if (n) {
    const r = document.createElement("span");
    r.className = "block-error-badge text-xs text-red-600 bg-red-50 px-2 py-0.5 rounded-full dark:bg-red-900/20 dark:text-red-400", r.textContent = `${t.length} error${t.length > 1 ? "s" : ""}`, r.setAttribute("data-block-error-badge", "true"), n.querySelector(".flex")?.appendChild(r);
  }
  for (const r of t) {
    const a = e.querySelector(`[name="${r.field}"], [data-block-field-name="${r.field}"]`);
    if (a) {
      a.classList.add("border-red-500", "focus:ring-red-500");
      const o = a.closest("[data-component]");
      if (o) {
        const c = document.createElement("p");
        c.className = "block-field-error text-xs text-red-600 mt-1 dark:text-red-400", c.textContent = r.message, c.setAttribute("data-block-field-error", "true"), o.appendChild(c);
      }
    }
  }
}
function ut(e) {
  e.classList.remove("block-item--invalid"), e.dataset.blockValid = "true", e.querySelectorAll("[data-block-error-badge]").forEach((t) => t.remove()), e.querySelectorAll("[data-block-field-error]").forEach((t) => t.remove()), e.querySelectorAll(".border-red-500").forEach((t) => {
    t.classList.remove("border-red-500", "focus:ring-red-500");
  });
}
function ft(e, t) {
  for (const n of t) {
    const r = e.querySelector(`[name="${n}"], [data-block-field-name="${n}"]`);
    if (!r) continue;
    r.setAttribute("data-block-required", "true");
    const a = r.closest("[data-component]")?.querySelector("label") ?? r.closest("label");
    if (a && !a.querySelector("[data-required-indicator]")) {
      const o = document.createElement("span");
      o.className = "block-required-indicator text-red-500 ml-0.5", o.textContent = " *", o.setAttribute("data-required-indicator", "true"), o.setAttribute("aria-hidden", "true"), a.appendChild(o);
    }
  }
}
function be(e, t) {
  const n = [];
  if (!Array.isArray(e) || !Array.isArray(t)) return {
    hasConflicts: !1,
    conflicts: [],
    embeddedCount: Array.isArray(e) ? e.length : 0,
    legacyCount: Array.isArray(t) ? t.length : 0
  };
  e.length, t.length;
  const r = Math.max(e.length, t.length);
  for (let a = 0; a < r; a++) {
    const o = e[a] || {}, c = t[a] || {}, f = o._type || c._type || `block_${a}`, y = /* @__PURE__ */ new Set([...Object.keys(o), ...Object.keys(c)]);
    for (const x of y) {
      if (x.startsWith("_")) continue;
      const A = o[x], E = c[x];
      G(A, E) || n.push({
        blockIndex: a,
        blockType: f,
        field: x,
        embeddedValue: A,
        legacyValue: E
      });
    }
  }
  return {
    hasConflicts: n.length > 0 || e.length !== t.length,
    conflicts: n,
    embeddedCount: e.length,
    legacyCount: t.length
  };
}
function G(e, t) {
  if (e === t) return !0;
  if (e == null || t == null) return e === t;
  if (typeof e != typeof t) return !1;
  if (Array.isArray(e) && Array.isArray(t))
    return e.length !== t.length ? !1 : e.every((n, r) => G(n, t[r]));
  if (typeof e == "object") {
    const n = Object.keys(e), r = Object.keys(t);
    return n.length !== r.length ? !1 : n.every((a) => G(e[a], t[a]));
  }
  return !1;
}
function pt(e) {
  const t = document.createElement("div");
  t.className = "block-conflict-report border border-amber-200 bg-amber-50 rounded-lg p-4 mb-4 dark:bg-amber-900/20 dark:border-amber-700", t.setAttribute("data-block-conflict-report", "true");
  const n = document.createElement("div");
  n.className = "flex items-center gap-2 mb-3";
  const r = document.createElement("span");
  r.className = "text-amber-600 dark:text-amber-400", r.innerHTML = '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>';
  const a = document.createElement("span");
  a.className = "font-medium text-amber-800 dark:text-amber-200", a.textContent = "Block Conflicts Detected", n.appendChild(r), n.appendChild(a), t.appendChild(n);
  const o = document.createElement("p");
  if (o.className = "text-sm text-amber-700 dark:text-amber-300 mb-3", o.textContent = `Embedded blocks (${e.embeddedCount}) differ from legacy blocks (${e.legacyCount}). Embedded blocks are authoritative.`, t.appendChild(o), e.conflicts.length > 0) {
    const y = document.createElement("details");
    y.className = "text-sm";
    const x = document.createElement("summary");
    x.className = "cursor-pointer text-amber-600 hover:text-amber-700 dark:text-amber-400 dark:hover:text-amber-300 font-medium", x.textContent = `View ${e.conflicts.length} field conflict${e.conflicts.length > 1 ? "s" : ""}`, y.appendChild(x);
    const A = document.createElement("ul");
    A.className = "mt-2 space-y-1 pl-4";
    for (const E of e.conflicts.slice(0, 10)) {
      const d = document.createElement("li");
      d.className = "text-amber-700 dark:text-amber-300", d.innerHTML = `<span class="font-mono text-xs">${E.blockType}[${E.blockIndex}].${E.field}</span>: <span class="text-green-600 dark:text-green-400">embedded</span> vs <span class="text-red-600 dark:text-red-400">legacy</span>`, A.appendChild(d);
    }
    if (e.conflicts.length > 10) {
      const E = document.createElement("li");
      E.className = "text-amber-600 dark:text-amber-400 italic", E.textContent = `...and ${e.conflicts.length - 10} more`, A.appendChild(E);
    }
    y.appendChild(A), t.appendChild(y);
  }
  const c = document.createElement("div");
  c.className = "mt-3 flex gap-2";
  const f = document.createElement("button");
  return f.type = "button", f.className = "text-xs px-3 py-1 rounded border border-amber-300 text-amber-700 hover:bg-amber-100 dark:border-amber-600 dark:text-amber-300 dark:hover:bg-amber-900/40", f.textContent = "Dismiss", f.addEventListener("click", () => t.remove()), c.appendChild(f), t.appendChild(c), t;
}
function he(e, t) {
  if (e.querySelector("[data-block-conflict-report]")?.remove(), !t.hasConflicts) return;
  const n = pt(t), r = e.querySelector("[data-block-list]");
  r ? r.parentElement?.insertBefore(n, r) : e.insertBefore(n, e.firstChild);
}
function mt() {
  const e = document.createElement("div");
  return e.className = "block-drop-indicator h-1 rounded-full bg-blue-500", e.setAttribute("data-block-drop-indicator", "true"), e.setAttribute("aria-hidden", "true"), e;
}
function U(e, t, n) {
  const r = Array.from(e.querySelectorAll("[data-block-item]")), a = r.find((c) => {
    const { top: f, height: y } = c.getBoundingClientRect();
    return c !== n && t < f + y / 2;
  });
  if (n && a === r[r.indexOf(n) + 1]) {
    X(e);
    return;
  }
  const o = e.querySelector("[data-block-drop-indicator]");
  o && o.nextElementSibling === (a ?? null) || e.insertBefore(o ?? mt(), a ?? null);
}
function X(e) {
  e.querySelectorAll("[data-block-drop-indicator]").forEach((t) => t.remove());
}
function bt(e, t) {
  const n = Array.from(e.querySelectorAll("[data-block-item]")), r = /* @__PURE__ */ new Map();
  n.forEach((a) => {
    r.set(a, a.getBoundingClientRect());
  }), e.offsetHeight, n.forEach((a) => {
    const o = r.get(a);
    if (!o) return;
    const c = a.getBoundingClientRect(), f = o.top - c.top;
    Math.abs(f) < 1 || a.animate([{ transform: `translateY(${f}px)` }, { transform: "translateY(0)" }], {
      duration: 200,
      easing: "ease-out"
    });
  }), t.animate([{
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
function ht() {
  const e = document.getElementById("block-editor-live-region");
  if (e) return e;
  const t = document.createElement("div");
  return t.id = "block-editor-live-region", t.setAttribute("aria-live", "polite"), t.setAttribute("aria-atomic", "true"), t.className = "sr-only", t.style.cssText = "position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0;", document.body.appendChild(t), t;
}
function T(e) {
  const t = ht();
  t.textContent = "", requestAnimationFrame(() => {
    t.textContent = e;
  });
}
function H(e, t) {
  const n = Array.from(e.querySelectorAll("[data-block-item]")), r = n.indexOf(t) + 1, a = n.length;
  return {
    label: t.querySelector("[data-block-header] span + span")?.textContent || t.dataset.blockType || "Block",
    position: r,
    total: a
  };
}
function yt(e, t, n = 50, r = 10) {
  const a = () => {
    if (!t.dragging) {
      t.scrollInterval && (clearInterval(t.scrollInterval), t.scrollInterval = null);
      return;
    }
    const o = e.getBoundingClientRect(), c = t.touchCurrentY;
    c < o.top + n ? e.scrollTop -= r : c > o.bottom - n && (e.scrollTop += r);
  };
  t.scrollInterval || (t.scrollInterval = window.setInterval(a, 16));
}
function gt(e, t) {
  const n = e.querySelectorAll('[name="_type"], [data-block-type-input]');
  if (n.length === 0) {
    const r = document.createElement("input");
    r.type = "hidden", r.name = "_type", r.value = t, r.readOnly = !0, r.disabled = !0, r.setAttribute("data-block-type-input", "true"), r.setAttribute("data-block-ignore", "true"), e.appendChild(r);
    return;
  }
  n.forEach((r) => {
    r.setAttribute("data-block-type-input", "true"), r.setAttribute("data-block-ignore", "true"), r.disabled = !0, r instanceof HTMLInputElement ? (r.value = t, r.readOnly = !0) : r instanceof HTMLSelectElement ? Array.from(r.options).forEach((o) => {
      o.selected = o.value === t;
    }) : (r.value = t, r.readOnly = !0);
    const a = r.closest("[data-component]");
    a && a.classList.add("hidden");
  });
}
function kt(e, t) {
  const n = e.querySelectorAll('[name="_schema"], [data-block-schema-input]');
  if (n.length === 0) {
    const r = document.createElement("input");
    r.type = "hidden", r.name = "_schema", r.value = t, r.disabled = !0, r.setAttribute("data-block-schema-input", "true"), r.setAttribute("data-block-ignore", "true"), e.appendChild(r);
    return;
  }
  n.forEach((r) => {
    r.setAttribute("data-block-schema-input", "true"), r.setAttribute("data-block-ignore", "true"), r.value = t, r.readOnly = !0, r.disabled = !0;
    const a = r.closest("[data-component]");
    a && a.classList.add("hidden");
  });
}
function vt(e) {
  const t = Pe(e);
  if (!t) return;
  const n = ke(e), r = De(e, n), a = e.dataset.blockField || t.output.name, o = ve(e.dataset.blockSortable), c = n.sortable ?? o ?? !1, f = c && (n.allowDrag ?? !0), y = n.dragFromHeader ?? !0, x = n.addLabel || t.addButton?.dataset.blockAddLabel || "Add block", A = n.emptyLabel || t.emptyState?.dataset.blockEmptyLabel || "No blocks added yet.", E = n.validateOnInput ?? !0;
  t.addButton && (t.addButton.textContent = x), t.emptyState && (t.emptyState.textContent = A);
  const d = t.list, $ = t.output, _ = /* @__PURE__ */ new WeakMap(), ne = V($.value, $.value.trim() || []), _e = ne === null || Array.isArray(ne) ? "[]" : $.value, ae = () => {
    const l = Array.from(d.querySelectorAll("[data-block-item]"));
    let i = !1;
    const u = l.map((p) => {
      if (_.has(p)) return _.get(p);
      const m = me(p), b = p.dataset.blockType || m._type || "";
      b && (m._type = b);
      const k = p.dataset.blockSchema || m._schema;
      if (k) m._schema = k;
      else {
        const q = D(r, b);
        q?.schemaVersion && (m._schema = q.schemaVersion);
      }
      if (E) {
        const q = D(r, b);
        if (q) {
          const B = it(p, q);
          dt(p, B), B.length > 0 && (i = !0);
        }
      }
      return m;
    });
    $.value = l.length > 0 ? JSON.stringify(u) : _e, e.dataset.blockEditorValid = i ? "false" : "true";
  }, Oe = () => {
    const l = Array.from(d.querySelectorAll("[data-block-item]")), i = d.querySelectorAll('input[type="radio"]:checked');
    l.forEach((u, p) => {
      Ze(u), u.querySelectorAll("input, select, textarea").forEach((m) => {
        const b = m.matches(ye) ? null : we(m);
        b && (m.setAttribute("data-block-field-name", b), m.name = Je(a, p, b));
      });
    }), i.forEach((u) => {
      u.checked = !0;
    });
  }, Ve = () => {
    if (!t.emptyState) return;
    const l = d.querySelector("[data-block-item]");
    t.emptyState.classList.toggle("hidden", !!l);
  }, C = () => {
    Oe(), ae(), Ve();
  }, oe = e.closest("form");
  oe && oe.addEventListener("submit", () => {
    ae();
  });
  const Y = (l, i) => {
    const u = st(l, i, n.schemaVersionPattern), p = typeof i?._type == "string" ? i._type : l.type, m = document.createElement("div");
    m.className = "border border-gray-200 rounded-lg bg-white shadow-sm dark:bg-slate-900 dark:border-gray-700", m.setAttribute("data-block-item", "true"), m.dataset.blockType = p;
    const b = document.createElement("div");
    b.className = "flex flex-wrap items-center justify-between gap-2 p-3 border-b border-gray-200 dark:border-gray-700", b.setAttribute("data-block-header", "true");
    const k = document.createElement("div");
    k.className = "flex items-center gap-2 text-sm font-medium text-gray-900 dark:text-white";
    const q = document.createElement("span");
    q.className = "inline-flex items-center justify-center h-6 min-w-[1.5rem] px-2 text-xs font-semibold uppercase rounded-full bg-gray-100 text-gray-700 dark:bg-slate-800 dark:text-slate-200", q.textContent = l.icon || l.label.slice(0, 1).toUpperCase();
    const B = document.createElement("span");
    B.textContent = l.label;
    const M = document.createElement("span");
    M.className = "text-xs text-gray-500 dark:text-gray-400", M.textContent = l.type;
    const I = document.createElement("span");
    I.className = "block-schema-badge inline-flex items-center text-xs font-mono text-blue-600 bg-blue-50 px-1.5 py-0.5 rounded dark:bg-blue-900/20 dark:text-blue-400", I.textContent = u, I.setAttribute("data-block-schema-badge", "true"), k.appendChild(q), k.appendChild(B), k.appendChild(M), k.appendChild(I);
    const s = document.createElement("div");
    if (s.className = "flex items-center gap-2", c) {
      const v = document.createElement("button");
      v.type = "button", v.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", v.textContent = "Up", v.setAttribute("data-block-move-up", "true");
      const w = document.createElement("button");
      w.type = "button", w.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", w.textContent = "Down", w.setAttribute("data-block-move-down", "true"), s.appendChild(v), s.appendChild(w);
    }
    const h = document.createElement("button");
    h.type = "button", h.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", h.textContent = "Collapse", h.setAttribute("data-block-collapse", "true");
    const g = document.createElement("button");
    if (g.type = "button", g.className = "text-xs text-red-600 hover:text-red-700", g.textContent = "Remove", g.setAttribute("data-block-remove", "true"), s.appendChild(h), s.appendChild(g), f) {
      const v = document.createElement("span");
      v.className = "text-xs text-gray-400 cursor-move", v.textContent = "Drag", v.setAttribute("data-block-drag-handle", "true"), s.appendChild(v);
      const w = y ? b : v;
      w.draggable = !0, w.classList.add("cursor-move");
    }
    b.appendChild(k), b.appendChild(s);
    const S = document.createElement("div");
    S.className = "p-4 space-y-4", S.setAttribute("data-block-body", "true"), S.appendChild(Se(l.template)), m.appendChild(b), m.appendChild(S), gt(m, p), kt(m, u), m.dataset.blockSchema = u, i && Me(m, i);
    const L = l.requiredFields || [];
    return L.length > 0 && ft(S, L), (l.collapsed ?? !1) && (S.classList.add("hidden"), m.dataset.blockCollapsed = "true", h.textContent = "Expand"), m;
  }, W = (l, i) => {
    const u = D(r, l);
    if (!u) return;
    const p = Y(u, i);
    d.appendChild(p), C();
  };
  Q.set(e, W);
  const Fe = (l, i) => {
    const u = Y(lt(l), i);
    i._schema || u.querySelector("[data-block-schema-badge]")?.remove(), _.set(u, i), d.appendChild(u), C();
  }, ce = t.addButton, P = t.addSelect;
  if (ce && P && ce.addEventListener("click", () => {
    const l = P.value.trim();
    l && (W(l), P.value = "");
  }), e.addEventListener("click", (l) => {
    const i = l.target;
    if (!(i instanceof HTMLElement)) return;
    const u = i.closest("[data-block-item]");
    if (!u) return;
    const p = i.closest("[data-formgen-array-action]");
    if (p) {
      et(p), C();
      return;
    }
    if (i.closest("[data-block-remove]")) {
      u.remove(), C();
      return;
    }
    if (i.closest("[data-block-collapse]")) {
      const m = u.querySelector("[data-block-body]");
      if (m) {
        const b = m.classList.toggle("hidden");
        u.dataset.blockCollapsed = b ? "true" : "false";
        const k = i.closest("[data-block-collapse]");
        k && (k.textContent = b ? "Expand" : "Collapse");
      }
      return;
    }
    if (i.closest("[data-block-move-up]")) {
      const m = u.previousElementSibling;
      m && d.insertBefore(u, m), C();
      return;
    }
    if (i.closest("[data-block-move-down]")) {
      const m = u.nextElementSibling;
      m && d.insertBefore(m, u), C();
      return;
    }
  }), e.addEventListener("input", (l) => {
    const i = l.target;
    !(i instanceof HTMLElement) || !i.closest("[data-block-item]") || C();
  }), e.addEventListener("change", (l) => {
    const i = l.target;
    !(i instanceof HTMLElement) || !i.closest("[data-block-item]") || C();
  }), e.addEventListener("invalid", (l) => {
    l.target.closest('[data-block-collapsed="true"]')?.querySelector("[data-block-collapse]")?.click();
  }, !0), f) {
    const l = n.enableTouch ?? !0, i = n.enableAnimations ?? !0, u = n.enableCrossEditor ?? !1, p = {
      dragging: null,
      touchStartY: 0,
      touchCurrentY: 0,
      scrollInterval: null
    }, m = (s) => s.closest("[data-block-drag-handle]") ? !0 : y && s.closest("[data-block-header]") ? !s.closest("button, input, select, textarea") : !1, b = (s) => {
      const h = d.querySelector("[data-block-drop-indicator]");
      if (!h) return;
      h.replaceWith(s), C(), i && bt(d, s);
      const g = H(d, s);
      T(`${g.label} moved to position ${g.position} of ${g.total}`);
    }, k = () => {
      X(d), p.dragging?.classList.remove("block-item--dragging", "opacity-50"), p.dragging = null;
    }, q = (s) => {
      const h = s.dataTransfer?.types ?? [];
      if (p.dragging || u && h.includes("application/x-block"))
        return s.preventDefault(), !0;
      const g = h.includes("Files") ? 'input[type="file"]' : "input, textarea, [contenteditable]", S = s.target, L = S instanceof HTMLElement ? S : S.parentElement;
      return !h.includes("application/x-block-type") && !L?.closest(g) && s.preventDefault(), !1;
    };
    let B = null;
    const M = (s) => {
      B = s.target;
    };
    d.addEventListener("pointerdown", M), d.addEventListener("mousedown", M), d.addEventListener("dragstart", (s) => {
      const h = s.target;
      if (!(h instanceof HTMLElement) || !h.matches("[data-block-header], [data-block-drag-handle]")) return;
      if (!m(B && h.contains(B) ? B : h)) {
        s.preventDefault();
        return;
      }
      const g = h.closest("[data-block-item]");
      if (!g) return;
      if (p.dragging = g, g.classList.add("block-item--dragging", "opacity-50"), s.dataTransfer) {
        if (s.dataTransfer.effectAllowed = u ? "copyMove" : "move", s.dataTransfer.setData("application/x-block-type", g.dataset.blockType || ""), u) {
          const O = _.get(g) ?? {
            ...me(g),
            _type: g.dataset.blockType || "",
            _schema: g.dataset.blockSchema || ""
          };
          s.dataTransfer.setData("application/x-block", JSON.stringify(O));
        }
        const L = g.querySelector("[data-block-header]"), { left: v, top: w } = L.getBoundingClientRect();
        s.dataTransfer.setDragImage(L, s.clientX - v, s.clientY - w);
      }
      const S = H(d, g);
      T(`Dragging ${S.label} from position ${S.position} of ${S.total}`);
    });
    let I = null;
    if (d.addEventListener("dragenter", (s) => {
      I = s.target, q(s);
    }), d.addEventListener("dragover", (s) => {
      q(s) && (s.dataTransfer && (s.dataTransfer.dropEffect = p.dragging ? "move" : "copy"), U(d, s.clientY, p.dragging));
    }), d.addEventListener("dragleave", (s) => {
      s.target === I && X(d);
    }), d.addEventListener("drop", (s) => {
      if (q(s)) {
        if (U(d, s.clientY, p.dragging), p.dragging) b(p.dragging);
        else {
          const h = V(s.dataTransfer?.getData("application/x-block"), null), g = h?._type && D(r, h._type);
          if (g) {
            const S = Y(g, Ne(h));
            d.insertBefore(S, d.querySelector("[data-block-drop-indicator]")), C(), T(`Block ${h._type} added from another editor`);
          }
        }
        k();
      }
    }), d.addEventListener("dragend", k), l) {
      let s = null, h = null;
      const g = 10;
      d.addEventListener("touchstart", (L) => {
        const v = L.touches[0], w = v.target;
        if (!m(w)) return;
        const O = w.closest("[data-block-item]");
        O && (p.touchStartY = v.clientY, p.touchCurrentY = v.clientY, s = O);
      }, { passive: !0 }), d.addEventListener("touchmove", (L) => {
        if (!s) return;
        const v = L.touches[0];
        if (p.touchCurrentY = v.clientY, !h) {
          if (Math.abs(v.clientY - p.touchStartY) < g) return;
          h = s.cloneNode(!0), h.classList.add("block-item--touch-dragging"), h.style.cssText = `
            position: fixed;
            left: 0;
            right: 0;
            margin: 0 16px;
            z-index: 9999;
            pointer-events: none;
            opacity: 0.9;
            box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
            transform: scale(1.02);
          `, document.body.appendChild(h), s.classList.add("block-item--placeholder", "opacity-50"), p.dragging = s, T(`Dragging ${H(d, s).label}. Move finger to reposition.`);
        }
        L.preventDefault(), h.style.top = `${v.clientY - h.offsetHeight / 2}px`, U(d, v.clientY, s), yt(d, p);
      }, { passive: !1 });
      const S = () => {
        p.scrollInterval && (clearInterval(p.scrollInterval), p.scrollInterval = null), h && (h.remove(), h = null, s?.classList.remove("block-item--placeholder"), k()), s = null;
      };
      d.addEventListener("touchend", () => {
        s && h && b(s), S();
      }), d.addEventListener("touchcancel", S);
    }
  }
  if (t.addSelect) {
    const l = document.createElement("option");
    l.value = "", l.textContent = "Select block type", t.addSelect.appendChild(l), r.forEach((i) => {
      const u = document.createElement("option");
      u.value = i.type, u.textContent = i.label, t.addSelect?.appendChild(u);
    }), t.addSelect.value = "";
  }
  e.addEventListener("keydown", (l) => {
    const i = l.target;
    if (!(i instanceof HTMLElement)) return;
    const u = i.closest("[data-block-item]");
    if (!u) return;
    const p = i.closest("[data-block-header]");
    if (p)
      switch (l.key) {
        case "Delete":
        case "Backspace":
          l.shiftKey && (l.preventDefault(), u.remove(), C(), d.querySelector("[data-block-item] [data-block-header]")?.focus());
          break;
        case "ArrowUp":
          if (l.altKey && c) {
            l.preventDefault();
            const b = u.previousElementSibling;
            if (b) {
              d.insertBefore(u, b), C(), u.querySelector("[data-block-header]")?.focus();
              const k = H(d, u);
              T(`${k.label} moved to position ${k.position} of ${k.total}`);
            } else T("Already at the top");
          } else if (!l.altKey) {
            l.preventDefault();
            const b = u.previousElementSibling?.querySelector("[data-block-header]");
            b ? b.focus() : T("At the first block");
          }
          break;
        case "ArrowDown":
          if (l.altKey && c) {
            l.preventDefault();
            const b = u.nextElementSibling;
            if (b) {
              d.insertBefore(b, u), C(), u.querySelector("[data-block-header]")?.focus();
              const k = H(d, u);
              T(`${k.label} moved to position ${k.position} of ${k.total}`);
            } else T("Already at the bottom");
          } else if (!l.altKey) {
            l.preventDefault();
            const b = u.nextElementSibling?.querySelector("[data-block-header]");
            b ? b.focus() : T("At the last block");
          }
          break;
        case "Enter":
        case " ":
          i.matches("[data-block-collapse]") || i.matches("[data-block-remove]") || i.matches("[data-block-move-up]") || i.matches("[data-block-move-down]") ? (l.preventDefault(), i.click()) : p && !i.matches("button") && (l.preventDefault(), u.querySelector("[data-block-collapse]")?.click());
          break;
        case "Escape":
          const m = u.querySelector("[data-block-body]");
          if (m && !m.classList.contains("hidden")) {
            l.preventDefault(), m.classList.add("hidden"), u.dataset.blockCollapsed = "true";
            const b = u.querySelector("[data-block-collapse]");
            b && (b.textContent = "Expand");
          }
      }
  });
  const Re = () => {
    d.querySelectorAll("[data-block-header]").forEach((l) => {
      l.hasAttribute("tabindex") || (l.setAttribute("tabindex", "0"), l.setAttribute("role", "button"), l.setAttribute("aria-label", "Block header - Press Enter to collapse/expand, Shift+Delete to remove"));
    });
  };
  new MutationObserver(() => {
    Re(), window.FormgenBehaviors?.initJSONEditors?.();
  }).observe(d, {
    childList: !0,
    subtree: !0
  });
  const J = ie($.value, []);
  J.forEach((l) => {
    if (l === null) return;
    const i = typeof l._type == "string" ? l._type : "";
    D(r, i) ? W(i, l) : Fe(i, l);
  });
  const le = n.showConflicts ?? !0;
  if (le && n.legacyBlocks && Array.isArray(n.legacyBlocks)) {
    const l = be(J, n.legacyBlocks);
    l.hasConflicts && he(e, l);
  }
  const se = e.dataset.blockLegacy;
  if (le && se) {
    const l = ie(se, []);
    if (l.length > 0) {
      const i = be(J, l);
      i.hasConflicts && he(e, i);
    }
  }
  C();
}
function Ct(e, t) {
  const n = document.createElement("template");
  n.setAttribute("data-block-template", ""), n.dataset.blockType = t.type, n.dataset.blockLabel = t.label, t.icon && (n.dataset.blockIcon = t.icon), t.schemaVersion && (n.dataset.blockSchemaVersion = t.schemaVersion), t.requiredFields && t.requiredFields.length > 0 && (n.dataset.blockRequiredFields = t.requiredFields.join(",")), n.innerHTML = t.html, e.appendChild(n);
}
function qt(e) {
  e && De(e, ke(e));
}
function wt(e, t) {
  Q.get(e)?.(t);
}
function xt(e = document) {
  Array.from(e.querySelectorAll('[data-component="block"], [data-block-editor]')).filter((t) => !t.querySelector("[data-block-editor]") && !Q.has(t)).filter((t) => t.dataset.blockLibraryPicker !== "true" && t.dataset.blockInit !== "manual").forEach((t) => vt(t));
}
Ye(() => xt());
export {
  wt as addEditorBlock,
  vt as initBlockEditor,
  xt as initBlockEditors,
  ct as isSameBlockType,
  ft as markRequiredFields,
  qt as refreshBlockTemplateRegistry,
  Ct as registerBlockTemplate
};

//# sourceMappingURL=block_editor.js.map