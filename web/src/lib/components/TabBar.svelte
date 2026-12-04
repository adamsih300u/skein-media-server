<script lang="ts">
  export interface Tab {
    id: string;
    label: string;
    href: string;
  }
  interface Props {
    tabs: readonly Tab[];
    active: string;
    label: string;
  }
  const { tabs, active, label }: Props = $props();
</script>

<nav aria-label={label}>
  {#each tabs as t (t.id)}
    <a href={t.href} data-replace aria-current={t.id === active ? "page" : undefined}>{t.label}</a>
  {/each}
</nav>

<style>
  nav {
    display: flex;
    gap: 0.25rem;
    box-shadow: inset 0 -1px 0 var(--line);
    margin-bottom: 1.5rem;
    overflow-x: auto;
    overflow-y: hidden;
  }
  a {
    padding: 0.6rem 1rem;
    color: var(--muted);
    text-decoration: none;
    border-bottom: 2px solid transparent;
    white-space: nowrap;
  }
  a:hover {
    color: inherit;
  }
  a[aria-current="page"] {
    color: inherit;
    border-bottom-color: var(--accent);
  }
</style>
