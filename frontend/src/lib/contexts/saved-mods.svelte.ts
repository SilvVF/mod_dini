import { Events } from "@wailsio/runtime";
import { getContext, onMount, setContext, untrack } from "svelte";
import {
  ModService,
  StorageState,
  type DataProgress,
  type ModInfoUpdate,
  type ModSaved,
  type Pack,
  type Preset,
  type PresetItem,
  type Submission,
  type SubmissionFile,
} from "../bindings/changeme";
import { compact } from "#lib/ts-ext.ts";
import { displayError } from "#lib/state/log-store.svelte.ts";

export interface SavedMods {
  mods: Record<string, ModSaved>;
  presets: Record<number, Preset>;
  dlProgress: Record<string, DataProgress>;
  add(
    toolId: string,
    sub: Submission,
    files: SubmissionFile[],
    packs: Pack[],
  ): void;
  compressMod(modId: string): void;
  updateInfo(modId: string, info: ModInfoUpdate): void;
  setAsEnabledPkgs(id: string, ids: string[]): void;
  enablePkg(modId: string, id: string): void;
  toggleAllPkgs(id: string): void;
  remove(modID: string): void;
  removePreset(presetId: number): void;
  createPresetFromActivePacks(name: string, toolId: string): void;
  createPreset(name: string, toolId: string, modIds?: string[]): void;
  createPresetFromItems(
    name: string,
    toolId: string,
    items: PresetItem[],
  ): void;
  removeFromPreset(presetId: number, modId: string): void;
  renamePreset(presetId: number, name: string): void;
  enablePreset(presetId: number): void;
  addToPreset(presetId: number, modId: string, packIds: string[]): void;
}

const SAVED_MODS_KEY = Symbol("savedMods");

function run(call: Promise<unknown>, context: string) {
  call.catch((e) => displayError(e, context));
}

function createPresetRecord(data: Preset[]) {
  const presets: { [key: string]: Preset } = {};
  for (const item of data) {
    presets[item.id] = item;
  }
  return presets;
}

export function setSavedModsContext(
  initialMods: () => Record<string, ModSaved>,
  initialPresets: () => Preset[],
) {
  let context = $state<SavedMods>({
    mods: initialMods(),
    presets: createPresetRecord(initialPresets()),
    dlProgress: {},
    add(toolId, sub, files, packs) {
      run(ModService.Save(toolId, sub, files, packs), "Couldn't save mod");
    },
    remove(modID) {
      run(ModService.Remove(modID, true), "Couldn't remove mod");
    },
    updateInfo(modId, info) {
      run(ModService.UpdateInfo(modId, info), "Couldn't update mod info");
    },
    toggleAllPkgs(id) {
      const mod = this.mods[id];
      if (!mod) return;
      const anyEnabled = mod.packages?.some(
        (p) => p.storage === StorageState.StorageActive,
      );
      if (anyEnabled) {
        this.setAsEnabledPkgs(mod.id, []);
      } else {
        const packs = mod.packages?.map((p) => p.id) ?? [];
        this.setAsEnabledPkgs(mod.id, packs);
      }
    },
    setAsEnabledPkgs(id, ids) {
      run(ModService.EnablePacks(id, ids), "Couldn't enable packs");
    },
    enablePkg(modId, id) {
      const mod = this.mods[modId];
      if (!mod || !mod.packages) return;

      const enabled = new Set(
        mod.packages
          .filter((p) => p.storage === StorageState.StorageActive)
          .map((p) => p.id),
      );
      if (enabled.has(id)) {
        enabled.delete(id);
      } else {
        enabled.add(id);
      }
      this.setAsEnabledPkgs(mod.id, Array.from(enabled));
    },
    removePreset(presetId: number) {
      run(ModService.RemovePreset(presetId), "Couldn't remove preset");
    },
    addToPreset(presetId: number, modId: string, packIds: string[]) {
      run(
        ModService.AddToPreset(presetId, {
          modId: modId,
          packIds: packIds,
        }),
        "Couldn't add mod to preset",
      );
    },
    removeFromPreset(presetId: number, modId: string) {
      const preset = this.presets[presetId];
      if (!preset) return;

      const updated = preset.mods?.filter((item) => item.modId !== modId) ?? [];
      run(
        ModService.UpdatePreset(presetId, preset.name, updated),
        "Couldn't update preset",
      );
    },
    renamePreset(presetId: number, name: string) {
      const preset = this.presets[presetId];
      if (!preset) return;
      run(
        ModService.UpdatePreset(preset.id, name, preset.mods),
        "Couldn't rename preset",
      );
    },
    compressMod(modId: string) {
      run(ModService.CompressMod(modId), "Couldn't compress mod");
    },
    createPreset(name: string, toolId: string, modIds?: string[]): void {
      const selectedIds = modIds ? new Set(modIds) : undefined;

      const selectedMods = Object.values(this.mods).filter((mod) => {
        if (mod.toolId !== toolId) return false;

        if (selectedIds) return selectedIds.has(mod.id);

        return mod.packages?.some(
          (p) => p.storage === StorageState.StorageActive,
        );
      });

      const presetItems: PresetItem[] = selectedMods.map((mod) => ({
        modId: mod.id,
        packIds:
          mod.packages
            ?.filter((p) => p.storage === StorageState.StorageActive)
            .map((p) => p.id) ?? [],
      }));

      run(
        ModService.CreatePreset(toolId, name, presetItems),
        "Couldn't create preset",
      );
    },
    createPresetFromItems(name: string, toolId: string, items: PresetItem[]) {
      const valid = items.filter(
        (item) => this.mods[item.modId]?.toolId === toolId,
      );
      if (valid.length === 0) return;
      run(
        ModService.CreatePreset(toolId, name, valid),
        "Couldn't create preset",
      );
    },
    createPresetFromActivePacks(name: string, toolId: string) {
      const enabled = Object.values(this.mods)
        .filter((m) => m.toolId === toolId)
        .filter((m) =>
          m.packages?.some((p) => p.storage === StorageState.StorageActive),
        );
      const presetItems: PresetItem[] = [];
      for (const mod of enabled) {
        presetItems.push({
          modId: mod.id,
          packIds:
            mod.packages
              ?.filter((p) => p.storage === StorageState.StorageActive)
              ?.map((p) => p.id) ?? [],
        });
      }

      run(
        ModService.CreatePreset(toolId, name, presetItems),
        "Couldn't create preset",
      );
    },
    enablePreset(presetId: number) {
      run(ModService.EnablePreset(presetId), "Couldn't enable preset");
    },
  });

  $effect.pre(() => {
    const incoming = initialMods();
    untrack(() => {
      context.mods = incoming;
    });
  });

  $effect.pre(() => {
    const incoming = initialPresets();

    untrack(() => {
      context.presets = createPresetRecord(incoming);
    });
  });

  setContext(SAVED_MODS_KEY, context);

  onMount(() => {
    const unsubscribe = Events.On("group-update", ({ data }) => {
      if (!data) return;
      context.presets[data.id] = data;
    });

    return () => unsubscribe();
  });

  onMount(() => {
    const unsubscribe = Events.On("group-removed", ({ data }) => {
      if (!data) return;
      delete context.presets[data];
    });

    return () => unsubscribe();
  });

  onMount(() => {
    const unsubscribe = Events.On("mod-removed", ({ data }) => {
      if (!data) return;
      delete context.mods[data];
    });

    return () => unsubscribe();
  });

  onMount(() => {
    const unsubscribe = Events.On("mods-loaded", ({ data }) => {
      if (!data) return;
      console.log("loaded", data);
      context.mods = compact(data);
    });

    return () => unsubscribe();
  });

  onMount(() => {
    const unsubscribe = Events.On("mod-update", ({ data }) => {
      console.log("mod-update", data);
      if (!data) return;
      context.mods[data.id] = data;
    });

    return () => unsubscribe();
  });

  onMount(() => {
    const unsubscribe = Events.On("mod-download-progress", ({ data }) => {
      if (!data) return;
      context.dlProgress[data.id] = data;
    });

    return () => unsubscribe();
  });

  return context;
}

export function getSavedModsContext() {
  return getContext<SavedMods>(SAVED_MODS_KEY);
}
