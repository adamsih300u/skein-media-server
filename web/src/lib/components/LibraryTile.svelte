<script lang="ts">
  import type { Library } from "../api/client";
  import { refreshLibraryArt, scanLibrary } from "../api/endpoints";
  import { href, router } from "../router.svelte";
  import ContextMenu, { type MenuItem } from "./ContextMenu.svelte";
  import ScanBadge from "./ScanBadge.svelte";

  interface Props {
    lib: Library;
    /** Admins get the right-click menu and the ⋯ button. */
    admin: boolean;
    onchange: () => void;
  }
  const { lib, admin, onchange }: Props = $props();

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
    <strong>{lib.name}</strong>
    <span>{lib.itemCount} {lib.kind === "movies" ? "movies" : "shows"}</span>
    <ScanBadge scan={lib.scan} />
    {#if note}<span class="note" role="status">{note}</span>{/if}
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
    display: grid;
    gap: 0.2rem;
    min-width: 11rem;
    padding: 0.9rem 1.1rem;
    border: 1px solid var(--line);
    border-radius: 0.5rem;
    background: var(--panel);
    color: inherit;
    text-decoration: none;
  }
  a:hover,
  a:focus-visible {
    border-color: var(--accent);
    outline: none;
  }
  span {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .note {
    color: var(--accent);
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
