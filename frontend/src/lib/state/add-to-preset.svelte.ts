import type { SavedMods } from "#lib/contexts/saved-mods.svelte.ts";
import type { ModSaved, Preset } from "../bindings/changeme";

export class AddToPresetState {
  open = $state(false);
  target = $state<Preset | null>(null);
  selected = $state<string[]>([]);

  #saved: SavedMods;
  #getMod: () => ModSaved;

  constructor(saved: SavedMods, getMod: () => ModSaved) {
    this.#saved = saved;
    this.#getMod = getMod;
  }

  get presets() {
    return Object.values(this.#saved.presets).filter(
      (p) => p.toolId === this.#getMod().toolId,
    );
  }

  get packs() {
    return this.#getMod().packages ?? [];
  }

  get canConfirm() {
    return this.target !== null && this.selected.length > 0;
  }
  
  get inPresets() {
    return this.presets.filter(this.isInPreset);
  }

  remove(preset: Preset) {
    this.#saved.removeFromPreset(preset.id, this.#getMod().id);
  }

  isInPreset = (preset: Preset) =>
    preset.mods?.some((m) => m.modId === this.#getMod().id) ?? false;

  isSelected = (packId: string) => this.selected.includes(packId);

  start(preset: Preset) {
    const mod = this.#getMod();

    if (this.packs.length <= 1) {
      this.#saved.addToPreset(
        preset.id,
        mod.id,
        this.packs.map((p) => p.id),
      );
      return;
    }

    // Pre-select packs already in the preset, otherwise all of them
    const existing = preset.mods?.find((m) => m.modId === mod.id);
    this.selected = existing?.packIds?.length
      ? [...existing.packIds]
      : this.packs.map((p) => p.id);
    this.target = preset;
    this.open = true;
  }

  toggle(packId: string, checked: boolean) {
    this.selected = checked
      ? this.selected.includes(packId)
        ? this.selected
        : [...this.selected, packId]
      : this.selected.filter((id) => id !== packId);
  }

  confirm() {
    if (!this.target || this.selected.length === 0) return;
    this.#saved.addToPreset(this.target.id, this.#getMod().id, this.selected);
    this.close();
  }

  close() {
    this.open = false;
  }
}
