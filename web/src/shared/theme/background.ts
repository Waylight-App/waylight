/**
 * Background values (#277), shared by the global background and the
 * per-tab background. The server validates the same forms
 * (kernel.ParseBackground):
 *
 * - "" – default (for a tab: the global background)
 * - an http(s) image URL
 * - "/api/appearance/backgrounds/<id>" – a picture uploaded to this server
 * - "builtin:<name>" – a gradient, colour or scene drawn by CSS, no request at all
 */

/** A background that ships with the app. */
export interface BuiltinBackground {
  name: string;
  /** CSS background-image value. */
  css: string;
  /** True for plain colours, false for gradients and scenes. */
  plain: boolean;
  /** Tile size of a repeating pattern; other backgrounds cover the page. */
  tile?: string;
}

/** Phases of the day that change how strongly the dot grid shows. */
export type DayPhase = 'morning' | 'evening' | 'night';

const MORNING_START_HOUR = 6;
const EVENING_START_HOUR = 17;
const NIGHT_START_HOUR = 22;

/** The phase of the day for a local time. */
export function dayPhase(now: Date): DayPhase {
  const h = now.getHours();
  if (h >= NIGHT_START_HOUR || h < MORNING_START_HOUR) return 'night';
  return h >= EVENING_START_HOUR ? 'evening' : 'morning';
}

/** Share of the accent colour in the dots, by phase: quiet by day, brighter at night. */
const DOT_STRENGTH: Record<DayPhase, number> = { morning: 14, evening: 24, night: 40 };
const DOT_RADIUS_PX = 1.5;
const DOT_TILE = '24px 24px';

/** A dot grid in the accent colour; the dots get stronger as the day goes on. */
export function dotsCss(phase: DayPhase): string {
  const share = DOT_STRENGTH[phase];
  return `radial-gradient(circle, color-mix(in srgb, var(--color-accent) ${share}%, transparent) ${DOT_RADIUS_PX}px, transparent ${DOT_RADIUS_PX + 0.5}px)`;
}

export const BUILTIN_PREFIX = 'builtin:';

/** Names of the animated scenes (#1119); their drawing code loads on first use. */
export const SPECIAL_SCENE_NAMES = [
  'lighthouse',
  'torch',
  'runway',
  'horizon',
  'aurora',
  'fireflies',
  'city',
  'constellation',
] as const;
export type SpecialSceneName = (typeof SPECIAL_SCENE_NAMES)[number];

const SPECIAL_PREFIX = 'special-';

/** The animated scene of a background value, if it is one. */
export function specialScene(value: string): SpecialSceneName | undefined {
  const v = value.trim();
  if (!v.startsWith(BUILTIN_PREFIX + SPECIAL_PREFIX)) return undefined;
  const name = v.slice((BUILTIN_PREFIX + SPECIAL_PREFIX).length);
  return SPECIAL_SCENE_NAMES.find((n) => n === name);
}

/**
 * Shares of the accent colour in a scene. The strong glow sits below the
 * header, away from the bare text of the top bar and the greeting; the tint
 * behind them stays low enough to keep subtle text at 4.5:1.
 */
const SCENE_GLOW = '30%';
const SCENE_TINT = '14%';

/** Where a scene has dissolved completely into the page colour, as a share of the viewport height. */
const SCENE_FADE_END = '62%';

/** Dissolves a scene into the page colour below the header. */
const SCENE_FADE = `linear-gradient(to bottom, transparent 0%, var(--color-bg) ${SCENE_FADE_END})`;

const SPECIAL_GLOW_Y: Record<SpecialSceneName, number> = {
  lighthouse: 38,
  torch: 30,
  runway: 22,
  horizon: 40,
  aurora: 26,
  fireflies: 34,
  city: 44,
  constellation: 30,
};

/** The still look of an animated scene: the picker preview and the reduced-motion fallback. */
const specialCss = (name: SpecialSceneName): string =>
  `${SCENE_FADE}, radial-gradient(ellipse 70% 20% at 50% ${SPECIAL_GLOW_Y[name]}%, ${accent(SCENE_GLOW)}, transparent 70%)`;

const accent = (share: string): string => `color-mix(in srgb, var(--color-accent) ${share}, transparent)`;

/** A star: a dot of the text colour at a position of the sky. */
const star = (x: number, y: number): string =>
  `radial-gradient(circle at ${x}% ${y}%, color-mix(in srgb, var(--color-text) 60%, transparent) 0 1px, transparent 1.5px)`;

const STAR_COUNT = 12;
/** Spreads the stars over the sky without a table of positions. */
const stars = (): string[] =>
  Array.from({ length: STAR_COUNT }, (_, i) => star((i * 61 + 7) % 97, (i * 29 + 5) % 41));

/**
 * Built-in backgrounds: CSS only, so they work offline and weigh nothing.
 * The scenes are made of theme tokens and fade into the page colour, so they
 * follow the colour scheme and the accent colour.
 */
export const BUILTIN_BACKGROUNDS: readonly BuiltinBackground[] = [
  { name: 'dusk', css: 'linear-gradient(135deg, #2b1055 0%, #7597de 100%)', plain: false },
  { name: 'dawn', css: 'linear-gradient(135deg, #ff9a8b 0%, #ff6a88 55%, #ff99ac 100%)', plain: false },
  { name: 'forest', css: 'linear-gradient(160deg, #134e5e 0%, #71b280 100%)', plain: false },
  { name: 'ocean', css: 'linear-gradient(160deg, #0f2027 0%, #203a43 50%, #2c5364 100%)', plain: false },
  { name: 'aurora', css: 'linear-gradient(135deg, #00c9a7 0%, #845ec2 100%)', plain: false },
  { name: 'sand', css: 'linear-gradient(160deg, #e6dada 0%, #c9b79c 100%)', plain: false },
  { name: 'slate', css: 'linear-gradient(#2f3640, #2f3640)', plain: true },
  { name: 'paper', css: 'linear-gradient(#f4f1ea, #f4f1ea)', plain: true },
  { name: 'dots', css: dotsCss('evening'), plain: false, tile: DOT_TILE },
  {
    name: 'scene-horizon',
    css: `${SCENE_FADE}, radial-gradient(ellipse 80% 22% at 50% 40%, ${accent(SCENE_GLOW)}, transparent 70%), linear-gradient(to bottom, ${accent(SCENE_TINT)}, transparent 45%)`,
    plain: false,
  },
  {
    name: 'scene-lamp',
    css: `${SCENE_FADE}, radial-gradient(ellipse 28% 24% at 50% 34%, ${accent(SCENE_GLOW)}, transparent 75%), conic-gradient(from 155deg at 50% -4%, transparent 0deg, ${accent(SCENE_TINT)} 25deg, transparent 50deg)`,
    plain: false,
  },
  {
    name: 'scene-stars',
    css: `${SCENE_FADE}, ${stars().join(', ')}, radial-gradient(ellipse 80% 30% at 50% 36%, ${accent(SCENE_TINT)}, transparent 70%)`,
    plain: false,
  },
  ...SPECIAL_SCENE_NAMES.map((name) => ({
    name: SPECIAL_PREFIX + name,
    css: specialCss(name),
    plain: false,
  })),
];
const DOTS = 'dots';

const uploaded = /^\/api\/appearance\/backgrounds\/[A-Za-z0-9_-]{1,64}$/;
const builtin = /^builtin:[a-z0-9-]{1,32}$/;
// Quotes, parentheses, backslashes and whitespace could break out of url().
const imageUrl = /^https?:\/\/[^\s"'()\\]+$/i;

/** Whether a value is a background the server accepts. */
export function isValidBackground(value: string): boolean {
  const v = value.trim();
  return v === '' || uploaded.test(v) || builtin.test(v) || (imageUrl.test(v) && v.length <= 2048);
}

/** True for a picture uploaded to this server. */
export const isUploadedBackground = (value: string): boolean => uploaded.test(value.trim());

/** The built-in background of a value, if it is one. */
export function builtinBackground(value: string): BuiltinBackground | undefined {
  const v = value.trim();
  if (!v.startsWith(BUILTIN_PREFIX)) return undefined;
  return BUILTIN_BACKGROUNDS.find((b) => b.name === v.slice(BUILTIN_PREFIX.length));
}

/**
 * The CSS background-image for a value, or null for the default. Unknown
 * built-in names (from a newer version) fall back to the default.
 */
export function backgroundCss(value: string, now: Date = new Date()): string | null {
  const v = value.trim();
  if (v === '') return null;
  if (v === BUILTIN_PREFIX + DOTS) return dotsCss(dayPhase(now));
  if (v.startsWith(BUILTIN_PREFIX)) return builtinBackground(v)?.css ?? null;
  if (uploaded.test(v) || imageUrl.test(v)) return `url("${v}")`;
  return null;
}

/** The tile size of a patterned background, or null when it covers the page. */
export function backgroundTile(value: string): string | null {
  return builtinBackground(value)?.tile ?? null;
}

/**
 * The CSS background of the page itself. An animated scene draws on a canvas
 * instead, so it adds nothing here; its static look is for previews.
 */
export function pageBackgroundCss(value: string, now: Date = new Date()): string | null {
  return specialScene(value) ? null : backgroundCss(value, now);
}
