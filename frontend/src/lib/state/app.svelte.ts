import { SettingsKey, ToolID } from "../bindings/changeme";
import { goto } from "$app/navigation";
import huihuiIcon from "#lib/assets/huihui168.ico";
import gamebananaIcon from "#lib/assets/gamebananaIcon.png";

export const tools = [
  {
    id: "gimi",
    process: "genshinimpact.exe",
    src: "https://images.gamebanana.com/img/ico/games/686d7fdcbeb5a.png",
    providers: ["gamebanana"],
    dirKey: SettingsKey.GIMIFolder,
  },
  {
    id: "wwmi",
    process: "client-win64-shipping.exe",
    src: "https://images.gamebanana.com/img/ico/games/686bf76048ba2.png",
    providers: ["gamebanana", "huihui"],
    dirKey: SettingsKey.WWMIFolder,
  },
  {
    id: "zzmi",
    process: "zenlesszonezero.exe",
    src: "https://images.gamebanana.com/img/ico/games/657d72ea51567.png",
    providers: ["gamebanana", "huihui"],
    dirKey: SettingsKey.ZZMIFolder,
  },
  {
    id: "srmi",
    process: "starrail.exe",
    src: "https://images.gamebanana.com/img/ico/games/686d7fe451b81.png",
    providers: ["gamebanana", "huihui"],
    dirKey: SettingsKey.SRMIFolder,
  },
];

export function providerIcon(provider: string): string {
  switch (provider) {
    case "huihui":
      return huihuiIcon;
    case "gamebanana":
      return gamebananaIcon;
  }
  return "";
}

export function toolName(toolId: string): string {
  switch (toolId) {
    case "zzmi":
      return "Zenless Zone Zero";
    case "srmi":
      return "Honkai Star Rail";
    case "wwmi":
      return "Wuthering Waves";
    case "gimi":
      return "Genshin Impact";
  }
  return "";
}

const KEY = "activeTool";
const stored = localStorage.getItem(KEY);

export function isValidTool(
  toolId: string | null | undefined,
): toolId is ToolID {
  return tools.some((t) => t.id === toolId);
}

export const appState = $state<{ activeTool: ToolID }>({
  activeTool: isValidTool(stored) ? stored : "zzmi",
});

export function setActiveTool(toolId: string) {
  if (isValidTool(toolId)) appState.activeTool = toolId;
}

$effect.root(() => {
  $effect(() => {
    localStorage.setItem(KEY, appState.activeTool);
  });
});

export function getRouteForProvider(
  toolId: string,
  provider: string,
): string | undefined {
  const conf = tools.find((t) => t.id === toolId)!;
  if (conf.providers.some((p) => p === provider)) {
    switch (provider) {
      case "huihui":
        return `/source/huihui/${HUIHUI_CATEGORY[toolId]}`;
      case "gamebanana":
        return `/source/gamebanana/${GAMEBANANA_CATEGORY[toolId]}`;
    }
  }

  return undefined;
}

export const HUIHUI_CATEGORY: Record<ToolID, string> = {
  zzmi: "zzz",
  srmi: "starrail",
  wwmi: "wuwa",
  gimi: "",
};

export const GAMEBANANA_CATEGORY: Record<ToolID, string> = {
  zzmi: "30305",
  srmi: "22832",
  wwmi: "29524",
  gimi: "18140",
};

export const PROVIDER_CATEGORY: Record<string, Record<ToolID, string>> = {
  huihui: HUIHUI_CATEGORY,
  gamebanana: GAMEBANANA_CATEGORY,
};

export function currentHuiHuiCategory() {
  return HUIHUI_CATEGORY[appState.activeTool];
}

export function currentGamebannaCategory() {
  return GAMEBANANA_CATEGORY[appState.activeTool];
}

export function toolFromCategory(provider: string, category: string) {
  const map = PROVIDER_CATEGORY[provider];
  if (!map || !category) return undefined;
  return (Object.keys(map) as ToolID[]).find((id) => map[id] === category);
}

export function toolBanner(toolId: string): string {
  switch (toolId) {
    case "zzmi":
      return "https://images.gamebanana.com/img/Webpage/Game/Profile/Background/66868c3874664.jpg";
    case "srmi":
      return "https://images.gamebanana.com/img/Webpage/Game/Profile/Background/6876c3e492e8d.jpg";
    case "wwmi":
      return "https://images.gamebanana.com/img/Webpage/Game/Profile/Background/6654974ecec33.jpg";
    case "gimi":
      return "https://images.gamebanana.com/img/Webpage/Game/Profile/Background/68c8f553e9533.png";
  }
  return "";
}

export const previewHref = (modId: string, packId: string) =>
  `/model/${modId}/${packId}`;

export function openPreview(e: Event, modId: string, packId: string) {
  e.preventDefault();
  goto(previewHref(modId, packId), {
    shallow: true,
    state: { preview: { modId, packId } },
  });
}
