import { t, type MessageKey } from '../i18n';

/**
 * DWD event names (German, in capitals) to translated labels. The first
 * matching fragment wins, so the more specific ones come first: "GLATTEIS"
 * before "GLÄTTE", "ORKAN" before "STURM" before "BÖEN".
 */
const EVENTS: readonly [fragment: string, key: MessageKey][] = [
  ['GEWITTER', 'weather.warning_event.thunderstorm'],
  ['HAGEL', 'weather.warning_event.hail'],
  ['ORKAN', 'weather.warning_event.hurricane'],
  ['STURM', 'weather.warning_event.storm'],
  ['BÖEN', 'weather.warning_event.gusts'],
  ['WIND', 'weather.warning_event.wind'],
  ['REGEN', 'weather.warning_event.rain'],
  ['SCHNEE', 'weather.warning_event.snow'],
  ['GLATTEIS', 'weather.warning_event.black_ice'],
  ['GLÄTTE', 'weather.warning_event.ice'],
  ['FROST', 'weather.warning_event.frost'],
  ['NEBEL', 'weather.warning_event.fog'],
  ['TAUWETTER', 'weather.warning_event.thaw'],
  ['HITZE', 'weather.warning_event.heat'],
  ['UV', 'weather.warning_event.uv'],
];

/** Sentence case for a headline written in capitals; other text stays as it is. */
export function sentenceCase(text: string): string {
  if (text !== text.toUpperCase()) return text;
  const lower = text.toLowerCase();
  return lower.charAt(0).toUpperCase() + lower.slice(1);
}

/**
 * The label of an official weather warning in the interface language: a
 * known DWD event becomes a short translated name, anything else its own
 * text in sentence case.
 */
export function warningLabel(event: string): string {
  const upper = event.toUpperCase();
  const known = EVENTS.find(([fragment]) => upper.includes(fragment));
  return known ? t(known[1]) : sentenceCase(event);
}
