<script lang="ts">
  import { tick, untrack } from "svelte";
  import { Copy, Trash2, X } from "@lucide/svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { cn } from "#lib/utils.ts";
  import { logStore } from "#lib/state/log-store.svelte.ts";
  import { Collapsible } from "bits-ui";


  const MIN_HEIGHT = 120;
  const DEFAULT_HEIGHT = 288;
  const MAX_VIEWPORT_RATIO = 0.8;
  const STICK_THRESHOLD = 24;

  const levelClass: Record<string, string> = {
    error: "text-red-400",
    warn: "text-yellow-400",
    info: "text-foreground",
  };

  let height = $state(DEFAULT_HEIGHT);
  let dragging = $state(false);
  let viewport = $state<HTMLDivElement>();
  let stick = $state(true);
  let filter = $state<"all" | "error">("all");

  const errorCount = $derived(
    logStore.entries.filter((e) => e.level === "error").length,
  );

  const visible = $derived(
    filter === "error"
      ? logStore.entries.filter((e) => e.level === "error")
      : logStore.entries,
  );

  const tabs = $derived([
    { id: "all" as const, label: "Logs", count: 0 },
    { id: "error" as const, label: "Errors", count: errorCount },
  ]);

  function formatTime(iso: string) {
    return new Date(iso).toLocaleTimeString([], { hour12: false });
  }

  function startResize(e: PointerEvent) {
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    dragging = true;
  }

  function resize(e: PointerEvent) {
    if (!dragging) return;
    const max = window.innerHeight * MAX_VIEWPORT_RATIO;
    height = Math.min(
      max,
      Math.max(MIN_HEIGHT, window.innerHeight - e.clientY),
    );
  }

  function endResize(e: PointerEvent) {
    dragging = false;
    (e.currentTarget as HTMLElement).releasePointerCapture(e.pointerId);
  }

  function handleScroll() {
    if (!viewport) return;
    const distance =
      viewport.scrollHeight - viewport.scrollTop - viewport.clientHeight;
    stick = distance < STICK_THRESHOLD;
  }

  function copyLogs() {
    navigator.clipboard.writeText(logStore.text());
  }

  function handleKeydown(e: KeyboardEvent) {
    if ((e.ctrlKey || e.metaKey) && e.key === "`") {
      e.preventDefault();
      logStore.toggle();
    }
  }

  $effect(() => {
    void viewport;
    void visible.length;
    void logStore.open;
    if (!untrack(() => stick)) return;
    tick().then(() => viewport?.scrollTo({ top: viewport.scrollHeight }));
  });
</script>

<svelte:window onkeydown={handleKeydown} />

<Collapsible.Root
  bind:open={logStore.open}
  class="fixed inset-x-0 bottom-0 z-40"
>
  <Collapsible.Content>
    <div
      class={cn(
        "bg-background relative flex flex-col border-t shadow-[0_-4px_16px_rgba(0,0,0,0.25)]",
        dragging && "select-none",
      )}
      style:height="{height}px"
    >
      <div
        role="separator"
        aria-orientation="horizontal"
        aria-label="Resize panel"
        tabindex="-1"
        class={cn(
          "absolute inset-x-0 -top-1 z-10 h-2 cursor-row-resize transition-colors hover:bg-primary/40",
          dragging && "bg-primary/60",
        )}
        onpointerdown={startResize}
        onpointermove={resize}
        onpointerup={endResize}
        onpointercancel={endResize}
      ></div>

      <div class="flex h-9 shrink-0 items-center justify-between border-b px-2">
        <div class="flex h-full items-center">
          {#each tabs as tab (tab.id)}
            <button
              type="button"
              class={cn(
                "relative flex h-full items-center gap-1.5 px-3 text-xs uppercase tracking-wide transition-colors",
                filter === tab.id
                  ? "text-foreground after:bg-primary after:absolute after:inset-x-3 after:bottom-0 after:h-px"
                  : "text-muted-foreground hover:text-foreground",
              )}
              onclick={() => (filter = tab.id)}
            >
              {tab.label}
              {#if tab.count > 0}
                <span
                  class="bg-destructive text-destructive-foreground rounded-full px-1.5 text-[10px] leading-4 font-medium"
                >
                  {tab.count}
                </span>
              {/if}
            </button>
          {/each}
        </div>

        <div class="flex items-center gap-0.5">
          <Button
            variant="ghost"
            size="icon"
            class="size-7"
            onclick={copyLogs}
            title="Copy all"
          >
            <Copy class="size-3.5" />
            <span class="sr-only">Copy all</span>
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="size-7"
            onclick={() => logStore.clear()}
            title="Clear"
          >
            <Trash2 class="size-3.5" />
            <span class="sr-only">Clear</span>
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="size-7"
            onclick={() => (logStore.open = false)}
            title="Close"
          >
            <X class="size-3.5" />
            <span class="sr-only">Close</span>
          </Button>
        </div>
      </div>

      <div
        bind:this={viewport}
        onscroll={handleScroll}
        class="min-h-0 flex-1 overflow-y-auto py-2 font-mono text-xs"
      >
        {#each visible as entry}
          <div class="flex gap-3 px-3 leading-5 hover:bg-muted/40">
            <span class="text-muted-foreground shrink-0">
              {formatTime(entry.time)}
            </span>
            <span class="text-muted-foreground shrink-0">
              [{entry.source}]
            </span>
            <span
              class={cn(
                "min-w-0 whitespace-pre-wrap break-all",
                levelClass[entry.level],
              )}
            >
              {entry.message}
            </span>
          </div>
        {:else}
          <div class="text-muted-foreground px-3">No output yet.</div>
        {/each}
      </div>
    </div>
  </Collapsible.Content>
</Collapsible.Root>
