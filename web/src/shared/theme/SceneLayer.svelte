<script lang="ts">
  import { readPalette, SPECIAL_SCENES, type Palette, type SpecialSceneName } from './sceneDraw';

  /**
   * An animated scene on a canvas behind the page (#1119). The canvas
   * dissolves into the page colour below the header, ignores input, stops
   * while the tab is hidden and draws a single still frame when the person
   * prefers reduced motion.
   */
  interface Props {
    name: SpecialSceneName;
  }
  let { name }: Props = $props();

  let canvas: HTMLCanvasElement;

  const FRAME_MS = 1000 / 30;
  const MAX_FRAME_S = 0.05;
  const STILL_TIME_S = 12;

  $effect(() => {
    const context = canvas.getContext('2d');
    if (!context) return;
    const ctx: CanvasRenderingContext2D = context;
    const draw = SPECIAL_SCENES[name];
    const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
    let palette: Palette = readPalette();
    let width = 0;
    let height = 0;
    let t = still ? STILL_TIME_S : 0;
    let last = 0;
    let raf = 0;
    let pointer: { x: number; y: number } | null = null;

    function size() {
      const ratio = devicePixelRatio || 1;
      width = canvas.clientWidth;
      height = canvas.clientHeight;
      canvas.width = Math.round(width * ratio);
      canvas.height = Math.round(height * ratio);
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
      palette = readPalette();
    }

    function paint() {
      ctx.clearRect(0, 0, width, height);
      const now = new Date();
      draw({ ctx, width, height, t, hour: now.getHours() + now.getMinutes() / 60, pointer, palette });
    }

    function tick(ms: number) {
      raf = requestAnimationFrame(tick);
      if (ms - last < FRAME_MS) return;
      t += Math.min(MAX_FRAME_S, (ms - last) / 1000);
      last = ms;
      paint();
    }

    function onVisibility() {
      cancelAnimationFrame(raf);
      if (!document.hidden && !still) {
        last = performance.now();
        raf = requestAnimationFrame(tick);
      }
    }

    function onPointer(e: PointerEvent) {
      const r = canvas.getBoundingClientRect();
      pointer = e.clientY > r.bottom ? null : { x: e.clientX - r.left, y: e.clientY - r.top };
    }

    const resize = new ResizeObserver(() => {
      size();
      paint();
    });
    resize.observe(canvas);
    // The theme can change while the page is open.
    const theme = new MutationObserver(() => {
      palette = readPalette();
      if (still) paint();
    });
    theme.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['style', 'data-theme', 'class'],
    });
    size();
    paint();
    if (!still) {
      addEventListener('pointermove', onPointer);
      document.addEventListener('visibilitychange', onVisibility);
      onVisibility();
    }
    return () => {
      cancelAnimationFrame(raf);
      resize.disconnect();
      theme.disconnect();
      removeEventListener('pointermove', onPointer);
      document.removeEventListener('visibilitychange', onVisibility);
    };
  });
</script>

<canvas bind:this={canvas} aria-hidden="true"></canvas>

<style>
  /* Behind all content; the lower part dissolves into the page colour. */
  canvas {
    position: fixed;
    inset: 0 0 auto 0;
    z-index: -1;
    width: 100%;
    height: min(62vh, 520px);
    pointer-events: none;
    mask-image: linear-gradient(#000 45%, transparent);
  }
</style>
