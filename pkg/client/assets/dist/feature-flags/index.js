import { escapeAttribute as u, escapeHTML as d } from "../shared/html.js";
import { httpRequest as b, readHTTPError as w } from "../shared/transport/http-client.js";
import { a as E, i as l, n as g, t as h } from "../chunks/entity-renderer-DjI18qqO.js";
var B = class {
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
    t ? (this.searchBox = new E({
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
function P(e) {
  const t = (e || "").trim().replace(/\/+$/, ""), s = /\/api(\/|$)/.test(t) ? t : `${t || ""}/api`;
  return [
    {
      scope: "tenant",
      resolver: l(`${s}/tenants`, {
        labelField: (a) => String(a.name || ""),
        descriptionField: (a) => String(a.slug || ""),
        searchParam: "q"
      }),
      renderer: new h({ badgeField: "status" }),
      placeholder: "Search tenants by name..."
    },
    {
      scope: "org",
      resolver: l(`${s}/organizations`, {
        labelField: (a) => String(a.name || ""),
        searchParam: "q"
      }),
      renderer: new h({ badgeField: "status" }),
      placeholder: "Search organizations..."
    },
    {
      scope: "user",
      resolver: l(`${s}/users`, {
        labelField: (a) => String(a.displayName || a.username || a.email || ""),
        descriptionField: (a) => String(a.email || ""),
        searchParam: "q"
      }),
      renderer: new g({
        avatarField: "avatar",
        emailField: "email",
        roleField: "role"
      }),
      placeholder: "Search users..."
    }
  ];
}
function q(e) {
  const t = [
    {
      scope: "tenant",
      resolver: l(`${e.basePath}/crud/tenants`, {
        labelField: (s) => String(s.name || ""),
        descriptionField: (s) => String(s.slug || ""),
        searchParam: "q"
      }),
      renderer: new h({ badgeField: "status" }),
      placeholder: "Search tenants..."
    },
    {
      scope: "org",
      resolver: l(`${e.basePath}/crud/organizations`, {
        labelField: (s) => String(s.name || ""),
        searchParam: "q"
      }),
      renderer: new h({ badgeField: "status" }),
      placeholder: "Search organizations..."
    },
    {
      scope: "user",
      resolver: l(`${e.basePath}/crud/users`, {
        labelField: (s) => String(s.display_name || s.username || s.email || ""),
        descriptionField: (s) => String(s.email || ""),
        searchParam: "q"
      }),
      renderer: new g({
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
  return new B({
    input: e.inputSelector,
    scopeSelect: e.scopeSelectSelector,
    container: e.containerSelector,
    scopeConfigs: t,
    onSelect: e.onSelect,
    onScopeChange: e.onScopeChange
  });
}
var C = {
  scopeSelect: "#flag-scope",
  scopeIdInput: "#flag-scope-id",
  applyScopeBtn: "#apply-scope",
  refreshBtn: "#refresh-flags",
  searchInput: "#flag-search",
  mutableState: "#mutable-state",
  tableBody: "#flags-table",
  emptyState: "#flags-empty"
}, x = [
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
], $ = 6, m = {
  check: '<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"/></svg>',
  x: '<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>',
  minus: '<svg class="w-4 h-4 flag-muted" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4"/></svg>',
  chevronDown: '<svg class="w-4 h-4 flag-muted" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>',
  chevronRight: '<svg class="w-4 h-4 flag-muted" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>'
};
function f(e) {
  e.hidePopover?.(), e.classList.add("hidden"), e.previousElementSibling?.setAttribute("aria-expanded", "false");
}
var M = class {
  constructor(e, t = {}, s) {
    this.scopeSelect = null, this.scopeIdInput = null, this.applyScopeBtn = null, this.refreshBtn = null, this.searchInput = null, this.mutableStateEl = null, this.tableBody = null, this.emptyState = null, this.loadVersion = 0, this.allFlags = [], this.isMutable = !1, this.expandedKeys = /* @__PURE__ */ new Set(), this.documentClickHandler = null, this.scopeSearchBox = null, this.config = e, this.selectors = {
      ...C,
      ...t
    }, this.toast = s || window.toastManager || null;
  }
  init() {
    this.cacheElements(), this.bindEvents(), this.initScopeSearch(), this.syncFromQuery(), this.scopeIdInput?.addEventListener("input", () => this.resetResults("Apply scope to view flags.")), this.loadFlags();
  }
  destroy() {
    this.documentClickHandler && (document.removeEventListener("click", this.documentClickHandler), this.documentClickHandler = null), this.scopeSearchBox && (this.scopeSearchBox.destroy(), this.scopeSearchBox = null);
  }
  cacheElements() {
    this.scopeSelect = document.querySelector(this.selectors.scopeSelect), this.scopeIdInput = document.querySelector(this.selectors.scopeIdInput), this.applyScopeBtn = document.querySelector(this.selectors.applyScopeBtn), this.refreshBtn = document.querySelector(this.selectors.refreshBtn), this.searchInput = document.querySelector(this.selectors.searchInput), this.mutableStateEl = document.querySelector(this.selectors.mutableState), this.tableBody = document.querySelector(this.selectors.tableBody), this.emptyState = document.querySelector(this.selectors.emptyState);
  }
  bindEvents() {
    this.applyScopeBtn?.addEventListener("click", () => this.loadFlags()), this.refreshBtn?.addEventListener("click", () => this.loadFlags()), this.searchInput?.addEventListener("input", () => this.renderFlags(this.allFlags, this.isMutable)), this.documentClickHandler = () => {
      this.tableBody?.querySelectorAll(".action-menu-dropdown").forEach(f);
    }, document.addEventListener("click", this.documentClickHandler);
  }
  initScopeSearch() {
    if (!this.scopeSelect || !this.scopeIdInput) return;
    const e = this.buildScopeConfigs(), t = this.scopeIdInput.parentElement;
    t && (t.style.position = "relative", this.scopeSearchBox = new B({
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
        resolver: l(`${e}/crud/tenants`, {
          labelField: (t) => String(t.name || ""),
          descriptionField: (t) => String(t.slug || ""),
          searchParam: "q"
        }),
        renderer: new h({ badgeField: "status" }),
        placeholder: "Search tenants...",
        minChars: 1
      },
      {
        scope: "org",
        resolver: l(`${e}/crud/organizations`, {
          labelField: (t) => String(t.name || ""),
          searchParam: "q"
        }),
        renderer: new h({ badgeField: "status" }),
        placeholder: "Search organizations...",
        minChars: 1
      },
      {
        scope: "user",
        resolver: l(`${e}/crud/users`, {
          labelField: (t) => String(t.display_name || t.username || t.email || "Unknown"),
          descriptionField: (t) => String(t.email || ""),
          searchParam: "q"
        }),
        renderer: new g({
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
    t && ![
      "system",
      "tenant",
      "org",
      "user"
    ].includes(t) || (t && this.scopeSearchBox ? (this.scopeSearchBox.setScope(t), t !== "system" && s && this.scopeSearchBox.setScopeId(s)) : (t && this.scopeSelect && (this.scopeSelect.value = t), s && this.scopeIdInput && (this.scopeIdInput.value = s)));
  }
  syncUrl() {
    const e = new URLSearchParams(), t = this.scopeSelect?.value || "system";
    e.set("scope", t), t !== "system" && this.scopeIdInput?.value.trim() && e.set("scope_id", this.scopeIdInput.value.trim());
    const s = e.toString(), a = s ? `${window.location.pathname}?${s}` : window.location.pathname;
    window.history.replaceState({}, "", a);
  }
  buildScopeParams() {
    const e = this.scopeSearchBox?.getScope() || this.scopeSelect?.value || "system", t = this.scopeSearchBox?.getScopeId() || this.scopeIdInput?.value.trim() || "", s = new URLSearchParams();
    return s.set("scope", e), e !== "system" && t && s.set("scope_id", t), {
      scope: e,
      scopeId: t,
      params: s
    };
  }
  resetResults(e) {
    this.loadVersion++, this.allFlags = [], this.isMutable = !1, this.mutableStateEl && (this.mutableStateEl.textContent = "—"), this.tableBody && (this.tableBody.innerHTML = ""), this.searchInput && (this.searchInput.disabled = !0), this.emptyState?.classList.add("hidden");
    const t = document.getElementById("flags-count");
    t && (t.textContent = "");
    const s = document.getElementById("flags-status");
    s && (s.hidden = !e, s.textContent = e);
    const a = document.getElementById("scope-id-container");
    a && (a.hidden = this.scopeSelect?.value === "system");
  }
  async loadFlags() {
    const { scope: e, scopeId: t, params: s } = this.buildScopeParams();
    if (e !== "system" && !t) {
      this.resetResults("Enter a scope ID and apply scope.");
      return;
    }
    this.resetResults("Loading flags…");
    const a = this.loadVersion;
    this.syncUrl();
    const o = `${this.config.apiPath}?${s.toString()}`;
    try {
      const r = await b(o, { headers: { Accept: "application/json" } });
      if (!r.ok) {
        const c = await w(r, "Failed to load flags.", { appendStatusToFallback: !1 });
        if (a !== this.loadVersion) return;
        this.resetResults("Could not load flags. Select Refresh to retry."), this.toast?.error(c);
        return;
      }
      const n = await r.json();
      if (a !== this.loadVersion) return;
      const i = document.getElementById("flags-status");
      i && (i.hidden = !0), this.searchInput && (this.searchInput.disabled = !1), this.isMutable = !!n.mutable, this.mutableStateEl && (this.mutableStateEl.textContent = this.isMutable ? "Available" : "Read only"), this.allFlags = n.flags || [], this.renderFlags(this.allFlags, this.isMutable);
    } catch {
      if (a !== this.loadVersion) return;
      this.resetResults("Could not load flags. Select Refresh to retry.");
    }
  }
  async updateFlag(e, t) {
    const s = this.loadVersion, { scope: a, scopeId: o } = this.buildScopeParams();
    if (a !== "system" && !o) {
      this.toast?.error("Scope ID required for tenant/org/user scopes."), await this.loadFlags();
      return;
    }
    const r = {
      key: e,
      scope: a
    };
    o && (r.scope_id = o);
    let n = "POST";
    t === "unset" ? n = "DELETE" : r.enabled = t === "enabled";
    try {
      const i = await b(this.config.apiPath, {
        method: n,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(r)
      });
      if (i.ok)
        this.toast?.success("Flag updated.");
      else {
        const c = await w(i, "Failed to update flag.", { appendStatusToFallback: !1 });
        this.toast?.error(c);
      }
    } catch {
      this.toast?.error("Failed to update flag.");
    }
    s === this.loadVersion && await this.loadFlags();
  }
  renderFlags(e, t) {
    if (!this.tableBody || !this.emptyState) return;
    this.tableBody.innerHTML = "";
    const s = (this.searchInput?.value || "").toLowerCase().trim(), a = s ? e.filter((r) => r.key && r.key.toLowerCase().includes(s)) : e;
    this.pruneExpandedKeys(e);
    const o = document.getElementById("flags-count");
    if (o && (o.textContent = s ? a.length + " of " + e.length : String(e.length)), a.length === 0) {
      this.emptyState.classList.remove("hidden");
      return;
    }
    this.emptyState.classList.add("hidden"), a.forEach((r) => {
      this.createFlagRows(r, t).forEach((n) => this.tableBody.appendChild(n));
    }), this.wireKeyToggles(), this.wireActionMenus();
  }
  createFlagRows(e, t) {
    const s = e.effective ? "Enabled" : "Disabled", a = this.badge(s, e.effective ? "on" : "off"), o = e.source || "unknown", r = e.default && e.default.set ? e.default.value ? "Enabled" : "Disabled" : "—", n = this.normalizeOverrideState(e), i = e.override && e.override.value !== void 0 ? e.override.value ? "Enabled" : "Disabled" : "—", c = n === "enabled" || n === "disabled" ? i : "Default", F = this.badge(c, n === "enabled" ? "on" : n === "disabled" ? "off" : "neutral"), I = this.currentOverrideValue(e), p = e.key || "", y = this.hasDescription(e), v = y && this.expandedKeys.has(p), S = document.createElement("tr");
    return S.className = "admin-datagrid__row", S.innerHTML = `
      <td class="px-4 py-3 text-sm">
        ${y ? this.renderKeyToggle(p, v) : `<div class="font-mono">${d(p)}</div>`}
      </td>
      <td class="px-4 py-3 text-sm">${a}</td>
      <td class="px-4 py-3 text-sm flag-muted capitalize">${d(o)}</td>
      <td class="px-4 py-3 text-sm flag-muted">${r}</td>
      <td class="px-4 py-3 text-sm">${F}</td>
      <td class="px-4 py-3 text-sm">${this.renderActionMenu(p, I, !t)}</td>
    `, v ? [S, this.createDescriptionRow(e)] : [S];
  }
  renderKeyToggle(e, t) {
    const s = this.descriptionRowId(e), a = t ? `Hide description for ${e}` : `Show description for ${e}`;
    return `
      <button
        type="button"
        class="feature-flag-key-toggle inline-flex max-w-full items-center gap-2 rounded text-left font-mono"
        data-flag-key="${u(e)}"
        aria-expanded="${t ? "true" : "false"}"
        aria-controls="${u(s)}"
        aria-label="${u(a)}"
      >
        <span aria-hidden="true">${t ? m.chevronDown : m.chevronRight}</span>
        <span class="break-all">${d(e)}</span>
      </button>
    `;
  }
  createDescriptionRow(e) {
    const t = e.key || "", s = document.createElement("tr");
    return s.id = this.descriptionRowId(t), s.className = "feature-flag-description-row", s.dataset.flagDetailKey = t, s.innerHTML = `
      <td colspan="${$}" class="px-4 py-3 text-sm flag-muted">
        <div class="max-w-4xl leading-6 wrap-anywhere">${d(String(e.description || "").trim())}</div>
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
    return t === "on" ? `<span class="${s} status-active">${d(e)}</span>` : t === "off" ? `<span class="${s} status-disabled">${d(e)}</span>` : `<span class="${s} status-draft">${d(e)}</span>`;
  }
  normalizeOverrideState(e) {
    return (e.override?.state ? String(e.override.state) : "missing").toLowerCase();
  }
  currentOverrideValue(e) {
    const t = this.normalizeOverrideState(e);
    return t === "enabled" ? "enabled" : t === "disabled" ? "disabled" : "unset";
  }
  renderActionMenu(e, t, s) {
    const a = s ? "opacity-50 pointer-events-none" : "", o = x.find((r) => r.value === t);
    return `
      <div class="relative action-menu ${a}" data-flag-key="${u(e)}">
        <button type="button" aria-label="Update ${u(e)}" aria-expanded="false" class="action-menu-trigger btn btn-secondary gap-2" ${s ? "disabled" : ""}>
          <span class="action-menu-label">${o?.label || "Default"}</span>
          ${m.chevronDown}
        </button>
        <div popover="manual" class="action-menu-dropdown hidden m-0 w-36 border rounded-lg shadow-lg">
          ${x.map((r) => `
            <button type="button" data-value="${r.value}" aria-current="${r.value === t}" class="action-menu-item w-full text-left px-3 py-2 text-sm flex items-center gap-2">
              ${m[r.icon] || ""}
              ${r.label}
            </button>
          `).join("")}
        </div>
      </div>
    `;
  }
  wireActionMenus() {
    this.tableBody?.querySelectorAll(".action-menu").forEach((e) => {
      const t = e.querySelector(".action-menu-trigger"), s = e.querySelector(".action-menu-dropdown"), a = e.querySelectorAll(".action-menu-item"), o = e.dataset.flagKey;
      !t || !s || !o || (t.addEventListener("click", (r) => {
        r.stopPropagation();
        const n = s.classList.contains("hidden");
        if (this.documentClickHandler?.(), !!n) {
          if (t.setAttribute("aria-expanded", "true"), s.classList.remove("hidden"), s.showPopover) {
            s.showPopover();
            const i = t.getBoundingClientRect();
            s.style.left = Math.max(4, i.right - s.offsetWidth) + "px";
            const c = i.bottom + s.offsetHeight + 4 > window.innerHeight;
            s.style.top = (c ? i.top - s.offsetHeight - 4 : i.bottom + 4) + "px";
          }
          s.querySelector('[aria-current="true"]')?.focus({ preventScroll: !0 });
        }
      }), e.addEventListener("keydown", (r) => {
        r.key === "Escape" && (f(s), t.focus());
      }), a.forEach((r) => {
        r.addEventListener("click", async (n) => {
          n.stopPropagation();
          const i = r.dataset.value;
          f(s), await this.updateFlag(o, i);
        });
      }));
    });
  }
};
export {
  M as FeatureFlagsManager,
  B as ScopeSearchBox,
  P as createDefaultScopeConfigs,
  q as createScopeSearchBox
};

//# sourceMappingURL=index.js.map