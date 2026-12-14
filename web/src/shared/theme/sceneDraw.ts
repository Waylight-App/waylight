/**
 * Drawing code of the animated special scenes (#1119). Every scene paints
 * with the page, text and accent colour of the theme only, so it follows the
 * colour scheme and the accent colour, and leaves the page colour itself to
 * the page: the canvas is transparent where nothing is drawn.
 */

export interface Rgb {
  r: number;
  g: number;
  b: number;
}

/** The theme colours a scene is made of. */
export interface Palette {
  bg: Rgb;
  text: Rgb;
  accent: Rgb;
}

/** What a scene gets for one frame. */
export interface Frame {
  ctx: CanvasRenderingContext2D;
  width: number;
  height: number;
  /** Seconds of animation time. */
  t: number;
  /** Local time of day in hours, 0 to 24. */
  hour: number;
  /** Pointer position on the canvas, or null while it is elsewhere. */
  pointer: { x: number; y: number } | null;
  palette: Palette;
}

export type SceneDraw = (f: Frame) => void;

/** Shares of the colours in a scene; kept low so text on the scene stays readable. */
const GLOW = 0.28;
const HAZE = 0.12;
const STAR_ALPHA = 0.45;

const FALLBACK: Palette = {
  bg: { r: 19, g: 24, b: 41 },
  text: { r: 242, g: 239, b: 232 },
  accent: { r: 242, g: 180, b: 65 },
};

const HEX = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i;
const RGB = /^rgba?\(\s*(\d+)[\s,]+(\d+)[\s,]+(\d+)/i;

/** Parses a computed CSS colour (hex or rgb) or returns null. */
export function parseColor(value: string): Rgb | null {
  const v = value.trim();
  const hex = HEX.exec(v);
  if (hex)
    return { r: parseInt(hex[1] ?? '', 16), g: parseInt(hex[2] ?? '', 16), b: parseInt(hex[3] ?? '', 16) };
  const rgb = RGB.exec(v);
  if (rgb) return { r: Number(rgb[1]), g: Number(rgb[2]), b: Number(rgb[3]) };
  return null;
}

/** Reads the palette of the current theme from the root element. */
export function readPalette(root: Element = document.documentElement): Palette {
  const style = getComputedStyle(root);
  const pick = (name: string, fallback: Rgb): Rgb => parseColor(style.getPropertyValue(name)) ?? fallback;
  return {
    bg: pick('--color-bg', FALLBACK.bg),
    text: pick('--color-text', FALLBACK.text),
    accent: pick('--color-accent', FALLBACK.accent),
  };
}

const rgba = (c: Rgb, a: number): string => `rgba(${c.r},${c.g},${c.b},${a})`;

/** A repeatable pseudo-random number in [0, 1) for an index. */
const rnd = (i: number): number => {
  const x = Math.sin(i * 127.1) * 43758.5453;
  return x - Math.floor(x);
};

const dot = (ctx: CanvasRenderingContext2D, x: number, y: number, r: number, fill: string): void => {
  ctx.fillStyle = fill;
  ctx.beginPath();
  ctx.arc(x, y, r, 0, Math.PI * 2);
  ctx.fill();
};

const STAR_TWINKLE_SPEED = 1.5;

function stars(f: Frame, count: number, area: number, strength = 1): void {
  const { ctx, width, t, palette } = f;
  for (let i = 0; i < count; i++) {
    const twinkle = 0.35 + 0.35 * Math.sin(t * STAR_TWINKLE_SPEED + i);
    dot(
      ctx,
      rnd(i) * width,
      rnd(i + 99) * area,
      rnd(i + 7) * 1.2 + 0.3,
      rgba(palette.text, STAR_ALPHA * strength * twinkle),
    );
  }
}

/** A soft glow around a point. */
function glow(f: Frame, x: number, y: number, radius: number, alpha: number): void {
  const g = f.ctx.createRadialGradient(x, y, 0, x, y, radius);
  g.addColorStop(0, rgba(f.palette.accent, alpha));
  g.addColorStop(1, rgba(f.palette.accent, 0));
  f.ctx.fillStyle = g;
  f.ctx.fillRect(x - radius, y - radius, radius * 2, radius * 2);
}

const LIGHTHOUSE_SWEEP_SPEED = 0.55;
const LIGHTHOUSE_SWEEP_RANGE = 1.25;

export const lighthouse: SceneDraw = (f) => {
  const { ctx, width: w, height: h, t, palette } = f;
  stars(f, 40, h * 0.5);
  const sea = h * 0.78;
  const lx = w - Math.min(110, w * 0.16);
  const ly = sea - h * 0.3;
  const angle = -Math.PI / 2 - Math.PI * 0.55 + Math.sin(t * LIGHTHOUSE_SWEEP_SPEED) * LIGHTHOUSE_SWEEP_RANGE;
  const reach = w * 1.4;
  const spread = 0.11;
  const beam = ctx.createRadialGradient(lx, ly, 8, lx, ly, reach * 0.8);
  beam.addColorStop(0, rgba(palette.accent, GLOW));
  beam.addColorStop(1, rgba(palette.accent, 0));
  ctx.fillStyle = beam;
  ctx.beginPath();
  ctx.moveTo(lx, ly);
  ctx.lineTo(lx + Math.cos(angle - spread) * reach, ly + Math.sin(angle - spread) * reach);
  ctx.lineTo(lx + Math.cos(angle + spread) * reach, ly + Math.sin(angle + spread) * reach);
  ctx.fill();
  for (let r = 0; r < 6; r++) {
    ctx.strokeStyle = rgba(palette.text, 0.06 + r * 0.02);
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    for (let x = 0; x <= w; x += 8) {
      const y = sea + 8 + r * 12 + Math.sin(x * 0.03 + t * (1 + r * 0.15) + r * 2) * (2 + r * 0.5);
      if (x === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    ctx.stroke();
  }
  ctx.fillStyle = rgba(palette.text, 0.55);
  ctx.beginPath();
  ctx.moveTo(lx - 18, sea);
  ctx.lineTo(lx - 10, ly + 10);
  ctx.lineTo(lx + 10, ly + 10);
  ctx.lineTo(lx + 18, sea);
  ctx.fill();
  ctx.fillStyle = rgba(palette.accent, 0.9);
  ctx.fillRect(lx - 13, ly - 8, 26, 18);
};

const TORCH_RADIUS = 200;
const TORCH_IDLE_SPEED = 0.7;

export const torchLight: SceneDraw = (f) => {
  const { width: w, height: h, t, pointer } = f;
  const x = pointer?.x ?? w / 2 + Math.sin(t * TORCH_IDLE_SPEED) * w * 0.32;
  const y = pointer?.y ?? h * 0.5 + Math.sin(t * TORCH_IDLE_SPEED * 2) * h * 0.12;
  glow(f, x, y, TORCH_RADIUS, GLOW);
  glow(f, x, y, TORCH_RADIUS * 0.4, GLOW);
  stars(f, 30, h * 0.5, 0.6);
};

const RUNWAY_LIGHTS = 14;
const RUNWAY_SPEED = 0.07;

export const runway: SceneDraw = (f) => {
  const { ctx, width: w, height: h, t, palette } = f;
  const hz = h * 0.3;
  const cx = w / 2;
  stars(f, 40, hz);
  glow(f, cx, hz, w * 0.4, HAZE);
  for (let i = 0; i < RUNWAY_LIGHTS; i++) {
    const p = (i / RUNWAY_LIGHTS + t * RUNWAY_SPEED) % 1;
    const z = p * p;
    const y = hz + (h - hz) * z;
    const half = 12 + (w * 0.5 - 12) * z;
    const r = 1 + z * 6;
    for (const side of [-1, 1]) {
      dot(ctx, cx + side * half, y, r * 2.4, rgba(palette.accent, 0.08));
      dot(ctx, cx + side * half, y, r, rgba(palette.accent, 0.7));
    }
  }
};

const HALF_DAY = 12;
const DAY_START_HOUR = 6;
const NIGHT_START_HOUR = 18;

export const horizon: SceneDraw = (f) => {
  const { ctx, width: w, height: h, hour, palette } = f;
  const hz = h * 0.62;
  const isDay = hour >= DAY_START_HOUR && hour < NIGHT_START_HOUR;
  const p = ((((hour - (isDay ? DAY_START_HOUR : NIGHT_START_HOUR)) % 24) + 24) % 24) / HALF_DAY;
  const sx = w * 0.08 + w * 0.84 * p;
  const sy = hz - Math.sin(p * Math.PI) * (hz - h * 0.2);
  if (!isDay) stars(f, 60, hz);
  ctx.strokeStyle = rgba(palette.text, 0.12);
  ctx.setLineDash([3, 7]);
  ctx.lineWidth = 1;
  ctx.beginPath();
  for (let i = 0; i <= 60; i++) {
    const k = i / 60;
    const x = w * 0.08 + w * 0.84 * k;
    const y = hz - Math.sin(k * Math.PI) * (hz - h * 0.2);
    if (i === 0) ctx.moveTo(x, y);
    else ctx.lineTo(x, y);
  }
  ctx.stroke();
  ctx.setLineDash([]);
  glow(f, sx, sy, 90, isDay ? GLOW : HAZE);
  dot(ctx, sx, sy, 22, rgba(palette.accent, isDay ? 0.85 : 0.5));
  if (!isDay) dot(ctx, sx + 9, sy - 6, 19, rgba(palette.bg, 1));
  ctx.fillStyle = rgba(palette.text, 0.1);
  ctx.fillRect(0, hz, w, 1.5);
};

const AURORA_BANDS = 3;

export const northernLights: SceneDraw = (f) => {
  const { ctx, width: w, height: h, t, palette } = f;
  stars(f, 50, h * 0.5, 0.7);
  for (let k = 0; k < AURORA_BANDS; k++) {
    const base = h * (0.28 + k * 0.1);
    const g = ctx.createLinearGradient(0, base - 40, 0, base + 130);
    g.addColorStop(0, rgba(palette.accent, 0));
    g.addColorStop(0.3, rgba(palette.accent, (GLOW * 0.7) / (1 + k * 0.5)));
    g.addColorStop(1, rgba(palette.accent, 0));
    ctx.fillStyle = g;
    const edge = (x: number): number =>
      base + Math.sin(x * 0.004 + t * 0.35 + k * 1.7) * 36 + Math.sin(x * 0.011 - t * 0.6 + k) * 12;
    ctx.beginPath();
    ctx.moveTo(0, edge(0));
    for (let x = 0; x <= w; x += 6) ctx.lineTo(x, edge(x));
    for (let x = w; x >= 0; x -= 6) ctx.lineTo(x, edge(x) + 120 + Math.sin(x * 0.02 + t) * 16);
    ctx.fill();
  }
};

const FIREFLIES = 50;

export const fireflies: SceneDraw = (f) => {
  const { ctx, width: w, height: h, t, palette } = f;
  for (let i = 0; i < FIREFLIES; i++) {
    const x = rnd(i + 9) * w + Math.sin(t * 0.3 + i) * 40;
    const y = h * 0.15 + rnd(i + 5) * h * 0.55 + Math.cos(t * 0.4 + i * 2) * 26;
    const pulse = 0.5 + 0.5 * Math.sin(t * 2 + i * 3);
    dot(ctx, x, y, 8, rgba(palette.accent, 0.05 + 0.1 * pulse));
    dot(ctx, x, y, 2.2, rgba(palette.accent, 0.35 + 0.5 * pulse));
  }
};

const BUILDINGS = 14;
const TOWER_INDEX = 9;

export const city: SceneDraw = (f) => {
  const { ctx, width: w, height: h, t, hour, palette } = f;
  stars(f, 30, h * 0.35, 0.6);
  const evening = hour >= NIGHT_START_HOUR || hour < DAY_START_HOUR;
  const lit = evening ? 0.55 : 0.2;
  const bw = w / BUILDINGS;
  for (let b = 0; b < BUILDINGS; b++) {
    const bh = h * (0.18 + rnd(b) * 0.3 + (b === TOWER_INDEX ? 0.14 : 0));
    const x = b * bw;
    const y = h * 0.82 - bh;
    ctx.fillStyle = rgba(palette.text, 0.07);
    ctx.fillRect(x + 3, y, bw - 6, bh);
    for (let wy = y + 12; wy < h * 0.82 - 12; wy += 20) {
      for (let wx = x + 10; wx < x + bw - 14; wx += 16) {
        if (rnd(b * 977 + wy * 13 + wx) < lit) {
          ctx.fillStyle = rgba(palette.accent, 0.6);
          ctx.fillRect(wx, wy, 6, 9);
        }
      }
    }
  }
  const tx = bw * (TOWER_INDEX + 0.5);
  const ty = h * 0.82 - h * (0.18 + rnd(TOWER_INDEX) * 0.3 + 0.14) - 8;
  const blink = 0.5 + 0.5 * Math.sin(t * 3);
  glow(f, tx, ty, 26, 0.1 + 0.2 * blink);
  dot(ctx, tx, ty, 3.5, rgba(palette.accent, 0.9));
};

const CONSTELLATION: ReadonlyArray<readonly [number, number]> = [
  [0.08, 0.9],
  [0.18, 0.68],
  [0.3, 0.78],
  [0.4, 0.55],
  [0.55, 0.62],
  [0.62, 0.44],
  [0.74, 0.5],
  [0.82, 0.3],
  [0.9, 0.2],
];
const CONSTELLATION_SPEED = 0.6;
const CONSTELLATION_PAUSE = 3;

export const constellation: SceneDraw = (f) => {
  const { ctx, width: w, height: h, t, palette } = f;
  stars(f, 70, h * 0.8, 0.7);
  const pts = CONSTELLATION.map(
    ([a, b], i) =>
      [a * w + Math.sin(t * 0.5 + i) * 4, h * 0.12 + b * h * 0.6 + Math.cos(t * 0.4 + i) * 4] as const,
  );
  const last = pts.length - 1;
  const reach = Math.min(last, (t * CONSTELLATION_SPEED) % (pts.length + CONSTELLATION_PAUSE));
  ctx.strokeStyle = rgba(palette.accent, 0.45);
  ctx.lineWidth = 1.5;
  ctx.beginPath();
  pts.forEach(([x, y], i) => {
    if (i > reach) return;
    const prev = pts[i - 1];
    const share = Math.min(1, reach - i + 1);
    if (!prev) ctx.moveTo(x, y);
    else ctx.lineTo(prev[0] + (x - prev[0]) * share, prev[1] + (y - prev[1]) * share);
  });
  ctx.stroke();
  pts.forEach(([x, y], i) => {
    const on = i <= reach;
    dot(ctx, x, y, on ? 11 : 5, rgba(palette.accent, on ? 0.14 : 0.05));
    dot(ctx, x, y, on ? 3 : 1.8, rgba(on ? palette.accent : palette.text, on ? 0.9 : 0.4));
  });
};

/** The special scenes by name; the value of a background is `builtin:special-<name>`. */
export const SPECIAL_SCENES = {
  lighthouse,
  torch: torchLight,
  runway,
  horizon,
  aurora: northernLights,
  fireflies,
  city,
  constellation,
} as const satisfies Record<string, SceneDraw>;

export type SpecialSceneName = keyof typeof SPECIAL_SCENES;
