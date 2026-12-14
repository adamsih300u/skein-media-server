<script lang="ts">
  import type { ItemDetail } from "../api/client";
  import { listConvertProfiles, queueConversion } from "../api/endpoints";
  import { changeLanguageTitle } from "../api/languageEndpoints";
  import { queuedNote } from "./convert/queuedNote";
  import { href } from "../router.svelte";
  import ContextMenu, { type MenuItem } from "./ContextMenu.svelte";
  import EditDialog from "./EditDialog.svelte";
  import TagDialog from "./TagDialog.svelte";

  // The admin's More menu on an item page. Viewers' buttons stay in the main
  // row; every admin action lives here, so the row never grows.
  interface Props {
    item: ItemDetail;
    onsaved: () => void;
  }
  const { item, onsaved }: Props = $props();

  let edit = $state<EditDialog>();
  let tags = $state<TagDialog>();
  let at = $state<{ x: number; y: number } | null>(null);
  let note = $state<string | null>(null);

  const video = $derived(item.kind === "movie" || item.kind === "episode" || item.kind === "series" || item.kind === "season");
  const music = $derived(item.kind === "album" || item.kind === "track");

  async function filterLanguage(): Promise<void> {
    try {
      const n = await changeLanguageTitle(item.id, "add");
      note = n === 0 ? "Already in the language filter" : n === 1 ? "Added to the language filter" : `Added ${n} titles to the language filter`;
    } catch (e) {
      note = e instanceof Error ? e.message : String(e);
    }
  }

  let profileMenu = $state<MenuItem[] | null>(null);

  // Lists the conversion profiles; picking one queues this title under it.
  async function chooseProfile(): Promise<void> {
    try {
      const profiles = await listConvertProfiles();
      if (profiles.length === 0) {
        note = "No conversion profiles. Add one in Admin, Transcode.";
        return;
      }
      profileMenu = profiles.map((p) => ({
        label: p.name,
        run: async () => {
          try {
            note = queuedNote(await queueConversion(p.id, [item.id]));
          } catch (e) {
            note = e instanceof Error ? e.message : String(e);
          }
        },
      }));
    } catch (e) {
      note = e instanceof Error ? e.message : String(e);
    }
  }

  const entries = $derived<MenuItem[]>([
    { label: "Edit details", run: () => void edit?.show() },
    ...(video ? [{ label: "Filter language", run: filterLanguage }] : []),
    ...(video ? [{ label: "Add to conversion queue", run: chooseProfile }] : []),
    ...(music ? [{ label: "Edit file tags", run: () => void tags?.show() }] : []),
  ]);

  function open(e: MouseEvent): void {
    note = null;
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    at = { x: r.left, y: r.bottom + 4 };
  }
</script>

<button type="button" class="more" aria-label="More" title="More" aria-haspopup="menu" aria-expanded={at !== null} onclick={open}>⋯</button>
{#if at}<ContextMenu x={at.x} y={at.y} items={entries} onclose={() => (at = null)} />{/if}
{#if at && profileMenu}<ContextMenu x={at.x} y={at.y} items={profileMenu} onclose={() => (profileMenu = null)} />{/if}
{#if note}<span class="note">{note} · <a href={href("/admin/transcode")}>Transcode</a> · <a href={href("/admin/language")}>Language filter</a></span>{/if}

<EditDialog bind:this={edit} itemId={item.id} {onsaved} />
{#if music}<TagDialog bind:this={tags} itemId={item.id} album={item.kind === "album"} {onsaved} />{/if}

<style>
  .more {
    width: 2.6rem;
    height: 2.6rem;
    padding: 0;
    border-radius: 50%;
    display: grid;
    place-items: center;
    font-size: 1.2rem;
    line-height: 1;
  }
  .note {
    color: var(--muted);
    font-size: 0.85rem;
  }
</style>
