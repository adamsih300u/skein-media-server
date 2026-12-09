<script lang="ts">
  import { getBudget } from "../api/endpoints";
  import type { Preferences } from "../api/client";
  import { allowanceText } from "../budget";
  import { preferences } from "../preferences.svelte";
  import { href } from "../router.svelte";

  let allowance = $state<string | null>(null);
  $effect(() => {
    getBudget().then(
      (b) => (allowance = allowanceText(b)),
      () => {},
    );
  });

  let prefError = $state<string | null>(null);
  $effect(() => {
    void preferences.refresh();
  });

  async function change(patch: Partial<Preferences>): Promise<void> {
    prefError = null;
    try {
      await preferences.save(patch);
    } catch (e) {
      prefError = e instanceof Error ? e.message : String(e);
    }
  }
</script>

<div>
  {#if allowance}
    <h2>Viewing time</h2>
    <p class="muted">{allowance}</p>
  {/if}
  <h2>Recommendations</h2>
  <label class="check">
    <input
      type="checkbox"
      disabled={!preferences.current}
      checked={preferences.current?.acceptRecommendations ?? false}
      onchange={(e) => change({ acceptRecommendations: e.currentTarget.checked })}
    />
    Let others recommend things to me
  </label>
  <h2>Wrapped</h2>
  <label class="check">
    <input type="checkbox" disabled={!preferences.current} checked={preferences.wrapped} onchange={(e) => change({ wrapped: e.currentTarget.checked })} />
    Show my Wrapped, the year-in-review story
  </label>
  {#if preferences.wrapped}<p class="muted"><a href={href("/wrapped")}>Open my Wrapped</a></p>{/if}
  {#if prefError}<p class="error">{prefError}</p>{/if}
</div>

<style>
  div {
    max-width: 34rem;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 1rem;
  }
  .muted {
    color: var(--muted);
    margin: 0;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
