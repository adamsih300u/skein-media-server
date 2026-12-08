<script lang="ts">
  import { copyText } from "../clipboard";
  import Icon from "./Icon.svelte";

  // A copy icon. Where the browser refuses the clipboard, it shows the text.
  interface Props {
    label: string;
    value: () => Promise<string>;
  }
  const { label, value }: Props = $props();

  let copied = $state(false);
  let fallback = $state<string | null>(null);
  let error = $state<string | null>(null);

  async function copy(): Promise<void> {
    error = fallback = null;
    const text = value();
    try {
      await copyText(text);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      await text.then(
        (t) => (fallback = t),
        (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
      );
    }
  }
</script>

<button type="button" onclick={copy} title={copied ? "Copied" : label} aria-label={label}>
  <Icon name={copied ? "check" : "copy"} size={16} />
</button>
{#if fallback}<code>{fallback}</code>{/if}
{#if error}<span class="error">{error}</span>{/if}

<style>
  button {
    border: 0;
    background: none;
    padding: 0.15rem;
    color: var(--muted);
    cursor: pointer;
    vertical-align: middle;
  }
  code {
    overflow-wrap: anywhere;
    user-select: all;
  }
  .error {
    color: var(--error);
  }
</style>
