import type { ServerMessageKey } from '../../../api-client/generated/server-messages/chores';

/** German translations of the backend messages of `chores` (#102, #683). */
export const serverDe: Record<ServerMessageKey, string> = {
  // 1 task today
  srv_b02f4545b938ddfc: 'Heute 1 Aufgabe',
  // No chores yet
  srv_8fb7d91db33f9672: 'Noch keine Aufgaben',
  // Nothing to do today
  srv_53bf4bebb859bdf9: 'Heute ist nichts zu tun',
  // The chore does not exist.
  srv_2dd4860e77e0ca9e: 'Die Aufgabe existiert nicht.',
  // {count} tasks today
  srv_4548096ca54179fb: 'Heute {count} Aufgaben',
  // {title} ({name})
  srv_bd31a1ae5c8ba411: '{title} ({name})',
  // Recurring household chores that the people on the list take turns with.
  srv_22129ec15fc8bc33:
    'Wiederkehrende Aufgaben im Haushalt, die sich die Personen auf der Liste abwechselnd teilen.',
  // Add a chore with New chore, set how often it repeats and list the people who take turns. Tick it off when it is done.
  srv_eeae591ee786a12e:
    'Lege mit „Neue Aufgabe“ eine Aufgabe an, stelle ein, wie oft sie wiederkehrt, und trage die Personen ein, die sich abwechseln. Hake sie ab, wenn sie erledigt ist.',
  // A chore can rotate between at most {max} people.
  srv_7e6eb570992c53e5: 'Eine Aufgabe kann höchstens zwischen {max} Personen wechseln.',
  // A name may be at most {max} characters long.
  srv_17d83919a873d2dd: 'Ein Name darf höchstens {max} Zeichen lang sein.',
  // Repeat a chore every 1 to {max} days.
  srv_5a053bcb319d4ffa: 'Eine Aufgabe wiederholt sich alle 1 bis {max} Tage.',
  // The chore must be between 1 and {max} characters long.
  srv_0588306ab102e0e3: 'Die Aufgabe muss zwischen 1 und {max} Zeichen lang sein.',
};
