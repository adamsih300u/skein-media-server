<script lang="ts">
  import { addToPlaylist, createPlaylist, listPlaylists } from "../api/musicEndpoints";
  import { music } from "../music/engine.svelte";
  import type { QueueEntry } from "../music/queue";
  import { playlistItems, trackItems } from "../music/trackMenu";
  import ContextMenu, { type MenuItem } from "./ContextMenu.svelte";
  import Icon from "./Icon.svelte";
  import NewPlaylistDialog from "./NewPlaylistDialog.svelte";

  // One menu per track: Play next, Add to queue, Add to playlist and, in an
  // editable playlist, Remove. The row opens it with the button or a right click.
  interface Props {
    trackId: string;
    entry: QueueEntry | undefined;
    onremove?: (() => void) | undefined;
    /** Result text for the list to announce. */
    onnote: (text: string) => void;
  }
  const { trackId, entry, onremove, onnote }: Props = $props();

  type Spot = { x: number; y: number };
  let button = $state<HTMLButtonElement>();
  let dialog = $state<NewPlaylistDialog>();
  let at = $state<Spot | null>(null);
  let picker = $state<(Spot & { items: MenuItem[] }) | null>(null);

  const fail = (what: string) => (e: unknown): void => onnote(`${what}: ${e instanceof Error ? e.message : String(e)}`);

  async function choosePlaylist(spot: Spot): Promise<void> {
    const lists = (await listPlaylists().catch(() => [])).filter((p) => p.canEdit);
    const add = (p: (typeof lists)[number]): Promise<void> =>
      addToPlaylist(p.id, [trackId]).then(() => onnote(`Added to ${p.name}`), fail("Could not add to the playlist"));
    picker = { ...spot, items: playlistItems(lists, add, () => dialog?.show()) };
  }

  const items = (spot: Spot): MenuItem[] =>
    trackItems({
      playNext: () => entry && music.playNext([entry]),
      enqueue: () => entry && music.enqueue([entry]),
      choosePlaylist: () => choosePlaylist(spot),
      remove: onremove,
    });

  /** Open the menu at a point, for a right click on the row. */
  export function openAt(x: number, y: number): void {
    at = { x, y };
  }

  function openFromButton(): void {
    const r = button?.getBoundingClientRect();
    if (r) at = { x: r.right - 208, y: r.bottom + 4 };
  }

  function closed(): void {
    at = null;
    picker = null;
    button?.focus();
  }

  const create = (name: string): Promise<void> =>
    createPlaylist(name, [trackId]).then(() => onnote(`Created ${name}`), fail("Could not create the playlist"));
</script>

<button bind:this={button} type="button" class="more" title="More" aria-label="More" aria-haspopup="menu" aria-expanded={at !== null || picker !== null} onclick={openFromButton}>
  <Icon name="more" size={18} />
</button>
{#if at}<ContextMenu x={at.x} y={at.y} items={items(at)} onclose={() => (at = null)} />{/if}
{#if picker}<ContextMenu x={picker.x} y={picker.y} items={picker.items} onclose={closed} />{/if}
<NewPlaylistDialog bind:this={dialog} oncreate={create} />

<style>
  .more {
    flex: none;
    width: 2.25rem;
    height: 2.25rem;
    padding: 0;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: none;
    color: var(--muted);
    opacity: 0;
  }
  .more:focus-visible,
  .more[aria-expanded="true"] {
    opacity: 1;
  }
  .more:hover {
    background: var(--line);
    color: inherit;
  }
  @media (hover: none) {
    .more {
      opacity: 1;
    }
  }
</style>
