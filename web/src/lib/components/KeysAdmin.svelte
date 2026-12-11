<script lang="ts">
  import ApiKeysPanel from "./ApiKeysPanel.svelte";
  import ArrKeys from "./ArrKeys.svelte";
</script>

<h2>Server keys</h2>
<p class="muted">
  Sync all users with a tool such as WatchState. Add Skein there as a <b>Jellyfin</b> server at
  <code>{location.origin}</code>. A server key can change <b>every user's</b> watched marks and favorites, so protect it
  like an admin password.
</p>
<ApiKeysPanel scope="server" suggest="WatchState" />

<h2>Worker keys</h2>
<p class="muted">
  A worker connects with a worker key. Set it as <code>SKEIN_API_KEY</code> on the worker.
</p>
<ApiKeysPanel scope="worker" suggest="Worker" />

<ArrKeys />

<style>
  .muted {
    color: var(--muted);
  }
</style>
