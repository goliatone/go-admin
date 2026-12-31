import { escapeAttribute as S, escapeHTML as u } from "../shared/html.js";
import { httpRequest as F, readHTTPError as B } from "../shared/transport/http-client.js";
import { a as C, i as h, n as b, t as f } from "../chunks/entity-renderer-DjI18qqO.js";
var E = class {
  constructor(e) {
    if (this.searchBox = null, this.scopeConfigs = /* @__PURE__ */ new Map(), this.currentScope = "system", this.selectedResult = null, this.config = e, typeof e.input == "string") {
      const t = document.querySelector(e.input);
      if (!t) throw new Error(`ScopeSearchBox: Input element not found: ${e.input}`);
      this.input = t;
    } else this.input = e.input;
    if (typeof e.scopeSelect == "string") {
      const t = document.querySelector(e.scopeSelect);
      if (!t) throw new Error(`ScopeSearchBox: Scope select not found: ${e.scopeSelect}`);
      this.scopeSelect = t;
    } else this.scopeSelect = e.scopeSelect;
    if (e.container) if (typeof e.container == "string") {
      const t = document.querySelector(e.container);
      if (!t) throw new Error(`ScopeSearchBox: Container not found: ${e.container}`);
      this.container = t;
    } else this.container = e.container;
    else this.container = this.input.parentElement || document.body;
    for (const t of e.scopeConfigs) this.scopeConfigs.set(t.scope, t);
  }
  init() {
    this.bindScopeSelect(), this.currentScope = this.scopeSelect.value || "system", this.updateForScope(this.currentScope);
  }
  destroy() {
    this.searchBox && (this.searchBox.destroy(), this.searchBox = null);
  }
  getScope() {
    return this.currentScope;
  }
  getScopeId() {
    return this.input.value.trim();
  }
  getSelectedResult() {
    return this.selectedResult;
  }
  setScope(e) {
    this.scopeSelect.value = e, this.updateForScope(e);
  }
  setScopeId(e) {
    this.input.value = e, this.searchBox && this.searchBox.setValue(e);
  }
  clear() {
    this.selectedResult = null, this.searchBox ? this.searchBox.clear() : this.input.value = "", this.config.onClear?.();
  }
  bindScopeSelect() {
    this.scopeSelect.addEventListener("change", () => {
      const e = this.scopeSelect.value;
      this.updateForScope(e), this.config.onScopeChange?.(e);
    });
  }
  updateForScope(e) {
    if (this.currentScope = e, this.selectedResult = null, this.searchBox && (this.searchBox.destroy(), this.searchBox = null), e === "system") {
      this.input.value = "", this.input.disabled = !0, this.input.placeholder = "N/A (System scope)";
      return;
    }
    this.input.disabled = !1, this.input.value = "";
    const t = this.scopeConfigs.get(e);
    t ? (this.searchBox = new C({
      input: this.input,
      container: this.container,
      resolver: t.resolver,
      renderer: t.renderer,
      placeholder: t.placeholder || this.getDefaultPlaceholder(e),
      minChars: t.minChars ?? 2,
      onSelect: (s) => {
        this.selectedResult = s, this.config.onSelect?.(e, s);
      },
      onClear: () => {
        this.selectedResult = null, this.config.onClear?.();
      }
    }), this.searchBox.init()) : this.input.placeholder = this.getDefaultPlaceholder(e);
  }
  getDefaultPlaceholder(e) {
    return this.config.defaultPlaceholder || {
      system: "N/A",
      tenant: "Search tenants...",
      org: "Search organizations...",
      user: "Search users..."
    }[e] || "Enter ID...";
  }
};
function q(e) {
  const t = (e || "").trim().replace(/\/+$/, ""), s = /\/api(\/|$)/.test(t) ? t : `${t || ""}/api`;
  return [
    {
      scope: "tenant",
      resolver: h(`${s}/tenants`, {
        labelField: (a) => String(a.name || ""),
        descriptionField: (a) => String(a.slug || ""),
        searchParam: "q"
      }),
      renderer: new f({ badgeField: "status" }),
      placeholder: "Search tenants by name..."
    },
    {
      scope: "org",
      resolver: h(`${s}/organizations`, {
        labelField: (a) => String(a.name || ""),
        searchParam: "q"
      }),
      renderer: new f({ badgeField: "status" }),
      placeholder: "Search organizations..."
    },
    {
      scope: "user",
      resolver: h(`${s}/users`, {
        labelField: (a) => String(a.displayName || a.username || a.email || ""),
        descriptionField: (a) => String(a.email || ""),
        searchParam: "q"
      }),
      renderer: new b({
        avatarField: "avatar",
        emailField: "email",
        roleField: "role"
      }),
      placeholder: "Search users..."
    }
  ];
}
function M(e) {
  const t = [
    {
      scope: "tenant",
      resolver: h(`${e.basePath}/crud/tenants`, {
        labelField: (s) => String(s.name || ""),
        descriptionField: (s) => String(s.slug || ""),
        searchParam: "q"
      }),
      renderer: new f({ badgeField: "status" }),
      placeholder: "Search tenants..."
    },
    {
      scope: "org",
      resolver: h(`${e.basePath}/crud/organizations`, {
        labelField: (s) => String(s.name || ""),
        searchParam: "q"
      }),
      renderer: new f({ badgeField: "status" }),
      placeholder: "Search organizations..."
    },
    {
      scope: "user",
      resolver: h(`${e.basePath}/crud/users`, {
        labelField: (s) => String(s.display_name || s.username || s.email || ""),
        descriptionField: (s) => String(s.email || ""),
        searchParam: "q"
      }),
      renderer: new b({
        avatarField: "avatar",
        emailField: "email",
        roleField: "role"
      }),
      placeholder: "Search users..."
    }
  ].map((s) => {
    const a = e.customConfigs?.[s.scope];
    return a ? {
      ...s,
      ...a
    } : s;
  });
  return new E({
    input: e.inputSelector,
    scopeSelect: e.scopeSelectSelector,
    container: e.containerSelector,
    scopeConfigs: t,
    onSelect: e.onSelect,
    onScopeChange: e.onScopeChange
  });
}
var $ = {
  scopeSelect: "#flag-scope",
  scopeIdInput: "#flag-scope-id",
  applyScopeBtn: "#apply-scope",
  refreshBtn: "#refresh-flags",
  searchInput: "#flag-search",
  mutableState: "#mutable-state",
  tableBody: "#flags-table",
  emptyState: "#flags-empty"
}, I = [
  {
    value: "unset",
    label: "Default",
    icon: "minus"
  },
  {
    value: "enabled",
    label: "Enabled",
    icon: "check"
  },
  {
    value: "disabled",
    label: "Disabled",
    icon: "x"
  }
], R = 6;
function m(e, t = !1) {
  return `<svg aria-hidden="true" class="w-4 h-4${t ? " flag-muted" : ""}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="${e}"/></svg>`;
}
var y = {
  check: m("M5 13l4 4L19 7"),
  x: m("M6 18L18 6M6 6l12 12"),
  minus: m("M20 12H4", !0),
  chevronDown: m("M19 9l-7 7-7-7", !0),
  chevronRight: m("M9 5l7 7-7 7", !0)
};
function v(e) {
  e.hidePopover?.(), e.classList.add("hidden"), e.previousElementSibling?.setAttribute("aria-expanded", "false");
}
var A = class {
  constructor(e, t = {}, s) {
    this.scopeSelect = null, this.scopeIdInput = null, this.applyScopeBtn = null, this.refreshBtn = null, this.searchInput = null, this.mutableStateEl = null, this.tableBody = null, this.emptyState = null, this.loadVersion = 0, this.loadedScope = "", this.saving = !1, this.allFlags = [], this.isMutable = !1, this.expandedKeys = /* @__PURE__ */ new Set(), this.documentClickHandler = null, this.scopeSearchBox = null, this.config = e, this.selectors = {
      ...$,
      ...t
    }, this.toast = s || window.toastManager || null;
  }
  init() {
    this.cacheElements(), this.bindEvents(), this.initScopeSearch();
    const e = this.syncFromQuery();
    this.scopeIdInput?.addEventListener("input", () => this.resetResults("Apply scope to view flags.")), e ? this.loadFlags() : this.resetResults("Invalid scope. Choose a scope and apply it.");
  }
  destroy() {
    this.documentClickHandler && (document.removeEventListener("click", this.documentClickHandler), this.documentClickHandler = null), this.scopeSearchBox && (this.scopeSearchBox.destroy(), this.scopeSearchBox = null);
  }
  cacheElements() {
    this.scopeSelect = document.querySelector(this.selectors.scopeSelect), this.scopeIdInput = document.querySelector(this.selectors.scopeIdInput), this.applyScopeBtn = document.querySelector(this.selectors.applyScopeBtn), this.refreshBtn = document.querySelector(this.selectors.refreshBtn), this.searchInput = document.querySelector(this.selectors.searchInput), this.mutableStateEl = document.querySelector(this.selectors.mutableState), this.tableBody = document.querySelector(this.selectors.tableBody), this.emptyState = document.querySelector(this.selectors.emptyState);
  }
  bindEvents() {
    this.applyScopeBtn?.addEventListener("click", () => this.loadFlags()), this.refreshBtn?.addEventListener("click", () => this.loadFlags()), this.searchInput?.addEventListener("input", () => this.renderFlags(this.allFlags, this.isMutable)), this.documentClickHandler = () => {
      this.tableBody?.querySelectorAll(".action-menu-dropdown").forEach(v);
    }, document.addEventListener("click", this.documentClickHandler);
  }
  initScopeSearch() {
    if (!this.scopeSelect || !this.scopeIdInput) return;
    const e = this.buildScopeConfigs(), t = this.scopeIdInput.parentElement;
    t && (t.style.position = "relative", this.scopeSearchBox = new E({
      input: this.scopeIdInput,
      scopeSelect: this.scopeSelect,
      container: t,
      scopeConfigs: e,
      onSelect: (s, a) => {
        this.scopeIdInput && (this.scopeIdInput.value = a.id, this.resetResults("Apply scope to view flags."));
      },
      onScopeChange: (s) => {
        s === "system" ? this.loadFlags() : this.resetResults("Enter a scope ID and apply scope.");
      },
      onClear: () => {
        this.resetResults("Enter a scope ID and apply scope.");
      }
    }), this.scopeSearchBox.init());
  }
  buildScopeConfigs() {
    const e = this.config.basePath;
    return [
      {
        scope: "tenant",
        resolver: h(`${e}/crud/tenants`, {
          labelField: (t) => String(t.name || ""),
          descriptionField: (t) => String(t.slug || ""),
          searchParam: "q"
        }),
        renderer: new f({ badgeField: "status" }),
        placeholder: "Search tenants...",
        minChars: 1
      },
      {
        scope: "org",
        resolver: h(`${e}/crud/organizations`, {
          labelField: (t) => String(t.name || ""),
          searchParam: "q"
        }),
        renderer: new f({ badgeField: "status" }),
        placeholder: "Search organizations...",
        minChars: 1
      },
      {
        scope: "user",
        resolver: h(`${e}/crud/users`, {
          labelField: (t) => String(t.display_name || t.username || t.email || "Unknown"),
          descriptionField: (t) => String(t.email || ""),
          searchParam: "q"
        }),
        renderer: new b({
          avatarField: "avatar",
          emailField: "email",
          roleField: "role"
        }),
        placeholder: "Search users...",
        minChars: 1
      }
    ];
  }
  syncFromQuery() {
    const e = new URLSearchParams(window.location.search), t = e.get("scope"), s = e.get("scope_id");
    return t !== null && ![
      "system",
      "tenant",
      "org",
      "user"
    ].includes(t) || s && (!t || t === "system") || e.getAll("scope").length > 1 || e.getAll("scope_id").length > 1 ? !1 : (t && this.scopeSearchBox ? (this.scopeSearchBox.setScope(t), t !== "system" && s && this.scopeSearchBox.setScopeId(s)) : (t && this.scopeSelect && (this.scopeSelect.value = t), s && this.scopeIdInput && (this.scopeIdInput.value = s)), !0);
  }
  buildScopeParams() {
    const e = this.scopeSearchBox?.getScope() || this.scopeSelect?.value || "system", t = e === "system" ? "" : this.scopeIdInput?.value.trim() || "", s = new URLSearchParams();
    return s.set("scope", e), e !== "system" && t && s.set("scope_id", t), {
      scope: e,
      scopeId: t,
      params: s
    };
  }
  resetResults(e) {
    this.loadVersion++, this.loadedScope = "", this.allFlags = [], this.isMutable = !1, this.mutableStateEl && (this.mutableStateEl.textContent = "—"), this.tableBody && (this.tableBody.innerHTML = ""), this.searchInput && (this.searchInput.disabled = !0), this.emptyState?.classList.add("hidden");
    const t = document.getElementById("flags-count");
    t && (t.textContent = "");
    const s = document.getElementById("flags-status");
    s && (s.hidden = !e, s.textContent = e);
    const a = document.getElementById("scope-id-container");
    a && (a.hidden = this.scopeSelect?.value === "system");
  }
  async loadFlags() {
    if (this.saving) return;
    const { scope: e, scopeId: t, params: s } = this.buildScopeParams();
    if (e !== "system" && !t) {
      this.resetResults("Enter a scope ID and apply scope.");
      return;
    }
    this.resetResults("Loading flags…");
    const a = this.loadVersion, l = s.toString();
    window.history.replaceState(window.history.state, "", window.location.pathname + "?" + l + window.location.hash);
    const r = `${this.config.apiPath}?${s.toString()}`;
    try {
      const i = await F(r, { headers: { Accept: "application/json" } });
      if (!i.ok) {
        const c = await B(i, "Failed to load flags.", { appendStatusToFallback: !1 });
        if (a !== this.loadVersion) return;
        this.resetResults("Could not load flags. Select Refresh to retry."), this.toast?.error(c);
        return;
      }
      const n = await i.json();
      if (a !== this.loadVersion) return;
      if (n.scope !== e || (n.scope_id ?? "") !== t || typeof n.mutable != "boolean" || !Array.isArray(n.flags) || !n.flags.every((c) => typeof c?.key == "string" && c.key.trim() && typeof c.effective == "boolean") || l !== this.buildScopeParams().params.toString()) {
        this.resetResults("Invalid flag response. Select Refresh to retry.");
        return;
      }
      this.loadedScope = l;
      const d = document.getElementById("flags-status");
      d && (d.hidden = !0), this.searchInput && (this.searchInput.disabled = !1), this.isMutable = n.mutable, this.mutableStateEl && (this.mutableStateEl.textContent = this.isMutable ? "Available" : "Read only"), this.allFlags = n.flags, this.renderFlags(this.allFlags, this.isMutable);
    } catch {
      if (a !== this.loadVersion) return;
      this.resetResults("Could not load flags. Select Refresh to retry.");
    }
  }
  async updateFlag(e, t) {
    if (this.saving || !this.isMutable || !this.allFlags.some((o) => o.key === e)) return;
    const { scope: s, scopeId: a, params: l } = this.buildScopeParams();
    if (this.loadedScope !== l.toString()) {
      this.resetResults("Apply scope to view flags.");
      return;
    }
    const r = {
      key: e,
      scope: s
    };
    a && (r.scope_id = a);
    let i = "POST";
    t === "unset" ? i = "DELETE" : r.enabled = t === "enabled", this.saving = !0, this.resetResults("Saving flag…");
    const n = this.loadVersion, d = [
      this.scopeSelect,
      this.scopeIdInput,
      this.applyScopeBtn,
      this.refreshBtn
    ].filter((o) => o && !o.disabled);
    d.forEach((o) => {
      o && (o.disabled = !0);
    });
    let c = !1;
    try {
      const o = await F(this.config.apiPath, {
        method: i,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(r)
      });
      if (o.ok)
        this.toast?.success("Flag updated.");
      else {
        c = !0;
        const p = await B(o, "Failed to update flag.", { appendStatusToFallback: !1 });
        this.toast?.error(p);
      }
    } catch {
      c = !0, this.toast?.error("Failed to update flag.");
    } finally {
      this.saving = !1, d.forEach((o) => {
        o && (o.disabled = !1);
      });
    }
    n === this.loadVersion && (c ? this.resetResults("Could not update flag. Refresh to check the current value.") : await this.loadFlags());
  }
  renderFlags(e, t) {
    if (!this.tableBody || !this.emptyState) return;
    this.tableBody.innerHTML = "";
    const s = (this.searchInput?.value || "").toLowerCase().trim(), a = s ? e.filter((r) => r.key && r.key.toLowerCase().includes(s)) : e;
    this.pruneExpandedKeys(e);
    const l = document.getElementById("flags-count");
    if (l && (l.textContent = s ? a.length + " of " + e.length : String(e.length)), a.length === 0) {
      this.emptyState.classList.remove("hidden");
      return;
    }
    this.emptyState.classList.add("hidden"), a.forEach((r) => {
      this.createFlagRows(r, t).forEach((i) => this.tableBody.appendChild(i));
    }), this.wireKeyToggles(), this.wireActionMenus();
  }
  createFlagRows(e, t) {
    const s = e.effective ? "Enabled" : "Disabled", a = this.badge(s, e.effective ? "on" : "off"), l = e.override?.inherited_from === "system" ? "System override" : e.source || "unknown", r = e.default && e.default.set ? e.default.value ? "Enabled" : "Disabled" : "—", i = this.normalizeOverrideState(e), n = e.override && e.override.value !== void 0 ? e.override.value ? "Enabled" : "Disabled" : "—", d = i === "enabled" || i === "disabled" ? n : "Default", c = this.badge(d, i === "enabled" ? "on" : i === "disabled" ? "off" : "neutral"), o = this.currentOverrideValue(e), p = e.key || "", w = this.hasDescription(e), x = w && this.expandedKeys.has(p), g = document.createElement("tr");
    return g.className = "admin-datagrid__row", g.innerHTML = `
      <td class="px-4 py-3 text-sm">
        ${w ? this.renderKeyToggle(p, x) : `<div class="font-mono">${u(p)}</div>`}
      </td>
      <td class="px-4 py-3 text-sm">${a}</td>
      <td class="px-4 py-3 text-sm flag-muted capitalize">${u(l)}</td>
      <td class="px-4 py-3 text-sm flag-muted">${r}</td>
      <td class="px-4 py-3 text-sm">${c}</td>
      <td class="px-4 py-3 text-sm">${this.renderActionMenu(p, o, !t)}</td>
    `, x ? [g, this.createDescriptionRow(e)] : [g];
  }
  renderKeyToggle(e, t) {
    const s = this.descriptionRowId(e), a = t ? `Hide description for ${e}` : `Show description for ${e}`;
    return `
      <button
        type="button"
        class="feature-flag-key-toggle inline-flex max-w-full items-center gap-2 rounded text-left font-mono"
        data-flag-key="${S(e)}"
        aria-expanded="${t ? "true" : "false"}"
        aria-controls="${S(s)}"
        aria-label="${S(a)}"
      >
        <span aria-hidden="true">${t ? y.chevronDown : y.chevronRight}</span>
        <span class="break-all">${u(e)}</span>
      </button>
    `;
  }
  createDescriptionRow(e) {
    const t = e.key || "", s = document.createElement("tr");
    return s.id = this.descriptionRowId(t), s.className = "feature-flag-description-row", s.dataset.flagDetailKey = t, s.innerHTML = `
      <td colspan="${R}" class="px-4 py-3 text-sm flag-muted">
        <div class="max-w-4xl leading-6 wrap-anywhere">${u(String(e.description || "").trim())}</div>
      </td>
    `, s;
  }
  hasDescription(e) {
    return typeof e.description == "string" && e.description.trim().length > 0;
  }
  descriptionRowId(e) {
    let t = 0;
    for (let s = 0; s < e.length; s += 1) t = t * 31 + e.charCodeAt(s) >>> 0;
    return `feature-flag-description-${t.toString(36)}`;
  }
  pruneExpandedKeys(e) {
    const t = new Set(e.map((s) => s.key || "").filter(Boolean));
    this.expandedKeys.forEach((s) => {
      t.has(s) || this.expandedKeys.delete(s);
    });
  }
  wireKeyToggles() {
    this.tableBody?.querySelectorAll(".feature-flag-key-toggle").forEach((e) => {
      e.addEventListener("click", (t) => {
        t.stopPropagation();
        const s = e.dataset.flagKey || "";
        s && (this.expandedKeys.has(s) ? this.expandedKeys.delete(s) : this.expandedKeys.add(s), this.renderFlags(this.allFlags, this.isMutable), this.tableBody?.querySelectorAll(".feature-flag-key-toggle").forEach((a) => {
          a.dataset.flagKey === s && a.focus({ preventScroll: !0 });
        }));
      });
    });
  }
  badge(e, t) {
    const s = "status-badge";
    return t === "on" ? `<span class="${s} status-active">${u(e)}</span>` : t === "off" ? `<span class="${s} status-disabled">${u(e)}</span>` : `<span class="${s} status-draft">${u(e)}</span>`;
  }
  normalizeOverrideState(e) {
    return (e.override?.state ? String(e.override.state) : "missing").toLowerCase();
  }
  currentOverrideValue(e) {
    const t = this.normalizeOverrideState(e);
    return t === "enabled" ? "enabled" : t === "disabled" ? "disabled" : "unset";
  }
  renderActionMenu(e, t, s) {
    const a = s ? "opacity-50 pointer-events-none" : "", l = I.find((r) => r.value === t);
    return `
      <div class="relative action-menu ${a}" data-flag-key="${S(e)}">
        <button type="button" aria-label="Update ${S(e)}" aria-expanded="false" class="action-menu-trigger btn btn-secondary gap-2" ${s ? "disabled" : ""}>
          <span class="action-menu-label">${l?.label || "Default"}</span>
          ${y.chevronDown}
        </button>
        <div popover="manual" class="action-menu-dropdown hidden m-0 w-36 border rounded-lg shadow-lg">
          ${I.map((r) => `
            <button type="button" data-value="${r.value}" aria-current="${r.value === t}" class="action-menu-item w-full text-left px-3 py-2 text-sm flex items-center gap-2">
              ${y[r.icon] || ""}
              ${r.label}
            </button>
          `).join("")}
        </div>
      </div>
    `;
  }
  wireActionMenus() {
    this.tableBody?.querySelectorAll(".action-menu").forEach((e) => {
      const t = e.querySelector(".action-menu-trigger"), s = e.querySelector(".action-menu-dropdown"), a = e.querySelectorAll(".action-menu-item"), l = e.dataset.flagKey;
      !t || !s || !l || (t.addEventListener("click", (r) => {
        r.stopPropagation();
        const i = s.classList.contains("hidden");
        if (this.documentClickHandler?.(), !!i) {
          if (t.setAttribute("aria-expanded", "true"), s.classList.remove("hidden"), s.showPopover) {
            s.showPopover();
            const n = t.getBoundingClientRect();
            s.style.left = Math.max(4, n.right - s.offsetWidth) + "px";
            const d = n.bottom + s.offsetHeight + 4 > window.innerHeight;
            s.style.top = (d ? n.top - s.offsetHeight - 4 : n.bottom + 4) + "px";
          }
          s.querySelector('[aria-current="true"]')?.focus({ preventScroll: !0 });
        }
      }), e.addEventListener("keydown", (r) => {
        r.key === "Escape" && (v(s), t.focus());
      }), a.forEach((r) => {
        r.addEventListener("click", async (i) => {
          i.stopPropagation();
          const n = r.dataset.value;
          v(s), await this.updateFlag(l, n);
        });
      }));
    });
  }
};
export {
  A as FeatureFlagsManager,
  E as ScopeSearchBox,
  q as createDefaultScopeConfigs,
  M as createScopeSearchBox
};

//# sourceMappingURL=index.js.map