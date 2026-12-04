<script lang="ts">
  import type { ItemDetail } from "../api/client";

  type Stream = ItemDetail["streams"][number];
  interface Props {
    streams: Stream[];
  }
  const { streams }: Props = $props();

  function describe(s: Stream): string {
    const parts: string[] = [s.codec.toUpperCase()];
    if (s.profile) parts.push(s.profile);
    if (s.width && s.height) parts.push(`${s.width}×${s.height}`);
    if (s.frameRate) parts.push(`${s.frameRate.toFixed(3).replace(/\.?0+$/, "")} fps`);
    if (s.bitDepth && s.bitDepth > 8) parts.push(`${s.bitDepth}-bit`);
    if (s.channels) parts.push(`${s.channels} ch`);
    if (s.title) parts.push(s.title);
    return parts.join(" · ");
  }
</script>

{#if streams.length}
  <table>
    <tbody>
      {#each streams as s (s.index)}
        <tr>
          <th>{s.type}</th>
          <td>{describe(s)}</td>
          <td class="lang">{s.language ?? ""}{s.default ? " · default" : ""}{s.forced ? " · forced" : ""}</td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
  table {
    border-collapse: collapse;
    font-size: 0.9rem;
    margin: 1rem 0;
  }
  th {
    text-align: left;
    text-transform: capitalize;
    color: var(--muted);
    font-weight: 500;
    padding: 0.3rem 1.5rem 0.3rem 0;
  }
  td {
    padding: 0.3rem 1.5rem 0.3rem 0;
  }
  .lang {
    color: var(--muted);
  }
</style>
