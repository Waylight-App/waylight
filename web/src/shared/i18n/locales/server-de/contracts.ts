import type { ServerMessageKey } from '../../../api-client/generated/server-messages/contracts';

/** German translations of the backend messages of `contracts` (#102, #687). */
export const serverDe: Record<ServerMessageKey, string> = {
  // Enter a cost between 0 and 1,000,000.
  srv_bbee068cd310e235: 'Bitte Kosten zwischen 0 und 1.000.000 eingeben.',
  // No deadlines ahead
  srv_c198ebaf810e6f0e: 'Keine Fristen in Sicht',
  // The contract does not exist.
  srv_9868ddfdf1b03925: 'Der Vertrag existiert nicht.',
  // The period must be monthly, quarterly or yearly.
  srv_f06b513cc209bee6: 'Der Zeitraum muss monatlich, vierteljährlich oder jährlich sein.',
  // {name}: cancel by {date}
  srv_b9de50756b290a2b: '{name}: kündigen bis {date}',
  // Add a contract with its cost, the end of the term and the notice period. You get a reminder before the cancellation deadline.
  srv_4c598cb1f9b8a4ac:
    'Lege einen Vertrag mit Kosten, Laufzeitende und Kündigungsfrist an. Vor der Kündigungsfrist bekommst du eine Erinnerung.',
  // Your contracts by next cancellation deadline, with the monthly total cost.
  srv_818c9d703702319b: 'Deine Verträge nach der nächsten Kündigungsfrist, mit den monatlichen Gesamtkosten.',
  // Remind between 0 and {max} days before the deadline.
  srv_ad963feb8bacc572: 'Die Erinnerung kommt 0 bis {max} Tage vor der Frist.',
  // The notice period must be between 0 and {max} days.
  srv_6349f5450e120875: 'Die Kündigungsfrist muss zwischen 0 und {max} Tagen liegen.',
  // The provider may be at most {max} characters long.
  srv_40699fff21da34cb: 'Der Anbieter darf höchstens {max} Zeichen lang sein.',
  // The renewal must be between 0 and {max} months.
  srv_3ed07cb314b7f698: 'Die Verlängerung muss zwischen 0 und {max} Monaten liegen.',
};
