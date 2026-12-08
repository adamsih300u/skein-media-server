<script lang="ts">
  import { untrack } from "svelte";
  import type { LanguageCategory, LanguageSettings } from "../../api/client";
  import "../settings-form.css";

  // The one word list that applies to every filtered user.
  interface Props {
    settings: LanguageSettings;
    onsave: (s: LanguageSettings) => Promise<void>;
  }
  const { settings, onsave }: Props = $props();

  const labels: Record<LanguageCategory, string> = {
    strong: "Strong",
    mild: "Mild",
    blasphemy: "Blasphemy",
    sexual: "Sexual",
  };
  const all = Object.keys(labels) as LanguageCategory[];

  // Taken once, so a refresh of the queue does not undo what you are typing.
  let categories = $state(untrack(() => [...settings.categories]));
  let always = $state(untrack(() => settings.always.join("\n")));
  let never = $state(untrack(() => settings.never.join("\n")));
  let saved = $state(false);

  const words = (text: string): string[] => text.split(/[\s,]+/).filter(Boolean);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    await onsave({ ...settings, categories, always: words(always), never: words(never) });
    saved = true;
  }
</script>

<form class="settings" onsubmit={submit} oninput={() => (saved = false)}>
  {#each all as c (c)}
    <label class="row">
      <input type="checkbox" value={c} bind:group={categories} />
      {labels[c]}
    </label>
  {/each}
  <label>Always mute, one word per line<textarea rows="4" bind:value={always}></textarea></label>
  <label>Never mute, one word per line<textarea rows="4" bind:value={never}></textarea></label>
  <div class="row">
    <button>Save</button>
    {#if saved}<span class="muted">Saved. It applies the next time a title plays.</span>{/if}
  </div>
</form>

<style>
  .settings label.row {
    display: flex;
  }
</style>
