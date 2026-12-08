/** A date as YYYY-MM-DD in the browser's time zone (toISOString would give the UTC day). */
export function isoDay(d: Date): string {
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/** Today as YYYY-MM-DD. */
export const todayIso = (now: Date = new Date()): string => isoDay(now);

/** Shows a YYYY-MM-DD day. It is read at noon so that no time zone rule moves it to another day. */
export function formatDay(day: string, locale: string, options: Intl.DateTimeFormatOptions): string {
  return new Date(`${day}T12:00:00`).toLocaleDateString(locale, options);
}
