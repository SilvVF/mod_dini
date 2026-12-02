// keybinds.svelte.ts
import { Events, Window } from "@wailsio/runtime";
import type { BindingInfo } from "../bindings/changeme";

class Keybinds {
  #list = $state<BindingInfo[]>([]);
  #handlers = new Map<string, () => void>();
  #name = $state("");

  constructor() {
    try {
      Window.Name().then((n) => {
        this.#name = n;
      });
    } catch {}
  }

  /** Register a handler for a binding name. Returns an unsubscribe fn. */
  on(name: string, fn: () => void) {
    this.#handlers.set(name, fn);
    return () => {
      if (this.#handlers.get(name) === fn) this.#handlers.delete(name);
    };
  }

  run() {
    return Events.On("hotkey", ({ data }) => {
      console.log("hotkey", data, "name: " + this.#name);
      if (this.#name !== "" && data.windowName === this.#name) {
        this.#handlers.get(data.event)?.();
      }
    });
  }

  get list() {
    return this.#list;
  }

  set list(keybinds: BindingInfo[]) {
    this.#list = keybinds;
  }
}

export const keybinds = new Keybinds();
