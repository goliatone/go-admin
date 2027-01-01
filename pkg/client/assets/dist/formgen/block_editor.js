import { deepCloneJSON as je } from "../shared/deep-clone.js";
import { onReady as Ye } from "../shared/dom-ready.js";
import { parseJSONArray as le, parseJSONValue as U } from "../shared/json-parse.js";
var ce = /* @__PURE__ */ new WeakMap(), K = /* @__PURE__ */ new WeakMap(), N = "[data-formgen-array-items]", We = [
  "name",
  "data-block-field-name",
  "data-formgen-array-name",
  "data-formgen-array-path"
], he = "[data-block-ignore], [data-relationship-hidden] *";
function ge(e) {
  const t = U(e, null);
  return t && typeof t == "object" ? t : {};
}
function ye(e) {
  return ge(e.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function ke(e) {
  if (e == null) return;
  const t = e.trim().toLowerCase();
  if (t === "true") return !0;
  if (t === "false") return !1;
}
function Je(e) {
  const t = e.querySelector("[data-block-list]"), n = e.querySelector("input[data-block-output]");
  if (!t || !n) return null;
  const r = e.querySelector("[data-block-add-select]"), o = e.querySelector("[data-block-add]"), a = e.querySelector("[data-block-empty]");
  return {
    root: e,
    list: t,
    output: n,
    addSelect: r ?? void 0,
    addButton: o ?? void 0,
    emptyState: a ?? void 0
  };
}
function _(e) {
  return e.replace(/\]/g, "").split(/\.|\[/).map((t) => t.trim()).filter((t) => t.length > 0);
}
function Pe(e, t, n) {
  if (!e) return n;
  const r = _(n);
  let o = `${e}[${t}]`;
  for (const a of r) o += `[${a}]`;
  return o;
}
function ve(e, t) {
  if (!e || !t) return;
  const n = _(t);
  let r = e;
  for (const o of n) {
    if (r == null) return;
    r = r[o];
  }
  return r;
}
function Ue(e, t, n) {
  if (!t) return;
  const r = _(t);
  if (r.length === 0) return;
  let o = e;
  r.forEach((a, l) => {
    const m = l === r.length - 1, g = r[l + 1], E = g !== void 0 && /^\d+$/.test(g);
    if (m) {
      if (a === "") return;
      o[a] = n;
      return;
    }
    (o[a] == null || typeof o[a] != "object") && (o[a] = E ? [] : {}), o = o[a];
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
  return t.hasAttribute("data-json-editor-input") ? U(t.value, t.value) : t.value;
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
function xe(e) {
  return e.endsWith("[]") ? e.slice(0, -2) : e;
}
function Ge(e) {
  return ge(e.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function Ee(e, t) {
  if (t.endsWith("[]") || e.name.endsWith("[]")) return !0;
  const n = Ge(e);
  return n.multiple === !0 || n.multiple === "true";
}
function Qe(e) {
  if (typeof e != "number" && typeof e != "boolean") return [String(e)];
  const t = btoa(JSON.stringify({
    t: typeof e,
    v: e
  }));
  return [String(e), `__fg_enum_v1:${t.replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "")}`];
}
function se(e, t) {
  if (t == null) return;
  const n = (Array.isArray(t) ? t : [t]).flatMap(Qe);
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
    const o = Array.from(e.options).filter((a) => n.includes(a.value));
    e.selectedIndex = -1, o.slice(0, e.multiple ? void 0 : 1).forEach((a) => {
      a.selected = !0;
    });
    return;
  }
  e.value = typeof t == "object" ? JSON.stringify(t, null, e instanceof HTMLTextAreaElement ? 2 : 0) : String(t), e.validity?.stepMismatch && e.setAttribute("step", "any");
  const r = e.closest("[data-json-editor]")?.querySelector("[data-json-editor-preview]");
  r && (r.textContent = e.value);
}
var Xe = [
  "id",
  "for",
  "list",
  "aria-labelledby",
  "aria-describedby",
  "aria-controls"
], ie = 0;
function Ae(e) {
  const t = e.content.cloneNode(!0), n = Array.from(t.querySelectorAll("*")).filter((o) => o instanceof HTMLElement), r = n.map((o) => o.id).filter(Boolean);
  return ie += 1, n.forEach((o) => {
    Xe.forEach((a) => {
      const l = o.getAttribute(a)?.split(" ");
      l && o.setAttribute(a, l.map((m) => r.includes(m) ? `${m}--${ie}` : m).join(" "));
    }), o.matches(N) && o.setAttribute("data-formgen-array-initialized", "true");
  }), t;
}
function V(e) {
  return Array.from(e.querySelectorAll(":scope > [data-formgen-array-item]"));
}
function Se(e) {
  const t = e.querySelector(":scope > template"), n = Ae(t).firstElementChild;
  return n.querySelectorAll("[data-formgen-prototype-disabled]").forEach((r) => {
    r.disabled = !1;
    const o = r.closest("[data-json-editor-disabled]");
    o?.removeAttribute("data-json-editor-disabled"), o?.querySelectorAll("button").forEach((a) => {
      a.disabled = !1;
    });
  }), Ce(n, `${e.dataset.formgenArrayName}[${V(e).length}]`), e.insertBefore(n, t), n;
}
function Ce(e, t) {
  const n = e.dataset.formgenArrayPath ?? "";
  n !== t && [e, ...Array.from(e.querySelectorAll("*"))].forEach((r) => {
    We.forEach((o) => {
      const a = r.getAttribute(o);
      a?.startsWith(n) && r.setAttribute(o, t + a.slice(n.length));
    });
  });
}
function Ze(e) {
  e.querySelectorAll(N).forEach((t) => {
    V(t).forEach((n, r) => Ce(n, `${t.dataset.formgenArrayName}[${r}]`));
  });
}
function et(e) {
  if (e.dataset.formgenArrayAction === "add") {
    const r = e.parentElement?.querySelector(`:scope > ${N}`);
    r && Se(r).querySelector("input, select, textarea")?.focus();
    return;
  }
  const t = e.closest("[data-formgen-array-item]"), n = t?.closest(N)?.parentElement?.querySelector(':scope > [data-formgen-array-action="add"]');
  t?.remove(), n?.focus();
}
function z(e, t) {
  const n = e.closest(N);
  return Array.from(e.querySelectorAll(t)).filter((r) => r.parentElement?.closest(N) === n);
}
function qe(e) {
  const t = e.closest("[data-media-picker-hidden], [data-fg-uploader-hidden]")?.previousElementSibling ?? e;
  return t.getAttribute("data-block-field-name") || t.getAttribute("name");
}
function G(e, t) {
  const n = e.dataset.formgenArrayPath ?? "", r = t.dataset.formgenArrayName || qe(t);
  return r?.startsWith(n) ? r.slice(n.length).replace(/^\./, "") : void 0;
}
function we(e) {
  const t = /* @__PURE__ */ new Map();
  return z(e, "input, select, textarea").forEach((n) => {
    const r = n.matches(he) ? void 0 : G(e, n);
    r !== void 0 && (t.has(r) || t.set(r, []), t.get(r).push(n));
  }), t;
}
var J = "_hidden";
function Q(e) {
  return e.closest("[data-component]")?.querySelector(":scope > [data-stored-value]") ?? null;
}
function Le(e) {
  return e?.dataset.storedValue === "true";
}
function Be(e, t) {
  const n = _(xe(t)), r = n.pop() ?? "";
  return {
    note: (n.length > 0 ? ve(e, n.join(".")) : e)?.[J],
    name: r
  };
}
function de(e, t, n) {
  const r = Q(e[0]), { note: o, name: a } = Be(n, t ?? ""), l = (c) => c?.includes(a) ?? !1, [m, g] = [l(o?.fields), l(o?.again)];
  if (!r || !(m || g)) return !1;
  const E = r.querySelector("[data-stored-value-note]");
  if (E.textContent = E.dataset[m ? g ? "storedAgain" : "stored" : "again"] ?? "", r.hidden = !1, !m) return !0;
  r.dataset.storedValue = "true";
  const A = r.querySelector("[data-stored-value-removal]");
  return A && (A.hidden = !1, A.querySelector("input").checked = l(o.removed)), e.forEach((c) => {
    [
      "required",
      "aria-required",
      "data-validation-required"
    ].forEach((C) => c.removeAttribute(C));
  }), !0;
}
function tt(e) {
  !(e instanceof HTMLSelectElement) || e.multiple || !e.options.length || (e.querySelector('option[value=""]') || e.prepend(document.createElement("option")), e.value = "");
}
function rt(e, t, n) {
  const { note: r, name: o } = Be(e, t);
  r && (r.removed = (r.removed ?? []).filter((a) => a !== o).concat(n ? o : []));
}
function Te(e) {
  if (!e || typeof e != "object") return e;
  Object.values(e).forEach(Te);
  const t = e[J];
  return t && (e[J] = { again: [...t.fields ?? [], ...t.again ?? []] }), e;
}
function Ie(e) {
  return e == null || e === "" || typeof e == "object" && Object.keys(e).length === 0;
}
var F = /* @__PURE__ */ new WeakMap();
function X(e) {
  const t = F.get(e), n = /* @__PURE__ */ new Map(), r = (o, a, l, m) => {
    const g = Q(o), E = Le(g), A = E ? g.querySelector("[data-stored-value-remove]")?.checked : void 0, c = JSON.stringify(A ? [l, A] : l), C = t?.get(a), $ = g && C?.value === void 0 && (Ie(l) || E && l === !1);
    n.set(a, C && C.shown === c ? C : {
      shown: c,
      value: $ ? void 0 : m,
      removed: A
    });
  };
  return we(e).forEach((o, a) => {
    const l = o.some((m) => Ee(m, a)) ? ze(o) : Ke(o);
    r(o[0], a, l, l);
  }), z(e, N).forEach((o) => {
    const a = G(e, o);
    if (a === void 0) return;
    const l = V(o).map(Ne), m = l.length > 0 || t?.get(a)?.value !== void 0 ? l.map((g) => g.value) : void 0;
    r(o, a, l.map((g) => g.shown), m);
  }), n;
}
function Ne(e) {
  const t = X(e), n = t.get("");
  if (n) return n;
  const r = JSON.stringify(Array.from(t, ([a, l]) => [a, l.shown])), o = F.get(e)?.get("");
  return o?.shown === r ? o : {
    shown: r,
    value: $e(e, t)
  };
}
function $e(e, t) {
  const n = F.get(e)?.get("")?.value, r = n && typeof n == "object" && !Array.isArray(n) ? je(n) : {};
  return t.forEach(({ value: o, removed: a }, l) => {
    o !== void 0 && Ue(r, xe(l), o), a !== void 0 && rt(r, l, a);
  }), r;
}
function ue(e) {
  return $e(e, X(e));
}
function nt(e, t, n) {
  if (/^(select-multiple|checkbox|radio)$/.test(e[0].type) || !Array.isArray(n) || !Ee(e[0], t)) {
    e.forEach((r) => se(r, n));
    return;
  }
  for (let r = 0; r < Math.max(e.length, n.length); r += 1) {
    if (!e[r]) {
      const o = e[r - 1].cloneNode(!0);
      o.removeAttribute("id"), e[r - 1].after(o), e.push(o);
    }
    se(e[r], n[r] ?? "");
  }
}
function De(e, t) {
  const n = (o) => o === "" ? t : o && ve(t, o);
  we(e).forEach((o, a) => {
    const l = n(a);
    if (l != null) {
      nt(o, a, l);
      return;
    }
    (l === void 0 && de(o, a, t) || !(o[0].required || o[0].querySelector("option[selected]"))) && tt(o[0]);
  }), z(e, N).forEach((o) => {
    const a = G(e, o), l = n(a);
    if (l === void 0) {
      de([o], a, t);
      return;
    }
    V(o).forEach((m) => m.remove()), (Array.isArray(l) ? l : l === null ? [] : [l]).forEach((m) => De(Se(o), m));
  });
  const r = /* @__PURE__ */ new Map();
  X(e).forEach(({ shown: o, value: a }, l) => {
    const m = n(l);
    (m !== void 0 || a === !1 || Ie(a)) && r.set(l, {
      shown: o,
      value: m
    });
  }), F.set(e, r), r.set("", {
    shown: Ne(e).shown,
    value: t
  });
}
function ot(e, t) {
  const n = /* @__PURE__ */ new Map();
  return e.querySelectorAll("template[data-block-template]").forEach((r) => {
    const o = r.dataset.blockType?.trim();
    if (!o) return;
    const a = r.dataset.blockLabel?.trim() || o, l = r.dataset.blockIcon?.trim(), m = ke(r.dataset.blockCollapsed), g = r.dataset.blockSchemaVersion?.trim() || He(o, t.schemaVersionPattern), E = r.dataset.blockRequiredFields?.trim(), A = E ? E.split(",").map((c) => c.trim()).filter(Boolean) : t.requiredFields?.[o] || [];
    n.set(o, {
      type: o,
      label: a,
      icon: l || void 0,
      collapsed: m,
      schemaVersion: g,
      requiredFields: A,
      template: r
    });
  }), n;
}
function at(e, t) {
  const n = (r) => r.trim().toLowerCase().replace(/_/g, "-");
  return n(e) === n(t);
}
function H(e, t) {
  return e.get(t) ?? Array.from(e.values()).find((n) => at(n.type, t));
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
function Me(e, t) {
  const n = ce.get(e) ?? /* @__PURE__ */ new Map(), r = ot(e, t);
  return n.clear(), r.forEach((o, a) => n.set(a, o)), ce.set(e, n), n;
}
function He(e, t) {
  return t ? t.replace("{type}", e) : `${e}@v1.0.0`;
}
function ct(e, t, n) {
  const r = t && typeof t._schema == "string" ? t._schema.trim() : "";
  return r || (e.schemaVersion ? e.schemaVersion : He(e.type, n));
}
function st(e, t) {
  const n = [], r = t.requiredFields || [];
  for (const o of r) {
    const a = e.querySelector(`[name="${o}"], [data-block-field-name="${o}"]`);
    if (!a || Le(Q(a))) continue;
    let l = !1;
    if (a instanceof HTMLInputElement)
      if (a.type === "checkbox") l = !a.checked;
      else if (a.type === "radio") {
        const m = e.querySelectorAll(`[name="${a.name}"]`);
        l = !Array.from(m).some((g) => g.checked);
      } else l = !a.value.trim();
    else a instanceof HTMLSelectElement ? l = !a.value || a.value === "" : l = !a.value.trim();
    l && n.push({
      field: o,
      message: `${o} is required`
    });
  }
  return n;
}
function it(e, t) {
  if (dt(e), t.length === 0) return;
  e.classList.add("block-item--invalid"), e.dataset.blockValid = "false";
  const n = e.querySelector("[data-block-header]");
  if (n) {
    const r = document.createElement("span");
    r.className = "block-error-badge text-xs text-red-600 bg-red-50 px-2 py-0.5 rounded-full dark:bg-red-900/20 dark:text-red-400", r.textContent = `${t.length} error${t.length > 1 ? "s" : ""}`, r.setAttribute("data-block-error-badge", "true"), n.querySelector(".flex")?.appendChild(r);
  }
  for (const r of t) {
    const o = e.querySelector(`[name="${r.field}"], [data-block-field-name="${r.field}"]`);
    if (o) {
      o.classList.add("border-red-500", "focus:ring-red-500");
      const a = o.closest("[data-component]");
      if (a) {
        const l = document.createElement("p");
        l.className = "block-field-error text-xs text-red-600 mt-1 dark:text-red-400", l.textContent = r.message, l.setAttribute("data-block-field-error", "true"), a.appendChild(l);
      }
    }
  }
}
function dt(e) {
  e.classList.remove("block-item--invalid"), e.dataset.blockValid = "true", e.querySelectorAll("[data-block-error-badge]").forEach((t) => t.remove()), e.querySelectorAll("[data-block-field-error]").forEach((t) => t.remove()), e.querySelectorAll(".border-red-500").forEach((t) => {
    t.classList.remove("border-red-500", "focus:ring-red-500");
  });
}
function ut(e, t) {
  for (const n of t) {
    const r = e.querySelector(`[name="${n}"], [data-block-field-name="${n}"]`);
    if (!r) continue;
    r.setAttribute("data-block-required", "true");
    const o = r.closest("[data-component]")?.querySelector("label") ?? r.closest("label");
    if (o && !o.querySelector("[data-required-indicator]")) {
      const a = document.createElement("span");
      a.className = "block-required-indicator text-red-500 ml-0.5", a.textContent = " *", a.setAttribute("data-required-indicator", "true"), a.setAttribute("aria-hidden", "true"), o.appendChild(a);
    }
  }
}
function fe(e, t) {
  const n = [];
  if (!Array.isArray(e) || !Array.isArray(t)) return {
    hasConflicts: !1,
    conflicts: [],
    embeddedCount: Array.isArray(e) ? e.length : 0,
    legacyCount: Array.isArray(t) ? t.length : 0
  };
  e.length, t.length;
  const r = Math.max(e.length, t.length);
  for (let o = 0; o < r; o++) {
    const a = e[o] || {}, l = t[o] || {}, m = a._type || l._type || `block_${o}`, g = /* @__PURE__ */ new Set([...Object.keys(a), ...Object.keys(l)]);
    for (const E of g) {
      if (E.startsWith("_")) continue;
      const A = a[E], c = l[E];
      P(A, c) || n.push({
        blockIndex: o,
        blockType: m,
        field: E,
        embeddedValue: A,
        legacyValue: c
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
function P(e, t) {
  if (e === t) return !0;
  if (e == null || t == null) return e === t;
  if (typeof e != typeof t) return !1;
  if (Array.isArray(e) && Array.isArray(t))
    return e.length !== t.length ? !1 : e.every((n, r) => P(n, t[r]));
  if (typeof e == "object") {
    const n = Object.keys(e), r = Object.keys(t);
    return n.length !== r.length ? !1 : n.every((o) => P(e[o], t[o]));
  }
  return !1;
}
function ft(e) {
  const t = document.createElement("div");
  t.className = "block-conflict-report border border-amber-200 bg-amber-50 rounded-lg p-4 mb-4 dark:bg-amber-900/20 dark:border-amber-700", t.setAttribute("data-block-conflict-report", "true");
  const n = document.createElement("div");
  n.className = "flex items-center gap-2 mb-3";
  const r = document.createElement("span");
  r.className = "text-amber-600 dark:text-amber-400", r.innerHTML = '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>';
  const o = document.createElement("span");
  o.className = "font-medium text-amber-800 dark:text-amber-200", o.textContent = "Block Conflicts Detected", n.appendChild(r), n.appendChild(o), t.appendChild(n);
  const a = document.createElement("p");
  if (a.className = "text-sm text-amber-700 dark:text-amber-300 mb-3", a.textContent = `Embedded blocks (${e.embeddedCount}) differ from legacy blocks (${e.legacyCount}). Embedded blocks are authoritative.`, t.appendChild(a), e.conflicts.length > 0) {
    const g = document.createElement("details");
    g.className = "text-sm";
    const E = document.createElement("summary");
    E.className = "cursor-pointer text-amber-600 hover:text-amber-700 dark:text-amber-400 dark:hover:text-amber-300 font-medium", E.textContent = `View ${e.conflicts.length} field conflict${e.conflicts.length > 1 ? "s" : ""}`, g.appendChild(E);
    const A = document.createElement("ul");
    A.className = "mt-2 space-y-1 pl-4";
    for (const c of e.conflicts.slice(0, 10)) {
      const C = document.createElement("li");
      C.className = "text-amber-700 dark:text-amber-300", C.innerHTML = `<span class="font-mono text-xs">${c.blockType}[${c.blockIndex}].${c.field}</span>: <span class="text-green-600 dark:text-green-400">embedded</span> vs <span class="text-red-600 dark:text-red-400">legacy</span>`, A.appendChild(C);
    }
    if (e.conflicts.length > 10) {
      const c = document.createElement("li");
      c.className = "text-amber-600 dark:text-amber-400 italic", c.textContent = `...and ${e.conflicts.length - 10} more`, A.appendChild(c);
    }
    g.appendChild(A), t.appendChild(g);
  }
  const l = document.createElement("div");
  l.className = "mt-3 flex gap-2";
  const m = document.createElement("button");
  return m.type = "button", m.className = "text-xs px-3 py-1 rounded border border-amber-300 text-amber-700 hover:bg-amber-100 dark:border-amber-600 dark:text-amber-300 dark:hover:bg-amber-900/40", m.textContent = "Dismiss", m.addEventListener("click", () => t.remove()), l.appendChild(m), t.appendChild(l), t;
}
function me(e, t) {
  if (e.querySelector("[data-block-conflict-report]")?.remove(), !t.hasConflicts) return;
  const n = ft(t), r = e.querySelector("[data-block-list]");
  r ? r.parentElement?.insertBefore(n, r) : e.insertBefore(n, e.firstChild);
}
function mt() {
  const e = document.createElement("div");
  return e.className = "block-drop-indicator", e.setAttribute("data-block-drop-indicator", "true"), e.setAttribute("aria-hidden", "true"), e;
}
function pe(e, t, n) {
  I(e);
  const r = mt();
  return t ? n === "before" ? t.parentElement?.insertBefore(r, t) : t.parentElement?.insertBefore(r, t.nextSibling) : e.appendChild(r), r;
}
function I(e) {
  e.querySelectorAll("[data-block-drop-indicator]").forEach((t) => t.remove());
}
function O(e, t, n) {
  const r = Array.from(e.querySelectorAll("[data-block-item]"));
  for (const o of r) {
    if (o === n) continue;
    const a = o.getBoundingClientRect();
    if (t >= a.top && t <= a.bottom) return {
      item: o,
      position: t < a.top + a.height / 2 ? "before" : "after"
    };
  }
  if (r.length > 0) {
    const o = r[r.length - 1];
    if (o !== n && t > o.getBoundingClientRect().bottom)
      return {
        item: o,
        position: "after"
      };
  }
  return null;
}
function be(e, t) {
  const n = Array.from(e.querySelectorAll("[data-block-item]")), r = /* @__PURE__ */ new Map();
  n.forEach((o) => {
    r.set(o, o.getBoundingClientRect());
  }), e.offsetHeight, n.forEach((o) => {
    const a = r.get(o);
    if (!a) return;
    const l = o.getBoundingClientRect(), m = a.top - l.top;
    Math.abs(m) < 1 || o.animate([{ transform: `translateY(${m}px)` }, { transform: "translateY(0)" }], {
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
function pt() {
  const e = document.getElementById("block-editor-live-region");
  if (e) return e;
  const t = document.createElement("div");
  return t.id = "block-editor-live-region", t.setAttribute("aria-live", "polite"), t.setAttribute("aria-atomic", "true"), t.className = "sr-only", t.style.cssText = "position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0;", document.body.appendChild(t), t;
}
function B(e) {
  const t = pt();
  t.textContent = "", requestAnimationFrame(() => {
    t.textContent = e;
  });
}
function D(e, t) {
  const n = Array.from(e.querySelectorAll("[data-block-item]")), r = n.indexOf(t) + 1, o = n.length;
  return {
    label: t.querySelector("[data-block-header] span")?.textContent || t.dataset.blockType || "Block",
    position: r,
    total: o
  };
}
function bt(e, t, n = 50, r = 10) {
  const o = () => {
    if (!t.dragging) {
      t.scrollInterval && (clearInterval(t.scrollInterval), t.scrollInterval = null);
      return;
    }
    const a = e.getBoundingClientRect(), l = t.touchCurrentY;
    l < a.top + n ? e.scrollTop -= r : l > a.bottom - n && (e.scrollTop += r);
  };
  t.scrollInterval || (t.scrollInterval = window.setInterval(o, 16));
}
function ht(e, t) {
  const n = e.querySelectorAll('[name="_type"], [data-block-type-input]');
  if (n.length === 0) {
    const r = document.createElement("input");
    r.type = "hidden", r.name = "_type", r.value = t, r.readOnly = !0, r.disabled = !0, r.setAttribute("data-block-type-input", "true"), r.setAttribute("data-block-ignore", "true"), e.appendChild(r);
    return;
  }
  n.forEach((r) => {
    r.setAttribute("data-block-type-input", "true"), r.setAttribute("data-block-ignore", "true"), r.disabled = !0, r instanceof HTMLInputElement ? (r.value = t, r.readOnly = !0) : r instanceof HTMLSelectElement ? Array.from(r.options).forEach((a) => {
      a.selected = a.value === t;
    }) : (r.value = t, r.readOnly = !0);
    const o = r.closest("[data-component]");
    o && o.classList.add("hidden");
  });
}
function gt(e, t) {
  const n = e.querySelectorAll('[name="_schema"], [data-block-schema-input]');
  if (n.length === 0) {
    const r = document.createElement("input");
    r.type = "hidden", r.name = "_schema", r.value = t, r.disabled = !0, r.setAttribute("data-block-schema-input", "true"), r.setAttribute("data-block-ignore", "true"), e.appendChild(r);
    return;
  }
  n.forEach((r) => {
    r.setAttribute("data-block-schema-input", "true"), r.setAttribute("data-block-ignore", "true"), r.value = t, r.readOnly = !0, r.disabled = !0;
    const o = r.closest("[data-component]");
    o && o.classList.add("hidden");
  });
}
function yt(e) {
  const t = Je(e);
  if (!t) return;
  const n = ye(e), r = Me(e, n), o = e.dataset.blockField || t.output.name, a = ke(e.dataset.blockSortable), l = n.sortable ?? a ?? !1, m = n.allowDrag ?? l, g = n.addLabel || t.addButton?.dataset.blockAddLabel || "Add block", E = n.emptyLabel || t.emptyState?.dataset.blockEmptyLabel || "No blocks added yet.", A = n.validateOnInput ?? !0;
  t.addButton && (t.addButton.textContent = g), t.emptyState && (t.emptyState.textContent = E);
  const c = t.list, C = t.output, $ = /* @__PURE__ */ new WeakMap(), Z = U(C.value, C.value.trim() || []), Oe = Z === null || Array.isArray(Z) ? "[]" : C.value, ee = () => {
    const s = Array.from(c.querySelectorAll("[data-block-item]"));
    let u = !1;
    const f = s.map((x) => {
      if ($.has(x)) return $.get(x);
      const i = ue(x), p = x.dataset.blockType || i._type || "";
      p && (i._type = p);
      const y = x.dataset.blockSchema || i._schema;
      if (y) i._schema = y;
      else {
        const d = H(r, p);
        d?.schemaVersion && (i._schema = d.schemaVersion);
      }
      if (A) {
        const d = H(r, p);
        if (d) {
          const h = st(x, d);
          it(x, h), h.length > 0 && (u = !0);
        }
      }
      return i;
    });
    C.value = s.length > 0 ? JSON.stringify(f) : Oe, e.dataset.blockEditorValid = u ? "false" : "true";
  }, _e = () => {
    const s = Array.from(c.querySelectorAll("[data-block-item]")), u = c.querySelectorAll('input[type="radio"]:checked');
    s.forEach((f, x) => {
      Ze(f), f.querySelectorAll("input, select, textarea").forEach((i) => {
        const p = i.matches(he) ? null : qe(i);
        p && (i.setAttribute("data-block-field-name", p), i.name = Pe(o, x, p));
      });
    }), u.forEach((f) => {
      f.checked = !0;
    });
  }, Ve = () => {
    if (!t.emptyState) return;
    const s = c.querySelector("[data-block-item]");
    t.emptyState.classList.toggle("hidden", !!s);
  }, q = () => {
    _e(), ee(), Ve();
  }, te = e.closest("form");
  te && te.addEventListener("submit", () => {
    ee();
  });
  const R = (s, u) => {
    const f = ct(s, u, n.schemaVersionPattern), x = typeof u?._type == "string" ? u._type : s.type, i = document.createElement("div");
    i.className = "border border-gray-200 rounded-lg bg-white shadow-sm dark:bg-slate-900 dark:border-gray-700", i.setAttribute("data-block-item", "true"), i.dataset.blockType = x, l && i.setAttribute("draggable", "true");
    const p = document.createElement("div");
    p.className = "flex flex-wrap items-center justify-between gap-2 p-3 border-b border-gray-200 dark:border-gray-700", p.setAttribute("data-block-header", "true");
    const y = document.createElement("div");
    y.className = "flex items-center gap-2 text-sm font-medium text-gray-900 dark:text-white";
    const d = document.createElement("span");
    d.className = "inline-flex items-center justify-center h-6 min-w-[1.5rem] px-2 text-xs font-semibold uppercase rounded-full bg-gray-100 text-gray-700 dark:bg-slate-800 dark:text-slate-200", d.textContent = s.icon || s.label.slice(0, 1).toUpperCase();
    const h = document.createElement("span");
    h.textContent = s.label;
    const b = document.createElement("span");
    b.className = "text-xs text-gray-500 dark:text-gray-400", b.textContent = s.type;
    const S = document.createElement("span");
    S.className = "block-schema-badge inline-flex items-center text-xs font-mono text-blue-600 bg-blue-50 px-1.5 py-0.5 rounded dark:bg-blue-900/20 dark:text-blue-400", S.textContent = f, S.setAttribute("data-block-schema-badge", "true"), y.appendChild(d), y.appendChild(h), y.appendChild(b), y.appendChild(S);
    const k = document.createElement("div");
    if (k.className = "flex items-center gap-2", l) {
      const T = document.createElement("button");
      T.type = "button", T.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", T.textContent = "Up", T.setAttribute("data-block-move-up", "true");
      const M = document.createElement("button");
      M.type = "button", M.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", M.textContent = "Down", M.setAttribute("data-block-move-down", "true"), k.appendChild(T), k.appendChild(M);
    }
    const v = document.createElement("button");
    v.type = "button", v.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", v.textContent = "Collapse", v.setAttribute("data-block-collapse", "true");
    const w = document.createElement("button");
    if (w.type = "button", w.className = "text-xs text-red-600 hover:text-red-700", w.textContent = "Remove", w.setAttribute("data-block-remove", "true"), k.appendChild(v), k.appendChild(w), l) {
      const T = document.createElement("span");
      T.className = "text-xs text-gray-400 cursor-move", T.textContent = "Drag", T.setAttribute("data-block-drag-handle", "true"), k.appendChild(T);
    }
    p.appendChild(y), p.appendChild(k);
    const L = document.createElement("div");
    L.className = "p-4 space-y-4", L.setAttribute("data-block-body", "true"), L.appendChild(Ae(s.template)), i.appendChild(p), i.appendChild(L), ht(i, x), gt(i, f), i.dataset.blockSchema = f, u && De(i, u);
    const ae = s.requiredFields || [];
    return ae.length > 0 && ut(L, ae), (s.collapsed ?? !1) && (L.classList.add("hidden"), i.dataset.blockCollapsed = "true", v.textContent = "Expand"), i;
  }, j = (s, u) => {
    const f = H(r, s);
    if (!f) return;
    const x = R(f, u);
    c.appendChild(x), q();
  };
  K.set(e, j);
  const Fe = (s, u) => {
    const f = R(lt(s), u);
    u._schema || f.querySelector("[data-block-schema-badge]")?.remove(), $.set(f, u), c.appendChild(f), q();
  }, re = t.addButton, Y = t.addSelect;
  if (re && Y && re.addEventListener("click", () => {
    const s = Y.value.trim();
    s && (j(s), Y.value = "");
  }), e.addEventListener("click", (s) => {
    const u = s.target;
    if (!(u instanceof HTMLElement)) return;
    const f = u.closest("[data-block-item]");
    if (!f) return;
    const x = u.closest("[data-formgen-array-action]");
    if (x) {
      et(x), q();
      return;
    }
    if (u.closest("[data-block-remove]")) {
      f.remove(), q();
      return;
    }
    if (u.closest("[data-block-collapse]")) {
      const i = f.querySelector("[data-block-body]");
      if (i) {
        const p = i.classList.toggle("hidden");
        f.dataset.blockCollapsed = p ? "true" : "false";
        const y = u.closest("[data-block-collapse]");
        y && (y.textContent = p ? "Expand" : "Collapse");
      }
      return;
    }
    if (u.closest("[data-block-move-up]")) {
      const i = f.previousElementSibling;
      i && c.insertBefore(f, i), q();
      return;
    }
    if (u.closest("[data-block-move-down]")) {
      const i = f.nextElementSibling;
      i && c.insertBefore(i, f), q();
      return;
    }
  }), e.addEventListener("input", (s) => {
    const u = s.target;
    !(u instanceof HTMLElement) || !u.closest("[data-block-item]") || q();
  }), e.addEventListener("change", (s) => {
    const u = s.target;
    !(u instanceof HTMLElement) || !u.closest("[data-block-item]") || q();
  }), e.addEventListener("invalid", (s) => {
    s.target.closest('[data-block-collapsed="true"]')?.querySelector("[data-block-collapse]")?.click();
  }, !0), l && m) {
    const s = n.dragFromHeader ?? !0, u = n.enableTouch ?? !0, f = n.enableAnimations ?? !0, x = n.enableCrossEditor ?? !1, i = {
      dragging: null,
      placeholder: null,
      touchStartY: 0,
      touchCurrentY: 0,
      scrollInterval: null,
      originalIndex: -1
    }, p = (d) => d.closest("[data-block-drag-handle]") ? !0 : s && d.closest("[data-block-header]") ? !d.closest("button, input, select, textarea") : !1, y = (d) => Array.from(c.querySelectorAll("[data-block-item]")).indexOf(d);
    if (c.addEventListener("dragstart", (d) => {
      const h = d.target;
      if (!(h instanceof HTMLElement)) return;
      if (!p(h)) {
        d.preventDefault();
        return;
      }
      const b = h.closest("[data-block-item]");
      if (!b) return;
      if (i.dragging = b, i.originalIndex = y(b), b.classList.add("block-item--dragging"), d.dataTransfer) {
        if (d.dataTransfer.effectAllowed = "move", d.dataTransfer.setData("text/plain", "block"), x) {
          const v = $.get(b) ?? {
            ...ue(b),
            _type: b.dataset.blockType || "",
            _schema: b.dataset.blockSchema || ""
          };
          d.dataTransfer.setData("application/x-block", JSON.stringify(v));
        }
        const k = b.cloneNode(!0);
        k.style.cssText = "position: absolute; top: -9999px; left: -9999px; opacity: 0.8; transform: rotate(2deg);", document.body.appendChild(k), d.dataTransfer.setDragImage(k, 20, 20), requestAnimationFrame(() => k.remove());
      }
      const S = D(c, b);
      B(`Dragging ${S.label} from position ${S.position} of ${S.total}. Use arrow keys to move.`);
    }), c.addEventListener("dragover", (d) => {
      d.preventDefault(), d.dataTransfer && (d.dataTransfer.dropEffect = "move");
      const h = d.clientY, b = O(c, h, i.dragging || void 0);
      b ? pe(c, b.item, b.position) : I(c);
    }), c.addEventListener("dragenter", (d) => {
      d.preventDefault();
    }), c.addEventListener("dragleave", (d) => {
      const h = d.relatedTarget;
      (!h || !c.contains(h)) && I(c);
    }), c.addEventListener("drop", (d) => {
      d.preventDefault(), I(c);
      const h = d.clientY, b = O(c, h, i.dragging || void 0);
      if (!i.dragging && x && d.dataTransfer) {
        const S = d.dataTransfer.getData("application/x-block");
        if (S) try {
          const k = JSON.parse(S), v = k._type, w = v && H(r, v);
          if (w) {
            const L = R(w, Te(k));
            b ? b.position === "before" ? c.insertBefore(L, b.item) : c.insertBefore(L, b.item.nextSibling) : c.appendChild(L), q(), B(`Block ${v} added from another editor`);
          }
        } catch {
        }
        return;
      }
      if (i.dragging && (b && (b.position === "before" ? c.insertBefore(i.dragging, b.item) : c.insertBefore(i.dragging, b.item.nextSibling)), f && be(c, i.dragging), y(i.dragging) !== i.originalIndex)) {
        const S = D(c, i.dragging);
        B(`${S.label} moved to position ${S.position} of ${S.total}`);
      }
    }), c.addEventListener("dragend", () => {
      I(c), i.dragging && (i.dragging.classList.remove("block-item--dragging"), i.dragging = null), i.originalIndex = -1, q();
    }), u) {
      let d = null, h = null, b = !1;
      const S = 10;
      c.addEventListener("touchstart", (k) => {
        const v = k.touches[0], w = v.target;
        if (!p(w)) return;
        const L = w.closest("[data-block-item]");
        L && (i.touchStartY = v.clientY, i.touchCurrentY = v.clientY, d = L, b = !1);
      }, { passive: !0 }), c.addEventListener("touchmove", (k) => {
        if (!d) return;
        const v = k.touches[0];
        if (i.touchCurrentY = v.clientY, !b) {
          if (Math.abs(v.clientY - i.touchStartY) < S) return;
          b = !0, h = d.cloneNode(!0), h.className = "block-item--touch-dragging", h.style.cssText = `
            position: fixed;
            left: 0;
            right: 0;
            margin: 0 16px;
            z-index: 9999;
            pointer-events: none;
            opacity: 0.9;
            box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
            transform: scale(1.02);
          `, document.body.appendChild(h), d.classList.add("block-item--placeholder"), i.dragging = d, i.originalIndex = y(d), B(`Dragging ${D(c, d).label}. Move finger to reposition.`);
        }
        k.preventDefault(), h && (h.style.top = `${v.clientY - h.offsetHeight / 2}px`);
        const w = O(c, v.clientY, d || void 0);
        w ? pe(c, w.item, w.position) : I(c), bt(c, i);
      }, { passive: !1 }), c.addEventListener("touchend", () => {
        if (i.scrollInterval && (clearInterval(i.scrollInterval), i.scrollInterval = null), I(c), h && (h.remove(), h = null), d && b) {
          d.classList.remove("block-item--placeholder");
          const k = O(c, i.touchCurrentY, d);
          if (k && (k.position === "before" ? c.insertBefore(d, k.item) : c.insertBefore(d, k.item.nextSibling)), f && be(c, d), y(d) !== i.originalIndex) {
            const v = D(c, d);
            B(`${v.label} moved to position ${v.position} of ${v.total}`);
          }
          q();
        }
        d = null, b = !1, i.dragging = null, i.originalIndex = -1;
      }), c.addEventListener("touchcancel", () => {
        i.scrollInterval && (clearInterval(i.scrollInterval), i.scrollInterval = null), I(c), h && (h.remove(), h = null), d && d.classList.remove("block-item--placeholder"), d = null, b = !1, i.dragging = null, i.originalIndex = -1;
      });
    }
  }
  if (t.addSelect) {
    const s = document.createElement("option");
    s.value = "", s.textContent = "Select block type", t.addSelect.appendChild(s), r.forEach((u) => {
      const f = document.createElement("option");
      f.value = u.type, f.textContent = u.label, t.addSelect?.appendChild(f);
    }), t.addSelect.value = "";
  }
  e.addEventListener("keydown", (s) => {
    const u = s.target;
    if (!(u instanceof HTMLElement)) return;
    const f = u.closest("[data-block-item]");
    if (!f) return;
    const x = u.closest("[data-block-header]");
    if (x)
      switch (s.key) {
        case "Delete":
        case "Backspace":
          s.shiftKey && (s.preventDefault(), f.remove(), q(), c.querySelector("[data-block-item] [data-block-header]")?.focus());
          break;
        case "ArrowUp":
          if (s.altKey && l) {
            s.preventDefault();
            const p = f.previousElementSibling;
            if (p) {
              c.insertBefore(f, p), q(), f.querySelector("[data-block-header]")?.focus();
              const y = D(c, f);
              B(`${y.label} moved to position ${y.position} of ${y.total}`);
            } else B("Already at the top");
          } else if (!s.altKey) {
            s.preventDefault();
            const p = f.previousElementSibling?.querySelector("[data-block-header]");
            p ? p.focus() : B("At the first block");
          }
          break;
        case "ArrowDown":
          if (s.altKey && l) {
            s.preventDefault();
            const p = f.nextElementSibling;
            if (p) {
              c.insertBefore(p, f), q(), f.querySelector("[data-block-header]")?.focus();
              const y = D(c, f);
              B(`${y.label} moved to position ${y.position} of ${y.total}`);
            } else B("Already at the bottom");
          } else if (!s.altKey) {
            s.preventDefault();
            const p = f.nextElementSibling?.querySelector("[data-block-header]");
            p ? p.focus() : B("At the last block");
          }
          break;
        case "Enter":
        case " ":
          u.matches("[data-block-collapse]") || u.matches("[data-block-remove]") || u.matches("[data-block-move-up]") || u.matches("[data-block-move-down]") ? (s.preventDefault(), u.click()) : x && !u.matches("button") && (s.preventDefault(), f.querySelector("[data-block-collapse]")?.click());
          break;
        case "Escape":
          const i = f.querySelector("[data-block-body]");
          if (i && !i.classList.contains("hidden")) {
            s.preventDefault(), i.classList.add("hidden"), f.dataset.blockCollapsed = "true";
            const p = f.querySelector("[data-block-collapse]");
            p && (p.textContent = "Expand");
          }
      }
  });
  const Re = () => {
    c.querySelectorAll("[data-block-header]").forEach((s) => {
      s.hasAttribute("tabindex") || (s.setAttribute("tabindex", "0"), s.setAttribute("role", "button"), s.setAttribute("aria-label", "Block header - Press Enter to collapse/expand, Shift+Delete to remove"));
    });
  };
  new MutationObserver(() => {
    Re(), window.FormgenBehaviors?.initJSONEditors?.();
  }).observe(c, {
    childList: !0,
    subtree: !0
  });
  const W = le(C.value, []);
  W.forEach((s) => {
    if (s === null) return;
    const u = typeof s._type == "string" ? s._type : "";
    H(r, u) ? j(u, s) : Fe(u, s);
  });
  const ne = n.showConflicts ?? !0;
  if (ne && n.legacyBlocks && Array.isArray(n.legacyBlocks)) {
    const s = fe(W, n.legacyBlocks);
    s.hasConflicts && me(e, s);
  }
  const oe = e.dataset.blockLegacy;
  if (ne && oe) {
    const s = le(oe, []);
    if (s.length > 0) {
      const u = fe(W, s);
      u.hasConflicts && me(e, u);
    }
  }
  q();
}
function At(e, t) {
  const n = document.createElement("template");
  n.setAttribute("data-block-template", ""), n.dataset.blockType = t.type, n.dataset.blockLabel = t.label, t.icon && (n.dataset.blockIcon = t.icon), t.schemaVersion && (n.dataset.blockSchemaVersion = t.schemaVersion), t.requiredFields && t.requiredFields.length > 0 && (n.dataset.blockRequiredFields = t.requiredFields.join(",")), n.innerHTML = t.html, e.appendChild(n);
}
function St(e) {
  e && Me(e, ye(e));
}
function Ct(e, t) {
  K.get(e)?.(t);
}
function kt(e = document) {
  Array.from(e.querySelectorAll('[data-component="block"], [data-block-editor]')).filter((t) => !t.querySelector("[data-block-editor]") && !K.has(t)).filter((t) => t.dataset.blockLibraryPicker !== "true" && t.dataset.blockInit !== "manual").forEach((t) => yt(t));
}
Ye(() => kt());
export {
  Ct as addEditorBlock,
  yt as initBlockEditor,
  kt as initBlockEditors,
  at as isSameBlockType,
  ut as markRequiredFields,
  St as refreshBlockTemplateRegistry,
  At as registerBlockTemplate
};

//# sourceMappingURL=block_editor.js.map