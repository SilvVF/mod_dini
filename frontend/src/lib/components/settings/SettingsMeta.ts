import { untrack, type Component } from "svelte";
import { Eye, Folder, Globe, Settings2 } from "@lucide/svelte";
import { Category } from "#lib/bindings/changeme/models.ts";
import { displayError } from "#lib/state/log-store.svelte.ts";

const categoryLabelOverrides: Partial<Record<Category, string>> = {
  [Category.CategoryInGame]: "In game",
};

function defaultCategoryLabel(key: string) {
  return key.replace(/^Category/, "").replace(/([a-z])([A-Z])/g, "$1 $2");
}

const warnedIcons = new Set<string>();

export const SettingsMeta = {
  categories: Object.entries(Category)
    .filter(([key]) => key !== "$zero")
    .map(([key, id]) => ({
      id: id as Category,
      label:
        categoryLabelOverrides[id as Category] ?? defaultCategoryLabel(key),
    })),
  categoryLabel: (id: Category) => {
    return SettingsMeta.categories.find((c) => c.id === id)?.label ?? id;
  },

  resolveIcon: (name?: string): Component => {
    if (!name) return Settings2;

    const icon = icons[name];
    if (icon) return icon;

    if (!warnedIcons.has(name)) {
      warnedIcons.add(name);
      untrack(() => {
        displayError(
          new Error(`Unresolved icon "${name}", falling back to Settings2`),
          "SettingsMeta.resolveIcon",
        );
      });
    }

    return Settings2;
  },
};

const icons: Record<string, Component> = {
  eye: Eye,
  folder: Folder,
  globe: Globe,
};
