<script lang="ts">
  // The Skein emblem: a ring, an inverted V of geese seen from above, and the
  // name inside. One component, used by the splash and the sign-in screen.
  interface Props {
    size?: number;
    animate?: boolean;
    /** Ring and birds only, for small sizes where the lettering can't be read. */
    compact?: boolean;
  }
  const { size = 200, animate = false, compact = false }: Props = $props();

  interface Bird {
    x: number;
    y: number;
    scale: number;
  }

  // The leader at the apex, then pairs along each arm, a little smaller as
  // they trail back.
  const ARM = 3;
  const birds: Bird[] = [{ x: 100, y: 46, scale: 1 }];
  for (let k = 1; k <= ARM; k++) {
    const scale = 1 - 0.09 * k;
    birds.push({ x: 100 - 17 * k, y: 46 + 15 * k, scale }, { x: 100 + 17 * k, y: 46 + 15 * k, scale });
  }

  // One goose from above, head up: body, swept wings, short tail.
  const GOOSE = "M0,-7 L1.3,-3 L10,3 L2,1.8 L1.2,7 L0,5 L-1.2,7 L-2,1.8 L-10,3 L-1.3,-3 Z";
</script>

<svg class:animate class:compact viewBox="0 0 200 200" width={size} height={size} role="img" aria-label="Skein Media Server">
  <circle class="ring" cx="100" cy="100" r={compact ? 90 : 92} pathLength="1" />
  <!-- Without the lettering the flock is larger and sits centered in the ring. -->
  <g transform={compact ? "translate(100 102) scale(1.2) translate(-100 -68.5)" : undefined}>
    {#each birds as b, i (i)}
      <g class="bird" style:--d="{0.5 + i * 0.12}s" transform="translate({b.x} {b.y}) scale({b.scale})">
        <path d={GOOSE} />
      </g>
    {/each}
  </g>
  {#if !compact}
    <text class="name" x="100" y="140" text-anchor="middle">Skein</text>
    <text class="sub" x="100" y="158" text-anchor="middle">Media Server</text>
  {/if}
</svg>

<style>
  svg {
    display: block;
    color: var(--accent);
  }
  svg {
    shape-rendering: geometricPrecision;
  }
  /* Small marks need a heavier line to stay smooth on screen. */
  .ring {
    fill: none;
    stroke: currentColor;
    stroke-width: 3;
  }
  .compact .ring {
    stroke-width: 7;
  }
  .bird path {
    fill: currentColor;
  }
  .name {
    fill: var(--text);
    font-size: 26px;
    font-weight: 700;
    letter-spacing: 0.12em;
  }
  .sub {
    fill: var(--muted);
    font-size: 11px;
    letter-spacing: 0.22em;
    text-transform: uppercase;
  }

  .animate .ring {
    stroke-dasharray: 1;
    stroke-dashoffset: 1;
    animation: draw 1s ease-out forwards;
  }
  .animate .bird {
    opacity: 0;
    animation: arrive 0.6s ease-out var(--d) forwards;
  }
  .animate .name,
  .animate .sub {
    opacity: 0;
    animation: fade 0.7s ease-out 1.1s forwards;
  }
  @keyframes draw {
    to {
      stroke-dashoffset: 0;
    }
  }
  @keyframes arrive {
    from {
      opacity: 0;
      translate: 0 14px;
    }
    to {
      opacity: 1;
      translate: 0 0;
    }
  }
  @keyframes fade {
    to {
      opacity: 1;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .animate .ring,
    .animate .bird,
    .animate .name,
    .animate .sub {
      animation: none;
      opacity: 1;
      stroke-dashoffset: 0;
    }
  }
</style>
