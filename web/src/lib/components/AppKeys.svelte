<script lang="ts">
  import ApiKeysPanel from "./ApiKeysPanel.svelte";
</script>

<h2>Sync tools and apps (Jellyfin keys)</h2>
<p class="muted">
  For WatchState and other tools that ask for a Jellyfin API key. Add Skein there as a <b>Jellyfin</b> server at
  <code>{location.origin}</code>. A key sees and changes only your own watched marks and has no admin rights. To sync everyone with one key, an admin
  makes a server key under Admin, API keys.
</p>
<ApiKeysPanel scope="app" suggest="WatchState" />

<style>
  .muted {
    color: var(--muted);
  }
</style>
