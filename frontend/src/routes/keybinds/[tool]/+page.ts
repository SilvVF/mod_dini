import { ModService } from "#lib/bindings/changeme/index.ts";
import { queryClient } from "#lib/components/dini/utils.ts";
import type { PageLoad } from "./$types";
import { isValidTool } from "#lib/state/app.svelte.ts";

export const load: PageLoad = async ({ params }) => {
  const tool = params.tool;

  if (!isValidTool(tool)) {
    throw Error("invalid tool id");
  }

  const data = await queryClient.query({
    queryKey: ["keybinds", tool],
    queryFn: async () => await ModService.CurrentBindsForTool(tool),
  });

  return {
    keybinds: data ?? [],
  };
};
