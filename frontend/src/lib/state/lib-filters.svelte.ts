import { goto } from "$app/navigation";
import { page, type ReadonlyURLSearchParams } from "$app/state";
import { untrack } from "svelte";

export type ModFilter = "all" | "enabled" | "disabled";
export type SidebarTab = "all" | "with-mods";

const MOD_FILTERS = ["all", "enabled", "disabled"] as const;
const SIDEBAR_TABS = ["all", "with-mods"] as const;
const STORAGE_KEY = "page-filters";
const PARAM_KEYS = ["filter", "q", "tab", "sq", "item"] as const;

type Stored = Partial<{
  filter: string;
  q: string;
  tab: string;
  sq: string;
  item: string;
}>;

function pick<T extends string>(
  value: string | null | undefined,
  allowed: readonly T[],
  fallback: T,
): T {
  return allowed.includes(value as T) ? (value as T) : fallback;
}

function readStored(): Stored {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    const parsed = raw ? JSON.parse(raw) : {};
    return parsed && typeof parsed === "object" ? parsed : {};
  } catch {
    return {};
  }
}

function writeStored(value: Stored) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(value));
  } catch {
    // storage full or blocked; ignore
  }
}

const hasFilterParams = (params: ReadonlyURLSearchParams) =>
  PARAM_KEYS.some((k) => params.has(k));

export class PageFilters {
  modFilter = $state<ModFilter>("all");
  modSearch = $state("");
  sidebarTab = $state<SidebarTab>("all");
  sidebarSearch = $state("");
  selectedItemId = $state<string | undefined>(undefined);

  constructor() {
    const params = page.url.searchParams;

    // Initial load: URL params if present, otherwise localStorage.
    if (hasFilterParams(params)) {
      this.#applyParams(params);
    } else {
      this.#applyStored(readStored());
    }

    // URL -> state. Runs whenever page.url changes (links, back/forward, goto).
    $effect(() => {
      const params = page.url.searchParams;

      untrack(() => {
        // Bare URL: keep current state rather than wiping it.
        if (!hasFilterParams(params)) return;

        // Skip if the URL already matches state (i.e. we wrote it ourselves).
        // This also avoids trimming trailing spaces out of the search box mid-typing.
        if (params.toString() === this.queryString) return;

        this.#applyParams(params);
      });
    });

    // state -> URL + localStorage.
    $effect(() => {
      const qs = this.queryString;
      const snapshot = this.snapshot;
      writeStored(snapshot);
      untrack(() => this.#writeUrl(qs));
    });
  }

  /** Missing params mean defaults: the URL is the full picture. */
  #applyParams(params: ReadonlyURLSearchParams) {
    this.modFilter = pick(params.get("filter"), MOD_FILTERS, "all");
    this.modSearch = params.get("q") ?? "";
    this.sidebarTab = pick(params.get("tab"), SIDEBAR_TABS, "all");
    this.sidebarSearch = params.get("sq") ?? "";
    this.selectedItemId = params.get("item") ?? undefined;
  }

  #applyStored(stored: Stored) {
    this.modFilter = pick(stored.filter, MOD_FILTERS, "all");
    this.modSearch = stored.q ?? "";
    this.sidebarTab = pick(stored.tab, SIDEBAR_TABS, "all");
    this.sidebarSearch = stored.sq ?? "";
    this.selectedItemId = stored.item ?? undefined;
  }

  #lastTool() {
    return localStorage.getItem("last-filter-tool");
  }

  /** Full state for localStorage (defaults included). */
  get snapshot(): Stored {
    return {
      filter: this.modFilter,
      q: this.modSearch,
      tab: this.sidebarTab,
      sq: this.sidebarSearch,
      item: this.selectedItemId,
    };
  }

  /** Non-default values only, so the URL stays clean. */
  get queryString() {
    const next = new URLSearchParams();
    if (this.modFilter !== "all") next.set("filter", this.modFilter);
    if (this.modSearch.trim()) next.set("q", this.modSearch.trim());
    if (this.sidebarTab !== "all") next.set("tab", this.sidebarTab);
    if (this.sidebarSearch.trim()) next.set("sq", this.sidebarSearch.trim());
    if (this.selectedItemId) next.set("item", this.selectedItemId);
    return next.toString();
  }

  get hasActiveFilters() {
    return this.modFilter !== "all" || this.modSearch.trim() !== "";
  }

  clearModFilters() {
    this.modFilter = "all";
    this.modSearch = "";
  }

  reset(toolId: string) {
    const last = this.#lastTool();
    if (last && toolId != last) {
      this.selectedItemId = undefined;
    }
    localStorage.setItem("last-filter-tool", toolId);
  }

  #writeUrl(qs: string) {
    const current = window.location.search.replace(/^\?/, "");
    if (current === qs) return;

    const url = qs
      ? `${window.location.pathname}?${qs}`
      : window.location.pathname;

    goto(url, {
      shallow: true,
      replace: true,
      state: page.state,
      reset: false,
    });
  }
}
