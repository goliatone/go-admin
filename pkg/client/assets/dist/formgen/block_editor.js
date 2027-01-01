import { deepCloneJSON as $e } from "../shared/deep-clone.js";
import { onReady as De } from "../shared/dom-ready.js";
import { parseJSONArray as oe, parseJSONValue as W } from "../shared/json-parse.js";
var ae = /* @__PURE__ */ new WeakMap(), J = /* @__PURE__ */ new WeakMap(), N = "[data-formgen-array-items]", Me = [
  "name",
  "data-block-field-name",
  "data-formgen-array-name",
  "data-formgen-array-path"
], me = "[data-block-ignore], [data-relationship-hidden] *";
function pe(t) {
  const e = W(t, null);
  return e && typeof e == "object" ? e : {};
}
function be(t) {
  return pe(t.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function he(t) {
  if (t == null) return;
  const e = t.trim().toLowerCase();
  if (e === "true") return !0;
  if (e === "false") return !1;
}
function He(t) {
  const e = t.querySelector("[data-block-list]"), n = t.querySelector("input[data-block-output]");
  if (!e || !n) return null;
  const r = t.querySelector("[data-block-add-select]"), o = t.querySelector("[data-block-add]"), a = t.querySelector("[data-block-empty]");
  return {
    root: t,
    list: e,
    output: n,
    addSelect: r ?? void 0,
    addButton: o ?? void 0,
    emptyState: a ?? void 0
  };
}
function P(t) {
  return t.replace(/\]/g, "").split(/\.|\[/).map((e) => e.trim()).filter((e) => e.length > 0);
}
function Fe(t, e, n) {
  if (!t) return n;
  const r = P(n);
  let o = `${t}[${e}]`;
  for (const a of r) o += `[${a}]`;
  return o;
}
function Oe(t, e) {
  if (!t || !e) return;
  const n = P(e);
  let r = t;
  for (const o of n) {
    if (r == null) return;
    r = r[o];
  }
  return r;
}
function Re(t, e, n) {
  if (!e) return;
  const r = P(e);
  if (r.length === 0) return;
  let o = t;
  r.forEach((a, i) => {
    const b = i === r.length - 1, x = r[i + 1], A = x !== void 0 && /^\d+$/.test(x);
    if (b) {
      if (a === "") return;
      o[a] = n;
      return;
    }
    (o[a] == null || typeof o[a] != "object") && (o[a] = A ? [] : {}), o = o[a];
  });
}
function Ve(t) {
  if (t.length === 0) return;
  const e = t[0];
  if (e instanceof HTMLSelectElement && e.multiple) return Array.from(e.selectedOptions).map((n) => n.value);
  if (e instanceof HTMLInputElement) {
    if (e.type === "radio") {
      const n = t.find((r) => r.checked);
      return n ? n.value : void 0;
    }
    if (e.type === "checkbox")
      return t.length > 1 ? t.filter((n) => n.checked).map((n) => n.value) : e.checked;
  }
  return e.hasAttribute("data-json-editor-input") ? W(e.value, e.value) : e.value;
}
function _e(t) {
  const e = [];
  return t.forEach((n) => {
    if (n instanceof HTMLInputElement && n.type === "checkbox") {
      n.checked && e.push(n.value);
      return;
    }
    if (n instanceof HTMLSelectElement && n.multiple) {
      e.push(...Array.from(n.selectedOptions).map((r) => r.value));
      return;
    }
    n.value.trim() !== "" && e.push(n.value);
  }), e;
}
function Ye(t) {
  return t.endsWith("[]") ? t.slice(0, -2) : t;
}
function je(t) {
  return pe(t.closest("[data-component-config]")?.getAttribute("data-component-config") ?? null);
}
function ge(t, e) {
  if (e.endsWith("[]") || t.name.endsWith("[]")) return !0;
  const n = je(t);
  return n.multiple === !0 || n.multiple === "true";
}
function le(t, e) {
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
    const r = Array.isArray(e) ? e.map(String) : [String(e)];
    Array.from(t.options).forEach((o) => {
      o.selected = r.includes(o.value);
    });
    return;
  }
  t.value = typeof e == "object" ? JSON.stringify(e, null, t instanceof HTMLTextAreaElement ? 2 : 0) : String(e);
  const n = t.closest("[data-json-editor]")?.querySelector("[data-json-editor-preview]");
  n && (n.textContent = t.value);
}
var We = [
  "id",
  "for",
  "list",
  "aria-labelledby",
  "aria-describedby",
  "aria-controls"
], ce = 0;
function ye(t) {
  const e = t.content.cloneNode(!0), n = Array.from(e.querySelectorAll("*")).filter((o) => o instanceof HTMLElement), r = n.map((o) => o.id).filter(Boolean);
  return ce += 1, n.forEach((o) => {
    We.forEach((a) => {
      const i = o.getAttribute(a)?.split(" ");
      i && o.setAttribute(a, i.map((b) => r.includes(b) ? `${b}--${ce}` : b).join(" "));
    }), o.matches(N) && o.setAttribute("data-formgen-array-initialized", "true");
  }), e;
}
function O(t) {
  return Array.from(t.querySelectorAll(":scope > [data-formgen-array-item]"));
}
function ke(t) {
  const e = t.querySelector(":scope > template"), n = ye(e).firstElementChild;
  return n.querySelectorAll("[data-formgen-prototype-disabled]").forEach((r) => {
    r.disabled = !1;
    const o = r.closest("[data-json-editor-disabled]");
    o?.removeAttribute("data-json-editor-disabled"), o?.querySelectorAll("button").forEach((a) => {
      a.disabled = !1;
    });
  }), xe(n, `${t.dataset.formgenArrayName}[${O(t).length}]`), t.insertBefore(n, e), n;
}
function xe(t, e) {
  const n = t.dataset.formgenArrayPath ?? "";
  n !== e && [t, ...Array.from(t.querySelectorAll("*"))].forEach((r) => {
    Me.forEach((o) => {
      const a = r.getAttribute(o);
      a?.startsWith(n) && r.setAttribute(o, e + a.slice(n.length));
    });
  });
}
function Je(t) {
  t.querySelectorAll(N).forEach((e) => {
    O(e).forEach((n, r) => xe(n, `${e.dataset.formgenArrayName}[${r}]`));
  });
}
function Pe(t) {
  if (t.dataset.formgenArrayAction === "add") {
    const r = t.parentElement?.querySelector(`:scope > ${N}`);
    r && ke(r).querySelector("input, select, textarea")?.focus();
    return;
  }
  const e = t.closest("[data-formgen-array-item]"), n = e?.closest(N)?.parentElement?.querySelector(':scope > [data-formgen-array-action="add"]');
  e?.remove(), n?.focus();
}
function U(t, e) {
  const n = t.closest(N);
  return Array.from(t.querySelectorAll(e)).filter((r) => r.parentElement?.closest(N) === n);
}
function ve(t) {
  const e = t.closest("[data-media-picker-hidden], [data-fg-uploader-hidden]")?.previousElementSibling ?? t;
  return e.getAttribute("data-block-field-name") || e.getAttribute("name");
}
function K(t, e) {
  const n = t.dataset.formgenArrayPath ?? "", r = e.dataset.formgenArrayName || ve(e);
  return r?.startsWith(n) ? r.slice(n.length).replace(/^\./, "") : void 0;
}
function Ee(t) {
  const e = /* @__PURE__ */ new Map();
  return U(t, "input, select, textarea").forEach((n) => {
    const r = n.matches(me) ? void 0 : K(t, n);
    r !== void 0 && (e.has(r) || e.set(r, []), e.get(r).push(n));
  }), e;
}
var z = /* @__PURE__ */ new WeakMap();
function G(t) {
  const e = z.get(t), n = /* @__PURE__ */ new Map(), r = (o, a, i) => {
    const b = JSON.stringify(a), x = e?.get(o);
    n.set(o, x && x.shown === b ? x : {
      shown: b,
      value: i
    });
  };
  return Ee(t).forEach((o, a) => {
    const i = o.some((b) => ge(b, a)) ? _e(o) : Ve(o);
    r(a, i, i);
  }), U(t, N).forEach((o) => {
    const a = K(t, o);
    if (a === void 0) return;
    const i = O(o).map(Ae), b = i.length > 0 || e?.has(a) ? i.map((x) => x.value) : void 0;
    r(a, i.map((x) => x.shown), b);
  }), n;
}
function Ae(t) {
  const e = G(t), n = e.get("");
  if (n) return n;
  const r = JSON.stringify(Array.from(e, ([i, b]) => [i, b.shown])), o = z.get(t)?.get("");
  if (o?.shown === r) return o;
  const a = o?.value;
  return {
    shown: r,
    value: Se(a && typeof a == "object" && !Array.isArray(a) ? $e(a) : {}, e)
  };
}
function Se(t, e) {
  return e.forEach(({ value: n }, r) => {
    n !== void 0 && Re(t, Ye(r), n);
  }), t;
}
function se(t) {
  return Se({}, G(t));
}
function Ue(t, e, n) {
  if (/^(select-multiple|checkbox|radio)$/.test(t[0].type) || !Array.isArray(n) || !ge(t[0], e)) {
    t.forEach((r) => le(r, n));
    return;
  }
  for (let r = 0; r < Math.max(t.length, n.length); r += 1) {
    if (!t[r]) {
      const o = t[r - 1].cloneNode(!0);
      o.removeAttribute("id"), t[r - 1].after(o), t.push(o);
    }
    le(t[r], n[r] ?? "");
  }
}
function Ce(t, e) {
  const n = (o) => o === "" ? e : o && Oe(e, o);
  Ee(t).forEach((o, a) => {
    const i = n(a);
    i !== void 0 && Ue(o, a, i);
  }), U(t, N).forEach((o) => {
    const a = n(K(t, o));
    a !== void 0 && (O(o).forEach((i) => i.remove()), (Array.isArray(a) ? a : a === null ? [] : [a]).forEach((i) => Ce(ke(o), i)));
  });
  const r = /* @__PURE__ */ new Map();
  G(t).forEach(({ shown: o }, a) => {
    const i = n(a);
    i !== void 0 && r.set(a, {
      shown: o,
      value: i
    });
  }), z.set(t, r), t.hasAttribute("data-formgen-array-item") && r.set("", {
    shown: Ae(t).shown,
    value: e
  });
}
function Ke(t, e) {
  const n = /* @__PURE__ */ new Map();
  return t.querySelectorAll("template[data-block-template]").forEach((r) => {
    const o = r.dataset.blockType?.trim();
    if (!o) return;
    const a = r.dataset.blockLabel?.trim() || o, i = r.dataset.blockIcon?.trim(), b = he(r.dataset.blockCollapsed), x = r.dataset.blockSchemaVersion?.trim() || qe(o, e.schemaVersionPattern), A = r.dataset.blockRequiredFields?.trim(), q = A ? A.split(",").map((s) => s.trim()).filter(Boolean) : e.requiredFields?.[o] || [];
    n.set(o, {
      type: o,
      label: a,
      icon: i || void 0,
      collapsed: b,
      schemaVersion: x,
      requiredFields: q,
      template: r
    });
  }), n;
}
function ze(t, e) {
  const n = (r) => r.trim().toLowerCase().replace(/_/g, "-");
  return n(t) === n(e);
}
function M(t, e) {
  return t.get(e) ?? Array.from(t.values()).find((n) => ze(n.type, e));
}
function Ge(t) {
  const e = document.createElement("template");
  return e.innerHTML = '<p class="text-sm text-gray-500 dark:text-gray-400">This type of block cannot be edited here. The block stays as it is when you save.</p>', {
    type: t,
    label: "Unknown block",
    icon: "?",
    template: e
  };
}
function we(t, e) {
  const n = ae.get(t) ?? /* @__PURE__ */ new Map(), r = Ke(t, e);
  return n.clear(), r.forEach((o, a) => n.set(a, o)), ae.set(t, n), n;
}
function qe(t, e) {
  return e ? e.replace("{type}", t) : `${t}@v1.0.0`;
}
function Qe(t, e, n) {
  const r = e && typeof e._schema == "string" ? e._schema.trim() : "";
  return r || (t.schemaVersion ? t.schemaVersion : qe(t.type, n));
}
function Xe(t, e) {
  const n = [], r = e.requiredFields || [];
  for (const o of r) {
    const a = t.querySelector(`[name="${o}"], [data-block-field-name="${o}"]`);
    if (!a) continue;
    let i = !1;
    if (a instanceof HTMLInputElement)
      if (a.type === "checkbox") i = !a.checked;
      else if (a.type === "radio") {
        const b = t.querySelectorAll(`[name="${a.name}"]`);
        i = !Array.from(b).some((x) => x.checked);
      } else i = !a.value.trim();
    else a instanceof HTMLSelectElement ? i = !a.value || a.value === "" : i = !a.value.trim();
    i && n.push({
      field: o,
      message: `${o} is required`
    });
  }
  return n;
}
function Ze(t, e) {
  if (et(t), e.length === 0) return;
  t.classList.add("block-item--invalid"), t.dataset.blockValid = "false";
  const n = t.querySelector("[data-block-header]");
  if (n) {
    const r = document.createElement("span");
    r.className = "block-error-badge text-xs text-red-600 bg-red-50 px-2 py-0.5 rounded-full dark:bg-red-900/20 dark:text-red-400", r.textContent = `${e.length} error${e.length > 1 ? "s" : ""}`, r.setAttribute("data-block-error-badge", "true"), n.querySelector(".flex")?.appendChild(r);
  }
  for (const r of e) {
    const o = t.querySelector(`[name="${r.field}"], [data-block-field-name="${r.field}"]`);
    if (o) {
      o.classList.add("border-red-500", "focus:ring-red-500");
      const a = o.closest("[data-component]");
      if (a) {
        const i = document.createElement("p");
        i.className = "block-field-error text-xs text-red-600 mt-1 dark:text-red-400", i.textContent = r.message, i.setAttribute("data-block-field-error", "true"), a.appendChild(i);
      }
    }
  }
}
function et(t) {
  t.classList.remove("block-item--invalid"), t.dataset.blockValid = "true", t.querySelectorAll("[data-block-error-badge]").forEach((e) => e.remove()), t.querySelectorAll("[data-block-field-error]").forEach((e) => e.remove()), t.querySelectorAll(".border-red-500").forEach((e) => {
    e.classList.remove("border-red-500", "focus:ring-red-500");
  });
}
function tt(t, e) {
  for (const n of e) {
    const r = t.querySelector(`[name="${n}"], [data-block-field-name="${n}"]`);
    if (!r) continue;
    r.setAttribute("data-block-required", "true");
    const o = r.closest("[data-component]")?.querySelector("label") ?? r.closest("label");
    if (o && !o.querySelector("[data-required-indicator]")) {
      const a = document.createElement("span");
      a.className = "block-required-indicator text-red-500 ml-0.5", a.textContent = " *", a.setAttribute("data-required-indicator", "true"), a.setAttribute("aria-hidden", "true"), o.appendChild(a);
    }
  }
}
function ie(t, e) {
  const n = [];
  if (!Array.isArray(t) || !Array.isArray(e)) return {
    hasConflicts: !1,
    conflicts: [],
    embeddedCount: Array.isArray(t) ? t.length : 0,
    legacyCount: Array.isArray(e) ? e.length : 0
  };
  t.length, e.length;
  const r = Math.max(t.length, e.length);
  for (let o = 0; o < r; o++) {
    const a = t[o] || {}, i = e[o] || {}, b = a._type || i._type || `block_${o}`, x = /* @__PURE__ */ new Set([...Object.keys(a), ...Object.keys(i)]);
    for (const A of x) {
      if (A.startsWith("_")) continue;
      const q = a[A], s = i[A];
      j(q, s) || n.push({
        blockIndex: o,
        blockType: b,
        field: A,
        embeddedValue: q,
        legacyValue: s
      });
    }
  }
  return {
    hasConflicts: n.length > 0 || t.length !== e.length,
    conflicts: n,
    embeddedCount: t.length,
    legacyCount: e.length
  };
}
function j(t, e) {
  if (t === e) return !0;
  if (t == null || e == null) return t === e;
  if (typeof t != typeof e) return !1;
  if (Array.isArray(t) && Array.isArray(e))
    return t.length !== e.length ? !1 : t.every((n, r) => j(n, e[r]));
  if (typeof t == "object") {
    const n = Object.keys(t), r = Object.keys(e);
    return n.length !== r.length ? !1 : n.every((o) => j(t[o], e[o]));
  }
  return !1;
}
function rt(t) {
  const e = document.createElement("div");
  e.className = "block-conflict-report border border-amber-200 bg-amber-50 rounded-lg p-4 mb-4 dark:bg-amber-900/20 dark:border-amber-700", e.setAttribute("data-block-conflict-report", "true");
  const n = document.createElement("div");
  n.className = "flex items-center gap-2 mb-3";
  const r = document.createElement("span");
  r.className = "text-amber-600 dark:text-amber-400", r.innerHTML = '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>';
  const o = document.createElement("span");
  o.className = "font-medium text-amber-800 dark:text-amber-200", o.textContent = "Block Conflicts Detected", n.appendChild(r), n.appendChild(o), e.appendChild(n);
  const a = document.createElement("p");
  if (a.className = "text-sm text-amber-700 dark:text-amber-300 mb-3", a.textContent = `Embedded blocks (${t.embeddedCount}) differ from legacy blocks (${t.legacyCount}). Embedded blocks are authoritative.`, e.appendChild(a), t.conflicts.length > 0) {
    const x = document.createElement("details");
    x.className = "text-sm";
    const A = document.createElement("summary");
    A.className = "cursor-pointer text-amber-600 hover:text-amber-700 dark:text-amber-400 dark:hover:text-amber-300 font-medium", A.textContent = `View ${t.conflicts.length} field conflict${t.conflicts.length > 1 ? "s" : ""}`, x.appendChild(A);
    const q = document.createElement("ul");
    q.className = "mt-2 space-y-1 pl-4";
    for (const s of t.conflicts.slice(0, 10)) {
      const T = document.createElement("li");
      T.className = "text-amber-700 dark:text-amber-300", T.innerHTML = `<span class="font-mono text-xs">${s.blockType}[${s.blockIndex}].${s.field}</span>: <span class="text-green-600 dark:text-green-400">embedded</span> vs <span class="text-red-600 dark:text-red-400">legacy</span>`, q.appendChild(T);
    }
    if (t.conflicts.length > 10) {
      const s = document.createElement("li");
      s.className = "text-amber-600 dark:text-amber-400 italic", s.textContent = `...and ${t.conflicts.length - 10} more`, q.appendChild(s);
    }
    x.appendChild(q), e.appendChild(x);
  }
  const i = document.createElement("div");
  i.className = "mt-3 flex gap-2";
  const b = document.createElement("button");
  return b.type = "button", b.className = "text-xs px-3 py-1 rounded border border-amber-300 text-amber-700 hover:bg-amber-100 dark:border-amber-600 dark:text-amber-300 dark:hover:bg-amber-900/40", b.textContent = "Dismiss", b.addEventListener("click", () => e.remove()), i.appendChild(b), e.appendChild(i), e;
}
function de(t, e) {
  if (t.querySelector("[data-block-conflict-report]")?.remove(), !e.hasConflicts) return;
  const n = rt(e), r = t.querySelector("[data-block-list]");
  r ? r.parentElement?.insertBefore(n, r) : t.insertBefore(n, t.firstChild);
}
function nt() {
  const t = document.createElement("div");
  return t.className = "block-drop-indicator", t.setAttribute("data-block-drop-indicator", "true"), t.setAttribute("aria-hidden", "true"), t;
}
function ue(t, e, n) {
  I(t);
  const r = nt();
  return e ? n === "before" ? e.parentElement?.insertBefore(r, e) : e.parentElement?.insertBefore(r, e.nextSibling) : t.appendChild(r), r;
}
function I(t) {
  t.querySelectorAll("[data-block-drop-indicator]").forEach((e) => e.remove());
}
function F(t, e, n) {
  const r = Array.from(t.querySelectorAll("[data-block-item]"));
  for (const o of r) {
    if (o === n) continue;
    const a = o.getBoundingClientRect();
    if (e >= a.top && e <= a.bottom) return {
      item: o,
      position: e < a.top + a.height / 2 ? "before" : "after"
    };
  }
  if (r.length > 0) {
    const o = r[r.length - 1];
    if (o !== n && e > o.getBoundingClientRect().bottom)
      return {
        item: o,
        position: "after"
      };
  }
  return null;
}
function fe(t, e) {
  const n = Array.from(t.querySelectorAll("[data-block-item]")), r = /* @__PURE__ */ new Map();
  n.forEach((o) => {
    r.set(o, o.getBoundingClientRect());
  }), t.offsetHeight, n.forEach((o) => {
    const a = r.get(o);
    if (!a) return;
    const i = o.getBoundingClientRect(), b = a.top - i.top;
    Math.abs(b) < 1 || o.animate([{ transform: `translateY(${b}px)` }, { transform: "translateY(0)" }], {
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
function ot() {
  const t = document.getElementById("block-editor-live-region");
  if (t) return t;
  const e = document.createElement("div");
  return e.id = "block-editor-live-region", e.setAttribute("aria-live", "polite"), e.setAttribute("aria-atomic", "true"), e.className = "sr-only", e.style.cssText = "position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0;", document.body.appendChild(e), e;
}
function L(t) {
  const e = ot();
  e.textContent = "", requestAnimationFrame(() => {
    e.textContent = t;
  });
}
function $(t, e) {
  const n = Array.from(t.querySelectorAll("[data-block-item]")), r = n.indexOf(e) + 1, o = n.length;
  return {
    label: e.querySelector("[data-block-header] span")?.textContent || e.dataset.blockType || "Block",
    position: r,
    total: o
  };
}
function at(t, e, n = 50, r = 10) {
  const o = () => {
    if (!e.dragging) {
      e.scrollInterval && (clearInterval(e.scrollInterval), e.scrollInterval = null);
      return;
    }
    const a = t.getBoundingClientRect(), i = e.touchCurrentY;
    i < a.top + n ? t.scrollTop -= r : i > a.bottom - n && (t.scrollTop += r);
  };
  e.scrollInterval || (e.scrollInterval = window.setInterval(o, 16));
}
function lt(t, e) {
  const n = t.querySelectorAll('[name="_type"], [data-block-type-input]');
  if (n.length === 0) {
    const r = document.createElement("input");
    r.type = "hidden", r.name = "_type", r.value = e, r.readOnly = !0, r.disabled = !0, r.setAttribute("data-block-type-input", "true"), r.setAttribute("data-block-ignore", "true"), t.appendChild(r);
    return;
  }
  n.forEach((r) => {
    r.setAttribute("data-block-type-input", "true"), r.setAttribute("data-block-ignore", "true"), r.disabled = !0, r instanceof HTMLInputElement ? (r.value = e, r.readOnly = !0) : r instanceof HTMLSelectElement ? Array.from(r.options).forEach((a) => {
      a.selected = a.value === e;
    }) : (r.value = e, r.readOnly = !0);
    const o = r.closest("[data-component]");
    o && o.classList.add("hidden");
  });
}
function ct(t, e) {
  const n = t.querySelectorAll('[name="_schema"], [data-block-schema-input]');
  if (n.length === 0) {
    const r = document.createElement("input");
    r.type = "hidden", r.name = "_schema", r.value = e, r.disabled = !0, r.setAttribute("data-block-schema-input", "true"), r.setAttribute("data-block-ignore", "true"), t.appendChild(r);
    return;
  }
  n.forEach((r) => {
    r.setAttribute("data-block-schema-input", "true"), r.setAttribute("data-block-ignore", "true"), r.value = e, r.readOnly = !0, r.disabled = !0;
    const o = r.closest("[data-component]");
    o && o.classList.add("hidden");
  });
}
function st(t) {
  const e = He(t);
  if (!e) return;
  const n = be(t), r = we(t, n), o = t.dataset.blockField || e.output.name, a = he(t.dataset.blockSortable), i = n.sortable ?? a ?? !1, b = n.allowDrag ?? i, x = n.addLabel || e.addButton?.dataset.blockAddLabel || "Add block", A = n.emptyLabel || e.emptyState?.dataset.blockEmptyLabel || "No blocks added yet.", q = n.validateOnInput ?? !0;
  e.addButton && (e.addButton.textContent = x), e.emptyState && (e.emptyState.textContent = A);
  const s = e.list, T = e.output, H = /* @__PURE__ */ new WeakMap(), Q = W(T.value, T.value.trim() || []), Le = Q === null || Array.isArray(Q) ? "[]" : T.value, X = () => {
    const l = Array.from(s.querySelectorAll("[data-block-item]"));
    let u = !1;
    const f = l.map((v) => {
      if (H.has(v)) return H.get(v);
      const c = se(v), m = v.dataset.blockType || c._type || "";
      m && (c._type = m);
      const g = v.dataset.blockSchema || c._schema;
      if (g) c._schema = g;
      else {
        const d = M(r, m);
        d?.schemaVersion && (c._schema = d.schemaVersion);
      }
      if (q) {
        const d = M(r, m);
        if (d) {
          const h = Xe(v, d);
          Ze(v, h), h.length > 0 && (u = !0);
        }
      }
      return c;
    });
    T.value = l.length > 0 ? JSON.stringify(f) : Le, t.dataset.blockEditorValid = u ? "false" : "true";
  }, Be = () => {
    const l = Array.from(s.querySelectorAll("[data-block-item]")), u = s.querySelectorAll('input[type="radio"]:checked');
    l.forEach((f, v) => {
      Je(f), f.querySelectorAll("input, select, textarea").forEach((c) => {
        const m = c.matches(me) ? null : ve(c);
        m && (c.setAttribute("data-block-field-name", m), c.name = Fe(o, v, m));
      });
    }), u.forEach((f) => {
      f.checked = !0;
    });
  }, Te = () => {
    if (!e.emptyState) return;
    const l = s.querySelector("[data-block-item]");
    e.emptyState.classList.toggle("hidden", !!l);
  }, S = () => {
    Be(), X(), Te();
  }, Z = t.closest("form");
  Z && Z.addEventListener("submit", () => {
    X();
  });
  const R = (l, u) => {
    const f = Qe(l, u, n.schemaVersionPattern), v = typeof u?._type == "string" ? u._type : l.type, c = document.createElement("div");
    c.className = "border border-gray-200 rounded-lg bg-white shadow-sm dark:bg-slate-900 dark:border-gray-700", c.setAttribute("data-block-item", "true"), c.dataset.blockType = v, i && c.setAttribute("draggable", "true");
    const m = document.createElement("div");
    m.className = "flex flex-wrap items-center justify-between gap-2 p-3 border-b border-gray-200 dark:border-gray-700", m.setAttribute("data-block-header", "true");
    const g = document.createElement("div");
    g.className = "flex items-center gap-2 text-sm font-medium text-gray-900 dark:text-white";
    const d = document.createElement("span");
    d.className = "inline-flex items-center justify-center h-6 min-w-[1.5rem] px-2 text-xs font-semibold uppercase rounded-full bg-gray-100 text-gray-700 dark:bg-slate-800 dark:text-slate-200", d.textContent = l.icon || l.label.slice(0, 1).toUpperCase();
    const h = document.createElement("span");
    h.textContent = l.label;
    const p = document.createElement("span");
    p.className = "text-xs text-gray-500 dark:text-gray-400", p.textContent = l.type;
    const E = document.createElement("span");
    E.className = "block-schema-badge inline-flex items-center text-xs font-mono text-blue-600 bg-blue-50 px-1.5 py-0.5 rounded dark:bg-blue-900/20 dark:text-blue-400", E.textContent = f, E.setAttribute("data-block-schema-badge", "true"), g.appendChild(d), g.appendChild(h), g.appendChild(p), g.appendChild(E);
    const y = document.createElement("div");
    if (y.className = "flex items-center gap-2", i) {
      const B = document.createElement("button");
      B.type = "button", B.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", B.textContent = "Up", B.setAttribute("data-block-move-up", "true");
      const D = document.createElement("button");
      D.type = "button", D.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", D.textContent = "Down", D.setAttribute("data-block-move-down", "true"), y.appendChild(B), y.appendChild(D);
    }
    const k = document.createElement("button");
    k.type = "button", k.className = "text-xs text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white", k.textContent = "Collapse", k.setAttribute("data-block-collapse", "true");
    const C = document.createElement("button");
    if (C.type = "button", C.className = "text-xs text-red-600 hover:text-red-700", C.textContent = "Remove", C.setAttribute("data-block-remove", "true"), y.appendChild(k), y.appendChild(C), i) {
      const B = document.createElement("span");
      B.className = "text-xs text-gray-400 cursor-move", B.textContent = "Drag", B.setAttribute("data-block-drag-handle", "true"), y.appendChild(B);
    }
    m.appendChild(g), m.appendChild(y);
    const w = document.createElement("div");
    w.className = "p-4 space-y-4", w.setAttribute("data-block-body", "true"), w.appendChild(ye(l.template)), c.appendChild(m), c.appendChild(w), lt(c, v), ct(c, f), c.dataset.blockSchema = f, u && Ce(c, u);
    const ne = l.requiredFields || [];
    return ne.length > 0 && tt(w, ne), (l.collapsed ?? !1) && (w.classList.add("hidden"), c.dataset.blockCollapsed = "true", k.textContent = "Expand"), c;
  }, V = (l, u) => {
    const f = M(r, l);
    if (!f) return;
    const v = R(f, u);
    s.appendChild(v), S();
  };
  J.set(t, V);
  const Ie = (l, u) => {
    const f = R(Ge(l), u);
    u._schema || f.querySelector("[data-block-schema-badge]")?.remove(), H.set(f, u), s.appendChild(f), S();
  }, ee = e.addButton, _ = e.addSelect;
  if (ee && _ && ee.addEventListener("click", () => {
    const l = _.value.trim();
    l && (V(l), _.value = "");
  }), t.addEventListener("click", (l) => {
    const u = l.target;
    if (!(u instanceof HTMLElement)) return;
    const f = u.closest("[data-block-item]");
    if (!f) return;
    const v = u.closest("[data-formgen-array-action]");
    if (v) {
      Pe(v), S();
      return;
    }
    if (u.closest("[data-block-remove]")) {
      f.remove(), S();
      return;
    }
    if (u.closest("[data-block-collapse]")) {
      const c = f.querySelector("[data-block-body]");
      if (c) {
        const m = c.classList.toggle("hidden");
        f.dataset.blockCollapsed = m ? "true" : "false";
        const g = u.closest("[data-block-collapse]");
        g && (g.textContent = m ? "Expand" : "Collapse");
      }
      return;
    }
    if (u.closest("[data-block-move-up]")) {
      const c = f.previousElementSibling;
      c && s.insertBefore(f, c), S();
      return;
    }
    if (u.closest("[data-block-move-down]")) {
      const c = f.nextElementSibling;
      c && s.insertBefore(c, f), S();
      return;
    }
  }), t.addEventListener("input", (l) => {
    const u = l.target;
    !(u instanceof HTMLElement) || !u.closest("[data-block-item]") || S();
  }), t.addEventListener("change", (l) => {
    const u = l.target;
    !(u instanceof HTMLElement) || !u.closest("[data-block-item]") || S();
  }), t.addEventListener("invalid", (l) => {
    l.target.closest('[data-block-collapsed="true"]')?.querySelector("[data-block-collapse]")?.click();
  }, !0), i && b) {
    const l = n.dragFromHeader ?? !0, u = n.enableTouch ?? !0, f = n.enableAnimations ?? !0, v = n.enableCrossEditor ?? !1, c = {
      dragging: null,
      placeholder: null,
      touchStartY: 0,
      touchCurrentY: 0,
      scrollInterval: null,
      originalIndex: -1
    }, m = (d) => d.closest("[data-block-drag-handle]") ? !0 : l && d.closest("[data-block-header]") ? !d.closest("button, input, select, textarea") : !1, g = (d) => Array.from(s.querySelectorAll("[data-block-item]")).indexOf(d);
    if (s.addEventListener("dragstart", (d) => {
      const h = d.target;
      if (!(h instanceof HTMLElement)) return;
      if (!m(h)) {
        d.preventDefault();
        return;
      }
      const p = h.closest("[data-block-item]");
      if (!p) return;
      if (c.dragging = p, c.originalIndex = g(p), p.classList.add("block-item--dragging"), d.dataTransfer) {
        if (d.dataTransfer.effectAllowed = "move", d.dataTransfer.setData("text/plain", "block"), v) {
          const k = H.get(p) ?? {
            ...se(p),
            _type: p.dataset.blockType || "",
            _schema: p.dataset.blockSchema || ""
          };
          d.dataTransfer.setData("application/x-block", JSON.stringify(k));
        }
        const y = p.cloneNode(!0);
        y.style.cssText = "position: absolute; top: -9999px; left: -9999px; opacity: 0.8; transform: rotate(2deg);", document.body.appendChild(y), d.dataTransfer.setDragImage(y, 20, 20), requestAnimationFrame(() => y.remove());
      }
      const E = $(s, p);
      L(`Dragging ${E.label} from position ${E.position} of ${E.total}. Use arrow keys to move.`);
    }), s.addEventListener("dragover", (d) => {
      d.preventDefault(), d.dataTransfer && (d.dataTransfer.dropEffect = "move");
      const h = d.clientY, p = F(s, h, c.dragging || void 0);
      p ? ue(s, p.item, p.position) : I(s);
    }), s.addEventListener("dragenter", (d) => {
      d.preventDefault();
    }), s.addEventListener("dragleave", (d) => {
      const h = d.relatedTarget;
      (!h || !s.contains(h)) && I(s);
    }), s.addEventListener("drop", (d) => {
      d.preventDefault(), I(s);
      const h = d.clientY, p = F(s, h, c.dragging || void 0);
      if (!c.dragging && v && d.dataTransfer) {
        const E = d.dataTransfer.getData("application/x-block");
        if (E) try {
          const y = JSON.parse(E), k = y._type, C = k && M(r, k);
          if (C) {
            const w = R(C, y);
            p ? p.position === "before" ? s.insertBefore(w, p.item) : s.insertBefore(w, p.item.nextSibling) : s.appendChild(w), S(), L(`Block ${k} added from another editor`);
          }
        } catch {
        }
        return;
      }
      if (c.dragging && (p && (p.position === "before" ? s.insertBefore(c.dragging, p.item) : s.insertBefore(c.dragging, p.item.nextSibling)), f && fe(s, c.dragging), g(c.dragging) !== c.originalIndex)) {
        const E = $(s, c.dragging);
        L(`${E.label} moved to position ${E.position} of ${E.total}`);
      }
    }), s.addEventListener("dragend", () => {
      I(s), c.dragging && (c.dragging.classList.remove("block-item--dragging"), c.dragging = null), c.originalIndex = -1, S();
    }), u) {
      let d = null, h = null, p = !1;
      const E = 10;
      s.addEventListener("touchstart", (y) => {
        const k = y.touches[0], C = k.target;
        if (!m(C)) return;
        const w = C.closest("[data-block-item]");
        w && (c.touchStartY = k.clientY, c.touchCurrentY = k.clientY, d = w, p = !1);
      }, { passive: !0 }), s.addEventListener("touchmove", (y) => {
        if (!d) return;
        const k = y.touches[0];
        if (c.touchCurrentY = k.clientY, !p) {
          if (Math.abs(k.clientY - c.touchStartY) < E) return;
          p = !0, h = d.cloneNode(!0), h.className = "block-item--touch-dragging", h.style.cssText = `
            position: fixed;
            left: 0;
            right: 0;
            margin: 0 16px;
            z-index: 9999;
            pointer-events: none;
            opacity: 0.9;
            box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
            transform: scale(1.02);
          `, document.body.appendChild(h), d.classList.add("block-item--placeholder"), c.dragging = d, c.originalIndex = g(d), L(`Dragging ${$(s, d).label}. Move finger to reposition.`);
        }
        y.preventDefault(), h && (h.style.top = `${k.clientY - h.offsetHeight / 2}px`);
        const C = F(s, k.clientY, d || void 0);
        C ? ue(s, C.item, C.position) : I(s), at(s, c);
      }, { passive: !1 }), s.addEventListener("touchend", () => {
        if (c.scrollInterval && (clearInterval(c.scrollInterval), c.scrollInterval = null), I(s), h && (h.remove(), h = null), d && p) {
          d.classList.remove("block-item--placeholder");
          const y = F(s, c.touchCurrentY, d);
          if (y && (y.position === "before" ? s.insertBefore(d, y.item) : s.insertBefore(d, y.item.nextSibling)), f && fe(s, d), g(d) !== c.originalIndex) {
            const k = $(s, d);
            L(`${k.label} moved to position ${k.position} of ${k.total}`);
          }
          S();
        }
        d = null, p = !1, c.dragging = null, c.originalIndex = -1;
      }), s.addEventListener("touchcancel", () => {
        c.scrollInterval && (clearInterval(c.scrollInterval), c.scrollInterval = null), I(s), h && (h.remove(), h = null), d && d.classList.remove("block-item--placeholder"), d = null, p = !1, c.dragging = null, c.originalIndex = -1;
      });
    }
  }
  if (e.addSelect) {
    const l = document.createElement("option");
    l.value = "", l.textContent = "Select block type", e.addSelect.appendChild(l), r.forEach((u) => {
      const f = document.createElement("option");
      f.value = u.type, f.textContent = u.label, e.addSelect?.appendChild(f);
    }), e.addSelect.value = "";
  }
  t.addEventListener("keydown", (l) => {
    const u = l.target;
    if (!(u instanceof HTMLElement)) return;
    const f = u.closest("[data-block-item]");
    if (!f) return;
    const v = u.closest("[data-block-header]");
    if (v)
      switch (l.key) {
        case "Delete":
        case "Backspace":
          l.shiftKey && (l.preventDefault(), f.remove(), S(), s.querySelector("[data-block-item] [data-block-header]")?.focus());
          break;
        case "ArrowUp":
          if (l.altKey && i) {
            l.preventDefault();
            const m = f.previousElementSibling;
            if (m) {
              s.insertBefore(f, m), S(), f.querySelector("[data-block-header]")?.focus();
              const g = $(s, f);
              L(`${g.label} moved to position ${g.position} of ${g.total}`);
            } else L("Already at the top");
          } else if (!l.altKey) {
            l.preventDefault();
            const m = f.previousElementSibling?.querySelector("[data-block-header]");
            m ? m.focus() : L("At the first block");
          }
          break;
        case "ArrowDown":
          if (l.altKey && i) {
            l.preventDefault();
            const m = f.nextElementSibling;
            if (m) {
              s.insertBefore(m, f), S(), f.querySelector("[data-block-header]")?.focus();
              const g = $(s, f);
              L(`${g.label} moved to position ${g.position} of ${g.total}`);
            } else L("Already at the bottom");
          } else if (!l.altKey) {
            l.preventDefault();
            const m = f.nextElementSibling?.querySelector("[data-block-header]");
            m ? m.focus() : L("At the last block");
          }
          break;
        case "Enter":
        case " ":
          u.matches("[data-block-collapse]") || u.matches("[data-block-remove]") || u.matches("[data-block-move-up]") || u.matches("[data-block-move-down]") ? (l.preventDefault(), u.click()) : v && !u.matches("button") && (l.preventDefault(), f.querySelector("[data-block-collapse]")?.click());
          break;
        case "Escape":
          const c = f.querySelector("[data-block-body]");
          if (c && !c.classList.contains("hidden")) {
            l.preventDefault(), c.classList.add("hidden"), f.dataset.blockCollapsed = "true";
            const m = f.querySelector("[data-block-collapse]");
            m && (m.textContent = "Expand");
          }
      }
  });
  const Ne = () => {
    s.querySelectorAll("[data-block-header]").forEach((l) => {
      l.hasAttribute("tabindex") || (l.setAttribute("tabindex", "0"), l.setAttribute("role", "button"), l.setAttribute("aria-label", "Block header - Press Enter to collapse/expand, Shift+Delete to remove"));
    });
  };
  new MutationObserver(() => {
    Ne(), window.FormgenBehaviors?.initJSONEditors?.();
  }).observe(s, {
    childList: !0,
    subtree: !0
  });
  const Y = oe(T.value, []);
  Y.forEach((l) => {
    if (l === null) return;
    const u = typeof l._type == "string" ? l._type : "";
    M(r, u) ? V(u, l) : Ie(u, l);
  });
  const te = n.showConflicts ?? !0;
  if (te && n.legacyBlocks && Array.isArray(n.legacyBlocks)) {
    const l = ie(Y, n.legacyBlocks);
    l.hasConflicts && de(t, l);
  }
  const re = t.dataset.blockLegacy;
  if (te && re) {
    const l = oe(re, []);
    if (l.length > 0) {
      const u = ie(Y, l);
      u.hasConflicts && de(t, u);
    }
  }
  S();
}
function mt(t, e) {
  const n = document.createElement("template");
  n.setAttribute("data-block-template", ""), n.dataset.blockType = e.type, n.dataset.blockLabel = e.label, e.icon && (n.dataset.blockIcon = e.icon), e.schemaVersion && (n.dataset.blockSchemaVersion = e.schemaVersion), e.requiredFields && e.requiredFields.length > 0 && (n.dataset.blockRequiredFields = e.requiredFields.join(",")), n.innerHTML = e.html, t.appendChild(n);
}
function pt(t) {
  t && we(t, be(t));
}
function bt(t, e) {
  J.get(t)?.(e);
}
function it(t = document) {
  Array.from(t.querySelectorAll('[data-component="block"], [data-block-editor]')).filter((e) => !e.querySelector("[data-block-editor]") && !J.has(e)).filter((e) => e.dataset.blockLibraryPicker !== "true" && e.dataset.blockInit !== "manual").forEach((e) => st(e));
}
De(() => it());
export {
  bt as addEditorBlock,
  st as initBlockEditor,
  it as initBlockEditors,
  ze as isSameBlockType,
  tt as markRequiredFields,
  pt as refreshBlockTemplateRegistry,
  mt as registerBlockTemplate
};

//# sourceMappingURL=block_editor.js.map