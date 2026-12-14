<script lang="ts">
  import type { ImageKind, Item, UserData } from "../api/client";
  import { subtitle, title } from "../format";
  import { cardImageUrl, imageSrcset, imageTag, imageUrl } from "../images";
  import { longpress } from "../longpress";
  import { posterEntries, type RowAction } from "../posterMenu";
  import { href } from "../router.svelte";
  import { session } from "../session.svelte";
  import { isSquare } from "../shape";
  import { isWatchable } from "../watchable";
  import ContextMenu from "./ContextMenu.svelte";
  import ItemAdmin from "./ItemAdmin.svelte";

  interface Props {
    item: Item;
    wide?: boolean;
    /** Show the release year beside an album's artist or a book's author. */
    withYear?: boolean;
    /** The row's own menu entry, such as "Remove from Continue watching". */
    action?: RowAction | undefined;
    /** Another line carries the episode code, so an episode shows its title alone. */
    codeInCaption?: boolean;
    /** The server's 16:9 card picture. It replaces the item's own image and makes the poster wide. */
    card?: string | undefined;
    /** Where the poster goes when it is not the title page, such as a watch-together room. */
    to?: string | undefined;
  }
  const { item, wide: wideProp = false, withYear = false, action, codeInCaption = false, card, to }: Props = $props();
  const wide = $derived(wideProp || card !== undefined);

  // Wide cards show an episode still, or a landscape thumb, else a backdrop,
  // else the primary image (a video's frame).
  const kind = $derived<ImageKind>(
    !wide || item.kind === "episode" ? "primary" : imageTag(item, "thumb") ? "thumb" : imageTag(item, "backdrop") ? "backdrop" : "primary",
  );
  const widths = $derived(wide ? [320, 640] : [180, 360]);
  const src = $derived(card ? cardImageUrl(card, widths[0] ?? 320) : imageUrl(item, kind, widths[0] ?? 180));
  const srcset = $derived(
    card ? widths.map((w) => `${cardImageUrl(card, w)} ${w}w`).join(", ") : imageSrcset(item, kind, widths),
  );
  let failed = $state(false);

  // Your own state after a change from the menu; until then the item's.
  let changed = $state<UserData | undefined>(undefined);
  const userData = $derived(changed ?? item.userData);
  let menu = $state<{ x: number; y: number } | null>(null);
  let problem = $state<string | null>(null);

  async function apply(change: Promise<UserData>): Promise<void> {
    problem = null;
    try {
      changed = await change;
    } catch (e) {
      problem = e instanceof Error ? e.message : String(e);
    }
  }
  // Admins also get the item's admin actions. Their dialogs mount on the first
  // menu open, so a grid of posters carries none until one is used.
  let admin = $state<ItemAdmin>();
  let adminOpened = $state(false);
  const isAdmin = $derived(session.user?.isAdmin === true);
  const entries = $derived([
    ...posterEntries(item, userData, apply, action),
    ...(isAdmin && admin ? admin.entries().map((e, i) => (i === 0 ? { ...e, divider: true } : e)) : []),
  ]);
  function openAt(x: number, y: number): void {
    problem = null;
    adminOpened = isAdmin;
    menu = { x, y };
  }

  // Without art, a stable colour per title keeps grids scannable.
  function hue(s: string): number {
    let h = 0;
    for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0;
    return h % 360;
  }
  // How far into an unfinished movie or episode the viewer is, as a percentage.
  const progress = $derived(
    userData?.positionMs && item.durationMs ? Math.min(100, (userData.positionMs / item.durationMs) * 100) : 0,
  );
  const label = $derived(title(item));
  const playedWord = $derived(isWatchable(item.kind) ? "Watched" : "Played");
  const h = $derived(hue(label));
</script>

<a
  class="poster"
  class:wide
  class:square={!wide && isSquare(item.kind)}
  href={to ?? href(`/item/${item.id}`)}
  title={label}
  oncontextmenu={(e) => {
    e.preventDefault();
    openAt(e.clientX, e.clientY);
  }}
  use:longpress={{ onlongpress: openAt }}
>
  <div class="art" style:--h={h}>
    {#if src && !failed}
      <img
        {src}
        {srcset}
        sizes={wide ? "16rem" : "10rem"}
        alt=""
        loading="lazy"
        decoding="async"
        onerror={() => (failed = true)}
      />
    {:else}
      <span>{label}</span>
    {/if}
    {#if item.newCount && item.newCount > 1}
      <b class="badge" title="New episodes">{item.newCount}</b>
    {:else if userData?.played}
      <b class="badge" title={playedWord} aria-label={playedWord}>&#10003;</b>
    {:else if userData?.unplayedCount}
      <b class="badge" title="Unwatched episodes">{userData.unplayedCount}</b>
    {/if}
    {#if progress > 0}<i class="progress" style:width="{progress}%"></i>{/if}
  </div>
  <div class="name">{label}</div>
  <div class="sub">{problem ?? (codeInCaption && item.kind === "episode" ? item.name : subtitle(item, withYear))}</div>
</a>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={entries} onclose={() => (menu = null)} />{/if}
{#if adminOpened}
  <ItemAdmin bind:this={admin} id={item.id} kind={item.kind} at={menu} onsaved={() => (problem = "Saved. Reload to see the change.")} onnote={(text) => (problem = text)} />
{/if}

<style>
  .poster {
    display: block;
    color: inherit;
    text-decoration: none;
    -webkit-touch-callout: none; /* keep Safari's link preview off the long-press menu */
    content-visibility: auto;
    contain-intrinsic-size: 10rem 18rem;
  }
  .art {
    position: relative;
    aspect-ratio: 2 / 3;
    border-radius: 0.4rem;
    display: grid;
    place-items: end start;
    padding: 0.6rem;
    background: linear-gradient(160deg, hsl(var(--h) 45% 32%), hsl(calc(var(--h) + 40) 50% 14%));
    box-shadow: 0 1px 3px #0006;
    transition: transform 120ms ease, box-shadow 120ms ease;
    overflow: hidden;
  }
  .square {
    contain-intrinsic-size: 10rem 13rem;
  }
  .square .art {
    aspect-ratio: 1;
  }
  /* Show a tall book jacket whole rather than cutting off its title. */
  .square img {
    object-fit: contain;
  }
  .wide .art {
    aspect-ratio: 16 / 9;
  }
  img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .art span {
    font-weight: 650;
    font-size: 0.95rem;
    line-height: 1.2;
    text-shadow: 0 1px 2px #0008;
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .badge {
    position: absolute;
    top: 0.4rem;
    right: 0.4rem;
    min-width: 1.4rem;
    height: 1.4rem;
    padding: 0 0.3rem;
    border-radius: 0.7rem;
    display: grid;
    place-items: center;
    font-size: 0.75rem;
    background: var(--accent);
    color: #0b1220;
    box-shadow: 0 1px 3px #0008;
  }
  .progress {
    position: absolute;
    left: 0;
    bottom: 0;
    height: 0.25rem;
    background: var(--accent);
  }
  .poster:hover .art,
  .poster:focus-visible .art {
    transform: translateY(-2px);
    box-shadow: 0 0 0 2px var(--accent), 0 6px 16px #0008;
  }
  .poster:focus-visible {
    outline: none;
  }
  .name,
  .sub {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 0.85rem;
    margin-top: 0.35rem;
  }
  .sub {
    color: var(--muted);
    margin-top: 0.1rem;
    min-height: 1em;
  }
</style>
