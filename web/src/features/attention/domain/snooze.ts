/**
 * Snoozing an entry of the attention line (#1104): the line hides it until
 * the next morning, and the server keeps the snooze per account.
 */

/** Hour of the local morning a snooze ends at. */
export const SNOOZE_MORNING_HOUR = 6;

/** A snoozed entry of the line, as GET /api/attention/snoozes serves it. */
export interface Snooze {
  /** Key of the entry on the line, e.g. "compact:services". */
  entryId: string;
  /** How urgent the entry was when it was snoozed. */
  level: 'attention' | 'problem';
  /** Failures behind the entry then; 0 when it has none. */
  count: number;
  until: Date;
}

/** The next local morning after now: today's, while it has not come yet. */
export function nextMorning(now: Date): Date {
  const morning = new Date(now);
  morning.setHours(SNOOZE_MORNING_HOUR, 0, 0, 0);
  if (morning.getTime() <= now.getTime()) morning.setDate(morning.getDate() + 1);
  return morning;
}

/** What a snooze remembers about the entry it hides. */
export interface SnoozeSubject {
  id: string;
  level: 'attention' | 'problem';
  count?: number;
}

/** The snooze that hides an entry until the next morning. */
export function snoozeUntilMorning(entry: SnoozeSubject, now: Date): Snooze {
  return { entryId: entry.id, level: entry.level, count: entry.count ?? 0, until: nextMorning(now) };
}
