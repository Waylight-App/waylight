import { isDaylight } from './sun';

/** Supported color scheme preferences. */
export type ThemeMode = 'system' | 'light' | 'dark';

/** Resolves the effective scheme for a preference and the OS setting. */
export function resolveTheme(mode: ThemeMode, prefersDark: boolean): 'light' | 'dark' {
  if (mode === 'system') return prefersDark ? 'dark' : 'light';
  return mode;
}

/** A place whose sunset and sunrise switch the automatic scheme (#863). */
export interface SunPlace {
  id: string;
  lat: number;
  lon: number;
}

/** How often the sun schedule is checked, so the switch lands within a minute. */
const SUN_CHECK_MS = 60_000;

const darkQuery = '(prefers-color-scheme: dark)';

/**
 * Applies the theme to the document root. In "system" mode it follows the OS
 * setting, or the sun at a saved place when one is given (#863). Returns a
 * function that stops following.
 */
export function applyTheme(mode: ThemeMode, sun?: SunPlace): () => void {
  const media = window.matchMedia(darkQuery);
  const place = mode === 'system' && sun?.id ? sun : undefined;
  const apply = () => {
    const dark = place ? !isDaylight(new Date(), place.lat, place.lon) : media.matches;
    document.documentElement.dataset['theme'] = resolveTheme(mode, dark);
  };
  apply();
  media.addEventListener('change', apply);
  const timer = place ? setInterval(apply, SUN_CHECK_MS) : undefined;
  return () => {
    media.removeEventListener('change', apply);
    clearInterval(timer);
  };
}
