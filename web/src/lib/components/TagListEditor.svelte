<script lang="ts">
  // An editable list of lowercase tags, shown as removable chips.
  interface Props {
    label: string;
    hint: string;
    tags: string[];
    disabled: boolean;
    onchange: (next: string[]) => void;
  }
  const { label, hint, tags, disabled, onchange }: Props = $props();

  let draft = $state("");

  function add(e: SubmitEvent): void {
    e.preventDefault();
    const t = draft.trim().toLowerCase();
    draft = "";
    if (t && !tags.includes(t)) onchange([...tags, t]);
  }
</script>

<fieldset>
  <legend>{label}</legend>
  <p class="hint">{hint}</p>
  <div class="chips">
    {#each tags as tag (tag)}
      <span class="chip">
        {tag}
        <button type="button" {disabled} aria-label={`Remove ${tag}`} onclick={() => onchange(tags.filter((t) => t !== tag))}>×</button>
      </span>
    {:else}
      <span class="hint">None</span>
    {/each}
  </div>
  <form onsubmit={add}>
    <input bind:value={draft} {disabled} placeholder="Add a tag" aria-label={`Add to ${label}`} maxlength="64" />
    <button {disabled}>Add</button>
  </form>
</fieldset>

<style>
  fieldset {
    border: 1px solid var(--line);
    border-radius: 0.35rem;
    display: grid;
    gap: 0.5rem;
  }
  .hint {
    color: var(--muted);
    font-size: 0.85rem;
    margin: 0;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 0.35rem;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.1rem 0.2rem 0.1rem 0.6rem;
    border: 1px solid var(--line);
    border-radius: 999px;
    font-size: 0.85rem;
  }
  .chip button {
    border: 0;
    background: none;
    color: var(--muted);
    cursor: pointer;
    padding: 0 0.35rem;
  }
  form {
    display: flex;
    gap: 0.5rem;
  }
</style>
