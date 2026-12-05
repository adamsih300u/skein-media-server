<script lang="ts">
  import type { BudgetLimit } from "../api/client";

  // An account's viewing limit: minutes per rolling window of hours.
  interface Props {
    budget: BudgetLimit | undefined;
    disabled: boolean;
    onsave: (limit: BudgetLimit) => void;
    onclear: () => void;
  }
  const { budget, disabled, onsave, onclear }: Props = $props();

  let minutes = $state(120);
  let hours = $state(24);
  $effect(() => {
    minutes = budget?.maxMinutes ?? 120;
    hours = budget?.windowHours ?? 24;
  });

  function submit(e: SubmitEvent): void {
    e.preventDefault();
    onsave({ maxMinutes: minutes, windowHours: hours });
  }
</script>

<fieldset>
  <legend>Viewing time</legend>
  <form onsubmit={submit}>
    <input type="number" min="1" max="10080" bind:value={minutes} required aria-label="Minutes" />
    <span>minutes per</span>
    <input type="number" min="1" max="168" bind:value={hours} required aria-label="Hours" />
    <span>hours</span>
    <button {disabled}>{budget ? "Update" : "Limit"}</button>
    {#if budget}<button type="button" {disabled} onclick={onclear}>Remove</button>{/if}
  </form>
  <p>Rolling window; a new title can't start once it's used up. Admins are exempt.</p>
</fieldset>

<style>
  fieldset {
    border: 1px solid var(--line);
    border-radius: 0.35rem;
    display: grid;
    gap: 0.4rem;
  }
  form {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
  }
  input {
    width: 5rem;
  }
  p {
    color: var(--muted);
    font-size: 0.85rem;
    margin: 0;
  }
</style>
