<script lang="ts">
  import ApiKeysPanel from "./ApiKeysPanel.svelte";
</script>

<h2>Jellyfin keys</h2>
<p class="muted">
  For tools such as WatchState. Add Skein there as a <b>Jellyfin</b> server at <code>{location.origin}</code>. A key
  acts as you, without admin rights.
</p>
<ApiKeysPanel scope="app" suggest="WatchState" />

<style>
  .muted {
    color: var(--muted);
  }
</style>
