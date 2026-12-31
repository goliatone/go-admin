import { createLogger as b } from "../shared/logger.js";
import { escapeAttribute as v, escapeHTML as o } from "../shared/html.js";
import { httpRequest as E } from "../shared/transport/http-client.js";
import { s as A } from "../chunks/status-vocabulary-BYdivV6D.js";
import { t as C } from "../chunks/sortable.esm-ChQrsKAN.js";
import { n as T, t as N } from "../chunks/application-widgets-ghhHXoXr.js";
var z = class {
  constructor() {
    this.sortableInstances = [];
  }
  enable(t, e) {
    t.querySelectorAll("[data-widgets-grid]").forEach((a) => {
      const i = C.create(a, {
        handle: ".widget-drag-handle",
        draggable: "[data-widget]",
        animation: 150,
        ghostClass: "widget--ghost",
        chosenClass: "widget--chosen",
        dragClass: "widget--drag",
        group: "dashboard-widgets",
        onEnd: () => {
          e();
        }
      });
      this.sortableInstances.push(i);
    });
  }
  disable() {
    this.sortableInstances.forEach((t) => {
      t.destroy();
    }), this.sortableInstances = [];
  }
}, k = class {
  toggleWidth(t, e, a) {
    const i = e === a ? a / 2 : a;
    return this.applyWidth(t, i), i;
  }
  applyWidth(t, e) {
    t.dataset.span = e.toString(), t.style.setProperty("--span", e.toString());
  }
}, j = class {
  toggle(t) {
    const e = t.dataset.hidden !== "true";
    return this.applyVisibility(t, e), e;
  }
  applyVisibility(t, e) {
    e ? (t.dataset.hidden = "true", t.classList.add("is-hidden")) : (delete t.dataset.hidden, t.classList.remove("is-hidden"));
  }
}, D = b("DashboardPersistence"), B = class {
  async save(t, e) {
    const a = await E(t, {
      method: "POST",
      json: e
    });
    if (!a.ok) throw new Error(`Failed to save layout: ${a.statusText}`);
  }
  async load(t) {
    try {
      const e = await fetch(t);
      return e.ok ? await e.json() : null;
    } catch (e) {
      return D.warn("Failed to load layout preferences:", e), null;
    }
  }
}, w = b("WidgetGrid"), L = class {
  constructor(t) {
    this.container = null, this.saveTimer = null, this.statusElement = null, this.panelSchema = null, this.panelTabs = [], this.config = {
      apiEndpoint: t.apiEndpoint,
      preferencesEndpoint: t.preferencesEndpoint || `${t.apiEndpoint}/preferences`,
      areas: t.areas || [],
      defaultSpan: t.defaultSpan ?? 12,
      maxColumns: t.maxColumns ?? 12,
      saveDelay: t.saveDelay ?? 200,
      selectors: {
        areas: "[data-widgets-grid]",
        widgets: "[data-widget]",
        toolbar: "[data-widget-toolbar]",
        hideBtn: '[data-action="toggle-hide"]',
        resizeBtn: '[data-action="toggle-width"]',
        ...t.selectors
      },
      behaviors: t.behaviors || {},
      onSave: t.onSave || (() => {
      }),
      onError: t.onError || ((e) => w.error("WidgetGrid error:", e))
    }, this.behaviors = {
      dragDrop: t.behaviors?.dragDrop || new z(),
      resize: t.behaviors?.resize || new k(),
      visibility: t.behaviors?.visibility || new j(),
      persistence: t.behaviors?.persistence || new B()
    };
  }
  async init(t) {
    if (this.container = document.querySelector("[data-widget-grid]"), this.statusElement = document.getElementById("save-status"), !this.container) throw new Error("Widget grid container not found");
    const e = this.normalizePanelDetailState(t);
    e.schema && (this.panelSchema = e.schema, this.panelTabs = e.schema.tabs || []), this.normalizeRenderedWidgetSpans(), this.attachEventListeners(), this.initializeDragDrop(), e.data && this.validateHydration(e.data);
  }
  validateHydration(t) {
    if (!Array.isArray(t?.areas) || !this.container) return;
    const e = Array.from(this.container.querySelectorAll("[data-widgets-grid][data-area-grid]")).map((r) => r.dataset.areaGrid || r.dataset.areaCode || "").filter((r) => !!r);
    if (e.length === 0) return;
    const a = new Set(t.areas.map((r) => r?.code || r?.area_code || r?.id || "").filter((r) => typeof r == "string" && r.length > 0)), i = e.filter((r) => !a.has(r));
    i.length > 0 && w.warn("Hydration mismatch: rendered area(s) missing from server state", {
      missing: i,
      server: Array.from(a),
      dom: e
    });
  }
  getSchema() {
    return this.panelSchema;
  }
  getTabs() {
    return this.panelTabs;
  }
  normalizePanelDetailState(t) {
    if (!t) return {};
    if (t && typeof t == "object" && "data" in t) {
      const e = t;
      return {
        data: e.data,
        schema: e.schema
      };
    }
    return { data: t };
  }
  initializeDragDrop() {
    this.container && this.behaviors.dragDrop.enable(this.container, () => {
      this.saveLayout();
    });
  }
  normalizeRenderedWidgetSpans() {
    this.container && this.container.querySelectorAll("[data-widget]").forEach((t) => {
      const e = this.normalizeSpan(t.dataset.span);
      t.dataset.span = e.toString(), t.style.setProperty("--span", e.toString());
    });
  }
  normalizeSpan(t) {
    const e = Number.parseInt(String(t ?? ""), 10), a = Math.min(Math.max(this.config.defaultSpan, 1), this.config.maxColumns);
    return !Number.isFinite(e) || e < 1 || e > this.config.maxColumns ? a : e;
  }
  attachEventListeners() {
    this.container && (this.container.addEventListener("click", (t) => {
      const e = t.target.closest(this.config.selectors.hideBtn);
      if (e) {
        const a = e.closest("[data-widget]");
        a && (this.behaviors.visibility.toggle(a), this.saveLayout());
      }
    }), this.container.addEventListener("click", (t) => {
      const e = t.target.closest(this.config.selectors.resizeBtn);
      if (e) {
        const a = e.closest("[data-widget]");
        if (a) {
          const i = this.normalizeSpan(a.dataset.span), r = this.behaviors.resize.toggleWidth(a, i, this.config.maxColumns) === this.config.maxColumns ? "Half Width" : "Full Width", n = Array.from(e.childNodes).find((s) => s.nodeType === Node.TEXT_NODE);
          n && (n.textContent = r), this.saveLayout();
        }
      }
    }), this.container.querySelectorAll(this.config.selectors.resizeBtn).forEach((t) => {
      const e = t.closest("[data-widget]");
      if (e) {
        const a = this.normalizeSpan(e.dataset.span) === this.config.maxColumns ? "Half Width" : "Full Width", i = Array.from(t.childNodes).find((r) => r.nodeType === Node.TEXT_NODE);
        i && (i.textContent = a);
      }
    }));
  }
  saveLayout() {
    this.saveTimer !== null && clearTimeout(this.saveTimer), this.updateStatus("Saving layout…"), this.saveTimer = window.setTimeout(async () => {
      try {
        const t = this.serializeLayout();
        await this.behaviors.persistence.save(this.config.preferencesEndpoint, t), this.updateStatus("Layout saved"), this.config.onSave(t);
      } catch (t) {
        this.updateStatus("Save failed"), this.config.onError(t);
      }
    }, this.config.saveDelay);
  }
  serializeLayout() {
    const t = {
      area_order: {},
      hidden_widget_ids: [],
      layout_rows: {}
    };
    if (!this.container) return t;
    this.container.querySelectorAll(this.config.selectors.areas).forEach((a) => {
      const i = a.dataset.areaGrid || a.dataset.areaCode;
      if (!i) return;
      const r = Array.from(a.querySelectorAll('[data-widget]:not([data-hidden="true"])'));
      t.area_order[i] = r.map((n) => n.dataset.widget), t.layout_rows[i] = this.serializeRows(r);
    });
    const e = this.container.querySelectorAll('[data-widget][data-hidden="true"]');
    return t.hidden_widget_ids = Array.from(e).map((a) => a.dataset.widget), t;
  }
  serializeRows(t) {
    const e = [];
    let a = [], i = 0;
    return t.forEach((r) => {
      const n = r.dataset.widget, s = this.normalizeSpan(r.dataset.span);
      i + s > this.config.maxColumns && i > 0 && (e.push({ widgets: a }), a = [], i = 0), a.push({
        id: n,
        width: s
      }), i += s, i >= this.config.maxColumns && (e.push({ widgets: a }), a = [], i = 0);
    }), a.length > 0 && e.push({ widgets: a }), e;
  }
  updateStatus(t) {
    this.statusElement && (this.statusElement.textContent = t);
  }
  destroy() {
    this.saveTimer !== null && clearTimeout(this.saveTimer), this.behaviors.dragDrop.disable();
  }
}, O = {
  "admin.widget.user_stats": "User Statistics",
  "admin.widget.activity_feed": "Recent Activity",
  "admin.widget.quick_actions": "Quick Actions",
  "admin.widget.notifications": "Notifications",
  "admin.widget.settings_overview": "Settings Overview",
  "admin.widget.translation_progress": "Translation Progress",
  "admin.widget.content_stats": "Content Stats",
  "admin.widget.storage_stats": "Storage Stats",
  "admin.widget.system_health": "System Health",
  "admin.widget.bar_chart": "Bar Chart",
  "admin.widget.line_chart": "Line Chart",
  "admin.widget.pie_chart": "Pie Chart",
  "admin.widget.gauge_chart": "Gauge",
  "admin.widget.scatter_chart": "Scatter Chart"
}, W = /* @__PURE__ */ new Set([
  "admin.widget.bar_chart",
  "admin.widget.line_chart",
  "admin.widget.pie_chart",
  "admin.widget.gauge_chart",
  "admin.widget.scatter_chart"
]);
function I(t) {
  return JSON.stringify(t).replace(/</g, "\\u003c").replace(/>/g, "\\u003e").replace(/&/g, "\\u0026");
}
var R = class {
  constructor(t) {
    this.activityActionLabels = t.activityActionLabels || {};
  }
  render(t, e, a = !1) {
    const i = e === "admin.dashboard.main" || e === "admin.dashboard.footer", r = this.normalizeSpan(t.metadata?.layout?.width ?? t.span), n = t.hidden || !1, s = t.data?.title || t.config?.title || T(t.definition, t) || this.getTitle(t.definition), l = t.id || t.definition || `widget-${Math.random().toString(36).substr(2, 9)}`, d = this.renderContent(t);
    let c = '<div class="widget__toolbar">';
    return c += '<button type="button" class="hide-widget">Toggle Hide</button>', i ? c += '<button type="button" class="resize-widget">Half Width</button>' : c += '<button type="button" class="resize-widget" disabled title="Resize only available in Main or Operations">Half Width</button>', c += "</div>", `
      <article class="widget"
               data-widget="${v(l)}"
               data-span="${r}"
               data-area-code="${v(e)}"
               data-resizable="${i}"
               ${n ? 'data-hidden="true"' : ""}
               style="--span: ${r}">
        ${a ? "" : c}
        <div class="widget__header mb-4">
          ${a ? "" : `
      <button type="button" class="widget-drag-handle" title="Drag to reorder" aria-label="Drag to reorder widget">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8h16M4 16h16"></path>
        </svg>
      </button>
    `}
          <h3 class="text-lg font-semibold text-gray-900">${o(s)}</h3>
        </div>
        <div class="widget__content">
          ${d}
        </div>
      </article>
    `;
  }
  renderContent(t) {
    const e = t.definition || "", a = t.data || {}, i = t.config || {}, r = N(e);
    if (r) return r.render(t);
    if ([
      "admin.widget.notifications",
      "admin.widget.activity_feed",
      "admin.widget.user_stats"
    ].includes(e) && Object.keys(a).length === 0) return '<p role="status">Widget unavailable. Reload to try again.</p>';
    if (e === "admin.widget.user_stats") {
      const n = a.metric && a.value != null ? { [String(a.title || a.metric)]: a.value } : {
        Total: a.total ?? 0,
        Active: a.active ?? 0,
        "New Today": a.new_today ?? 0
      };
      return a.trend && (n.Trend = a.trend), `
        <div class="metrics">
          ${Object.entries(n).map(([s, l]) => `
            <div class="metric">
              <small>${o(s)}</small>
              <span>${o(this.formatNumber(l))}</span>
            </div>
          `).join("")}
        </div>
      `;
    }
    if (e === "admin.widget.user_profile_overview") {
      const n = a.values || {}, s = Object.entries(n);
      return s.length === 0 ? '<p class="text-gray-500">No profile data to display</p>' : `
        <dl class="space-y-2">
          ${s.map(([l, d]) => `
            <div class="flex items-start justify-between gap-4">
              <dt class="text-sm text-gray-600">${o(l)}</dt>
              <dd class="text-sm font-semibold text-gray-900">${o(d ?? "—")}</dd>
            </div>
          `).join("")}
        </dl>
      `;
    }
    if (e === "admin.widget.settings_overview") {
      const n = a.values || {}, s = Object.entries(n);
      return s.length === 0 ? '<p class="text-gray-500">No settings to display</p>' : `
        <dl class="space-y-2">
          ${s.map(([l, d]) => {
        const c = typeof d == "object" && d !== null ? d.value ?? d : d;
        return `
              <div class="flex items-start justify-between gap-4">
                <dt class="text-sm text-gray-600">${o(l)}</dt>
                <dd class="text-sm font-semibold text-gray-900">${o(c ?? "—")}</dd>
              </div>
            `;
      }).join("")}
        </dl>
      `;
    }
    if (e === "admin.widget.activity_feed") {
      const n = a.entries || [];
      return n.length === 0 ? '<p class="text-gray-500">No recent activity</p>' : `
        <ul class="space-y-3">
          ${n.map((s) => {
        const l = String(s?.actor || s?.metadata?.actor || "system").trim() || "system", d = String(s?.action || "").trim(), c = this.activityActionLabels?.[d] || d || "updated", u = String(s?.object || "").trim();
        return `
            <li class="py-3 border-b border-gray-100 last:border-b-0">
              <div class="font-semibold text-gray-900 text-sm">${o(l)}</div>
              <div class="text-gray-600 text-sm mt-1">${o(c)}${u ? ` ${o(u)}` : ""}</div>
            </li>
          `;
      }).join("")}
        </ul>
      `;
    }
    if (e === "admin.widget.quick_actions") {
      const n = a.actions || [];
      return n.length === 0 ? '<p class="text-gray-500">No quick actions configured</p>' : `
        <div class="space-y-2">
          ${n.map((s) => `
            <a class="block p-3 border border-gray-200 rounded-lg hover:border-blue-200 hover:bg-blue-50/50 transition" href="${v(s.url || "#")}" target="_blank" rel="noreferrer">
              <div class="flex items-center justify-between gap-2">
                <div class="font-semibold text-gray-900 text-sm">${o(s.label || "Action")}</div>
                ${s.method ? `<span class="text-xs px-2 py-1 bg-blue-100 text-blue-700 rounded">${o(s.method)}</span>` : ""}
              </div>
              ${s.description ? `<div class="text-gray-600 text-sm mt-1">${o(s.description)}</div>` : ""}
            </a>
          `).join("")}
        </div>
      `;
    }
    if (e === "admin.widget.chart_sample")
      return a.disabled ? '<p class="text-gray-500 text-sm italic">This legacy chart widget has been disabled.</p>' : '<p class="text-gray-500 text-sm italic">Legacy chart widgets are not supported in the canonical dashboard contract.</p>';
    if (e === "admin.widget.system_health") return `
        <div class="space-y-2 text-sm">
          <div class="flex justify-between">
            <span class="text-gray-600">Status:</span>
            <span class="font-semibold text-green-600">${o(a.status || "unknown")}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-600">Uptime:</span>
            <span class="font-semibold">${o(a.uptime || "N/A")}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-600">API Latency:</span>
            <span class="font-semibold">${o(a.api_latency || "N/A")}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-600">Database:</span>
            <span class="font-semibold ${a.db_status === "connected" ? "text-green-600" : "text-red-600"}">${o(a.db_status || "unknown")}</span>
          </div>
        </div>
      `;
    if (e === "admin.widget.content_stats") return `
        <div class="metrics">
          <div class="metric">
            <small>Published</small>
            <span>${o(this.formatNumber(a.published || 0))}</span>
          </div>
          <div class="metric">
            <small>Draft</small>
            <span>${o(this.formatNumber(a.draft || 0))}</span>
          </div>
          <div class="metric">
            <small>Scheduled</small>
            <span>${o(this.formatNumber(a.scheduled || 0))}</span>
          </div>
        </div>
      `;
    if (e === "admin.widget.storage_stats") return `
        <div class="metrics">
          <div class="metric">
            <small>Used</small>
            <span>${o(a.used || "0 GB")}</span>
          </div>
          <div class="metric">
            <small>Total</small>
            <span>${o(a.total || "0 GB")}</span>
          </div>
          <div class="metric">
            <small>Usage</small>
            <span>${o(a.percentage || "0%")}</span>
          </div>
        </div>
      `;
    if (e === "admin.widget.notifications") {
      const n = a.notifications || [];
      return n.length === 0 ? '<p class="text-gray-500">No notifications</p>' : `
        <ul class="space-y-3">
          ${n.slice(0, 5).map((s) => `
            <li class="py-3 border-b border-gray-100 last:border-b-0">
              <div class="flex items-start justify-between gap-3">
                <div>
                  <div class="font-semibold text-gray-900 text-sm">${o(s.title)}</div>
                  <div class="text-gray-600 text-sm mt-1">${o(s.message)}</div>
                </div>
                <span class="px-2 py-1 text-xs font-semibold ${s.read ? "text-gray-600 bg-gray-100" : "text-white bg-blue-500"} rounded-full whitespace-nowrap">
                  ${s.read ? "Read" : "New"}
                </span>
              </div>
            </li>
          `).join("")}
        </ul>
      `;
    }
    if (e === "admin.widget.translation_progress") {
      const n = a.summary || {}, s = a.status_counts || {}, l = a.locale_counts || {}, d = Array.isArray(a.links) ? a.links : [], c = Number(n.overdue || 0), u = a.updated_at ? String(a.updated_at) : "", h = (g, p) => A(String(g || ""), { count: this.formatNumber(p) });
      return `
        <div class="grid grid-cols-3 gap-3 mb-4">
          <div class="bg-gray-50 rounded-lg p-3 text-center">
            <div class="text-2xl font-bold text-gray-900">${o(this.formatNumber(n.total || 0))}</div>
            <div class="text-xs text-gray-500 uppercase tracking-wide">Total</div>
          </div>
          <div class="bg-blue-50 rounded-lg p-3 text-center">
            <div class="text-2xl font-bold text-blue-700">${o(this.formatNumber(n.active || 0))}</div>
            <div class="text-xs text-blue-600 uppercase tracking-wide">Active</div>
          </div>
          <div class="bg-purple-50 rounded-lg p-3 text-center">
            <div class="text-2xl font-bold text-purple-700">${o(this.formatNumber(n.review || 0))}</div>
            <div class="text-xs text-purple-600 uppercase tracking-wide">Review</div>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3 mb-4">
          <div class="${c > 0 ? "bg-red-50" : "bg-gray-50"} rounded-lg p-2 text-center">
            <div class="text-lg font-bold ${c > 0 ? "text-red-700" : "text-gray-600"}">
              ${o(this.formatNumber(c))}
            </div>
            <div class="text-xs ${c > 0 ? "text-red-600" : "text-gray-500"} uppercase tracking-wide">Overdue</div>
          </div>
          <div class="bg-green-50 rounded-lg p-2 text-center">
            <div class="text-lg font-bold text-green-700">${o(this.formatNumber(n.approved || 0))}</div>
            <div class="text-xs text-green-600 uppercase tracking-wide">Approved</div>
          </div>
        </div>

        ${Object.keys(s).length > 0 ? `
          <div class="mb-4 pt-3 border-t border-gray-100">
            <div class="text-xs text-gray-500 uppercase tracking-wide mb-2">By Status</div>
            <div class="flex flex-wrap gap-2">
              ${Object.entries(s).map(([g, p]) => h(g, p)).join("")}
            </div>
          </div>
        ` : ""}

        ${Object.keys(l).length > 0 ? `
          <div class="mb-4 pt-3 border-t border-gray-100">
            <div class="text-xs text-gray-500 uppercase tracking-wide mb-2">By Language</div>
            <div class="flex flex-wrap gap-2">
              ${Object.entries(l).map(([g, p]) => `
                <span class="inline-flex items-center gap-1 px-2 py-1 rounded text-xs font-medium bg-indigo-50 text-indigo-700">
                  <span class="uppercase font-semibold">${o(g)}</span>
                  <span class="text-indigo-500">${o(this.formatNumber(p))}</span>
                </span>
              `).join("")}
            </div>
          </div>
        ` : ""}

        ${d.length > 0 ? `
          <div class="pt-3 border-t border-gray-100">
            <div class="text-xs text-gray-500 uppercase tracking-wide mb-2">Quick Access</div>
            <div class="flex flex-wrap gap-2">
              ${d.map((g) => `
                <a href="${v(g.url || "#")}"
                   class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md text-xs font-medium bg-gray-100 text-gray-700 hover:bg-gray-200 hover:text-gray-900 transition-colors">
                  ${o(g.label || "Open")}
                  <svg class="w-3 h-3 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/>
                  </svg>
                </a>
              `).join("")}
            </div>
          </div>
        ` : ""}

        ${u ? `
          <div class="mt-4 pt-2 border-t border-gray-100 text-xs text-gray-400 text-center">
            Updated <time data-relative-time="${v(u)}">${o(u)}</time>
          </div>
        ` : ""}
      `;
    }
    if (W.has(e)) {
      const n = a.subtitle || i.subtitle || "", s = String(a.theme || "westeros"), l = String(a.chart_assets_host || "/dashboard/assets/echarts/"), d = a.chart_options ? I(a.chart_options) : "", c = v(`chart-${t.id || t.definition || Math.random().toString(36).slice(2, 10)}`);
      return `
        <div>
          ${n ? `<p class="text-sm text-gray-500 mb-3">${o(n)}</p>` : ""}
          ${d ? `
            <div class="chart-container" data-echart-widget data-chart-id="${c}" data-chart-theme="${v(s)}" data-chart-assets-host="${v(l)}">
              <div id="${c}" class="w-full" style="height: 360px;"></div>
              <script type="application/json" data-chart-options>${d}<\/script>
            </div>
          ` : '<p class="text-sm text-gray-500 italic">Chart configuration unavailable.</p>'}
          ${a.footer_note ? `<p class="text-xs text-gray-500 mt-2">${o(a.footer_note)}</p>` : ""}
        </div>
      `;
    }
    return `<pre class="text-xs text-gray-600 overflow-auto">${o(JSON.stringify(a, null, 2))}</pre>`;
  }
  getTitle(t) {
    return O[t] || t;
  }
  formatNumber(t) {
    return typeof t == "number" ? t.toLocaleString() : String(t);
  }
  normalizeSpan(t) {
    const e = Number.parseInt(String(t ?? ""), 10);
    return !Number.isFinite(e) || e < 1 || e > 12 ? 12 : e;
  }
}, m = b("AdminDashboard"), f = /* @__PURE__ */ new Map(), x = /* @__PURE__ */ new WeakMap();
async function q(t) {
  const e = new R(t), a = t.apiBasePath ? `${t.apiBasePath}/dashboard` : `${t.basePath}/api/dashboard`, i = document.getElementById("dashboard-export");
  i && i.addEventListener("click", () => window.open(a));
  const r = document.querySelector("[data-widget-grid]");
  if (!r) return;
  const n = !!document.querySelector("[data-dashboard-readonly]"), s = document.createElement("div");
  s.className = "mb-4", r.prepend(s);
  const l = r.querySelector(".dashboard-grid"), d = document.getElementById("save-status");
  async function c() {
    s.setAttribute("role", "status"), s.textContent = "Loading dashboard…", l && (l.hidden = !0), d && (d.hidden = !0);
    try {
      const u = await fetch(`${a}?view=widgets`);
      if (!u.ok) throw new Error(`Dashboard request failed (${u.status})`);
      const h = await u.json();
      if (!Array.isArray(h?.widgets) || h.widgets.some((p) => !p || typeof p.definition != "string")) throw new Error("Invalid dashboard response");
      if (!h.widgets.length) {
        s.textContent = "No widgets to display.";
        return;
      }
      const g = P(h.widgets);
      for (const p of Array.from(r.querySelectorAll("[data-area-grid]"))) {
        const y = p.dataset.areaGrid || "";
        p.innerHTML = (g[y] || []).map((_) => e.render(_, y, n)).join("");
      }
    } catch (u) {
      m.error("Dashboard load failed", u), s.setAttribute("role", "alert"), s.textContent = "Could not load the dashboard. ";
      const h = document.createElement("button");
      h.type = "button", h.className = "btn btn-secondary", h.textContent = "Retry", h.addEventListener("click", () => {
        c();
      }, { once: !0 }), s.append(h);
      return;
    }
    s.remove(), l && (l.hidden = !1), d && (d.hidden = n), n || await H(a), await V();
  }
  await c();
}
async function H(t) {
  await new L({
    apiEndpoint: t,
    preferencesEndpoint: `${t}/preferences`,
    areas: [
      "admin.dashboard.main",
      "admin.dashboard.sidebar",
      "admin.dashboard.footer"
    ],
    selectors: {
      hideBtn: ".hide-widget",
      resizeBtn: ".resize-widget"
    },
    onSave: (e) => {
      m.debug("Layout saved:", e);
    },
    onError: (e) => {
      m.error("Widget grid error:", e);
      const a = document.getElementById("save-status");
      a && (a.textContent = "Failed to save layout");
    }
  }).init();
}
function P(t) {
  return t.reduce((e, a) => {
    const i = a.area || "admin.dashboard.main";
    return e[i] || (e[i] = []), e[i].push(a), e;
  }, /* @__PURE__ */ Object.create(null));
}
function S(t) {
  const e = (t || "").trim();
  return e ? e.endsWith("/") ? e : `${e}/` : "/dashboard/assets/echarts/";
}
function $(t) {
  if (!t) return Promise.resolve();
  if (f.has(t)) return f.get(t);
  if (Array.from(document.scripts).find((a) => a.getAttribute("src") === t)) {
    const a = Promise.resolve();
    return f.set(t, a), a;
  }
  const e = new Promise((a, i) => {
    const r = document.createElement("script");
    r.src = t, r.async = !0, r.onload = () => a(), r.onerror = () => {
      f.delete(t), r.remove(), i(/* @__PURE__ */ new Error(`Failed to load chart asset: ${t}`));
    }, document.head.appendChild(r);
  });
  return f.set(t, e), e;
}
var M = /* @__PURE__ */ new Set([
  "default",
  "light",
  "dark"
]);
function F(t, e) {
  const a = (t || "").trim();
  return !a || M.has(a) ? "" : `${S(e)}themes/${a}.js`;
}
async function G(t, e) {
  const a = S(e);
  if (!window.echarts) {
    const i = document.querySelector('meta[name="admin-echarts-src"]')?.content.trim();
    await $(i || `${a}echarts.min.js`);
  }
  await $(F(t, a));
}
function U(t) {
  const e = t.querySelector("script[data-chart-options]");
  if (!e?.textContent) return null;
  try {
    return JSON.parse(e.textContent);
  } catch (a) {
    return m.error("[admin-dashboard] Failed to parse chart options", a), null;
  }
}
function J(t) {
  const e = (t.dataset.chartId || "").trim(), a = (t.dataset.chartTheme || "westeros").trim(), i = U(t), r = e ? document.getElementById(e) : null, n = window.echarts;
  if (!r || !i || !n) return;
  const s = n.getInstanceByDom(r) || n.init(r, a, { renderer: "canvas" });
  if (s.setOption(i, !0), !x.has(t) && window.ResizeObserver) {
    const l = new ResizeObserver(() => {
      try {
        s.resize();
      } catch (d) {
        m.warn("[admin-dashboard] Chart resize failed", d);
      }
    });
    l.observe(r), x.set(t, l);
  }
}
async function V() {
  const t = Array.from(document.querySelectorAll("[data-echart-widget]"));
  for (const e of t) {
    const a = (e.dataset.chartTheme || "westeros").trim(), i = e.dataset.chartAssetsHost || "";
    try {
      await G(a, i), J(e);
    } catch (r) {
      m.error("[admin-dashboard] Failed to hydrate chart widget", r);
    }
  }
}
function et() {
  const t = document.getElementById("admin-dashboard-config");
  if (!t?.textContent) {
    m.error("[admin-dashboard] Missing #admin-dashboard-config element");
    return;
  }
  try {
    q(JSON.parse(t.textContent)).catch((e) => {
      m.error("[admin-dashboard] Failed to initialize:", e);
    });
  } catch (e) {
    m.error("[admin-dashboard] Invalid config JSON:", e);
  }
}
export {
  z as DefaultDragDropBehavior,
  B as DefaultPersistenceBehavior,
  k as DefaultResizeBehavior,
  j as DefaultVisibilityBehavior,
  L as WidgetGrid,
  R as WidgetRenderer,
  et as bootstrapAdminDashboard,
  F as echartsThemeScriptURL,
  V as hydrateCharts,
  q as initAdminDashboard,
  U as parseChartOptions
};

//# sourceMappingURL=index.js.map