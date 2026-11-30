<script lang="ts">
  import { formatDistanceToNow } from "date-fns";
  import type { PageProps } from "./$types";

  import {
    InstallState,
    StorageState,
    UpdateKind,
    type ModSaved,
    type Pack,
  } from "#lib/bindings/changeme/index.ts";
  import type { PackageView } from "#lib/contexts/group-mods.ts";
  import { getSavedModsContext } from "#lib/contexts/saved-mods.svelte.ts";
  import { getModUpdatesContext } from "#lib/contexts/mod-updates.svelte.ts";
  import { openPreview, toolName, tools } from "#lib/state/app.svelte.ts";
  import { compact } from "#lib/ts-ext.ts";
  import { cn } from "#lib/utils.ts";

  import FileSelectDialog from "#lib/components/dini/FileSelectDialog.svelte";
  import Gallery from "#lib/components/dini/Gallery.svelte";
  import { buildPackageViews, formatSize } from "#lib/components/dini/utils.ts";
  import { Avatar, AvatarImage } from "#lib/components/ui/avatar/index.ts";
  import AvatarFallback from "#lib/components/ui/avatar/avatar-fallback.svelte";
  import { Badge } from "#lib/components/ui/badge/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { Checkbox } from "#lib/components/ui/checkbox/index.ts";
  import Progress from "#lib/components/ui/progress/progress.svelte";
  import * as Select from "#lib/components/ui/select/index.ts";
  import Spinner from "#lib/components/ui/spinner/spinner.svelte";
  import { Switch } from "#lib/components/ui/switch/index.ts";
  import { Tabs } from "#lib/components/ui/tabs/index.ts";
  import TabsContent from "#lib/components/ui/tabs/tabs-content.svelte";
  import TabsList from "#lib/components/ui/tabs/tabs-list.svelte";
  import TabsTrigger from "#lib/components/ui/tabs/tabs-trigger.svelte";

  import {
    ArrowLeft,
    Box,
    CalendarClock,
    CalendarPlus,
    ChevronRight,
    CircleArrowUp,
    Download,
    Files,
    Hash,
    Heart,
    History,
    Info,
    MessageCircle,
    Package,
    RefreshCw,
    RotateCw,
    Trash2,
    Wrench,
    X,
  } from "@lucide/svelte";
  import { tick } from "svelte";

  let { data }: PageProps = $props();
  const saved = getSavedModsContext();
  const updates = getModUpdatesContext();

  const submission = $derived(data.submission);
  const files = $derived(data.files);

  const localMod: ModSaved | undefined = $derived(
    saved.mods[`${submission.provider}:${submission.submissionId}`],
  );
  const toolKey = $derived(`tool:${submission.submissionId}`);
  const toolLocked = $derived(!!localMod || !!data.resolvedToolId);

  let toolId = $derived(
    localMod?.toolId ??
      data.resolvedToolId ??
      localStorage.getItem(toolKey) ??
      undefined,
  );
  const needsTool = $derived(!toolId);

  function selectTool(id: string) {
    toolId = id;
    localStorage.setItem(toolKey, id);
  }

  const characters = $derived(
    compact(
      toolId ? (data.rootFolder[toolId]?.characters.characters ?? {}) : {},
    ),
  );
  const packages = $derived(buildPackageViews(submission, files, localMod));

  const isActive = (p: Pack) => p.storage === StorageState.StorageActive;
  const isBusy = (p: Pack) =>
    p.storage === StorageState.StorageCompressing ||
    p.storage === StorageState.StorageRestoring;

  const installedPacks = $derived(
    localMod?.packages?.filter((p) => p.storage !== StorageState.StorageNone) ??
      [],
  );
  const isInstalled = $derived(installedPacks.length > 0);
  const enabledCount = $derived(installedPacks.filter(isActive).length);

  const IN_PROGRESS = [
    InstallState.InstallQueued,
    InstallState.InstallDownloading,
    InstallState.InstallExtracting,
  ];
  const installing = $derived(
    localMod?.packages?.some((p) => IN_PROGRESS.includes(p.state)) ?? false,
  );
  const dlProgress = $derived(
    localMod ? saved.dlProgress[localMod.id] : undefined,
  );

  // updates: filled by the backend when the page is fetched, or by a manual check
  const modUpdate = $derived(
    localMod ? updates.updates[localMod.id] : undefined,
  );
  const updateEntries = $derived(modUpdate?.updates ?? []);

  const updateByPack = $derived(
    Object.fromEntries(
      updateEntries.filter((u) => u.packId).map((u) => [u.packId, u]),
    ),
  );
  const changedUpdates = $derived(
    updateEntries.filter((u) => u.kind === UpdateKind.UpdateFileChanged),
  );
  const removedUpdates = $derived(
    updateEntries.filter((u) => u.kind === UpdateKind.UpdateFileRemoved),
  );
  const addedUpdates = $derived(
    updateEntries.filter((u) => u.kind === UpdateKind.UpdateFileAdded),
  );
  const hasUpdates = $derived(
    isInstalled && !installing && updateEntries.length > 0,
  );

  // every updatable pack starts selected; this tracks the ones the user unticked
  let deselected = $state<string[]>([]);
  const selectedIds = $derived(
    changedUpdates
      .map((u) => u.packId)
      .filter((id) => !deselected.includes(id)),
  );
  const allSelected = $derived(
    changedUpdates.length > 0 && selectedIds.length === changedUpdates.length,
  );
  const selectedBusy = $derived(
    installedPacks.some((p) => selectedIds.includes(p.id) && isBusy(p)),
  );

  const checkingUpdate = $derived(
    localMod ? !!updates.checkingIds[localMod.id] : false,
  );

  // dismissing = accept the remote state without installing it
  let dismissing = $state(false);

  async function dismiss(fileIds: string[]) {
    if (!localMod || dismissing || fileIds.length === 0) return;
    dismissing = true;
    try {
      await updates.accept(localMod.id, fileIds);
    } finally {
      dismissing = false;
    }
  }

  const dismissAll = () => dismiss(updateEntries.map((u) => u.fileId));

  function toggleSelected(packId: string, on: boolean) {
    deselected = on
      ? deselected.filter((id) => id !== packId)
      : [...deselected, packId];
  }

  function toggleSelectAll() {
    deselected = allSelected ? changedUpdates.map((u) => u.packId) : [];
  }

  const packLabel = (packId: string) => {
    const i = localMod?.packages?.findIndex((p) => p.id === packId) ?? -1;
    return localMod?.packages?.[i]?.name || `Pack ${i + 1}`;
  };
  const fileName = (fileId: string) =>
    files.find((f) => f.fileId === fileId)?.fileName ?? fileId;

  // manual re-check: forces a fresh provider fetch, results arrive via events
  function checkNow() {
    if (localMod) updates.check(localMod.id);
  }

  function applyUpdates() {
    if (!localMod || selectedIds.length === 0) return;
    const packs = installedPacks.filter((p) => selectedIds.includes(p.id));
    saved.add(localMod.toolId, submission, files, packs);
    deselected = [];
  }

  const heroKey = $derived(`hero:${submission.submissionId}`);
  const heroFromApi = $derived(localMod?.characterId ?? submission.hero);
  const canSelectHero = $derived(heroFromApi == null && localMod == null);

  let selectedHeroId = $derived(
    canSelectHero ? localStorage.getItem(heroKey) : heroFromApi,
  );
  const heroId = $derived(selectedHeroId ?? undefined);

  function selectHero(id: string | null) {
    selectedHeroId = id;
    if (id) localStorage.setItem(heroKey, id);
    else localStorage.removeItem(heroKey);
  }

  let heroQuery = $state("");
  const filteredCharacters = $derived(
    Object.entries(characters).filter(([_, folder]) =>
      folder.name.toLowerCase().includes(heroQuery.trim().toLowerCase()),
    ),
  );

  const downloads = $derived(files.reduce((n, f) => n + f.downloadCount, 0));
  const authorUrl = $derived(
    submission.provider === "gamebanana" && submission.authorRemoteId
      ? `https://gamebanana.com/members/${submission.authorRemoteId}`
      : "",
  );

  let dialogOpen = $state(false);
  let tab = $state("overview");

  let tabsEl = $state<HTMLElement>();

  async function openTab(value: string) {
    tab = value;
    await tick(); // let the new tab content render before measuring
    tabsEl?.scrollIntoView({ behavior: "smooth", block: "start" });
  }

  const tabs = [
    { value: "overview", label: "Overview", icon: Info },
    { value: "3d", label: "3D", icon: Box },
    { value: "changelog", label: "Changelog", icon: History },
    { value: "comments", label: "Comments", icon: MessageCircle },
    { value: "files", label: "Files", icon: Files },
  ];
  const comingSoon = ["changelog", "comments"];

  const progressPct = (p: Pack) =>
    dlProgress && dlProgress.packageId === p.id && dlProgress.total > 0
      ? (dlProgress.progress / dlProgress.total) * 100
      : 0;

  // timestamps arrive as unix seconds or milliseconds
  const toDate = (ts: number) => new Date(ts < 1e12 ? ts * 1000 : ts);
  const ago = (ts: number) =>
    ts ? formatDistanceToNow(toDate(ts), { addSuffix: true }) : "-";
  const initials = (s: string) => s.slice(0, 2).toUpperCase();

  function handleConfirmDownload(packs: PackageView[]) {
    if (!toolId) return;
    if (canSelectHero && selectedHeroId) submission.hero = selectedHeroId;
    saved.add(
      toolId,
      submission,
      files,
      packs.map((p) => p.pack),
    );
  }

  function reinstall() {
    if (localMod) saved.add(toolId, submission, files, installedPacks);
  }

  function setPackEnabled(pack: Pack, on: boolean) {
    if (!localMod) return;
    const ids = installedPacks
      .filter((p) => isActive(p) && p.id !== pack.id)
      .map((p) => p.id);
    if (on) ids.push(pack.id);
    saved.setAsEnabledPkgs(localMod.id, ids);
  }

  function toggleAll() {
    if (localMod) saved.toggleAllPkgs(localMod.id);
  }

  function deleteMod() {
    if (localMod) saved.remove(localMod.id);
  }

  const card = "flex items-center gap-4 rounded-xl border bg-muted/30 p-4";
  const tile =
    "flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground";
  const label = "text-xs uppercase tracking-wider text-muted-foreground";
</script>

{#snippet stat(Icon: typeof Download, name: string, value: string)}
  <div class={card}>
    <div class={tile}><Icon class="size-4" /></div>
    <div class="min-w-0">
      <div class={label}>{name}</div>
      <div class="truncate font-mono font-semibold" title={value}>{value}</div>
    </div>
  </div>
{/snippet}

{#snippet heroCard()}
  {@const characterFolder = heroId ? characters[heroId] : undefined}
  <div class={card}>
    <Avatar class="size-10">
      {#if heroId && characterFolder}
        <AvatarImage src={characterFolder.icon} alt={heroId} />
      {/if}
      <AvatarFallback
        >{initials(
          characterFolder ? characterFolder.name : "?",
        )}</AvatarFallback
      >
    </Avatar>

    <div class="min-w-0 flex-1">
      <div class="flex items-center gap-2 pb-1">
        <span class={label}>Hero</span>
        {#if heroFromApi}
          <Badge variant="outline" class="h-5 px-1.5 text-[10px]">API</Badge>
        {:else if heroId}
          <Badge variant="outline" class="h-5 px-1.5 text-[10px]">Manual</Badge>
        {/if}
      </div>

      {#if canSelectHero}
        <Select.Root
          type="single"
          value={selectedHeroId ?? ""}
          onValueChange={(value) => selectHero(value || null)}
          onOpenChange={(open) => {
            if (!open) heroQuery = "";
          }}
        >
          <Select.Trigger
            class="h-8 w-full border-0 px-2 text-left font-semibold shadow-none"
          >
            {characterFolder ? characterFolder.name : "Select a character"}
          </Select.Trigger>

          <Select.Content>
            <div class="sticky top-0 z-10 bg-popover p-1">
              <input
                bind:value={heroQuery}
                type="text"
                placeholder="Search characters..."
                class="h-8 w-full rounded-md border bg-background px-2 text-sm outline-none placeholder:text-muted-foreground focus-visible:ring-1 focus-visible:ring-ring"
                onkeydown={(e) => e.stopPropagation()}
              />
            </div>

            {#each filteredCharacters as [id, character] (id)}
              <Select.Item value={id} label={character.name}>
                <div class="flex items-center gap-2">
                  {#if character.icon}
                    <img
                      src={character.icon}
                      alt=""
                      class="size-5 rounded-full object-cover"
                    />
                  {/if}
                  <span>{character.name}</span>
                </div>
              </Select.Item>
            {:else}
              <div class="px-2 py-4 text-center text-sm text-muted-foreground">
                No characters found
              </div>
            {/each}
          </Select.Content>
        </Select.Root>
      {:else}
        <div class="truncate font-semibold">
          {characterFolder?.name ?? "Unknown"}
        </div>
      {/if}
    </div>
  </div>
{/snippet}

{#snippet toolCard(span: string)}
  <div class={cn(card, span, needsTool && "border-destructive/60")}>
    <div class={tile}><Wrench class="size-4" /></div>
    <div class="min-w-0 flex-1">
      <div class={cn(label, "pb-1")}>Install to</div>
      {#if toolLocked}
        <div class="truncate font-mono font-semibold">
          {toolName(toolId ?? "")}
        </div>
      {:else}
        <Select.Root
          type="single"
          value={toolId ?? ""}
          onValueChange={(v) => selectTool(v)}
        >
          <Select.Trigger
            class="h-8 w-full border-0 px-2 font-mono font-semibold shadow-none"
          >
            {toolId ? toolName(toolId) : "Select a tool"}
          </Select.Trigger>
          <Select.Content>
            {#each tools as t (t.id)}
              <Select.Item value={t.id} label={toolName(t.id)} />
            {/each}
          </Select.Content>
        </Select.Root>
      {/if}
    </div>
  </div>
{/snippet}

{#snippet authorCard()}
  <div class={card}>
    <Avatar class="size-10">
      <AvatarFallback>{initials(submission.author)}</AvatarFallback>
    </Avatar>
    <div class="min-w-0">
      <div class={label}>Author</div>
      <div class="truncate font-semibold">{submission.author}</div>
    </div>
    {#if authorUrl}
      <a
        href={authorUrl}
        target="_blank"
        rel="noreferrer"
        class="ml-auto inline-flex shrink-0 items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        View profile
        <ChevronRight class="size-4" />
      </a>
    {/if}
  </div>
{/snippet}

{#snippet fileRow(pkg: PackageView)}
  {@const working =
    pkg.status === "queued" ||
    pkg.status === "downloading" ||
    pkg.status === "extracting"}
  <div class="flex items-center gap-4 px-6 py-4">
    <div class="min-w-0 flex-1 space-y-0.5">
      <div class="break-all font-semibold">{pkg.file.fileName}</div>
      {#if pkg.file.description}
        <div class="text-sm text-muted-foreground">{pkg.file.description}</div>
      {/if}
      <div class="flex gap-3 text-sm text-muted-foreground">
        <span class="font-medium">{formatSize(pkg.file.size)}</span>
        <span>Updated {ago(pkg.file.addedAt)}</span>
        <span>{pkg.file.downloadCount.toLocaleString()} downloads</span>
      </div>
    </div>

    {#if pkg.pack.storage === StorageState.StorageCold}
      <Badge variant="outline">Compressed</Badge>
    {/if}

    {#if working}
      <div class="w-40 space-y-1">
        <Progress value={progressPct(pkg.pack)} />
        <div class="text-xs capitalize text-muted-foreground">
          {pkg.status}…
        </div>
      </div>
    {:else if pkg.status === "available"}
      <Button
        size="sm"
        variant="outline"
        class="gap-2"
        disabled={!toolId}
        onclick={() => (dialogOpen = true)}
      >
        <Download class="size-4" />
        Install
      </Button>
    {:else if pkg.status === "error"}
      <Badge variant="destructive">Failed</Badge>
      <Button
        size="sm"
        variant="outline"
        disabled={!toolId}
        onclick={() => (dialogOpen = true)}
      >
        Retry
      </Button>
    {:else}
      {#if updateByPack[pkg.pack.id]}
        <Badge variant="outline" class="gap-1">
          <CircleArrowUp class="size-3" />
          {updateByPack[pkg.pack.id].kind === UpdateKind.UpdateFileRemoved
            ? "Removed upstream"
            : "Update available"}
        </Badge>
      {/if}
      <Switch
        checked={isActive(pkg.pack)}
        disabled={isBusy(pkg.pack)}
        onCheckedChange={(on) => setPackEnabled(pkg.pack, on)}
      />
    {/if}
  </div>
{/snippet}

<FileSelectDialog
  bind:open={dialogOpen}
  packageView={packages}
  onConfirm={handleConfirmDownload}
  onCancel={() => (dialogOpen = false)}
/>

<div
  class="mx-auto flex h-full min-h-0 w-full flex-col gap-6 overflow-y-auto p-6"
>
  <Button
    variant="ghost"
    size="sm"
    class="w-fit gap-2"
    onclick={() => history.back()}
  >
    <ArrowLeft class="size-4" />
    Back to Mods
  </Button>

  <section class="rounded-2xl border bg-card">
    <div class="relative h-80 overflow-hidden rounded-t-2xl bg-muted">
      {#if submission.thumbnailUrl}
        <img
          src={submission.thumbnailUrl}
          alt=""
          class="absolute inset-0 size-full object-cover"
        />
      {/if}
      <div
        class="absolute inset-0 bg-linear-to-t from-background/90 via-background/30 to-transparent"
      ></div>

      <Badge
        variant="outline"
        class="absolute left-6 top-6 gap-1 rounded-full bg-background/60 px-3 py-1.5 backdrop-blur"
      >
        <Hash class="size-3" />
        {submission.submissionId}
      </Badge>

      <div
        class="absolute inset-x-6 bottom-6 flex items-end justify-between gap-4"
      >
        <div class="min-w-0">
          <h1 class="text-4xl font-bold tracking-tight">{submission.name}</h1>
          <p class="mt-1 text-lg text-muted-foreground">
            {submission.category}
          </p>
        </div>

        <Button
          variant="outline"
          class="shrink-0 gap-2 rounded-full bg-background/60 backdrop-blur"
          onclick={() => openTab("3d")}
        >
          <Box class="size-4" />
          View in 3D
        </Button>
      </div>
    </div>

    <div class="flex flex-col gap-4 p-8">
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {@render heroCard()}
        {@render authorCard()}
        {@render stat(Download, "Downloads", downloads.toLocaleString())}
        {@render stat(Heart, "Likes", submission.likes.toLocaleString())}
      </div>

      <hr />

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {@render stat(CalendarPlus, "Published", ago(submission.remoteAddedAt))}
        {@render stat(
          CalendarClock,
          "Last modified",
          ago(submission.remoteUpdatedAt),
        )}
        {@render toolCard(isInstalled ? "" : "lg:col-span-2")}
        {#if isInstalled}
          {@render stat(
            Package,
            "Installed files:",
            `${enabledCount} of ${files.length} files enabled`,
          )}
        {/if}
      </div>
    </div>

    <div
      class="flex flex-wrap items-center justify-between gap-3 border-t px-8 py-5"
    >
      <a
        href={submission.profileUrl}
        target="_blank"
        rel="noreferrer"
        class="font-semibold text-primary hover:underline"
      >
        View Post on {submission.provider}
      </a>

      <div class="flex flex-wrap items-center gap-3">
        {#if isInstalled}
          <Button
            variant="outline"
            class="gap-2"
            disabled={checkingUpdate || installing}
            onclick={checkNow}
          >
            {#if checkingUpdate}
              <Spinner data-icon="inline-start" />
            {:else}
              <RefreshCw class="size-4" />
            {/if}
            Check for updates
          </Button>

          <Button variant="outline" class="gap-2" onclick={reinstall}>
            <RotateCw class="size-4" />
            Reinstall
          </Button>

          <label
            class="flex cursor-pointer items-center gap-3 rounded-md border bg-background px-3 py-2 text-sm font-medium"
          >
            <Switch checked={enabledCount > 0} onCheckedChange={toggleAll} />
            Downloaded
          </label>

          <Button variant="destructive" class="gap-2" onclick={deleteMod}>
            <Trash2 class="size-4" />
            Delete Mod
          </Button>
        {:else if installing}
          <Button disabled size="sm">
            <Spinner data-icon="inline-start" />
            Installing...
          </Button>
        {:else}
          <Button disabled={!toolId} onclick={() => (dialogOpen = true)}>
            Download Mod
          </Button>
        {/if}
      </div>
    </div>
  </section>

  {#if hasUpdates}
    <section class="rounded-2xl border border-primary/40 bg-card">
      <div class="flex items-center gap-3 border-b px-6 py-4">
        <div class={tile}><CircleArrowUp class="size-4" /></div>
        <div class="min-w-0 flex-1">
          <h2 class="font-semibold">Updates available</h2>
          <p class="text-sm text-muted-foreground">
            Choose which packs to update. Packs you leave unticked stay as they
            are.
          </p>
        </div>
        <Button
          variant="ghost"
          size="sm"
          class="shrink-0 gap-1.5 text-muted-foreground"
          disabled={dismissing}
          onclick={dismissAll}
        >
          {#if dismissing}
            <Spinner data-icon="inline-start" />
          {:else}
            <X class="size-4" />
          {/if}
          Dismiss all
        </Button>
      </div>

      {#if changedUpdates.length > 0}
        <div class="divide-y">
          {#each changedUpdates as u (u.packId)}
            <label
              class="flex cursor-pointer items-center gap-4 px-6 py-3 hover:bg-muted/30"
            >
              <Checkbox
                checked={selectedIds.includes(u.packId)}
                onCheckedChange={(on) => toggleSelected(u.packId, !!on)}
              />
              <div class="min-w-0 flex-1">
                <div class="truncate font-semibold">{packLabel(u.packId)}</div>
                <div class="truncate text-sm text-muted-foreground">
                  {fileName(u.fileId)}
                </div>
              </div>
              <span class="font-mono text-sm text-muted-foreground">
                {formatSize(u.size)}
              </span>
              <Button
                variant="ghost"
                size="icon"
                class="size-8 shrink-0 text-muted-foreground"
                title="Dismiss this update"
                aria-label="Dismiss this update"
                disabled={dismissing}
                onclick={(e) => {
                  e.preventDefault(); // don't toggle the row's checkbox
                  dismiss([u.fileId]);
                }}
              >
                <X class="size-4" />
              </Button>
            </label>
          {/each}
        </div>

        <div
          class="flex flex-wrap items-center justify-between gap-3 border-t px-6 py-4"
        >
          <Button variant="ghost" size="sm" onclick={toggleSelectAll}>
            {allSelected ? "Deselect all" : "Select all"}
          </Button>
          <Button
            class="gap-2"
            disabled={selectedIds.length === 0 || selectedBusy}
            onclick={applyUpdates}
          >
            <Download class="size-4" />
            Update {selectedIds.length}
            {selectedIds.length === 1 ? "pack" : "packs"}
          </Button>
        </div>
      {/if}

      {#if addedUpdates.length > 0}
        <div
          class="flex flex-wrap items-center justify-between gap-3 border-t px-6 py-4"
        >
          <span class="text-sm text-muted-foreground">
            {addedUpdates.length}
            new {addedUpdates.length === 1 ? "file is" : "files are"} available that
            you haven't installed.
          </span>
          <div class="flex items-center gap-2">
            <Button
              size="sm"
              variant="ghost"
              class="text-muted-foreground"
              disabled={dismissing}
              onclick={() => dismiss(addedUpdates.map((u) => u.fileId))}
            >
              Dismiss
            </Button>
            <Button
              size="sm"
              variant="outline"
              disabled={!toolId}
              onclick={() => (dialogOpen = true)}
            >
              Choose files
            </Button>
          </div>
        </div>
      {/if}

      {#if removedUpdates.length > 0}
        <div
          class="flex flex-wrap items-center justify-between gap-3 border-t px-6 py-4"
        >
          <span class="text-sm text-muted-foreground">
            No longer on {submission.provider}:
            {removedUpdates.map((u) => packLabel(u.packId)).join(", ")}. Your
            local copies are untouched.
          </span>
          <Button
            size="sm"
            variant="ghost"
            class="text-muted-foreground"
            disabled={dismissing}
            onclick={() => dismiss(removedUpdates.map((u) => u.fileId))}
          >
            Dismiss
          </Button>
        </div>
      {/if}
    </section>
  {/if}

  <div bind:this={tabsEl} class="scroll-mt-6">
    <Tabs bind:value={tab}>
      <TabsList>
        {#each tabs as t (t.value)}
          {@const Icon = t.icon}
          <TabsTrigger value={t.value} class="gap-2">
            <Icon class="size-4" />
            {t.label}
            {#if t.value === "files"}
              <span class="text-muted-foreground">{files.length}</span>
            {/if}
          </TabsTrigger>
        {/each}
      </TabsList>

      <TabsContent value="overview" class="mt-4 flex flex-col gap-4">
        <section class="rounded-2xl border bg-card p-8">
          <h2 class="mb-4 text-xl font-semibold">Description</h2>
          {@html submission.description}
        </section>

        {#if submission.images && submission.images.length > 0}
          <Gallery
            shouldBlur={true}
            images={submission.images}
            nsfwSettings={{ disableBlur: false, blurStrength: 16 }}
          />
        {/if}
      </TabsContent>

      <TabsContent value="files" class="mt-4">
        <section class="divide-y overflow-hidden rounded-2xl border bg-card">
          {#each packages as pkg (pkg.pack.id)}
            {@render fileRow(pkg)}
          {/each}
        </section>
      </TabsContent>

      <TabsContent value="3d" class="mt-4">
        {#if localMod && isInstalled}
          <section class="divide-y overflow-hidden rounded-2xl border bg-card">
            {#each installedPacks as pack, i (pack.id)}
              <div class="flex items-center justify-between gap-4 px-6 py-4">
                <span class="truncate font-semibold">
                  {pack.name || `Pack ${i + 1}`}
                </span>
                <Button
                  size="sm"
                  variant="outline"
                  class="gap-2"
                  disabled={isBusy(pack)}
                  onclick={(e) => openPreview(e, localMod.id, pack.id)}
                >
                  <Box class="size-4" />
                  Preview
                </Button>
              </div>
            {/each}
          </section>
        {:else}
          <section class="rounded-2xl border bg-card p-8 text-muted-foreground">
            Install to view in 3D.
          </section>
        {/if}
      </TabsContent>

      {#each comingSoon as v (v)}
        <TabsContent value={v} class="mt-4">
          <section class="rounded-2xl border bg-card p-8 text-muted-foreground">
            Not available yet.
          </section>
        </TabsContent>
      {/each}
    </Tabs>
  </div>
</div>
