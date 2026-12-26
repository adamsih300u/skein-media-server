// Writes source/api/schema.gen.bs from api/openapi/skein.yaml: the types the
// app reads and sends, and the paths of the operations it calls.
import { readFileSync, writeFileSync } from "node:fs";
import { parse } from "yaml";

const spec = parse(readFileSync(new URL("../../api/openapi/skein.yaml", import.meta.url), "utf8"));
const schemas = spec.components.schemas;

const TYPES = [
  "Session", "CodeSignInRequest", "CodeSignIn", "CodeClaim", "Library", "ItemDetail", "ItemPage",
  "PlaybackRequest", "PlaybackPlan", "SubtitleFormat", "ProgressReport", "NowPlayingReport", "BudgetStatus", "Error",
  "Chapter", "Extra", "UserData", "RecommendationPage", "RecommendTargets", "RecommendRequest", "FolderList",
  "MixInfo", "MixDetail", "Playlist", "PlaylistDetail", "PlaylistAdd", "Station", "Bookmark", "NewBookmark",
  "Podcast", "PodcastEpisode", "PodcastProgress", "LiveGuide", "LiveSession", "Wrapped", "Preferences", "SystemInfo",
  "Markers", "PersonDetail", "ContinuePage", "NewParty", "PartyInfo", "PartyState", "PartyCommand", "LetterIndex",
  "ItemFilters", "Collection",
];
const OPERATIONS = [
  "startCodeSignIn", "claimCodeSignIn", "logout", "getMe", "listLibraries", "listItems", "itemLetters", "listFilters", "listCollections", "latestItems",
  "resumeItems", "getItem", "planPlayback", "reportProgress", "reportNowPlaying", "stopNowPlaying",
  "getSubtitle", "getItemImage", "getPerson", "getPersonImage", "getLibraryImage", "continueItems", "getCardImage",
  "listChapters", "getMarkers", "getTrickplayBif", "followingEpisode", "nextUpItems", "listItemExtras", "markPlayed", "markUnplayed",
  "addFavorite", "removeFavorite", "getRecommendTargets", "recommendItem", "listRecommendations",
  "endRecommendation", "listFolders", "createParty", "pollParty", "leaveParty", "inviteToParty", "sendPartyCommand",
  "scrobbleTrack", "listMixes", "getMix", "getRadio", "listPlaylists", "getPlaylist", "addPlaylistEntries",
  "listStations", "getStationStream", "listBookmarks", "addBookmark", "removeBookmark",
  "listPodcasts", "listPodcastEpisodes", "setPodcastProgress", "getPodcastAudio",
  "getLiveGuide", "playLiveChannel", "stopLiveSession", "getWrapped", "getPreferences", "getSystemInfo",
];

const refName = (s) => s?.$ref?.split("/").pop();
const wanted = new Set();
function want(name) {
  if (wanted.has(name)) return;
  wanted.add(name);
  walk(schemas[name]);
}
function walk(node) {
  if (!node || typeof node !== "object") return;
  if (node.$ref) return want(refName(node));
  Object.values(node).forEach(walk);
}
TYPES.forEach(want);

function typeOf(s) {
  const ref = refName(s);
  if (ref) {
    const target = schemas[ref];
    if (target.type === "string") return "string";
    return target.additionalProperties ? "object" : ref;
  }
  if (s.allOf) return typeOf(s.allOf[0]);
  if (s.type === "string") return "string";
  if (s.type === "boolean") return "boolean";
  if (s.type === "integer") return s.format === "int64" ? "longinteger" : "integer";
  if (s.type === "number") return "float";
  if (s.type === "array") return `${typeOf(s.items)}[]`;
  return "object";
}

function declare(name) {
  const s = schemas[name];
  if (s.enum) {
    return [`    enum ${name}`, ...s.enum.map((v) => `        ${v} = "${v}"`), "    end enum"];
  }
  const parts = s.allOf ?? [s];
  const parent = s.allOf ? parts.map(refName).find(Boolean) : undefined;
  const props = parts
    .filter((p) => !p.$ref)
    .flatMap((p) => Object.entries(p.properties ?? {}).map(([k, v]) => [k, v, (p.required ?? []).includes(k)]));
  if (props.length === 0 && !parent) return [];
  return [
    `    interface ${name}${parent ? ` extends ${parent}` : ""}`,
    ...props.map(([k, v, req]) => `        ${req ? "" : "optional "}${k} as ${typeOf(v)}`),
    "    end interface",
  ];
}

const ops = new Map();
for (const [path, item] of Object.entries(spec.paths)) {
  for (const [method, op] of Object.entries(item)) {
    if (op?.operationId) ops.set(op.operationId, { path, method: method.toUpperCase() });
  }
}

function operation(id) {
  const op = ops.get(id);
  if (!op) throw new Error(`${id} is not in skein.yaml`);
  const args = [...op.path.matchAll(/\{(\w+)\}/g)].map((m) => m[1]);
  const url = `"/api/v1${op.path}"`.replace(/\{(\w+)\}/g, '" + $1 + "').replace(/ \+ ""$/, "");
  return [
    `    function ${id}(${args.map((a) => `${a} as string`).join(", ")}) as Route`,
    `        return { method: "${op.method}", path: ${url} }`,
    "    end function",
  ];
}

const out = [
  "' Generated from api/openapi/skein.yaml by scripts/gen-api.mjs. Do not edit.",
  "namespace Api",
  "    interface Route",
  "        method as string",
  "        path as string",
  "    end interface",
  ...[...wanted].sort().flatMap(declare),
  ...OPERATIONS.flatMap(operation),
  "end namespace",
  "",
];
writeFileSync(new URL("../source/api/schema.gen.bs", import.meta.url), out.join("\n"));
