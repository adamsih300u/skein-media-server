<script lang="ts">
  import { changeLanguageTitle } from "../../api/languageEndpoints";
  import { href } from "../../router.svelte";

  // Admin: queue this title for the language filter.
  const { itemId }: { itemId: string } = $props();

  let result = $state<string | null>(null);
  let busy = $state(false);

  async function add(): Promise<void> {
    busy = true;
    try {
      const n = await changeLanguageTitle(itemId, "add");
      result = n === 0 ? "Already in the list" : n === 1 ? "Added" : `Added ${n} titles`;
    } catch (e) {
      result = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }
</script>

<button disabled={busy} onclick={add}>Filter language</button>
{#if result}<a href={href("/admin/language")}>{result}</a>{/if}
