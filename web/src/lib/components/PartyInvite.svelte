<script lang="ts">
  import type { Recipient } from "../api/client";
  import { getRecommendTargets } from "../api/endpoints";
  import { inviteToParty } from "../api/partyEndpoints";

  // Invite people to a room. The server decides who is listed; the invite
  // shows on their Home page (ADR 0065).
  interface Props {
    partyId: string;
    itemId: string;
  }
  const { partyId, itemId }: Props = $props();

  let people = $state<Recipient[]>([]);
  let invited = $state<ReadonlySet<string>>(new Set());
  let message = $state<string | null>(null);
  let failed = $state(false);

  $effect(() => {
    getRecommendTargets(itemId).then(
      (t) => (people = t.candidates),
      () => (people = []),
    );
  });

  async function invite(person: Recipient): Promise<void> {
    failed = false;
    try {
      await inviteToParty(partyId, person.id);
      invited = new Set([...invited, person.id]);
      message = `Invited ${person.name}.`;
    } catch (e) {
      failed = true;
      message = e instanceof Error ? e.message : String(e);
    }
  }
</script>

{#if people.length > 0}
  <h2>Invite</h2>
  <ul>
    {#each people as person (person.id)}
      <li>
        <span>{person.name}</span>
        <button type="button" disabled={invited.has(person.id)} onclick={() => void invite(person)}>
          {invited.has(person.id) ? "Invited" : "Invite"}
        </button>
      </li>
    {/each}
  </ul>
  {#if message}<p class:error={failed} role="status">{message}</p>{/if}
{/if}

<style>
  ul {
    list-style: none;
    padding: 0;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 0.4rem;
  }
  .error {
    color: var(--error);
  }
</style>
