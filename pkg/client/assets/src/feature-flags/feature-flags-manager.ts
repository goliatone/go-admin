/**
 * Feature Flags Manager
 * Manages feature flag display, filtering, and updates
 */

import type {
  Flag,
  FlagsPayload,
  FeatureFlagsConfig,
  FeatureFlagsSelectors,
  OverrideState,
  ActionMenuOption,
  ToastNotifier,
} from './types.js';
import type { ScopeType, ScopeConfig } from './scope-search/types.js';
import { ScopeSearchBox } from './scope-search/scope-search-box.js';
import { createCrudResolver } from '../searchbox/resolvers/api-resolver.js';
import { UserRenderer } from '../searchbox/renderers/user-renderer.js';
import { EntityRenderer } from '../searchbox/renderers/entity-renderer.js';
import { escapeAttribute, escapeHTML as escapeHtml } from '../shared/html.js';
import { httpRequest, readHTTPError } from '../shared/transport/http-client.js';

const DEFAULT_SELECTORS: FeatureFlagsSelectors = {
  scopeSelect: '#flag-scope',
  scopeIdInput: '#flag-scope-id',
  applyScopeBtn: '#apply-scope',
  refreshBtn: '#refresh-flags',
  searchInput: '#flag-search',
  mutableState: '#mutable-state',
  tableBody: '#flags-table',
  emptyState: '#flags-empty',
};

const ACTION_OPTIONS: ActionMenuOption[] = [
  { value: 'unset', label: 'Default', icon: 'minus' },
  { value: 'enabled', label: 'Enabled', icon: 'check' },
  { value: 'disabled', label: 'Disabled', icon: 'x' },
];

const FLAG_TABLE_COLUMN_COUNT = 6;

function icon(path: string, muted = false): string {
  return `<svg aria-hidden="true" class="w-4 h-4${muted ? ' flag-muted' : ''}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="${path}"/></svg>`;
}

const ICONS: Record<string, string> = {
  check: icon('M5 13l4 4L19 7'),
  x: icon('M6 18L18 6M6 6l12 12'),
  minus: icon('M20 12H4', true),
  chevronDown: icon('M19 9l-7 7-7-7', true),
  chevronRight: icon('M9 5l7 7-7 7', true),
};

function closeMenu(dropdown: HTMLElement): void {
  dropdown.hidePopover?.();
  dropdown.classList.add('hidden');
  dropdown.previousElementSibling?.setAttribute('aria-expanded', 'false');
}

export class FeatureFlagsManager {
  private config: FeatureFlagsConfig;
  private selectors: FeatureFlagsSelectors;
  private toast: ToastNotifier | null;

  private scopeSelect: HTMLSelectElement | null = null;
  private scopeIdInput: HTMLInputElement | null = null;
  private applyScopeBtn: HTMLButtonElement | null = null;
  private refreshBtn: HTMLButtonElement | null = null;
  private searchInput: HTMLInputElement | null = null;
  private mutableStateEl: HTMLElement | null = null;
  private tableBody: HTMLTableSectionElement | null = null;
  private emptyState: HTMLElement | null = null;

  private loadVersion = 0;
  private loadedScope = '';
  private saving = false;
  private allFlags: Flag[] = [];
  private isMutable = false;
  private expandedKeys = new Set<string>();
  private documentClickHandler: (() => void) | null = null;
  private scopeSearchBox: ScopeSearchBox | null = null;

  constructor(
    config: FeatureFlagsConfig,
    selectors: Partial<FeatureFlagsSelectors> = {},
    toast?: ToastNotifier
  ) {
    this.config = config;
    this.selectors = { ...DEFAULT_SELECTORS, ...selectors };
    this.toast = toast || (window as any).toastManager || null;
  }

  /**
   * Initialize the feature flags manager
   */
  init(): void {
    this.cacheElements();
    this.bindEvents();
    this.initScopeSearch();
    const validScope = this.syncFromQuery();
    this.scopeIdInput?.addEventListener('input', () => this.resetResults('Apply scope to view flags.'));
    if (validScope) this.loadFlags();
    else this.resetResults('Invalid scope. Choose a scope and apply it.');
  }

  /**
   * Destroy the manager and clean up event listeners
   */
  destroy(): void {
    if (this.documentClickHandler) {
      document.removeEventListener('click', this.documentClickHandler);
      this.documentClickHandler = null;
    }
    if (this.scopeSearchBox) {
      this.scopeSearchBox.destroy();
      this.scopeSearchBox = null;
    }
  }

  private cacheElements(): void {
    this.scopeSelect = document.querySelector<HTMLSelectElement>(this.selectors.scopeSelect);
    this.scopeIdInput = document.querySelector<HTMLInputElement>(this.selectors.scopeIdInput);
    this.applyScopeBtn = document.querySelector<HTMLButtonElement>(this.selectors.applyScopeBtn);
    this.refreshBtn = document.querySelector<HTMLButtonElement>(this.selectors.refreshBtn);
    this.searchInput = document.querySelector<HTMLInputElement>(this.selectors.searchInput);
    this.mutableStateEl = document.querySelector<HTMLElement>(this.selectors.mutableState);
    this.tableBody = document.querySelector<HTMLTableSectionElement>(this.selectors.tableBody);
    this.emptyState = document.querySelector<HTMLElement>(this.selectors.emptyState);
  }

  private bindEvents(): void {
    this.applyScopeBtn?.addEventListener('click', () => this.loadFlags());
    this.refreshBtn?.addEventListener('click', () => this.loadFlags());
    this.searchInput?.addEventListener('input', () => this.renderFlags(this.allFlags, this.isMutable));

    // Close only this table's menus.
    this.documentClickHandler = () => {
      this.tableBody?.querySelectorAll<HTMLElement>('.action-menu-dropdown').forEach(closeMenu);
    };
    document.addEventListener('click', this.documentClickHandler);
  }

  private initScopeSearch(): void {
    if (!this.scopeSelect || !this.scopeIdInput) return;

    // Build scope configs for tenant, org, user
    const scopeConfigs = this.buildScopeConfigs();

    // Create container for the searchbox dropdown
    const container = this.scopeIdInput.parentElement;
    if (!container) return;

    // Ensure container has relative positioning for dropdown
    container.style.position = 'relative';

    this.scopeSearchBox = new ScopeSearchBox({
      input: this.scopeIdInput,
      scopeSelect: this.scopeSelect,
      container,
      scopeConfigs,
      onSelect: (scope, result) => {
        // When a result is selected, use its ID
        if (this.scopeIdInput) {
          this.scopeIdInput.value = result.id;
          this.resetResults('Apply scope to view flags.');
        }
      },
      onScopeChange: (scope) => {
        // When scope changes, clear the ID and reload
        if (scope === 'system') {
          this.loadFlags();
        } else {
          this.resetResults('Enter a scope ID and apply scope.');
        }
      },
      onClear: () => {
        this.resetResults('Enter a scope ID and apply scope.');
      },
    });

    this.scopeSearchBox.init();
  }

  private buildScopeConfigs(): ScopeConfig[] {
    const basePath = this.config.basePath;

    return [
      {
        scope: 'tenant' as ScopeType,
        resolver: createCrudResolver<Record<string, unknown>>(`${basePath}/crud/tenants`, {
          labelField: (item) => String(item.name || ''),
          descriptionField: (item) => String(item.slug || ''),
          searchParam: 'q',
        }),
        renderer: new EntityRenderer({
          badgeField: 'status',
        }),
        placeholder: 'Search tenants...',
        minChars: 1,
      },
      {
        scope: 'org' as ScopeType,
        resolver: createCrudResolver<Record<string, unknown>>(`${basePath}/crud/organizations`, {
          labelField: (item) => String(item.name || ''),
          searchParam: 'q',
        }),
        renderer: new EntityRenderer({
          badgeField: 'status',
        }),
        placeholder: 'Search organizations...',
        minChars: 1,
      },
      {
        scope: 'user' as ScopeType,
        resolver: createCrudResolver<Record<string, unknown>>(`${basePath}/crud/users`, {
          labelField: (item) => String(item.display_name || item.username || item.email || 'Unknown'),
          descriptionField: (item) => String(item.email || ''),
          searchParam: 'q',
        }),
        renderer: new UserRenderer({
          avatarField: 'avatar',
          emailField: 'email',
          roleField: 'role',
        }),
        placeholder: 'Search users...',
        minChars: 1,
      },
    ];
  }

  private syncFromQuery(): boolean {
    const params = new URLSearchParams(window.location.search);
    const scope = params.get('scope') as ScopeType | null;
    const scopeId = params.get('scope_id');

    if ((scope !== null && !['system', 'tenant', 'org', 'user'].includes(scope)) ||
        (scopeId && (!scope || scope === 'system')) ||
        params.getAll('scope').length > 1 || params.getAll('scope_id').length > 1) return false;
    if (scope && this.scopeSearchBox) {
      this.scopeSearchBox.setScope(scope);
      if (scope !== 'system' && scopeId) {
        this.scopeSearchBox.setScopeId(scopeId);
      }
    } else {
      // Fallback for when scope search isn't enabled
      if (scope && this.scopeSelect) {
        this.scopeSelect.value = scope;
      }
      if (scopeId && this.scopeIdInput) {
        this.scopeIdInput.value = scopeId;
      }
    }
    return true;
  }

  private buildScopeParams(): { scope: string; scopeId: string; params: URLSearchParams } {
    // Use scopeSearchBox if available, otherwise fall back to direct element access
    const scope = this.scopeSearchBox?.getScope() || this.scopeSelect?.value || 'system';
    const scopeId = scope === 'system' ? '' : this.scopeIdInput?.value.trim() || '';
    const params = new URLSearchParams();
    params.set('scope', scope);

    if (scope !== 'system' && scopeId) {
      params.set('scope_id', scopeId);
    }

    return { scope, scopeId, params };
  }

  private resetResults(message: string): void {
    this.loadVersion++;
    this.loadedScope = '';
    this.allFlags = [];
    this.isMutable = false;
    if (this.mutableStateEl) this.mutableStateEl.textContent = '—';
    if (this.tableBody) this.tableBody.innerHTML = '';
    if (this.searchInput) this.searchInput.disabled = true;
    this.emptyState?.classList.add('hidden');
    const count = document.getElementById('flags-count');
    if (count) count.textContent = '';
    const status = document.getElementById('flags-status');
    if (status) {
      status.hidden = !message;
      status.textContent = message;
    }
    const idField = document.getElementById('scope-id-container');
    if (idField) idField.hidden = this.scopeSelect?.value === 'system';
  }

  async loadFlags(): Promise<void> {
    if (this.saving) return;
    const { scope, scopeId, params } = this.buildScopeParams();
    if (scope !== 'system' && !scopeId) {
      this.resetResults('Enter a scope ID and apply scope.');
      return;
    }
    this.resetResults('Loading flags…');
    const version = this.loadVersion;
    const requested = params.toString();
    window.history.replaceState(window.history.state, '', window.location.pathname + '?' + requested + window.location.hash);

    const url = `${this.config.apiPath}?${params.toString()}`;

    try {
      const response = await httpRequest(url, { headers: { Accept: 'application/json' } });

      if (!response.ok) {
        const message = await readHTTPError(response, 'Failed to load flags.', {
          appendStatusToFallback: false,
        });
        if (version !== this.loadVersion) return;
        this.resetResults('Could not load flags. Select Refresh to retry.');
        this.toast?.error(message);
        return;
      }

      const payload: FlagsPayload = await response.json();
      if (version !== this.loadVersion) return;
      if (payload.scope !== scope || (payload.scope_id ?? '') !== scopeId ||
          typeof payload.mutable !== 'boolean' || !Array.isArray(payload.flags) ||
          !payload.flags.every(flag => typeof flag?.key === 'string' && flag.key.trim() && typeof flag.effective === 'boolean') ||
          requested !== this.buildScopeParams().params.toString()) {
        this.resetResults('Invalid flag response. Select Refresh to retry.');
        return;
      }
      this.loadedScope = requested;
      const status = document.getElementById('flags-status');
      if (status) status.hidden = true;
      if (this.searchInput) this.searchInput.disabled = false;
      this.isMutable = payload.mutable;

      if (this.mutableStateEl) {
        this.mutableStateEl.textContent = this.isMutable ? 'Available' : 'Read only';
      }

      this.allFlags = payload.flags;
      this.renderFlags(this.allFlags, this.isMutable);
    } catch (err) {
      if (version !== this.loadVersion) return;
      this.resetResults('Could not load flags. Select Refresh to retry.');
    }
  }

  async updateFlag(key: string, state: OverrideState): Promise<void> {
    if (this.saving || !this.isMutable || !this.allFlags.some(flag => flag.key === key)) return;
    const { scope, scopeId, params } = this.buildScopeParams();
    if (this.loadedScope !== params.toString()) {
      this.resetResults('Apply scope to view flags.');
      return;
    }

    const payload: Record<string, any> = { key, scope };
    if (scopeId) {
      payload.scope_id = scopeId;
    }

    let method = 'POST';
    if (state === 'unset') {
      method = 'DELETE';
    } else {
      payload.enabled = state === 'enabled';
    }

    this.saving = true;
    this.resetResults('Saving flag…');
    const version = this.loadVersion;
    const controls = [this.scopeSelect, this.scopeIdInput, this.applyScopeBtn, this.refreshBtn]
      .filter(control => control && !control.disabled);
    controls.forEach(control => { if (control) control.disabled = true; });
    let failed = false;
    try {
      const response = await httpRequest(this.config.apiPath, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });

      if (!response.ok) {
        failed = true;
        const message = await readHTTPError(response, 'Failed to update flag.', {
          appendStatusToFallback: false,
        });
        this.toast?.error(message);
      } else {
        this.toast?.success('Flag updated.');
      }
    } catch (err) {
      failed = true;
      this.toast?.error('Failed to update flag.');
    } finally {
      this.saving = false;
      controls.forEach(control => { if (control) control.disabled = false; });
    }

    if (version !== this.loadVersion) return;
    if (failed) this.resetResults('Could not update flag. Refresh to check the current value.');
    else await this.loadFlags();
  }

  private renderFlags(flags: Flag[], mutable: boolean): void {
    if (!this.tableBody || !this.emptyState) return;

    this.tableBody.innerHTML = '';

    const searchTerm = (this.searchInput?.value || '').toLowerCase().trim();
    const filtered = searchTerm
      ? flags.filter((f) => f.key && f.key.toLowerCase().includes(searchTerm))
      : flags;

    this.pruneExpandedKeys(flags);
    const count = document.getElementById('flags-count');
    if (count) count.textContent = searchTerm ? filtered.length + ' of ' + flags.length : String(flags.length);

    if (filtered.length === 0) {
      this.emptyState.classList.remove('hidden');
      return;
    }

    this.emptyState.classList.add('hidden');

    filtered.forEach((flag) => {
      const rows = this.createFlagRows(flag, mutable);
      rows.forEach((row) => this.tableBody!.appendChild(row));
    });

    this.wireKeyToggles();
    this.wireActionMenus();
  }

  private createFlagRows(flag: Flag, mutable: boolean): HTMLTableRowElement[] {
    const effective = flag.effective ? 'Enabled' : 'Disabled';
    const effectiveBadge = this.badge(effective, flag.effective ? 'on' : 'off');
    const source = flag.override?.inherited_from === 'system' ? 'System override' : flag.source || 'unknown';
    const defaultValue =
      flag.default && flag.default.set ? (flag.default.value ? 'Enabled' : 'Disabled') : '—';

    const overrideState = this.normalizeOverrideState(flag);
    const overrideValue =
      flag.override && flag.override.value !== undefined
        ? flag.override.value
          ? 'Enabled'
          : 'Disabled'
        : '—';
    const overrideLabel =
      overrideState === 'enabled' || overrideState === 'disabled' ? overrideValue : 'Default';
    const overrideBadge = this.badge(
      overrideLabel,
      overrideState === 'enabled' ? 'on' : overrideState === 'disabled' ? 'off' : 'neutral'
    );

    const currentVal = this.currentOverrideValue(flag);
    const key = flag.key || '';
    const hasDescription = this.hasDescription(flag);
    const isExpanded = hasDescription && this.expandedKeys.has(key);

    const row = document.createElement('tr');
    row.className = 'admin-datagrid__row';
    row.innerHTML = `
      <td class="px-4 py-3 text-sm">
        ${hasDescription ? this.renderKeyToggle(key, isExpanded) : `<div class="font-mono">${escapeHtml(key)}</div>`}
      </td>
      <td class="px-4 py-3 text-sm">${effectiveBadge}</td>
      <td class="px-4 py-3 text-sm flag-muted capitalize">${escapeHtml(source)}</td>
      <td class="px-4 py-3 text-sm flag-muted">${defaultValue}</td>
      <td class="px-4 py-3 text-sm">${overrideBadge}</td>
      <td class="px-4 py-3 text-sm">${this.renderActionMenu(key, currentVal, !mutable)}</td>
    `;

    if (!isExpanded) {
      return [row];
    }

    return [row, this.createDescriptionRow(flag)];
  }

  private renderKeyToggle(key: string, isExpanded: boolean): string {
    const detailId = this.descriptionRowId(key);
    const label = isExpanded ? `Hide description for ${key}` : `Show description for ${key}`;
    return `
      <button
        type="button"
        class="feature-flag-key-toggle inline-flex max-w-full items-center gap-2 rounded text-left font-mono"
        data-flag-key="${escapeAttribute(key)}"
        aria-expanded="${isExpanded ? 'true' : 'false'}"
        aria-controls="${escapeAttribute(detailId)}"
        aria-label="${escapeAttribute(label)}"
      >
        <span aria-hidden="true">${isExpanded ? ICONS.chevronDown : ICONS.chevronRight}</span>
        <span class="break-all">${escapeHtml(key)}</span>
      </button>
    `;
  }

  private createDescriptionRow(flag: Flag): HTMLTableRowElement {
    const key = flag.key || '';
    const row = document.createElement('tr');
    row.id = this.descriptionRowId(key);
    row.className = 'feature-flag-description-row';
    row.dataset.flagDetailKey = key;
    row.innerHTML = `
      <td colspan="${FLAG_TABLE_COLUMN_COUNT}" class="px-4 py-3 text-sm flag-muted">
        <div class="max-w-4xl leading-6 wrap-anywhere">${escapeHtml(String(flag.description || '').trim())}</div>
      </td>
    `;
    return row;
  }

  private hasDescription(flag: Flag): boolean {
    return typeof flag.description === 'string' && flag.description.trim().length > 0;
  }

  private descriptionRowId(key: string): string {
    let hash = 0;
    for (let i = 0; i < key.length; i += 1) {
      hash = (hash * 31 + key.charCodeAt(i)) >>> 0;
    }
    return `feature-flag-description-${hash.toString(36)}`;
  }

  private pruneExpandedKeys(flags: Flag[]): void {
    const availableKeys = new Set(flags.map((flag) => flag.key || '').filter(Boolean));
    this.expandedKeys.forEach((key) => {
      if (!availableKeys.has(key)) {
        this.expandedKeys.delete(key);
      }
    });
  }

  private wireKeyToggles(): void {
    this.tableBody?.querySelectorAll<HTMLButtonElement>('.feature-flag-key-toggle').forEach((button) => {
      button.addEventListener('click', (event) => {
        event.stopPropagation();
        const key = button.dataset.flagKey || '';
        if (!key) return;
        if (this.expandedKeys.has(key)) {
          this.expandedKeys.delete(key);
        } else {
          this.expandedKeys.add(key);
        }
        this.renderFlags(this.allFlags, this.isMutable);
        this.tableBody?.querySelectorAll<HTMLButtonElement>('.feature-flag-key-toggle').forEach((item) => {
          if (item.dataset.flagKey === key) item.focus({ preventScroll: true });
        });
      });
    });
  }

  private badge(label: string, intent: 'on' | 'off' | 'neutral'): string {
    const base = 'status-badge';
    if (intent === 'on') {
      return `<span class="${base} status-active">${escapeHtml(label)}</span>`;
    }
    if (intent === 'off') {
      return `<span class="${base} status-disabled">${escapeHtml(label)}</span>`;
    }
    return `<span class="${base} status-draft">${escapeHtml(label)}</span>`;
  }

  private normalizeOverrideState(flag: Flag): string {
    const state = flag.override?.state ? String(flag.override.state) : 'missing';
    return state.toLowerCase();
  }

  private currentOverrideValue(flag: Flag): OverrideState {
    const state = this.normalizeOverrideState(flag);
    if (state === 'enabled') return 'enabled';
    if (state === 'disabled') return 'disabled';
    return 'unset';
  }

  private renderActionMenu(key: string, currentValue: OverrideState, disabled: boolean): string {
    const disabledClass = disabled ? 'opacity-50 pointer-events-none' : '';
    const currentOption = ACTION_OPTIONS.find((o) => o.value === currentValue);

    return `
      <div class="relative action-menu ${disabledClass}" data-flag-key="${escapeAttribute(key)}">
        <button type="button" aria-label="Update ${escapeAttribute(key)}" aria-expanded="false" class="action-menu-trigger btn btn-secondary gap-2" ${disabled ? 'disabled' : ''}>
          <span class="action-menu-label">${currentOption?.label || 'Default'}</span>
          ${ICONS.chevronDown}
        </button>
        <div popover="manual" class="action-menu-dropdown hidden m-0 w-36 border rounded-lg shadow-lg">
          ${ACTION_OPTIONS.map(
            (opt) => `
            <button type="button" data-value="${opt.value}" aria-current="${opt.value === currentValue}" class="action-menu-item w-full text-left px-3 py-2 text-sm flex items-center gap-2">
              ${ICONS[opt.icon] || ''}
              ${opt.label}
            </button>
          `
          ).join('')}
        </div>
      </div>
    `;
  }

  private wireActionMenus(): void {
    this.tableBody?.querySelectorAll('.action-menu').forEach((menu) => {
      const trigger = menu.querySelector<HTMLButtonElement>('.action-menu-trigger');
      const dropdown = menu.querySelector<HTMLElement>('.action-menu-dropdown');
      const items = menu.querySelectorAll<HTMLButtonElement>('.action-menu-item');
      const key = (menu as HTMLElement).dataset.flagKey;

      if (!trigger || !dropdown || !key) return;

      trigger.addEventListener('click', (e) => {
        e.stopPropagation();
        const opening = dropdown.classList.contains('hidden');
        this.documentClickHandler?.();
        if (!opening) return;
        trigger.setAttribute('aria-expanded', 'true');
        dropdown.classList.remove('hidden');
        // Use the top layer so the scrollable table cannot clip the last row.
        if (dropdown.showPopover) {
          dropdown.showPopover();
          const rect = trigger.getBoundingClientRect();
          dropdown.style.left = Math.max(4, rect.right - dropdown.offsetWidth) + 'px';
          const above = rect.bottom + dropdown.offsetHeight + 4 > window.innerHeight;
          dropdown.style.top = (above ? rect.top - dropdown.offsetHeight - 4 : rect.bottom + 4) + 'px';
        }
        dropdown.querySelector<HTMLButtonElement>('[aria-current="true"]')?.focus({ preventScroll: true });
      });
      menu.addEventListener('keydown', (event) => {
        if ((event as KeyboardEvent).key === 'Escape') {
          closeMenu(dropdown);
          trigger.focus();
        }
      });

      items.forEach((item) => {
        item.addEventListener('click', async (e) => {
          e.stopPropagation();
          const value = item.dataset.value as OverrideState;
          closeMenu(dropdown);
          await this.updateFlag(key, value);
        });
      });
    });
  }
}
