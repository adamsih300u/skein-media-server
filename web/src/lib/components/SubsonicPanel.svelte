<script lang="ts">
  import type { SubsonicAccess } from "../api/client";
  import { getSubsonicAccess, resetSubsonicAccess } from "../api/musicEndpoints";

  let access = $state<SubsonicAccess | null>(null);
  let shown = $state(false);
  let error = $state<string | null>(null);

  const fail = (e: unknown): void => void (error = e instanceof Error ? e.message : String(e));
  $effect(() => void getSubsonicAccess().then((a) => void (access = a), fail));

  async function reset(): Promise<void> {
    if (!confirm("Clients using the old app password will stop working. Continue?")) return;
    await resetSubsonicAccess().then((a) => ((access = a), (shown = true)), fail);
  }
</script>

<h2>Music apps (Subsonic)</h2>
<p class="muted">
  Point a Subsonic or OpenSubsonic app (Symfonium, DSub, Feishin and others) at
  <code>{location.origin}</code> and sign in with this app password. It is separate from your login
  password, and the app sees only the music you can see here.
</p>
{#if error}<p class="error">{error}</p>{/if}
{#if access}
  <dl>
    <dt>Username</dt>
    <dd><code>{access.username}</code></dd>
    <dt>App password</dt>
    <dd>
      <code>{shown ? access.appPassword : "••••••••••••"}</code>
      <button class="link" onclick={() => (shown = !shown)}>{shown ? "Hide" : "Show"}</button>
      <button class="link" onclick={reset}>Make a new one</button>
    </dd>
  </dl>
{/if}

<style>
  dl {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: 0.4rem 1rem;
  }
  dt,
  .muted {
    color: var(--muted);
  }
  dd {
    margin: 0;
  }
  .error {
    color: var(--error);
  }
</style>
