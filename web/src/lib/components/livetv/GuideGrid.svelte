<script lang="ts">
  import type { LiveChannel, LiveGuide, LiveProgram } from "../../api/client";
  import { liveLogoUrl } from "../../api/livetvEndpoints";
  import { blocks, marks } from "../../livetv/guide";

  // Channels down the side, time across the top.
  interface Props {
    guide: LiveGuide;
    now: number;
    onplay: (channel: LiveChannel) => void;
    onpick: (channel: LiveChannel, program: LiveProgram) => void;
  }
  const { guide, now, onplay, onpick }: Props = $props();

  const clock = new Intl.DateTimeFormat(undefined, { hour: "numeric", minute: "2-digit" });
  const nowAt = $derived((now - Date.parse(guide.from)) / (Date.parse(guide.to) - Date.parse(guide.from)));
</script>

<div class="scroll">
  <div class="grid">
    <div class="row head">
      <span class="channel"></span>
      <div class="times">
        {#each marks(guide.from, guide.to) as t (t)}<span>{clock.format(t)}</span>{/each}
      </div>
    </div>
    {#each guide.channels as channel (channel.id)}
      <div class="row">
        <button type="button" class="channel" onclick={() => onplay(channel)} title={`Watch ${channel.name}`}>
          {#if channel.hasLogo}<img src={liveLogoUrl(channel.id)} alt="" loading="lazy" />{/if}
          <span class="number">{channel.number}</span>
          <span class="name">{channel.name}</span>
        </button>
        <div class="listings">
          {#each blocks(channel.programs, guide.from, guide.to) as b (b.program.start)}
            <button
              type="button"
              class="program"
              class:on={Date.parse(b.program.start) <= now && now < Date.parse(b.program.stop)}
              style:left={`${b.left}%`}
              style:width={`${b.width}%`}
              onclick={() => onpick(channel, b.program)}
            >
              {b.program.title}
            </button>
          {:else}
            <span class="none">No listings</span>
          {/each}
          {#if nowAt >= 0 && nowAt <= 1}<i class="now" style:left={`${nowAt * 100}%`}></i>{/if}
        </div>
      </div>
    {/each}
  </div>
</div>

<style>
  .scroll {
    overflow-x: auto;
  }
  .grid {
    min-width: 52rem;
  }
  .row {
    display: grid;
    grid-template-columns: 12rem 1fr;
    gap: 2px;
    margin-bottom: 2px;
  }
  .times {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    color: var(--muted);
    font-size: 0.8rem;
  }
  button.channel {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    text-align: left;
    position: sticky;
    left: 0;
    z-index: 1;
    overflow: hidden;
  }
  img {
    width: 2rem;
    height: 2rem;
    object-fit: contain;
  }
  .number {
    color: var(--muted);
  }
  .name,
  .program {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .listings {
    position: relative;
    min-height: 3rem;
  }
  .program {
    position: absolute;
    top: 0;
    bottom: 0;
    padding: 0 0.5rem;
    text-align: left;
    background: var(--panel);
    border: 1px solid var(--line);
  }
  .program.on {
    border-color: var(--accent);
  }
  .none {
    display: grid;
    align-items: center;
    height: 100%;
    color: var(--muted);
    font-size: 0.85rem;
  }
  .now {
    position: absolute;
    top: 0;
    bottom: 0;
    width: 2px;
    background: var(--accent);
    pointer-events: none;
  }
</style>
