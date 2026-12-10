<script lang="ts">
  import type { LanguageFilter, LanguageSettings } from "../../api/client";
  import { getLanguageFilter, saveLanguageSettings } from "../../api/languageEndpoints";
  import LanguageTitles from "./LanguageTitles.svelte";
  import LanguageWords from "./LanguageWords.svelte";

  // Admin > Language filter: the queue and the word list.
  let view = $state<LanguageFilter | null>(null);
  let error = $state<string | null>(null);

  async function refresh(): Promise<void> {
    try {
      view = await getLanguageFilter();
      error = null;
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  async function save(settings: LanguageSettings): Promise<void> {
    try {
      await saveLanguageSettings(settings);
      await refresh();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  const active = $derived(view?.titles.some((t) => t.state === "queued" || t.state === "running") ?? false);
  $effect(() => {
    void refresh();
  });
  $effect(() => {
    if (!active) return;
    const t = setInterval(() => void refresh(), 5000);
    return () => clearInterval(t);
  });
</script>

{#if error}<p class="error">{error}</p>{/if}
{#if view}
  {#if !view.speechReady}
    <p class="error">No speech engine is free, so titles wait. A worker with speech is busy with a video or none is connected. To use this server's engine, add <code>COMPOSE_PROFILES=language-filter</code> to <code>.env</code> and run <code>docker compose up -d --build</code>.</p>
  {/if}
  <p>Turn the filter on for a person in <strong>Admin &gt; Users</strong>.</p>
  <h2>Titles</h2>
  <LanguageTitles titles={view.titles} paused={view.settings.paused} onpause={(paused) => view && save({ ...view.settings, paused })} onchange={refresh} />
  <h2>Words</h2>
  <LanguageWords settings={view.settings} onsave={save} />
{/if}

<style>
  h2 {
    font-size: 1.1rem;
    margin: 1.5rem 0 0.75rem;
  }
  .error {
    color: var(--error);
  }
</style>
