<script lang="ts">
  import tmdbLogo from "../../assets/tmdb-logo.svg";
  import type { ProviderStatus } from "../api/client";

  interface Props {
    providers: ProviderStatus[];
  }
  const { providers }: Props = $props();

  const labels: Record<string, string> = { tmdb: "TMDB", fanarttv: "fanart.tv" };
  const sources: Record<string, string> = {
    builtin: "Skein's built-in key",
    env: "your key (environment)",
    none: "no key, off",
  };
</script>

<section class="card">
  <h2>Metadata providers</h2>
  <ul>
    {#each providers as p (p.name)}
      <li>
        <strong>{labels[p.name] ?? p.name}</strong>
        <span class:off={!p.enabled}>{p.enabled ? "on" : "off"}</span>
        <span class="muted">{sources[p.keySource] ?? p.keySource}</span>
        {#if p.name === "fanarttv"}
          <span class="muted">{p.personalKey ? "personal key set" : "no personal key (new art ~7 days late)"}</span>
        {/if}
      </li>
    {/each}
  </ul>
  <div class="credit">
    <a href="https://www.themoviedb.org/" target="_blank" rel="noreferrer">
      <img src={tmdbLogo} alt="The Movie Database (TMDB)" height="14" />
    </a>
    <p>This product uses the TMDB API but is not endorsed or certified by TMDB.</p>
    <p>
      Logos, clear art, banners and disc art from
      <a href="https://fanart.tv/" target="_blank" rel="noreferrer">fanart.tv</a>.
    </p>
  </div>
</section>

<style>
  .card {
    max-width: 32rem;
    margin-top: 1.25rem;
    padding: 1.25rem 1.5rem;
    border: 1px solid var(--line);
    border-radius: 0.5rem;
    background: var(--panel);
  }
  h2 {
    margin: 0 0 0.75rem;
  }
  ul {
    list-style: none;
    padding: 0;
    margin: 0 0 1rem;
    display: grid;
    gap: 0.4rem;
  }
  li {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    align-items: baseline;
  }
  .off {
    color: var(--error);
  }
  .muted,
  .credit p {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .credit p {
    margin: 0.4rem 0 0;
  }
</style>
