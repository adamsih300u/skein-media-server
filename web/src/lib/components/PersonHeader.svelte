<script lang="ts">
  import type { PersonDetail } from "../api/client";
  import { personImageUrl } from "../images";

  // The photo, name, roles and bio of a person (ADR 0053, 0068). The bio
  // carries its source under it.
  interface Props {
    person: PersonDetail;
  }
  const { person }: Props = $props();

  const facts = $derived(
    [...person.roles, person.birthYear ? `born ${person.birthYear}` : ""].filter(Boolean).join(" · "),
  );
</script>

<header>
  {#if person.imageTag}
    <img src={personImageUrl(person.id, person.imageTag)} alt="" width="150" height="225" />
  {/if}
  <div>
    <h1>{person.name}</h1>
    {#if facts}<p class="facts">{facts}</p>{/if}
    {#if person.bio}
      <p class="bio">{person.bio}</p>
      {#if person.bioSource}
        <p class="source">
          Source:
          <a href={person.bioSource.url} target="_blank" rel="noreferrer">{person.bioSource.name}</a>{#if person.bioSource.licence}, {person.bioSource.licence}{/if}
        </p>
      {/if}
    {/if}
  </div>
</header>

<style>
  header {
    display: flex;
    gap: 1.5rem;
    align-items: flex-start;
    margin-bottom: 1.5rem;
  }
  img {
    width: 150px;
    height: 225px;
    object-fit: cover;
    border-radius: 0.5rem;
    background: var(--panel);
    flex: none;
  }
  h1 {
    margin: 0 0 0.25rem;
    font-size: 1.5rem;
  }
  .facts,
  .source {
    margin: 0 0 0.75rem;
    color: var(--muted);
    font-size: 0.85rem;
  }
  .bio {
    max-width: 60ch;
    margin: 0 0 0.5rem;
    line-height: 1.5;
    white-space: pre-line;
  }
</style>
