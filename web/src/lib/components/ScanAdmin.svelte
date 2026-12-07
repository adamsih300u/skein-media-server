<script lang="ts">
  import { getScanSettings, setScanSettings } from "../api/keyEndpoints";
  import { href } from "../router.svelte";
  import "./settings-form.css";

  const choices: [number, string][] = [
    [0, "Off"],
    [15, "Every 15 minutes"],
    [60, "Every hour"],
    [360, "Every 6 hours"],
    [720, "Every 12 hours"],
    [1440, "Once a day"],
  ];

  let minutes = $state<number | null>(null);
  let saved = $state(false);
  let error = $state<string | null>(null);

  const fail = (e: unknown): void => void (error = e instanceof Error ? e.message : String(e));
  $effect(() => void getScanSettings().then((s) => void (minutes = s.intervalMinutes), fail));

  async function save(next: number): Promise<void> {
    saved = false;
    error = null;
    await setScanSettings({ intervalMinutes: next }).then((s) => ((minutes = s.intervalMinutes), (saved = true)), fail);
  }
</script>

<h2>Timed scan</h2>
{#if minutes !== null}
  <form class="settings" onsubmit={(e) => e.preventDefault()}>
    <label>
      Look for new and removed files
      <select value={minutes} onchange={(e) => save(Number(e.currentTarget.value))}>
        {#each choices as [value, label] (value)}
          <option {value}>{label}</option>
        {/each}
      </select>
    </label>
    {#if saved}<p class="muted">Saved.</p>{/if}
    {#if error}<p class="error">{error}</p>{/if}
  </form>
{:else if error}
  <p class="settings error">{error}</p>
{/if}

<p class="muted">
  Sonarr, Radarr and Lidarr can also report changes at once. Set that up under <a href={href("/admin/keys")}>API keys</a>.
</p>

<style>
  .muted {
    color: var(--muted);
  }
</style>
