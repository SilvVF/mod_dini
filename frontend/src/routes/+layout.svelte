<script lang="ts">
    import "./layout.css";
    import favicon from "#lib/assets/favicon.svg";
    import type { LayoutProps } from "./$types";
    import { setSavedModsContext } from "#lib/contexts/saved-mods.svelte.ts";
    import Button from "#lib/components/ui/button/button.svelte";
    import {
        CircleAlert,
        FolderOpen,
        Keyboard,
        LoaderCircle,
        MoonIcon,
        Play,
        Settings,
        SunIcon,
        Terminal,
        TriangleAlert,
    } from "@lucide/svelte";
    import { createQuery, QueryClientProvider } from "@tanstack/svelte-query";
    import { SvelteQueryDevtools } from "@tanstack/svelte-query-devtools";
    import {
        getSettingsContext,
        setSettingsContext,
    } from "#lib/contexts/settings.svelte.ts";
    import * as Dialog from "#lib/components/ui/dialog/index.ts";
    import * as ContextMenu from "#lib/components/ui/context-menu/index.ts";
    import { navigating, page } from "$app/state";
    import { Category, SettingsKey } from "#lib/bindings/changeme/models.ts";
    import { goto } from "$app/navigation";
    import SettingsView from "#lib/components/settings/SettingsView.svelte";
    import { cn } from "#lib/utils.ts";
    import { ModService } from "#lib/bindings/changeme/index.ts";
    import {
        appState,
        getRouteForProvider,
        providerIcon,
        setActiveTool,
        tools,
    } from "#lib/state/app.svelte.ts";
    import {
        getProcessContext,
        setProcessContext,
    } from "#lib/contexts/process.svelte.ts";
    import { queryClient } from "#lib/components/dini/utils.ts";
    import NavBar from "#lib/components/dini/NavBar.svelte";
    import ModViewer from "#lib/components/viewer/ModViewer.svelte";
    import { toggleMode, ModeWatcher } from "mode-watcher";
    import ThemeSelect from "#lib/components/dini/ThemeSelect.svelte";
    import { appTheme } from "#lib/state/theme.svelte.ts";
    import { onDestroy, onMount } from "svelte";
    import { setModUpdatesContext } from "#lib/contexts/mod-updates.svelte.ts";
    import {
        Avatar,
        AvatarFallback,
        AvatarImage,
    } from "#lib/components/ui/avatar/index.ts";
    import { logStore } from "#lib/state/log-store.svelte.ts";
    import TerminalPanel from "#lib/components/dini/TerminalPanel.svelte";
    import { keybinds } from "#lib/state/keybind.svelte.ts";

    let { children, data }: LayoutProps = $props();

    const settingsHref = `/settings/${Category.CategoryGeneral}`;

    onMount(() => {
        const route = page.url.searchParams.get("route");

        if (route?.startsWith("/") && !route.startsWith("//")) {
            goto(route, { replaceState: true });
        }
    });

    onMount(() => {
        keybinds.list = data.keybinds ?? [];
    });

    const stop = keybinds.run();

    onDestroy(() => stop());

    onMount(() => {
        appTheme.apply();
    });

    setSavedModsContext(
        () => data.mods,
        () => data.presets,
    );
    setModUpdatesContext(() => data.updates);
    setSettingsContext(() => data.settings);
    setProcessContext();

    keybinds.on("toggle-keysheet", () => {
        handleOpenKeybinds(appState.activeTool);
    });

    const processState = getProcessContext();
    const settings = getSettingsContext();

    const toolId = $derived(appState.activeTool);

    const xxmiUnset = $derived.by(() => {
        const path = settings.current<string>(SettingsKey.XXMIFolder);
        return !path || path.trim() === "";
    });
    const activeToolConfig = $derived(tools.find((t) => t.id === toolId)!);
    const category = $derived(page.state.settings?.category);
    const isKeybindsRoute = $derived(page.route.id === "/keybinds/[tool]");

    let loading = $state(false);
    let progress = $state(0);

    const preview = createQuery(
        () => ({
            queryKey: [
                "preview3d",
                page.state.preview?.modId,
                page.state.preview?.packId,
            ],
            queryFn: handlePreviewPack,
            gcTime: 60_000,
            retry: false,
            enabled: page.state.preview !== undefined,
        }),
        () => queryClient,
    );

    const previewError = $derived(
        preview.error instanceof Error
            ? preview.error.message
            : String(preview.error),
    );

    $effect(() => {
        if (navigating.to) {
            loading = true;
            progress = 10;
            const timer = setInterval(
                () => (progress += (90 - progress) * 0.1),
                100,
            );
            return () => clearInterval(timer);
        }
        if (!loading) return;
        progress = 100;
        const timer = setTimeout(() => {
            loading = false;
            progress = 0;
        }, 200);
        return () => clearTimeout(timer);
    });

    function handlePreviewPack() {
        const { modId, packId } = page.state.preview!;
        return ModService.PreviewPack(modId, packId);
    }

    function handleOpenKeybinds(toolId: string) {
        ModService.OpenKeybindsWindow(toolId);
    }

    function handleLaunchTool(toolId: string) {
        processState.launch(toolId);
    }

    function handleOpenProvider(toolId: string, provider: string) {
        const route = getRouteForProvider(toolId, provider);
        if (route) {
            goto(route);
        }
    }

    function handleBack() {
        history.back();
    }

    function dirMissing(tool: (typeof tools)[number]) {
        const path = settings.current<string>(tool.dirKey);
        return !path || path.trim() === "";
    }

    function openSettings(category: Category) {
        goto(`/settings/${category}`, {
            shallow: true,
            state: { settings: { category } },
        });
    }

    function handleOpenSettings(e: MouseEvent) {
        if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0)
            return;
        e.preventDefault();
        goto(settingsHref, {
            shallow: true,
            state: { settings: { category: Category.CategoryGeneral } },
        });
    }
</script>

<svelte:head>
    <link rel="icon" href={favicon} />
</svelte:head>

<ModeWatcher />
<QueryClientProvider client={queryClient}>
    <div class="flex flex-col overflow-clip">
        <header
            class={cn(
                "bg-background/80 relative flex h-14 shrink-0 items-center gap-3 border-b px-4 backdrop-blur",
                isKeybindsRoute && "hidden",
            )}
        >
            <NavBar class="w-96 shrink" />

            <div class="bg-border h-6 w-px"></div>

            <nav class="flex items-center gap-1">
                {#each tools as tool (tool.id)}
                    {@const active = toolId === tool.id}
                    {@const running = processState.running(tool.process)}
                    {@const missing = dirMissing(tool)}
                    <ContextMenu.Root>
                        <ContextMenu.Trigger>
                            {#snippet child({ props })}
                                <Button
                                    {...props}
                                    variant="ghost"
                                    size="icon"
                                    class={cn(
                                        "size-10 rounded-xl",
                                        active &&
                                            "bg-accent ring-primary ring-2",
                                    )}
                                    onclick={() => setActiveTool(tool.id)}
                                    aria-label={tool.id}
                                >
                                    <span
                                        class="relative flex size-8 items-center justify-center"
                                    >
                                        <img
                                            src={tool.src}
                                            alt={tool.id}
                                            class={cn(
                                                "size-8 rounded-lg object-cover transition-opacity",
                                                active
                                                    ? "opacity-100"
                                                    : "opacity-60 hover:opacity-100",
                                            )}
                                        />
                                        {#if running}
                                            <LoaderCircle
                                                class="text-primary absolute size-5 animate-spin"
                                                strokeWidth={2.5}
                                            />
                                        {/if}
                                        {#if missing}
                                            <CircleAlert
                                                class="text-destructive bg-background absolute -top-1 -right-1 size-4 rounded-full"
                                                strokeWidth={2.5}
                                                aria-label={missing
                                                    ? `${tool.id} (folder not set)`
                                                    : tool.id}
                                            />
                                        {/if}
                                    </span>
                                </Button>
                            {/snippet}
                        </ContextMenu.Trigger>

                        <ContextMenu.Content class="w-48">
                            <ContextMenu.Item
                                disabled={running || missing || xxmiUnset}
                                onSelect={() => handleLaunchTool(tool.id)}
                            >
                                <Play class="size-4" />
                                Launch game
                            </ContextMenu.Item>
                            <ContextMenu.Item
                                class={cn(
                                    missing
                                        ? "text-destructive focus:text-destructive"
                                        : "",
                                )}
                                onSelect={() =>
                                    openSettings(Category.CategoryFolders)}
                            >
                                <FolderOpen class="size-4" />
                                {missing ? "Set" : "Change"} directory
                            </ContextMenu.Item>
                            <ContextMenu.Item
                                onSelect={() => handleOpenKeybinds(tool.id)}
                            >
                                <Keyboard class="size-4" />
                                Keybinds
                            </ContextMenu.Item>
                            {#each tool.providers as provider (provider)}
                                <ContextMenu.Item
                                    class="gap-2.5"
                                    onSelect={() =>
                                        handleOpenProvider(tool.id, provider)}
                                >
                                    <Avatar class="size-5">
                                        <AvatarImage
                                            src={providerIcon(provider)}
                                            alt=""
                                        />
                                        <AvatarFallback class="text-[10px]">
                                            {provider}
                                        </AvatarFallback>
                                    </Avatar>
                                    <span class="capitalize">{provider}</span>
                                </ContextMenu.Item>
                            {/each}
                        </ContextMenu.Content>
                    </ContextMenu.Root>
                {/each}
            </nav>

            {#if activeToolConfig.providers.length > 0}
                <div class="bg-border h-6 w-px"></div>
                <div class="flex items-center gap-1.5">
                    {#each activeToolConfig.providers as provider (provider)}
                        <Button
                            variant="secondary"
                            size="sm"
                            class="gap-2"
                            href={getRouteForProvider(
                                activeToolConfig.id,
                                provider,
                            )}
                        >
                            <Avatar class="size-5">
                                <AvatarImage
                                    src={providerIcon(provider)}
                                    alt=""
                                />
                                <AvatarFallback class="text-[10px]">
                                    {provider.slice(0, 2).toUpperCase()}
                                </AvatarFallback>
                            </Avatar>
                            <span class="capitalize">{provider}</span>
                        </Button>
                    {/each}
                </div>
            {/if}

            <div class="ml-auto flex items-center gap-1">
                <ThemeSelect />
                <Button onclick={toggleMode} variant="ghost" size="icon">
                    <SunIcon
                        class="size-4 scale-100 rotate-0 transition-all! dark:scale-0 dark:-rotate-90"
                    />
                    <MoonIcon
                        class="absolute size-4 scale-0 rotate-90 transition-all! dark:scale-100 dark:rotate-0"
                    />
                    <span class="sr-only">Toggle theme</span>
                </Button>
                <Button
                    variant="ghost"
                    size="icon"
                    href={settingsHref}
                    onclick={handleOpenSettings}
                >
                    <Settings class="size-4" />
                    <span class="sr-only">Settings</span>
                </Button>
                <Button
                    variant="ghost"
                    size="icon"
                    onclick={() => handleOpenKeybinds(toolId)}
                >
                    <Keyboard class="size-4" />
                    <span class="sr-only">Keybinds</span>
                </Button>
                <Button
                    variant="ghost"
                    size="icon"
                    class="relative"
                    onclick={() => logStore.toggle()}
                >
                    <Terminal class="size-4" />
                    {#if logStore.unreadErrors > 0}
                        <span
                            class="bg-destructive absolute top-1.5 right-1.5 size-2 rounded-full"
                        ></span>
                    {/if}
                    <span class="sr-only">Toggle logs</span>
                </Button>
            </div>

            {#if loading}
                <div
                    class="pointer-events-none absolute inset-x-0 bottom-0 h-0.5"
                >
                    <div
                        class="bg-primary h-full transition-[width] duration-200 ease-out"
                        style:width="{progress}%"
                    ></div>
                </div>
            {/if}
        </header>

        {#if xxmiUnset && !isKeybindsRoute}
            <div
                role="alert"
                class="bg-destructive/10 text-destructive border-destructive/30 flex shrink-0 items-center gap-3 border-b px-4 py-2 text-sm"
            >
                <TriangleAlert class="size-4 shrink-0" />
                <p class="flex-1">
                    <span class="font-medium">XXMI folder not set.</span>
                    No game can be launched until you choose it.
                </p>
                <Button
                    size="sm"
                    variant="destructive"
                    onclick={() => openSettings(Category.CategoryFolders)}
                >
                    <FolderOpen class="size-4" />
                    Set folder
                </Button>
            </div>
        {/if}

        <main class="min-h-0 overflow-clip">
            {@render children()}
        </main>

        {#if !isKeybindsRoute}
            <TerminalPanel />
        {/if}

        <Dialog.Root
            open={!!page.state.settings}
            onOpenChange={(open) => {
                if (!open) handleBack();
            }}
        >
            <Dialog.Content
                showCloseButton={false}
                class="h-[min(85vh,44rem)] w-[min(94vw,60rem)] max-w-none gap-0 overflow-hidden p-0 sm:max-w-none"
            >
                {#if category}
                    <SettingsView
                        {category}
                        onnavigate={(c) =>
                            goto(`/settings/${c}`, {
                                shallow: true,
                                replace: true,
                                state: { settings: { category: c } },
                            })}
                        onclose={handleBack}
                    />
                {/if}
            </Dialog.Content>
        </Dialog.Root>

        <Dialog.Root
            open={!!page.state.preview}
            onOpenChange={(open) => {
                if (!open) handleBack();
            }}
        >
            <Dialog.Content
                showCloseButton={false}
                escapeKeydownBehavior={preview.data ? "ignore" : "close"}
                class="h-[min(90vh,52rem)] w-[min(96vw,80rem)] max-w-none gap-0 overflow-hidden p-0 sm:max-w-none"
            >
                {#if preview.data}
                    <ModViewer
                        mod={preview.data.mod}
                        pack={preview.data.pack}
                        payload={preview.data.payload}
                        embedded
                        onClose={handleBack}
                    />
                {:else if preview.isError}
                    <div
                        class="m-auto flex max-w-md flex-col items-center gap-4 p-6 text-center"
                    >
                        <TriangleAlert class="text-destructive size-8" />
                        <div class="space-y-1">
                            <p class="font-medium">Couldn't load the preview</p>
                            <p
                                class="text-muted-foreground text-sm wrap-break-word"
                            >
                                {previewError}
                            </p>
                        </div>
                        <div class="flex gap-2">
                            <Button
                                variant="outline"
                                onclick={() => preview.refetch()}
                            >
                                Retry
                            </Button>
                            <Button variant="ghost" onclick={handleBack}>
                                Close
                            </Button>
                        </div>
                    </div>
                {:else}
                    <LoaderCircle class="m-auto size-6 animate-spin" />
                {/if}
            </Dialog.Content>
        </Dialog.Root>

        <SvelteQueryDevtools />
    </div>
</QueryClientProvider>
