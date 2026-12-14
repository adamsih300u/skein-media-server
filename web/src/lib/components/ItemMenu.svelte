<script lang="ts">
  import type { ItemDetail } from "../api/client";
  import { href } from "../router.svelte";
  import ContextMenu from "./ContextMenu.svelte";
  import ItemAdmin from "./ItemAdmin.svelte";

  // The admin's More menu on an item page. Viewers' buttons stay in the main
  // row; every admin action lives here, so the row never grows.
  interface Props {
    item: ItemDetail;
    onsaved: () => void;
  }
  const { item, onsaved }: Props = $props();

  let admin = $state<ItemAdmin>();
  let at = $state<{ x: number; y: number } | null>(null);
  let note = $state<string | null>(null);

  function open(e: MouseEvent): void {
    note = null;
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    at = { x: r.left, y: r.bottom + 4 };
  }
</script>

<button type="button" class="more" aria-label="More" title="More" aria-haspopup="menu" aria-expanded={at !== null} onclick={open}>⋯</button>
{#if at && admin}<ContextMenu x={at.x} y={at.y} items={admin.entries()} onclose={() => (at = null)} />{/if}
{#if note}<span class="note">{note} · <a href={href("/admin/transcode")}>Transcode</a> · <a href={href("/admin/language")}>Language filter</a></span>{/if}

<ItemAdmin bind:this={admin} id={item.id} kind={item.kind} {at} {onsaved} onnote={(text) => (note = text)} />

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
