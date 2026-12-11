<script lang="ts">
  import { getSystemInfo } from "../api/endpoints";
  import { API_LEVEL } from "../api/level.gen";
  import { WEB_VERSION } from "../version";
</script>

<div>
  <h2>About</h2>
  {#await getSystemInfo()}
    <p class="muted">Loading</p>
  {:then server}
    <dl>
      <dt>Web client</dt>
      <dd>{WEB_VERSION}</dd>
      <dt>Server</dt>
      <dd>{server.product} {server.version}</dd>
      <dt>API level</dt>
      <dd>{API_LEVEL} (server {server.apiLevel}, oldest client {server.minClientApiLevel})</dd>
    </dl>
  {:catch}
    <p class="error">The server did not answer. Reload the page.</p>
  {/await}
</div>

<style>
  dl {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: 0.4rem 1.25rem;
    margin: 0;
  }
  dt {
    color: var(--muted);
  }
  dd {
    margin: 0;
  }
</style>
