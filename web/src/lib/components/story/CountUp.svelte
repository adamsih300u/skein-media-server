<script lang="ts">
  interface Props {
    value: number;
    ms?: number;
  }
  const { value, ms = 1400 }: Props = $props();

  let shown = $state(0);

  $effect(() => {
    const target = value;
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) {
      shown = target;
      return;
    }
    const t0 = performance.now();
    let raf = 0;
    const step = (now: number): void => {
      const p = Math.min(1, (now - t0) / ms);
      shown = Math.round(target * (1 - (1 - p) ** 3));
      if (p < 1) raf = requestAnimationFrame(step);
    };
    raf = requestAnimationFrame(step);
    return () => cancelAnimationFrame(raf);
  });
</script>

<span>{shown.toLocaleString()}</span>
