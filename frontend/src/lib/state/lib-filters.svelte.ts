import { untrack } from "svelte";
import { goto } from "$app/navigation";
import { page } from "$app/state";
import { appState, tools } from "./app.svelte";

export type ModFilter = "all" | "enabled" | "disabled";
export type SidebarTab = "all" | "with-mods";

const MOD_FILTERS = ["all", "enabled", "disabled"] as const;
const SIDEBAR_TABS = ["all", "with-mods"] as const;

function pick<T extends string>(
  value: string | null,
  allowed: readonly T[],
  fallback: T,
): T {
  return allowed.includes(value as T) ? (value as T) : fallback;
}

export class PageFilters {
  modFilter = $state<ModFilter>("all");
  modSearch = $state("");
  sidebarTab = $state<SidebarTab>("all");
  sidebarSearch = $state("");
  selectedItemId = $state<string | undefined>(undefined);

  constructor() {
    const params = page.url.searchParams;
    this.modFilter = pick(params.get("filter"), MOD_FILTERS, "all");
    this.modSearch = params.get("q") ?? "";
    this.sidebarTab = pick(params.get("tab"), SIDEBAR_TABS, "all");
    this.sidebarSearch = params.get("sq") ?? "";
    this.selectedItemId = params.get("item") ?? undefined;

    $effect(() => {
      this.#writeUrl(this.queryString);
    });
  }

  #lastTool() {
    return localStorage.getItem("last-filter-tool");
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
    const last = this.#lastTool()
    if (last && toolId != last) {
      this.selectedItemId = undefined;
    }
    localStorage.setItem("last-filter-tool", toolId)
  }

  #writeUrl(qs: string) {
    untrack(() => {
      const current = page.url.search.replace(/^\?/, "");
      if (current === qs) return;
      goto(qs ? `${page.url.pathname}?${qs}` : page.url.pathname, {
        replaceState: true,
      });
    });
  }
}
