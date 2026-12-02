import { KeybindsService, ModService } from "#lib/bindings/changeme/index.js";
import { compact } from "#lib/ts-ext.ts";
import { redirect } from "@sveltejs/kit";
import type { LayoutLoad } from "./$types";

export const prerender = true;
export const ssr = false;

export const load: LayoutLoad = async ({ params, url }) => {
  const route = url.searchParams.get("route");

  if (route && route.startsWith("/") && !route.startsWith("//")) {
    redirect(303, encodeURI(route));
  }

  const rootFolder = await ModService.FolderConfig();
  const settings = await ModService.Settings();

  const mods = await ModService.Initial();

  const presets = await ModService.GetPresets();

  const updates = await ModService.LoadUpdates();

  const keybinds = await KeybindsService.List();

  return {
    rootFolder: compact(rootFolder ?? {}),
    settings: settings ?? [],
    mods: compact(mods ?? {}),
    presets: presets ?? [],
    updates: compact(updates ?? {}),
    keybinds: keybinds,
  };
};
