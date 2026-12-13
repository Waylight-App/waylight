import type { ServerMessageKey } from '../../../api-client/generated/server-messages/attention';

/**
 * German translations of the backend error messages of `attention` (#1104). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // Only your own account can snooze entries.
  srv_79ebf6c71899ad1b: 'Nur dein eigenes Konto kann Meldungen zurückstellen.',
  // The count is out of range.
  srv_35094f07083ef507: 'Die Anzahl liegt außerhalb des erlaubten Bereichs.',
  // The entry must be between 1 and 200 characters long.
  srv_23521bb75735d3ee: 'Die Meldung muss zwischen 1 und 200 Zeichen lang sein.',
  // The level must be attention or problem.
  srv_2cac901c07366f42: 'Die Stufe muss attention oder problem sein.',
  // The snooze must end within the next 48 hours.
  srv_1fdd3fdce8b86e18: 'Das Zurückstellen muss innerhalb der nächsten 48 Stunden enden.',
  // Too many entries are snoozed.
  srv_9a494b0f84fc9e6e: 'Es sind zu viele Meldungen zurückgestellt.',
};
