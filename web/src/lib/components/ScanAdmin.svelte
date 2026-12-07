<script lang="ts">
  import { getScanSettings, setScanSettings } from "../api/keyEndpoints";
  import ApiKeysPanel from "./ApiKeysPanel.svelte";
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

<h2>Sonarr, Radarr and Lidarr</h2>
<p class="muted">
  Have them tell Skein as soon as files change. In each app, add <b>Settings, Connect, Webhook</b>, tick the import,
  upgrade, rename and delete triggers, and fill in:
</p>
<dl>
  <dt>URL</dt>
  <dd><code>{location.origin}/api/v1/hooks/scan</code></dd>
  <dt>Method</dt>
  <dd>POST</dd>
  <dt>Username</dt>
  <dd>anything, for example <code>skein</code></dd>
  <dt>Password</dt>
  <dd>a scan key from below</dd>
</dl>
<p class="muted">A scan key can only ask for scans. Scripts may send it as an <code>X-Api-Key</code> header.</p>
<ApiKeysPanel scope="scan" suggest="Sonarr" />

<style>
  .muted,
  dt {
    color: var(--muted);
  }
  dl {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: 0.4rem 1rem;
  }
  dd {
    margin: 0;
    overflow-wrap: anywhere;
  }
</style>
