import { createLogger as j } from "../shared/logger.js";
import { escapeHTML as H } from "../shared/html.js";
import { onReady as R } from "../shared/dom-ready.js";
import { parseJSONArray as z, parseJSONValue as D } from "../shared/json-parse.js";
import { readHTTPJSON as J } from "../shared/transport/http-client.js";
import { addEditorBlock as U, initBlockEditor as W, isSameBlockType as V, refreshBlockTemplateRegistry as K, registerBlockTemplate as G } from "./block_editor.js";
var T = j("BlockLibraryPicker");
function Q(r) {
  const a = D(r, null);
  return a && typeof a == "object" ? a : {};
}
function X(r, a) {
  return D(r, a);
}
function Y(r) {
  const a = r.trim(), i = a.replace(/\/+$/, "");
  if (!i) {
    const k = a === "/" ? "/api" : "";
    return k ? {
      listBase: `${k}/panels/block_definitions`,
      templatesBase: `${k}/block_definitions_meta`
    } : {
      listBase: "",
      templatesBase: ""
    };
  }
  if (i.endsWith("/block_definitions_meta")) return {
    listBase: `${i.replace(/\/block_definitions_meta$/, "")}/panels/block_definitions`,
    templatesBase: i
  };
  if (i.endsWith("/panels/block_definitions")) return {
    listBase: i,
    templatesBase: i.replace(/\/panels\/block_definitions$/, "/block_definitions_meta")
  };
  if (i.endsWith("/block_definitions")) return {
    listBase: "",
    templatesBase: ""
  };
  const l = /\/api(\/|$)/.test(i) ? i : `${i}/api`;
  return {
    listBase: `${l}/panels/block_definitions`,
    templatesBase: `${l}/block_definitions_meta`
  };
}
function I(r, a) {
  const i = r.querySelector("[data-picker-load-error]");
  i && i.remove();
  const l = document.createElement("div");
  l.setAttribute("data-picker-load-error", "true"), l.className = "mt-2 rounded-md border border-red-200 bg-red-50 px-3 py-3 dark:border-red-800/70 dark:bg-red-900/20", l.innerHTML = `
    <div class="flex items-start gap-2">
      <svg class="mt-0.5 h-4 w-4 flex-shrink-0 text-red-500 dark:text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path>
      </svg>
      <p class="text-xs text-red-700 dark:text-red-300">${H(a)}</p>
    </div>
    <button type="button" data-picker-retry
            class="mt-2 ml-6 text-xs font-medium text-blue-600 hover:text-blue-700 dark:text-blue-400 dark:hover:text-blue-300">
      Retry
    </button>
  `, l.querySelector("[data-picker-retry]")?.addEventListener("click", () => {
    l.remove(), F(r);
  }), r.prepend(l), r.querySelector("[data-block-empty]")?.classList.add("hidden");
}
async function P(r) {
  const a = await fetch(r);
  if (!a.ok) throw new Error(`fetch ${r}: ${a.status}`);
  return J(a);
}
async function Z(r, a) {
  const i = new URLSearchParams();
  a || i.set("filter_status", "active");
  const l = i.toString(), k = await P(l ? `${r}?${l}` : r);
  return Array.isArray(k.items) ? k.items.map((n) => {
    const c = typeof n.status == "string" ? n.status.trim() : "";
    return {
      slug: n.slug ?? "",
      label: n.name ?? n.label ?? n.slug ?? "",
      icon: n.icon,
      category: n.category,
      description: n.description,
      schema_version: n.schema_version,
      required_fields: n.required_fields,
      status: n.status,
      disabled: c.toLowerCase() !== "active"
    };
  }) : [];
}
async function O(r, a, i) {
  if (a.length === 0) return [];
  let l = `${r}/templates?slugs=${encodeURIComponent(a.join(","))}`;
  return i && (l += "&include_inactive=true"), (await P(l)).items ?? [];
}
async function ee(r, a, i) {
  let l = `${r}/templates/${encodeURIComponent(a)}`;
  i && (l += "?include_inactive=true");
  try {
    return (await P(l)).items?.[0] ?? null;
  } catch {
    return null;
  }
}
function M(r, a) {
  G(r, {
    type: a.slug,
    label: a.label,
    icon: a.icon || void 0,
    schemaVersion: a.schema_version || void 0,
    requiredFields: a.required_fields ?? [],
    html: a.html
  }), K(r);
}
function te(r, a, i) {
  const l = a.searchable !== !1, k = a.groupByCategory !== !1, n = document.createElement("div");
  n.className = "absolute left-0 z-50 mt-1 w-80 rounded-lg border border-gray-200 bg-white shadow-xl overflow-hidden picker-popover dark:bg-slate-900 dark:border-gray-700", n.style.display = "none", n.setAttribute("data-picker-popover", "true"), n.setAttribute("data-picker-dropdown", "true"), n.setAttribute("role", "dialog"), n.setAttribute("aria-label", "Add block");
  let c = null;
  if (l) {
    const t = document.createElement("div");
    t.className = "sticky top-0 bg-white dark:bg-slate-900 border-b border-gray-100 dark:border-gray-700 p-2 z-10";
    const s = document.createElement("div");
    s.className = "relative";
    const p = document.createElement("svg");
    p.className = "absolute left-2.5 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400 pointer-events-none", p.setAttribute("fill", "none"), p.setAttribute("stroke", "currentColor"), p.setAttribute("viewBox", "0 0 24 24"), p.innerHTML = '<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"></path>', c = document.createElement("input"), c.type = "text", c.placeholder = "Search blocks…", c.className = "w-full pl-8 pr-3 py-1.5 text-sm rounded-md border border-gray-200 bg-gray-50 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent dark:bg-slate-800 dark:border-gray-600 dark:text-white dark:placeholder-gray-500", c.setAttribute("data-picker-search", "true"), c.setAttribute("autocomplete", "off"), s.appendChild(p), s.appendChild(c), t.appendChild(s), n.appendChild(t);
  }
  const m = document.createElement("div");
  m.className = "max-h-72 overflow-y-auto py-1", m.setAttribute("data-picker-cards", "true"), m.setAttribute("role", "listbox"), n.appendChild(m);
  const y = document.createElement("div");
  y.className = "px-4 py-8 text-center text-sm text-gray-500 dark:text-gray-400", y.setAttribute("data-picker-empty", "true"), y.style.display = "none";
  const h = document.createElement("svg");
  h.className = "mx-auto mb-2 w-8 h-8 text-gray-300 dark:text-gray-600", h.setAttribute("fill", "none"), h.setAttribute("stroke", "currentColor"), h.setAttribute("viewBox", "0 0 24 24"), h.innerHTML = '<path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4"></path>';
  const C = document.createElement("p");
  C.setAttribute("data-picker-empty-text", "true"), C.textContent = "No block types available", y.appendChild(h), y.appendChild(C), n.appendChild(y);
  let v = !1, d = -1, b = [], $ = [...r], E = /* @__PURE__ */ new Set();
  function A(t, s) {
    const p = s || !!t.disabled, o = document.createElement("button");
    o.type = "button", o.setAttribute("data-picker-item", t.slug), o.setAttribute("data-picker-card", t.slug), o.setAttribute("role", "option"), o.setAttribute("aria-selected", "false"), t.category && (o.dataset.category = t.category), o.className = "w-full flex items-center gap-3 px-3 py-2.5 text-left text-sm transition-colors " + (p ? "opacity-50 cursor-not-allowed" : "hover:bg-gray-50 dark:hover:bg-slate-800 focus:outline-none"), p && (o.disabled = !0, o.setAttribute("aria-disabled", "true"), o.title = t.status && t.status.toLowerCase() !== "active" ? "This block type is inactive" : "This block type is not available");
    const g = document.createElement("span");
    g.className = "inline-flex items-center justify-center h-9 w-9 shrink-0 rounded-lg text-xs font-semibold " + (p ? "bg-gray-100 text-gray-400 dark:bg-slate-800 dark:text-gray-500" : "bg-blue-50 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400"), g.textContent = t.icon || t.label.slice(0, 2).toUpperCase();
    const w = document.createElement("div");
    w.className = "flex-1 min-w-0";
    const B = document.createElement("div");
    B.className = "font-medium truncate " + (p ? "text-gray-400 dark:text-gray-500" : "text-gray-900 dark:text-white"), B.textContent = t.label;
    const N = document.createElement("div");
    N.className = "text-xs text-gray-500 dark:text-gray-400 truncate";
    const _ = [t.description || t.slug];
    return t.status && t.status.toLowerCase() !== "active" && _.push(`(${t.status})`), N.textContent = _.join(" "), w.appendChild(B), w.appendChild(N), o.appendChild(g), o.appendChild(w), o;
  }
  function x(t = "") {
    m.innerHTML = "", b = [], d = -1;
    const s = t.toLowerCase().trim(), p = s ? $.filter((o) => o.label.toLowerCase().includes(s) || o.slug.toLowerCase().includes(s) || (o.category || "").toLowerCase().includes(s) || (o.description || "").toLowerCase().includes(s)) : $;
    if (p.length === 0) {
      y.style.display = "";
      const o = y.querySelector("[data-picker-empty-text]");
      o && (o.textContent = s ? "No blocks match your search" : "No block types available");
      return;
    }
    if (y.style.display = "none", k) {
      const o = /* @__PURE__ */ new Map();
      for (const g of p) {
        const w = g.category || "other";
        o.has(w) || o.set(w, []), o.get(w).push(g);
      }
      for (const [g, w] of o) {
        const B = document.createElement("div");
        B.className = "px-3 py-1.5 text-xs font-semibold text-gray-400 uppercase tracking-wider sticky top-0 bg-white dark:bg-slate-900", B.setAttribute("data-picker-category", g), B.setAttribute("role", "presentation"), B.textContent = g, m.appendChild(B);
        for (const N of w) {
          const _ = A(N, E.has(N.slug));
          m.appendChild(_), _.disabled || b.push(_);
        }
      }
    } else for (const o of p) {
      const g = A(o, E.has(o.slug));
      m.appendChild(g), g.disabled || b.push(g);
    }
  }
  x();
  function u(t) {
    if (d >= 0 && d < b.length) {
      const s = b[d];
      s.classList.remove("bg-blue-50", "dark:bg-blue-900/20"), s.setAttribute("aria-selected", "false");
    }
    if (d = t, d >= 0 && d < b.length) {
      const s = b[d];
      s.classList.add("bg-blue-50", "dark:bg-blue-900/20"), s.setAttribute("aria-selected", "true"), typeof s.scrollIntoView == "function" && s.scrollIntoView({ block: "nearest" });
    }
  }
  c && c.addEventListener("input", () => {
    x(c.value);
  });
  function L(t) {
    switch (t.key) {
      case "ArrowDown":
        t.preventDefault(), b.length > 0 && u(d < b.length - 1 ? d + 1 : 0);
        break;
      case "ArrowUp":
        t.preventDefault(), b.length > 0 && u(d <= 0 ? b.length - 1 : d - 1);
        break;
      case "Enter":
        if (t.preventDefault(), d >= 0 && d < b.length) {
          const s = b[d].getAttribute("data-picker-item");
          s && i.onSelect(s);
        }
        break;
      case "Escape":
        t.preventDefault(), i.onClose();
        break;
      case "Tab":
        t.preventDefault(), c && document.activeElement !== c ? (c.focus(), d = -1) : b.length > 0 && u(0);
    }
  }
  m.addEventListener("click", (t) => {
    const s = t.target.closest("[data-picker-item]");
    if (!s || s.disabled) return;
    const p = s.getAttribute("data-picker-item");
    p && i.onSelect(p);
  });
  function f() {
    n.style.bottom = "", n.style.marginBottom = "", n.style.top = "", n.style.marginTop = "4px", requestAnimationFrame(() => {
      n.getBoundingClientRect().bottom > window.innerHeight - 8 && (n.style.bottom = "100%", n.style.top = "auto", n.style.marginBottom = "4px", n.style.marginTop = "0");
    });
  }
  function q() {
    n.style.display = "", v = !0, f(), c && (c.value = "", x(""), requestAnimationFrame(() => c.focus())), n.addEventListener("keydown", L);
  }
  function S() {
    n.style.display = "none", v = !1, d = -1, n.removeEventListener("keydown", L);
  }
  function e(t, s) {
    $ = t, s && (E = s), x(c?.value || "");
  }
  return {
    element: n,
    open: q,
    close: S,
    isOpen: () => v,
    updateCards: e
  };
}
async function F(r) {
  const a = Q((r.closest("[data-component-config]") || r).getAttribute("data-component-config")), i = r.dataset.apiBase || a.apiBase || "";
  if (!i) {
    T.warn("block-library-picker: missing data-api-base");
    return;
  }
  const { listBase: l, templatesBase: k } = Y(i);
  if (!l || !k) {
    T.warn("block-library-picker: invalid api base", i);
    return;
  }
  const n = X(r.dataset.allowedBlocks, a.allowedBlocks ?? []), c = a.deniedBlocks ?? [], m = parseInt(r.dataset.maxBlocks || "", 10) || a.maxBlocks || 0, y = a.lazyLoad !== !1, h = a.includeInactive === !0, C = /* @__PURE__ */ new Set();
  let v;
  try {
    v = await Z(l, h);
  } catch (e) {
    T.error("block-library-picker: metadata fetch failed", e), I(r, `Failed to load block definitions: ${e instanceof Error ? e.message : "Failed to load block definitions."}`);
    return;
  }
  const d = (e, t) => e.some((s) => V(s, t));
  v = v.filter((e) => (n.length === 0 || d(n, e.slug)) && !d(c, e.slug));
  const b = r.querySelector("input[data-block-output]"), $ = z(b?.value, []), E = [...new Set($.map((e) => e && typeof e == "object" ? e._type : "").filter((e) => typeof e == "string" && e.length > 0))];
  if (E.length > 0) try {
    const e = await O(k, E, h);
    for (const t of e)
      M(r, t), C.add(t.slug);
  } catch (e) {
    T.error("block-library-picker: template fetch failed", e), I(r, `Failed to load blocks: ${e instanceof Error ? e.message : "Failed to load blocks."}`);
    return;
  }
  if (!y) {
    const e = v.filter((t) => !C.has(t.slug)).map((t) => t.slug);
    if (e.length > 0) try {
      const t = await O(k, e, h);
      for (const s of t)
        M(r, s), C.add(s.slug);
    } catch (t) {
      T.error("block-library-picker: prefetch failed", t);
    }
  }
  W(r);
  const A = document.createElement("div");
  A.className = "mt-3", A.setAttribute("data-picker-controls", "true");
  const x = document.createElement("div");
  x.className = "relative inline-block";
  const u = document.createElement("button");
  u.type = "button", u.className = "inline-flex items-center gap-1.5 py-2 px-4 rounded-md border border-dashed border-gray-300 text-sm font-medium text-gray-600 hover:border-gray-400 hover:text-gray-700 hover:bg-gray-50 transition-colors dark:border-gray-600 dark:text-gray-400 dark:hover:border-gray-500 dark:hover:text-gray-300 dark:hover:bg-slate-800", u.setAttribute("data-picker-add-btn", "true"), u.innerHTML = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path></svg><span>${typeof a.addLabel == "string" && a.addLabel.trim() ? a.addLabel.trim() : "Add Block"}</span>`;
  const L = () => {
    if (m <= 0) return;
    const e = r.querySelectorAll("[data-block-item]").length >= m;
    u.disabled = e, u.classList.toggle("opacity-50", e), u.classList.toggle("cursor-not-allowed", e), u.title = e ? `Maximum of ${m} blocks reached` : "";
  }, f = te(v, a, {
    onSelect: (e) => q(e),
    onClose: () => {
      f.close(), u.focus();
    }
  });
  async function q(e) {
    const t = v.find((s) => s.slug === e);
    if (!(!t || t.disabled)) {
      if (m > 0 && r.querySelectorAll("[data-block-item]").length >= m) {
        f.close();
        return;
      }
      if (!C.has(e)) {
        const s = await ee(k, e, h);
        if (!s) {
          f.close();
          return;
        }
        M(r, s), C.add(e);
      }
      U(r, e), f.close(), L();
    }
  }
  if (u.addEventListener("click", (e) => {
    e.stopPropagation(), !u.disabled && (f.isOpen() ? f.close() : f.open());
  }), u.addEventListener("keydown", (e) => {
    e.key === "ArrowDown" && !f.isOpen() && !u.disabled && (e.preventDefault(), f.open());
  }), document.addEventListener("click", (e) => {
    f.isOpen() && !x.contains(e.target) && f.close();
  }), document.addEventListener("keydown", (e) => {
    e.key === "Escape" && f.isOpen() && (f.close(), u.focus());
  }), m > 0) {
    const e = r.querySelector("[data-block-list]");
    e && new MutationObserver(() => L()).observe(e, { childList: !0 }), L();
  }
  x.appendChild(u), x.appendChild(f.element), A.appendChild(x);
  const S = r.querySelector("[data-block-list]");
  S && S.nextSibling ? S.parentElement?.insertBefore(A, S.nextSibling) : r.appendChild(A), r.setAttribute("data-picker-initialized", "true");
}
async function re(r = document) {
  const a = Array.from(r.querySelectorAll('[data-block-library-picker="true"]')).filter((i) => i.getAttribute("data-picker-initialized") !== "true").map((i) => F(i));
  await Promise.all(a);
}
R(() => {
  re();
});
export {
  re as initBlockLibraryPickers
};

//# sourceMappingURL=block_library_picker.js.map