<script lang="ts">
  import type { IconName } from "../playback/icons";
  import Icon from "./Icon.svelte";

  interface Props {
    href: string;
    icon: IconName;
    /** Accessible name and tooltip. */
    label: string;
  }
  const { href, icon, label }: Props = $props();
</script>

<a class="round" {href} aria-label={label} title={label}><Icon name={icon} size={20} /></a>

<style>
  .round {
    display: grid;
    place-items: center;
    width: 2.2rem;
    height: 2.2rem;
    border-radius: 50%;
    color: var(--muted);
    text-decoration: none;
  }
  .round:hover {
    color: var(--text);
    background: var(--panel);
  }
</style>
