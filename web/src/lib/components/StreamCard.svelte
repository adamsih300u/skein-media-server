<script lang="ts">
  import type { ActiveStream } from "../api/client";
  import { clock } from "../format";

  interface Props {
    stream: ActiveStream;
  }
  const { stream }: Props = $props();

  // An admin who hides a library from themselves gets no picture of it.
  let noArt = $state(false);
  const art = $derived(stream.artItemId ? `/api/v1/items/${stream.artItemId}/images/primary?maxWidth=180` : undefined);
  const done = $derived(stream.durationMs > 0 ? Math.min((stream.positionMs / stream.durationMs) * 100, 100) : 0);
  const time = $derived(stream.durationMs > 0 ? `${clock(stream.positionMs)} / ${clock(stream.durationMs)}` : "Live");
  const who = $derived([stream.userName, stream.deviceName, stream.client, stream.away ? "away from home" : "at home"].filter(Boolean).join(" · "));
  const d = $derived(stream.delivery);
</script>

<article>
  {#if art && !noArt}<img src={art} alt="" onerror={() => (noArt = true)} />{:else}<div class="img"></div>{/if}
  <div class="body">
    <strong>{stream.title}</strong>
    <span class="muted">{stream.subtitle}</span>
    <span class="muted">{who}</span>
    <div class="rail"><i style:width="{done}%"></i></div>
    <span class="muted">{stream.paused ? "Paused" : "Playing"} · {time}</span>
    <span class="how" class:converting={d?.mode === "transcode"}>
      {d?.label ?? "Delivery not known"}{d?.placement ? ` · ${d.placement}` : ""}
    </span>
    {#if d && d.reasons.length > 0}<span class="muted">Because: {d.reasons.join("; ")}</span>{/if}
  </div>
</article>

<style>
  article {
    display: flex;
    gap: 1rem;
    padding: 0.75rem;
    border: 1px solid var(--line);
    border-radius: 0.5rem;
    background: var(--panel);
  }
  img,
  .img {
    flex: none;
    width: 4.5rem;
    height: 6.75rem;
    object-fit: contain;
    border-radius: 0.3rem;
    background: var(--bg);
  }
  .body {
    flex: 1;
    min-width: 0;
    display: grid;
    gap: 0.2rem;
    align-content: start;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .rail {
    height: 4px;
    border-radius: 2px;
    background: #fff2;
  }
  .rail i {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: var(--accent);
  }
  .how {
    font-size: 0.85rem;
    font-weight: 600;
  }
  .converting {
    color: var(--accent);
  }
</style>
