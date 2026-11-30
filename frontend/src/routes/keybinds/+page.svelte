<script lang="ts">
  import { StorageState } from "#lib/bindings/changeme/models.ts";
  import Keybinds from "#lib/components/dini/Keybinds.svelte";
  import { getSavedModsContext } from "#lib/contexts/saved-mods.svelte.ts";
  import { appState } from "#lib/state/app.svelte.ts";
  import { compact } from "#lib/ts-ext.ts";
  import type { PageProps } from "./$types";
  let { data }: PageProps = $props();

  let saved = getSavedModsContext();

  const characters = $derived(
    compact(data.rootFolder[appState.activeTool].characters.characters ?? {}),
  );
  const localCharacterNames = $derived.by(() => {
    const nameMap: { [key: string]: string } = {};
    for (const folder of Object.values(characters)) {
      for (const [provider, categoryId] of Object.entries(
        folder.sources ?? {},
      )) {
        nameMap[`${provider}:${categoryId}`] = folder.name;
      }
    }
    return nameMap;
  });

  const presetsForEnabledMods = $derived.by(() => {
    const enabledMods = Object.values(saved.mods).filter(
      (mod) =>
        mod.toolId === appState.activeTool &&
        mod.packages?.some((p) => p.storage === StorageState.StorageActive),
    );

    return enabledMods.map((mod) => ({
      mod,
      name: localCharacterNames[
        `${mod.submission.provider}:${mod.characterId === "" ? mod.characterId : mod.submission.category}`
      ],
      presets: data.keybinds.filter((bind) => bind.modId === mod.id),
    }));
  });
</script>

<div>
  <Keybinds data={presetsForEnabledMods} toolId={appState.activeTool} />
</div>
