<script lang="ts">
  import type { Snippet } from "svelte";

  // The frame of a Home tile: a cover with its label over a dark fade.
  interface Props {
    href: string;
    cover: Snippet;
    children: Snippet;
    oncontextmenu?: (e: MouseEvent) => void;
  }
  const { href, cover, children, oncontextmenu }: Props = $props();
</script>

<a {href} {oncontextmenu}>
  {@render cover()}
  <div class="label">{@render children()}</div>
</a>

<style>
  a {
    position: relative;
    display: block;
    width: 16rem;
    border: 1px solid var(--line);
    border-radius: 0.6rem;
    overflow: hidden;
    color: inherit;
    text-decoration: none;
    transition: transform 0.15s, border-color 0.15s;
  }
  a:hover,
  a:focus-visible {
    border-color: var(--accent);
    outline: none;
    transform: translateY(-2px);
  }
  /* White on a dark fade: readable on any theme color or poster. */
  .label {
    position: absolute;
    inset: auto 0 0;
    display: grid;
    gap: 0.1rem;
    padding: 1.6rem 0.9rem 0.6rem;
    background: linear-gradient(transparent, rgb(0 0 0 / 0.8));
    color: #fff;
  }
  .label :global(span) {
    color: rgb(255 255 255 / 0.75);
    font-size: 0.85rem;
  }
  @media (prefers-reduced-motion: reduce) {
    a {
      transition: none;
    }
  }
</style>
