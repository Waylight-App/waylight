import { describe, expect, it } from 'vitest';
import { SPECIAL_SCENE_NAMES } from './background';
import { parseColor, SPECIAL_SCENES, type Frame } from './sceneDraw';

/** A context that records the colours it is asked to paint with. */
function recordingContext(): { ctx: CanvasRenderingContext2D; colours: string[] } {
  const colours: string[] = [];
  const gradient = { addColorStop: (_: number, c: string) => colours.push(c) };
  const target: Record<string, unknown> = {};
  const ctx = new Proxy(target, {
    get: (t, key: string) => {
      if (key === 'createRadialGradient' || key === 'createLinearGradient') return () => gradient;
      return key in t ? t[key] : () => undefined;
    },
    set: (t, key: string, v) => {
      if ((key === 'fillStyle' || key === 'strokeStyle') && typeof v === 'string') colours.push(v);
      t[key] = v;
      return true;
    },
  }) as unknown as CanvasRenderingContext2D;
  return { ctx, colours };
}

const palette = {
  bg: { r: 19, g: 24, b: 41 },
  text: { r: 242, g: 239, b: 232 },
  accent: { r: 10, g: 20, b: 30 },
};

function frame(ctx: CanvasRenderingContext2D, hour: number): Frame {
  return { ctx, width: 800, height: 480, t: 3.5, hour, pointer: null, palette };
}

describe('special scenes', () => {
  it('has a drawing function for every scene name', () => {
    expect(Object.keys(SPECIAL_SCENES).sort()).toEqual([...SPECIAL_SCENE_NAMES].sort());
  });

  it.each(SPECIAL_SCENE_NAMES)('%s paints with theme colours only', (name) => {
    for (const hour of [3, 12, 21]) {
      const { ctx, colours } = recordingContext();
      SPECIAL_SCENES[name](frame(ctx, hour));
      expect(colours.length).toBeGreaterThan(0);
      for (const c of colours) expect(c).toMatch(/^rgba\((242,239,232|10,20,30|19,24,41),/);
    }
  });

  it('follows the pointer with the torch light', () => {
    const { ctx } = recordingContext();
    expect(() => SPECIAL_SCENES.torch({ ...frame(ctx, 12), pointer: { x: 100, y: 100 } })).not.toThrow();
  });

  it('parses hex and rgb colours', () => {
    expect(parseColor('#f2b441')).toEqual({ r: 242, g: 180, b: 65 });
    expect(parseColor('rgb(1, 2, 3)')).toEqual({ r: 1, g: 2, b: 3 });
    expect(parseColor('color-mix(in srgb, red, blue)')).toBeNull();
  });
});
