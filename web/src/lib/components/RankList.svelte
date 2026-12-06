<script lang="ts">
  import type { WrappedEntry } from "../api/client";
  import { href } from "../router.svelte";
  import { artUrl } from "../wrapped";

  interface Props {
    title: string;
    entries: WrappedEntry[];
    /** Pictures are square for music and tall for screen and books. */
    shape?: "square" | "tall";
    link?: boolean;
  }
  const { title, entries, shape = "square", link = true }: Props = $props();
</script>

{#if entries.length > 0}
  <section>
    <h2>{title}</h2>
    <ol>
      {#each entries as e, i (e.id)}
        <li>
          <span class="rank">{i + 1}</span>
          <img class={shape} src={artUrl(e.artId, 120)} alt="" loading="lazy" onerror={(ev) => ((ev.currentTarget as HTMLImageElement).style.visibility = "hidden")} />
          <div class="text">
            {#if link}<a href={href(`/item/${e.id}`)}>{e.name}</a>{:else}<strong>{e.name}</strong>{/if}
            {#if e.detail && e.detail !== "movie" && e.detail !== "series"}<span class="muted">{e.detail}</span>{/if}
          </div>
          <span class="plays">{e.plays} {e.plays === 1 ? "play" : "plays"}</span>
        </li>
      {/each}
    </ol>
  </section>
{/if}

<style>
  section {
    margin: 1.5rem 0;
  }
  h2 {
    font-size: 1.1rem;
    margin: 0 0 0.5rem;
  }
  ol {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.8rem;
    padding: 0.45rem 0;
    border-bottom: 1px solid var(--line);
  }
  .rank {
    width: 1.5rem;
    text-align: right;
    font-weight: 700;
    color: var(--muted);
  }
  img {
    flex: none;
    height: 3rem;
    object-fit: cover;
    border-radius: 0.3rem;
    background: var(--line);
  }
  img.square {
    width: 3rem;
  }
  img.tall {
    width: 2rem;
  }
  .text {
    display: grid;
    min-width: 0;
    flex: 1;
  }
  .plays {
    color: var(--muted);
    font-size: 0.85rem;
    white-space: nowrap;
  }
</style>
