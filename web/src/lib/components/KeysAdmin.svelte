<script lang="ts">
  import ApiKeysPanel from "./ApiKeysPanel.svelte";
  import ArrKeys from "./ArrKeys.svelte";
</script>

<h2>Sync for all users (server keys)</h2>
<p class="muted">
  For WatchState and other sync tools. Add Skein there as a <b>Jellyfin</b> server at <code>{location.origin}</code>,
  then pick users. One key reads and changes <b>every user's</b> watched marks and favorites, so guard it like an admin
  password. It can't play media or change accounts.
</p>
<ApiKeysPanel scope="server" suggest="WatchState" />

<ArrKeys />

<style>
  .muted {
    color: var(--muted);
  }
</style>
