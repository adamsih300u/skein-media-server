<script lang="ts">
  import type { PartyInfo } from "../lib/api/client";
  import { getParty } from "../lib/api/partyEndpoints";
  import Player from "../lib/components/Player.svelte";
  import PartyInvite from "../lib/components/PartyInvite.svelte";
  import { router, href } from "../lib/router.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  let info = $state<PartyInfo | null>(null);
  let error = $state<string | null>(null);
  let watching = $state(false);
  let copied = $state(false);

  const link = $derived(`${location.origin}${href(`/party/${id}`)}`);

  $effect(() => {
    getParty(id).then(
      (p) => (info = p),
      () => (error = "This room is gone, or the title isn't available to you."),
    );
  });

  async function copy(): Promise<void> {
    await navigator.clipboard.writeText(link).then(() => (copied = true), () => {});
  }
</script>

<main>
  {#if error}
    <p class="error">{error}</p>
  {:else if info}
    <h1>Watch together</h1>
    <p>{info.itemName}</p>
    <p class="muted">Anyone with an account here who can see this title can join with this link. Everyone in the room plays, pauses and skips together.</p>
    <p class="share">
      <input readonly value={link} aria-label="Room link" onfocus={(e) => e.currentTarget.select()} />
      <button onclick={() => void copy()}>{copied ? "Copied" : "Copy link"}</button>
    </p>
    <p><button class="primary" onclick={() => (watching = true)}>Join the room</button></p>
    <PartyInvite partyId={id} itemId={info.itemId} />
    {#if watching}
      <Player id={info.itemId} name={info.itemName} party={id} onclose={() => ((watching = false), router.back())} />
    {/if}
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem;
    max-width: 40rem;
  }
  .share {
    display: flex;
    gap: 0.5rem;
  }
  .share input {
    flex: 1;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
