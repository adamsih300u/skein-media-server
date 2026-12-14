<script lang="ts">
  import type { ItemDetail } from "../api/client";
  import { bytes } from "../format";
  import StreamTable from "./StreamTable.svelte";

  type Version = NonNullable<ItemDetail["versions"]>[number];
  interface Props {
    versions: Version[];
  }
  const { versions }: Props = $props();
</script>

<h3>Files</h3>
<ul>
  {#each versions as v (v.id)}
    <li>
      <strong>{v.name}</strong>
      <span class="meta">
        {[v.container?.toUpperCase(), v.sizeBytes ? bytes(v.sizeBytes) : "", v.lead ? "main file" : ""].filter(Boolean).join(" · ")}
      </span>
      {#if v.path}<code>{v.path}</code>{/if}
      <StreamTable streams={v.streams} />
    </li>
  {/each}
</ul>

<style>
  h3 {
    margin: 1rem 0 0.3rem;
    font-size: 0.95rem;
  }
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
    font-size: 0.9rem;
  }
  li {
    padding: 0.3rem 0;
  }
  .meta {
    color: var(--muted);
    margin-left: 0.6rem;
  }
  code {
    display: block;
    color: var(--muted);
    font-size: 0.8rem;
    word-break: break-all;
  }
</style>
