<script lang="ts">
  import type { Library } from "../api/client";
  import { refreshLibraryArt, rescanLibraryMetadata, scanLibrary } from "../api/endpoints";
  import { href, router } from "../router.svelte";
  import ContextMenu, { type MenuItem } from "./ContextMenu.svelte";
  import LibraryCover from "./LibraryCover.svelte";
  import ScanBadge from "./ScanBadge.svelte";

  interface Props {
    lib: Library;
    /** Admins get the right-click menu and the ⋯ button. */
    admin: boolean;
    onchange: () => void;
  }
  const { lib, admin, onchange }: Props = $props();

  /** What a library's count counts: its top-level titles. */
  const countNoun: Record<Library["kind"], string> = { movies: "movies", shows: "shows", music: "albums", audiobooks: "books" };

  let menu = $state<{ x: number; y: number } | null>(null);
  let note = $state<string | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;

  const scanning = $derived(lib.scan?.state === "queued" || lib.scan?.state === "running");
  const artBusy = $derived(lib.art?.state === "queued" || lib.art?.state === "running");

  function say(text: string): void {
    note = text;
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), 4000);
  }

  /** Runs an admin action, reports it under the tile and refreshes the list. */
  async function act(done: string, call: () => Promise<void>): Promise<void> {
    try {
      await call();
      say(done);
    } catch (e) {
      say(e instanceof Error ? e.message : String(e));
    }
    onchange();
  }

  const items = $derived<MenuItem[]>([
    { label: "Open", run: () => router.go(href(`/library/${lib.id}`)) },
    { label: "Rescan library", disabled: scanning, run: () => act("Scan queued", () => scanLibrary(lib.id)), divider: true },
    { label: "Refresh missing artwork", disabled: artBusy, run: () => act("Artwork refresh queued", () => refreshLibraryArt(lib.id, false)) },
    { label: "Re-check all artwork", disabled: artBusy, run: () => act("Artwork re-check queued", () => refreshLibraryArt(lib.id, true)) },
    { label: "Rescan metadata", disabled: scanning, run: () => act("Metadata rescan queued", () => rescanLibraryMetadata(lib.id)) },
    { label: "Library settings", run: () => router.go(href("/admin")), divider: true },
    { label: "Copy folder path", disabled: lib.paths.length === 0 || !navigator.clipboard, run: () => act("Path copied", () => navigator.clipboard.writeText(lib.paths.join("\n"))) },
  ]);

  function openAt(e: MouseEvent): void {
    if (!admin) return;
    e.preventDefault();
    menu = { x: e.clientX, y: e.clientY };
  }

  function openFromButton(e: MouseEvent): void {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    menu = { x: r.left, y: r.bottom + 4 };
  }
</script>

<div class="tile">
  <a href={href(`/library/${lib.id}`)} oncontextmenu={openAt}>
    <LibraryCover {lib} />
    <div class="label">
      <strong>{lib.name}</strong>
      <span>{lib.itemCount} {countNoun[lib.kind]}</span>
      <ScanBadge scan={lib.scan} />
      {#if note}<span class="note" role="status">{note}</span>{/if}
    </div>
  </a>
  {#if admin}
    <button class="more" aria-label="{lib.name} actions" aria-haspopup="menu" onclick={openFromButton}>⋯</button>
  {/if}
</div>
{#if menu}
  <ContextMenu x={menu.x} y={menu.y} {items} onclose={() => (menu = null)} />
{/if}

<style>
  .tile {
    position: relative;
  }
  a {
    position: relative;
    display: block;
    width: 16rem;
    border: 1px solid var(--line);
    border-radius: 0.6rem;
    overflow: hidden;
    color: inherit;
    text-decoration: none;
    transition: transform 0.15s, border-color 0.15s;
  }
  a:hover,
  a:focus-visible {
    border-color: var(--accent);
    outline: none;
    transform: translateY(-2px);
  }
  /* White on a dark fade: readable on any theme color or poster. */
  .label {
    position: absolute;
    inset: auto 0 0;
    display: grid;
    gap: 0.1rem;
    padding: 1.6rem 0.9rem 0.6rem;
    background: linear-gradient(transparent, rgb(0 0 0 / 0.8));
    color: #fff;
  }
  span {
    color: rgb(255 255 255 / 0.75);
    font-size: 0.85rem;
  }
  .note {
    color: #fff;
    font-weight: 600;
  }
  @media (prefers-reduced-motion: reduce) {
    a {
      transition: none;
    }
  }
  .more {
    position: absolute;
    top: 0.35rem;
    right: 0.35rem;
    padding: 0 0.5rem;
    line-height: 1.5;
    opacity: 0;
    transition: opacity 0.12s;
  }
  .tile:hover .more,
  .more:focus-visible {
    opacity: 1;
  }
  @media (hover: none) {
    .more {
      opacity: 1;
    }
  }
</style>
