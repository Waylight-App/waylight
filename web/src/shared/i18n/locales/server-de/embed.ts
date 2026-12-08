import type { ServerMessageKey } from '../../../api-client/generated/server-messages/embed';

/**
 * German translations of the backend messages of `embed` (#990). The keys come
 * from the generated catalogue of the same name; the type makes a missing
 * translation a compile error. The English original is shown as a comment above
 * each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // Another web page inside the widget, such as a graph panel, a camera view or a map.
  srv_a0e88bdbd54cfc85: 'Eine andere Webseite im Widget, etwa ein Diagramm, ein Kamerabild oder eine Karte.',
  // Open the widget settings and enter the address of the page.
  srv_2dcdc0560d935ab0: 'Gib in den Widget-Einstellungen die Adresse der Seite ein.',
  // The address must start with http:// or https:// and must not contain a password.
  srv_dcb780302dd7ede0:
    'Die Adresse muss mit http:// oder https:// beginnen und darf kein Passwort enthalten.',
  // The host of the address is not supported.
  srv_fe8919c9f3746763: 'Der Host der Adresse wird nicht unterstützt.',
  // There is no embedded page for this widget.
  srv_a93df1c1935db016: 'Für dieses Widget gibt es keine eingebettete Seite.',
  // Waylight cannot be embedded in itself.
  srv_fb21fab43b204aa2: 'Waylight kann nicht in sich selbst eingebettet werden.',
};
