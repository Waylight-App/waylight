import { t } from '../../../shared/i18n';
import type { TonightEvent } from '../domain/outlook';

/** The words for one appointment of today or tomorrow, used by both card views. */
export function appointmentText(event: TonightEvent, tomorrow: boolean, time: (d: Date) => string): string {
  const { title } = event;
  if (event.days) return t(tomorrow ? 'tonight.all_day_tomorrow' : 'tonight.all_day', { title });
  return t(tomorrow ? 'tonight.event_tomorrow' : 'tonight.event', { time: time(event.start), title });
}
