<script lang="ts">
  import { preferences } from "../preferences.svelte";

  let error = $state<string | null>(null);
  $effect(() => {
    void preferences.refresh();
  });

  const choices = $derived(preferences.current?.audioLanguageChoices ?? []);

  async function change(audioLanguage: string): Promise<void> {
    error = null;
    try {
      await preferences.save({ audioLanguage });
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
</script>

<div>
  <h2>Audio language</h2>
  <p class="muted">Every title starts in this language when the file has it. Pick another track in the player to change one viewing.</p>
  <select
    aria-label="Audio language"
    disabled={!preferences.current}
    value={preferences.current?.audioLanguage ?? ""}
    onchange={(e) => change(e.currentTarget.value)}
  >
    <option value="">File default</option>
    {#each choices as c (c.code)}
      <option value={c.code}>{c.name}</option>
    {/each}
  </select>
  {#if error}<p class="error">{error}</p>{/if}
</div>

<style>
  div {
    max-width: 34rem;
  }
  .muted {
    color: var(--muted);
  }
  select {
    min-width: 14rem;
  }
  .error {
    color: var(--error);
  }
</style>
