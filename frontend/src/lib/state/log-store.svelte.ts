import { Events } from "@wailsio/runtime";
import type { LogEntry } from "#lib/bindings/changeme/index.ts";

const MAX_ENTRIES = 2000;
const TRIM_COUNT = 500;

export function toMessage(err: unknown): string {
  const raw = err instanceof Error ? err.message : String(err);
  return raw.replace(/^Bound method returned an error:\s*/, "");
}

export function formatEntry(e: LogEntry) {
  return `${e.time} ${e.level.toUpperCase()} [${e.source}] ${e.message}`;
}

class LogStore {
  entries = $state<LogEntry[]>([]);
  unreadErrors = $state(0);
  #open = $state(false);

  constructor() {
    Events.On("log", ({ data }) => {
      if (data) this.push(data);
    });
  }

  get open() {
    return this.#open;
  }

  set open(value: boolean) {
    this.#open = value;
    if (value) this.unreadErrors = 0;
  }

  toggle() {
    this.open = !this.open;
  }

  push(e: LogEntry) {
    this.entries.push(e);
    if (this.entries.length > MAX_ENTRIES) this.entries.splice(0, TRIM_COUNT);
    if (e.level === "error" && !this.#open) this.unreadErrors++;
  }

  log(level: LogEntry["level"], message: string, source = "ui") {
    this.push({ time: new Date().toISOString(), level, source, message });
  }

  error(err: unknown, context?: string) {
    const message = toMessage(err);
    this.log("error", context ? `${context}: ${message}` : message);
    return message;
  }

  clear() {
    this.entries = [];
    this.unreadErrors = 0;
  }

  text() {
    return this.entries.map(formatEntry).join("\n");
  }
}

export const logStore = new LogStore();

export function displayError(err: unknown, context?: string) {
  logStore.error(err, context);
}
