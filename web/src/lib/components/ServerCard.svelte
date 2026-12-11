<script lang="ts">
  import type { SystemInfo } from "../api/client";

  interface Props {
    server: SystemInfo;
  }
  const { server }: Props = $props();
</script>

<section class="card">
  <h2>{server.name}</h2>
  <dl>
    <dt>Version</dt>
    <dd>{server.product} {server.version}</dd>
    <dt>API level</dt>
    <dd>{server.apiLevel}</dd>
    <dt>Jellyfin compat</dt>
    <dd>{server.jellyfinCompat}</dd>
    <dt>Roles</dt>
    <dd>{server.roles.join(", ")}</dd>
    <dt>Server ID</dt>
    <dd><code>{server.id}</code></dd>
  </dl>
</section>

<style>
  .card {
    max-width: 32rem;
    padding: 1.25rem 1.5rem;
    border: 1px solid var(--line);
    border-radius: 0.5rem;
    background: var(--panel);
  }
  h2 {
    margin: 0 0 1rem;
  }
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
