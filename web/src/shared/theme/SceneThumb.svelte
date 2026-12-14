<script lang="ts">
  import { type SpecialSceneName } from './background';
  import { readPalette, SPECIAL_SCENES } from './sceneDraw';

  /**
   * One still frame of an animated scene (#1121), for the picker and the
   * appearance settings. It is drawn at a fixed size and scaled by CSS, so the
   * shapes look the same in a swatch and in the large preview.
   */
  interface Props {
    name: SpecialSceneName;
  }
  let { name }: Props = $props();

  const WIDTH = 480;
  const HEIGHT = 300;
  /** Animation time of the still frame: far enough in for the constellation to be drawn. */
  const STILL_TIME_S = 12;

  let canvas: HTMLCanvasElement;

  $effect(() => {
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    const now = new Date();
    ctx.clearRect(0, 0, WIDTH, HEIGHT);
    SPECIAL_SCENES[name]({
      ctx,
      width: WIDTH,
      height: HEIGHT,
      t: STILL_TIME_S,
      hour: now.getHours() + now.getMinutes() / 60,
      pointer: { x: WIDTH * 0.62, y: HEIGHT * 0.45 },
      palette: readPalette(),
    });
  });
</script>

<canvas bind:this={canvas} width={WIDTH} height={HEIGHT} aria-hidden="true"></canvas>

<style>
  canvas {
    display: block;
    width: 100%;
    height: 100%;
    border-radius: inherit;
    background: var(--color-bg);
  }
</style>
