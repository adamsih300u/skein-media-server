<script lang="ts">
  import ApiKeysPanel from "./ApiKeysPanel.svelte";

  const secure = location.protocol === "https:";
</script>

<h2>Sonarr, Radarr and Lidarr</h2>
<p class="muted">
  Have them tell Skein as soon as files change. In each app, add <b>Settings, Connect, Emby / Jellyfin</b> and fill in:
</p>
<dl>
  <dt>Host</dt>
  <dd><code>{location.hostname}</code></dd>
  <dt>Port</dt>
  <dd><code>{location.port || (secure ? "443" : "80")}</code></dd>
  <dt>Use SSL</dt>
  <dd>{secure ? "on" : "off"}</dd>
  <dt>API key</dt>
  <dd>a scan key from below</dd>
  <dt>Send notifications</dt>
  <dd>off</dd>
</dl>
<p class="muted">
  A scan key can only ask for scans. Scripts may instead POST to
  <code>{location.origin}/api/v1/hooks/scan</code> with the key in an <code>X-Api-Key</code> header.
</p>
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
