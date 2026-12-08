import type { ServerMessageKey } from '../../../api-client/generated/server-messages/meals';

/** German translations of the backend messages of `meals` (#102, #682). */
export const serverDe: Record<ServerMessageKey, string> = {
  // Nothing planned for today
  srv_d88ce767c858967e: 'Für heute ist nichts geplant',
  // The dish does not exist.
  srv_d2f70f839ca60227: 'Das Gericht existiert nicht.',
  // The link must be a web address starting with http:// or https://.
  // The meal must be breakfast, lunch, dinner or empty.
  srv_6d9cc506ee0c6722: 'Die Mahlzeit muss Frühstück, Mittagessen, Abendessen oder leer sein.',
  // Today: {dish}
  srv_9482b4086fdf3088: 'Heute: {dish}',
  // and {count} more
  srv_bdb37f2bc1177fca: 'und {count} weitere',
  // A week of dishes with recipe links and ingredients.
  srv_81b91af7e128ddd1: 'Eine Woche Gerichte mit Rezeptlinks und Zutaten.',
  // Plan a dish with the plus next to a day and list its ingredients. With the shopping list on, one click adds them to it.
  srv_616c7908260482ba:
    'Plane ein Gericht mit dem Plus neben einem Tag und trage die Zutaten ein. Ist die Einkaufsliste aktiv, setzt ein Klick sie darauf.',
  // A dish may have at most {max} ingredients.
  srv_00e24aadc9445ee5: 'Ein Gericht darf höchstens {max} Zutaten haben.',
  // An ingredient may be at most {max} characters long.
  srv_5ef438ab114ed403: 'Eine Zutat darf höchstens {max} Zeichen lang sein.',
  // Ask for 1 to {max} days.
  srv_a62c34802cf44acc: 'Bitte 1 bis {max} Tage abfragen.',
  // The dish must be between 1 and {max} characters long.
  srv_74c6bae4f6ab9c80: 'Das Gericht muss zwischen 1 und {max} Zeichen lang sein.',
};
