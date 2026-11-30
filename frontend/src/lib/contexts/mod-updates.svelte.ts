import { Events } from "@wailsio/runtime";
import { getContext, onMount, setContext, untrack } from "svelte";
import { ModService, type ModUpdate } from "../bindings/changeme";

export interface ModUpdates {
  updates: Record<string, ModUpdate>;
  checking: boolean;
  checkingIds: Record<string, boolean>;
  readonly count: number;
  readonly countByTool: Record<string, number>;
  countFor(toolId: string): number;
  has(modId: string): boolean;
  checkAll(): Promise<void>;
  check(modId: string): Promise<ModUpdate | null>;
  accept(modId: string, fileIds: string[]): Promise<boolean>;
}

const MOD_UPDATES_KEY = Symbol("modUpdates");

export function setModUpdatesContext(initial: () => Record<string, ModUpdate>) {
  let context = $state<ModUpdates>({
    updates: initial() ?? {},
    checking: false,
    checkingIds: {},
    get count() {
      return Object.keys(this.updates).length;
    },
    get countByTool() {
      const counts: Record<string, number> = {};
      for (const { toolId } of Object.values(this.updates)) {
        counts[toolId] = (counts[toolId] ?? 0) + 1;
      }
      return counts;
    },
    countFor(toolId) {
      return this.countByTool[toolId] ?? 0;
    },
    has(modId) {
      return modId in this.updates;
    },
    async accept(modId, fileIds) {
      if (fileIds.length === 0) return true;
      try {
        await ModService.AcceptUpdate(modId, fileIds);
        return true;
      } catch (e) {
        console.log(e);
        return false;
      }
    },
    async check(modId) {
      if (this.checkingIds[modId]) return null;
      this.checkingIds[modId] = true;
      try {
        return await ModService.CheckUpdate(modId);
      } catch (e) {
        console.log(e);
        return null;
      } finally {
        delete this.checkingIds[modId];
      }
    },
    async checkAll() {
      try {
        await ModService.CheckAllUpdates();
      } catch (e) {
        console.log(e);
      }
    },
  });

  $effect.pre(() => {
    const incoming = initial();
    untrack(() => {
      context.updates = incoming ?? {};
    });
  });

  setContext(MOD_UPDATES_KEY, context);

  onMount(() => {
    const unsubscribe = Events.On("mod-update:changed", ({ data }) => {
      if (!data) return;
      context.updates[data.modId] = data;
    });
    return () => unsubscribe();
  });

  onMount(() => {
    const unsubscribe = Events.On("mod-update:deleted", ({ data }) => {
      if (!data) return;
      delete context.updates[data];
    });
    return () => unsubscribe();
  });

  onMount(() => {
    const offStart = Events.On("updates-check:started", () => {
      context.checking = true;
    });
    const offEnd = Events.On("updates-check:finished", () => {
      context.checking = false;
    });
    return () => {
      offStart();
      offEnd();
    };
  });

  return context;
}

export function getModUpdatesContext() {
  return getContext<ModUpdates>(MOD_UPDATES_KEY);
}
