<script lang="ts">
  import ConvertProfiles from "./ConvertProfiles.svelte";
  import ConvertQueue from "./ConvertQueue.svelte";
</script>

<h2>Library conversion</h2>
<p class="note">
  Rewrites the files on disk, one time. It does not change live transcoding, which converts a video while it plays.
</p>
<ConvertProfiles />
<ConvertQueue />

<style>
  .note {
    margin: 0 0 1rem;
    padding: 0.5rem 0.75rem;
    border-left: 3px solid var(--accent);
    background: #ffffff0a;
    color: var(--muted);
    font-size: 0.9rem;
    max-width: 40rem;
  }
</style>
