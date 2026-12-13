/** The window of the quiet mode (#1106): local clock times as "HH:MM". */
export interface QuietHours {
  enabled: boolean;
  start: string;
  end: string;
}

/** The night an account gets when it switches the quiet mode on. */
export const defaultQuietHours: QuietHours = { enabled: false, start: '22:00', end: '07:00' };

const MINUTES_PER_HOUR = 60;

/** How often the window is checked, so the mode switches within a minute. */
const QUIET_CHECK_MS = 60_000;

/** Minutes after midnight of "HH:MM", or undefined for anything else. */
export function minutesOfDay(clock: string): number | undefined {
  const m = /^([01]\d|2[0-3]):([0-5]\d)$/.exec(clock);
  return m ? Number(m[1]) * MINUTES_PER_HOUR + Number(m[2]) : undefined;
}

/**
 * Whether the quiet mode is active at a moment. The window includes its
 * start and excludes its end; an end before the start wraps past midnight.
 * A switched-off or invalid window is never active.
 */
export function isQuietNow(quiet: QuietHours | undefined, now: Date): boolean {
  if (!quiet?.enabled) return false;
  const start = minutesOfDay(quiet.start);
  const end = minutesOfDay(quiet.end);
  if (start === undefined || end === undefined || start === end) return false;
  const at = now.getHours() * MINUTES_PER_HOUR + now.getMinutes();
  return start < end ? at >= start && at < end : at >= start || at < end;
}

/**
 * Sets data-quiet on the document root while the window is active; base.css
 * styles it. Only the root attribute changes, never a stored layout. Returns
 * a function that stops following and removes the attribute.
 */
export function applyQuietMode(quiet: QuietHours | undefined): () => void {
  const root = document.documentElement;
  const apply = () => {
    if (isQuietNow(quiet, new Date())) root.setAttribute('data-quiet', 'true');
    else root.removeAttribute('data-quiet');
  };
  apply();
  const timer = quiet?.enabled ? setInterval(apply, QUIET_CHECK_MS) : undefined;
  return () => {
    clearInterval(timer);
    root.removeAttribute('data-quiet');
  };
}
