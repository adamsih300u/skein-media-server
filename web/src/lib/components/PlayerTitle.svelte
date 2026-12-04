<script lang="ts">
  // What is playing: the title's clear logo when it has one, else its name,
  // with the year (or episode code) beneath.
  interface Props {
    name: string;
    /** Year, or season and episode, shown under the title. */
    detail?: string | undefined;
    logo?: string | undefined;
  }
  const { name, detail, logo }: Props = $props();
  let logoFailed = $state(false);
</script>

<div class="title">
  {#if logo && !logoFailed}
    <img src={logo} alt={name} onerror={() => (logoFailed = true)} />
  {:else}
    <strong>{name}</strong>
  {/if}
  {#if detail}<span>{detail}</span>{/if}
</div>

<style>
  .title {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    min-width: 0;
    text-shadow: 0 1px 8px #000;
  }
  img {
    max-width: min(22rem, 40vw);
    max-height: 5rem;
    object-fit: contain;
    object-position: left bottom;
    filter: drop-shadow(0 1px 6px #000a);
  }
  strong {
    font-size: 1.4rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  span {
    color: #ffffffc0;
  }
</style>
