<script lang="ts">
  import type { NetworkSettingsView } from "../api/client";
  import { getNetworkSettings, setNetworkSettings } from "../api/endpoints";
  import "./settings-form.css";

  let view = $state<NetworkSettingsView | null>(null);
  let networks = $state("");
  let mbps = $state<number | null>(null);
  let busy = $state(false);
  let saved = $state(false);
  let error = $state<string | null>(null);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

  function show(next: NetworkSettingsView): void {
    view = next;
    networks = next.settings.localNetworks.join("\n");
    mbps = next.settings.remoteMaxKbps ? next.settings.remoteMaxKbps / 1000 : null;
  }

  $effect(() => {
    getNetworkSettings()
      .then(show)
      .catch((err: unknown) => (error = message(err)));
  });

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    saved = false;
    error = null;
    try {
      const localNetworks = networks.split(/[\s,]+/).filter(Boolean);
      show(await setNetworkSettings({ localNetworks, remoteMaxKbps: Math.round((mbps ?? 0) * 1000) }));
      saved = true;
    } catch (err) {
      error = message(err);
    } finally {
      busy = false;
    }
  }
</script>

<h2>Network</h2>
{#if view}
  <form class="settings" onsubmit={save}>
    <label>
      Limit for each stream away from home (Mbps)
      <input type="number" min="0.7" max="200" step="any" placeholder="No limit" bind:value={mbps} />
    </label>
    <label>
      Local networks, one per line
      <textarea rows="7" spellcheck="false" bind:value={networks}></textarea>
    </label>
    <p class="muted">Leave the list empty to restore the usual home network ranges.</p>
    <p class="muted">
      You are connecting from {view.yourAddress}, which counts as {view.yourAddressIsLocal ? "local" : "away from home"}.
    </p>
    {#if view.untrustedProxy}
      <p class="error">
        A proxy in front of Skein is not trusted, so every viewer may look local. Add its address to
        SKEIN_TRUSTED_PROXIES.
      </p>
    {/if}
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row">
      <button class="primary" disabled={busy}>Save</button>
      {#if saved}<span class="muted">Saved.</span>{/if}
    </div>
  </form>
{:else if error}
  <p class="settings error">{error}</p>
{/if}
