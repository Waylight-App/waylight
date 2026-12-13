import { t } from '../i18n';

const SECONDS_PER_MINUTE = 60;
const SECONDS_PER_HOUR = 3600;
const SECONDS_PER_DAY = 86_400;
/** Up to this age the text counts hours, beyond it days. */
const HOURS_LIMIT_SECONDS = 2 * SECONDS_PER_DAY;

/** "just now", "5 min ago", "3 h ago" or "2 d ago"; a time in the future reads as just now. */
export function agoText(at: Date, now: Date): string {
  const s = Math.max(0, (now.getTime() - at.getTime()) / 1000);
  if (s < SECONDS_PER_MINUTE) return t('time.just_now');
  if (s < SECONDS_PER_HOUR) return t('time.minutes_ago', { n: Math.floor(s / SECONDS_PER_MINUTE) });
  if (s < HOURS_LIMIT_SECONDS) return t('time.hours_ago', { n: Math.floor(s / SECONDS_PER_HOUR) });
  return t('time.days_ago', { n: Math.floor(s / SECONDS_PER_DAY) });
}

/** "Last reachable 4 min ago": says when a failing service was last fine (#1105). */
export function lastReachableText(at: Date, now: Date): string {
  return t('time.last_reachable', { time: agoText(at, now) });
}
