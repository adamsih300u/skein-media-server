<script module lang="ts">
  export interface MenuItem {
    label: string;
    selected?: boolean;
    onpick: () => void;
  }
</script>

<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    /** Accessible name and tooltip of the trigger. */
    label: string;
    items: MenuItem[];
    /** Shown when there are no items. */
    empty?: string;
    open: boolean;
    ontoggle: () => void;
    /** The trigger's face. */
    children: Snippet;
  }
  const { label, items, empty, open, ontoggle, children }: Props = $props();
</script>

<div class="slot" data-menu>
  <button type="button" class="trigger" aria-label={label} title={label} aria-haspopup="menu" aria-expanded={open} onclick={ontoggle}>
    {@render children()}
  </button>
  {#if open}
    <ul class="menu" role="menu" aria-label={label}>
      {#each items as item, i (i)}
        <li role="none">
          <button type="button" role="menuitemradio" aria-checked={item.selected ?? false} onclick={item.onpick}>{item.label}</button>
        </li>
      {:else}
        <li class="empty">{empty ?? "Nothing to show"}</li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .slot {
    position: relative;
  }
  .trigger {
    display: grid;
    place-items: center;
    padding: 0.4rem;
    border: 0;
    border-radius: 50%;
    background: transparent;
    color: #fff;
  }
  .trigger:hover,
  .trigger[aria-expanded="true"] {
    background: #fff2;
  }
  .menu {
    position: absolute;
    right: 0;
    bottom: calc(100% + 0.6rem);
    z-index: 3;
    min-width: 14rem;
    max-height: 60vh;
    overflow-y: auto;
    margin: 0;
    padding: 0.3rem;
    list-style: none;
    border-radius: 0.8rem;
    background: #14141cee;
    backdrop-filter: blur(10px);
  }
  .menu button {
    display: block;
    width: 100%;
    padding: 0.4rem 0.8rem;
    border: 0;
    border-radius: 0.5rem;
    background: transparent;
    color: #fff;
    text-align: left;
    white-space: nowrap;
  }
  .menu button:hover {
    background: #fff2;
  }
  .menu button[aria-checked="true"] {
    color: var(--accent, #6cf);
  }
  .empty {
    padding: 0.4rem 0.8rem;
    color: var(--muted);
  }
</style>
