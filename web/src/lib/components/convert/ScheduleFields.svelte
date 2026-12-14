<script lang="ts">
  import type { ConvertWindow } from "../../api/client";
  import { dayNames, newWindow } from "./profileForm";

  interface Props {
    windows: ConvertWindow[];
    zone: string;
  }
  let { windows = $bindable(), zone }: Props = $props();

  function toggle(w: ConvertWindow, d: number): void {
    w.days = w.days.includes(d) ? w.days.filter((x) => x !== d) : [...w.days, d].sort();
  }
</script>

<fieldset>
  <legend>Schedule</legend>
  {#each windows as w, i (i)}
    <div class="window">
      {#each dayNames as name, d (d)}
        <label class="check"><input type="checkbox" checked={w.days.includes(d)} onchange={() => toggle(w, d)} /> {name}</label>
      {/each}
      <label>From <input type="time" required bind:value={w.start} /></label>
      <label>To <input type="time" required bind:value={w.end} /></label>
      <button type="button" class="link" onclick={() => windows.splice(i, 1)}>Remove</button>
    </div>
  {/each}
  <button type="button" class="link" onclick={() => windows.push(newWindow())}>Add a window</button>
  <span class="muted">
    {#if windows.length === 0}No window: the profile runs at any time.{:else}Queued jobs start only inside a window. A running job finishes.{/if}
    Times use the server time zone{zone ? ` (${zone})` : ""}. A window that ends before it starts runs past midnight.
  </span>
</fieldset>

<style>
  .window {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem 0.75rem;
    align-items: center;
    margin-bottom: 0.5rem;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }
</style>
