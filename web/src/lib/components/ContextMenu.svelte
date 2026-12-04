<script lang="ts" module>
  export interface MenuItem {
    label: string;
    run: () => void | Promise<void>;
    disabled?: boolean;
    /** Draw a divider above this entry. */
    divider?: boolean;
  }
</script>

<script lang="ts">
  interface Props {
    x: number;
    y: number;
    items: MenuItem[];
    onclose: () => void;
  }
  const { x, y, items, onclose }: Props = $props();

  let menu = $state<HTMLUListElement>();
  let pos = $state({ left: 0, top: 0 });

  // Keep the menu inside the window, then move focus into it.
  $effect(() => {
    if (!menu) return;
    const r = menu.getBoundingClientRect();
    pos = {
      left: Math.max(4, Math.min(x, innerWidth - r.width - 4)),
      top: Math.max(4, Math.min(y, innerHeight - r.height - 4)),
    };
    menu.querySelector<HTMLButtonElement>("button:not(:disabled)")?.focus();
  });

  function buttons(): HTMLButtonElement[] {
    return [...(menu?.querySelectorAll<HTMLButtonElement>("button:not(:disabled)") ?? [])];
  }

  function onKey(e: KeyboardEvent): void {
    if (e.key === "Escape" || e.key === "Tab") {
      onclose();
      return;
    }
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    const all = buttons();
    if (all.length === 0) return;
    if (step !== undefined) {
      const at = all.indexOf(document.activeElement as HTMLButtonElement);
      all[(at + step + all.length) % all.length]?.focus();
    } else if (e.key === "Home") all[0]?.focus();
    else if (e.key === "End") all[all.length - 1]?.focus();
    else return;
    e.preventDefault();
  }

  function onPointer(e: PointerEvent): void {
    if (!menu?.contains(e.target as Node)) onclose();
  }

  function choose(item: MenuItem): void {
    onclose();
    void item.run();
  }
</script>

<svelte:window onkeydown={onKey} onpointerdown={onPointer} onresize={onclose} onblur={onclose} />
<svelte:document onscroll={onclose} />

<ul role="menu" bind:this={menu} style:left="{pos.left}px" style:top="{pos.top}px">
  {#each items as item (item.label)}
    <li role="none" class:divider={item.divider}>
      <button role="menuitem" disabled={item.disabled} onclick={() => choose(item)}>{item.label}</button>
    </li>
  {/each}
</ul>

<style>
  ul {
    position: fixed;
    z-index: 50;
    margin: 0;
    padding: 0.3rem;
    min-width: 13rem;
    list-style: none;
    background: var(--panel);
    border: 1px solid var(--line);
    border-radius: 0.5rem;
    box-shadow: 0 10px 30px #000a;
  }
  li.divider {
    margin-top: 0.3rem;
    padding-top: 0.3rem;
    border-top: 1px solid var(--line);
  }
  button {
    display: block;
    width: 100%;
    text-align: left;
    background: none;
    border: none;
    border-radius: 0.3rem;
    padding: 0.5rem 0.7rem;
  }
  button:hover:not(:disabled),
  button:focus-visible {
    background: var(--line);
    outline: none;
  }
</style>
