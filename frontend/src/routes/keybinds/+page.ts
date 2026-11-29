import { queryClient } from "#lib/components/dini/utils.ts";
import { appState } from "#lib/state/app.svelte.ts";
import { ModService } from "../../lib/bindings/changeme";
import { type ModKeyBindPreset } from "../../lib/bindings/changeme/models";
import type { PageLoad } from "./$types";

export const load: PageLoad = async () => {
  const data = await queryClient.query({
    queryKey: ["keybinds", appState.activeTool],
    queryFn: async () => await ModService.CurrentBindsForTool(appState.activeTool)
  });

  return {
    keybinds: data ?? [],
  };
};
