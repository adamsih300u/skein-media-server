<script lang="ts">
  import { home } from "../home.svelte";
  import { preferences } from "../preferences.svelte";

  let error = $state<string | null>(null);
  $effect(() => {
    void preferences.refresh();
  });

  const choices = $derived(preferences.current?.continueDaysChoices ?? []);

  async function change(days: number): Promise<void> {
    error = null;
    try {
      await preferences.save({ continueDays: days });
      void home.refresh();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
</script>

<div>
  <h2>Continue watching</h2>
  <p class="muted">Home lists unfinished titles and the next episode of your shows. A title you last watched before this limit leaves the list.</p>
  <label>
    Show titles watched in the last
    <select
      disabled={!preferences.current}
      value={preferences.current?.continueDays ?? 90}
      onchange={(e) => change(Number(e.currentTarget.value))}
    >
      {#each choices as c (c.days)}
        <option value={c.days}>{c.name}</option>
      {/each}
    </select>
  </label>
  {#if error}<p class="error">{error}</p>{/if}
</div>

<style>
  div {
    max-width: 34rem;
  }
  .muted {
    color: var(--muted);
  }
  label {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }
  .error {
    color: var(--error);
  }
</style>
