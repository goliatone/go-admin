/**
 * Admin Dashboard - Client-side initialization and rendering
 */

import { createLogger } from '../shared/logger.js';

import { WidgetGrid } from './widget-grid.js';
import { WidgetRenderer } from './widget-renderer.js';
import type { Widget, AdminDashboardConfig, DashboardResponse } from './types.js';

const logger = createLogger("AdminDashboard");

const chartScriptCache = new Map<string, Promise<void>>();
const chartResizeObservers = new WeakMap<HTMLElement, ResizeObserver>();

/**
 * Initialize the admin dashboard
 */
export async function initAdminDashboard(config: AdminDashboardConfig): Promise<void> {
  const renderer = new WidgetRenderer(config);
  const dashboardApi = config.apiBasePath
    ? `${config.apiBasePath}/dashboard`
    : `${config.basePath}/api/dashboard`;

  // Setup export button
  const exportBtn = document.getElementById('dashboard-export');
  if (exportBtn) {
    exportBtn.addEventListener('click', () => window.open(dashboardApi));
  }

  const root = document.querySelector<HTMLElement>('[data-widget-grid]');
  if (!root) return;
  const readOnly = !!document.querySelector('[data-dashboard-readonly]');
  const status = document.createElement('div');
  status.className = 'mb-4';
  root.prepend(status);
  const areas = root.querySelector<HTMLElement>('.dashboard-grid');
  const hint = document.getElementById('save-status');

  async function load(): Promise<void> {
    status.setAttribute('role', 'status');
    status.textContent = 'Loading dashboard…';
    if (areas) areas.hidden = true;
    if (hint) hint.hidden = true;
    try {
      const response = await fetch(`${dashboardApi}?view=widgets`);
      if (!response.ok) throw new Error(`Dashboard request failed (${response.status})`);
      const data: DashboardResponse = await response.json();
      if (!Array.isArray(data?.widgets) || data.widgets.some(w => !w || typeof w.definition !== 'string')) {
        throw new Error('Invalid dashboard response');
      }
      if (!data.widgets.length) {
        status.textContent = 'No widgets to display.';
        return;
      }
      const byArea = groupWidgetsByArea(data.widgets);
      for (const container of Array.from(root!.querySelectorAll<HTMLElement>('[data-area-grid]'))) {
        const area = container.dataset.areaGrid || '';
        container.innerHTML = (byArea[area] || []).map(w => renderer.render(w, area, readOnly)).join('');
      }
    } catch (error) {
      logger.error('Dashboard load failed', error);
      status.setAttribute('role', 'alert');
      status.textContent = 'Could not load the dashboard. ';
      const retry = document.createElement('button');
      retry.type = 'button';
      retry.className = 'btn btn-secondary';
      retry.textContent = 'Retry';
      retry.addEventListener('click', () => void load(), { once: true });
      status.append(retry);
      return;
    }
    status.remove();
    if (areas) areas.hidden = false;
    if (hint) hint.hidden = readOnly;
    if (!readOnly) await initGrid(dashboardApi);
    await hydrateCharts();
  }
  await load();
}

async function initGrid(dashboardApi: string): Promise<void> {
  // Initialize widget grid with drag & drop
  const grid = new WidgetGrid({
    apiEndpoint: dashboardApi,
    preferencesEndpoint: `${dashboardApi}/preferences`,
    areas: ['admin.dashboard.main', 'admin.dashboard.sidebar', 'admin.dashboard.footer'],
    selectors: {
      hideBtn: '.hide-widget',
      resizeBtn: '.resize-widget',
    },
    onSave: (layout) => {
      logger.debug('Layout saved:', layout);
    },
    onError: (error) => {
      logger.error('Widget grid error:', error);
      const statusEl = document.getElementById('save-status');
      if (statusEl) {
        statusEl.textContent = 'Failed to save layout';
      }
    },
  });

  await grid.init();
}

/**
 * Group widgets by their area code
 */
function groupWidgetsByArea(widgets: Widget[]): Record<string, Widget[]> {
  return widgets.reduce((acc, widget) => {
    const area = widget.area || 'admin.dashboard.main';
    if (!acc[area]) {
      acc[area] = [];
    }
    acc[area].push(widget);
    return acc;
  }, Object.create(null) as Record<string, Widget[]>);
}

function normalizeChartAssetsHost(rawHost: string): string {
  const trimmed = (rawHost || '').trim();
  if (!trimmed) {
    return '/dashboard/assets/echarts/';
  }
  return trimmed.endsWith('/') ? trimmed : `${trimmed}/`;
}

function ensureScript(src: string): Promise<void> {
  if (!src) {
    return Promise.resolve();
  }
  if (chartScriptCache.has(src)) {
    return chartScriptCache.get(src)!;
  }
  const existing = Array.from(document.scripts).find(script => script.getAttribute('src') === src);
  if (existing) {
    const done = Promise.resolve();
    chartScriptCache.set(src, done);
    return done;
  }
  const pending = new Promise<void>((resolve, reject) => {
    const script = document.createElement('script');
    script.src = src;
    script.async = true;
    script.onload = () => resolve();
    script.onerror = () => {
      chartScriptCache.delete(src);
      script.remove();
      reject(new Error(`Failed to load chart asset: ${src}`));
    };
    document.head.appendChild(script);
  });
  chartScriptCache.set(src, pending);
  return pending;
}

/**
 * Chart themes the ECharts runtime registers itself: ECharts 5 ships `light`
 * and `dark`, ECharts 6 ships `default` and `dark`. No theme script exists for
 * them under the chart assets host, so requesting one 404s and aborts
 * hydration.
 */
const RUNTIME_ECHARTS_THEMES = new Set(['default', 'light', 'dark']);

/**
 * Resolve the script that registers a named chart theme, or '' when the theme
 * is empty or provided by the ECharts runtime.
 */
export function echartsThemeScriptURL(theme: string, assetsHost: string): string {
  const name = (theme || '').trim();
  if (!name || RUNTIME_ECHARTS_THEMES.has(name)) {
    return '';
  }
  return `${normalizeChartAssetsHost(assetsHost)}themes/${name}.js`;
}

async function ensureEChartsAssets(theme: string, assetsHost: string): Promise<void> {
  const host = normalizeChartAssetsHost(assetsHost);
  if (!(window as any).echarts) {
    const configured = document.querySelector<HTMLMetaElement>('meta[name="admin-echarts-src"]')?.content.trim();
    await ensureScript(configured || `${host}echarts.min.js`);
  }
  await ensureScript(echartsThemeScriptURL(theme, host));
}

/**
 * Parse the chart options embedded in a chart container's JSON script element
 */
export function parseChartOptions(container: HTMLElement): Record<string, any> | null {
  const payloadEl = container.querySelector('script[data-chart-options]');
  if (!payloadEl?.textContent) {
    return null;
  }
  try {
    return JSON.parse(payloadEl.textContent);
  } catch (error) {
    logger.error('[admin-dashboard] Failed to parse chart options', error);
    return null;
  }
}

function mountChart(container: HTMLElement): void {
  const targetId = (container.dataset.chartId || '').trim();
  const theme = (container.dataset.chartTheme || 'westeros').trim();
  const options = parseChartOptions(container);
  const target = targetId ? document.getElementById(targetId) : null;
  const echarts = (window as any).echarts;
  if (!target || !options || !echarts) {
    return;
  }

  const chart = echarts.getInstanceByDom(target) || echarts.init(target, theme, { renderer: 'canvas' });
  chart.setOption(options, true);

  if (!chartResizeObservers.has(container) && window.ResizeObserver) {
    const observer = new ResizeObserver(() => {
      try {
        chart.resize();
      } catch (resizeError) {
        logger.warn('[admin-dashboard] Chart resize failed', resizeError);
      }
    });
    observer.observe(target);
    chartResizeObservers.set(container, observer);
  }
}

export async function hydrateCharts(): Promise<void> {
  const containers = Array.from(document.querySelectorAll<HTMLElement>('[data-echart-widget]'));
  for (const container of containers) {
    const theme = (container.dataset.chartTheme || 'westeros').trim();
    const assetsHost = container.dataset.chartAssetsHost || '';
    try {
      await ensureEChartsAssets(theme, assetsHost);
      mountChart(container);
    } catch (error) {
      logger.error('[admin-dashboard] Failed to hydrate chart widget', error);
    }
  }
}

/**
 * Bootstrap dashboard from JSON config embedded in page
 */
export function bootstrapAdminDashboard(): void {
  const configEl = document.getElementById('admin-dashboard-config');
  if (!configEl?.textContent) {
    logger.error('[admin-dashboard] Missing #admin-dashboard-config element');
    return;
  }

  try {
    const config: AdminDashboardConfig = JSON.parse(configEl.textContent);
    initAdminDashboard(config).catch(err => {
      logger.error('[admin-dashboard] Failed to initialize:', err);
    });
  } catch (err) {
    logger.error('[admin-dashboard] Invalid config JSON:', err);
  }
}
