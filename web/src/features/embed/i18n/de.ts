import type { en } from './en';

/** German UI texts of the embed widget (#990). */
export const de: Record<keyof typeof en, string> = {
  'widget.embed.title': 'Webseite',
  'widget.embed.description':
    'Eine andere Webseite im Widget, etwa ein Diagramm, ein Kamerabild oder eine Karte.',
  'embed.address': 'Adresse',
  'embed.title': 'Titel (optional)',
  'embed.hint':
    'Lade nur Seiten, denen du vertraust. Manche Seiten verbieten die Anzeige in anderen Seiten; ihr Widget bleibt leer.',
  'embed.not_set_up': 'Gib in den Widget-Einstellungen eine Adresse ein.',
  'embed.stays_empty': 'Bleibt leer, wenn die Seite das Einbetten verbietet.',
  'embed.open': 'In neuem Tab öffnen',
  'embed.mixed_content': 'Browser zeigen eine Seite über http nicht in Waylight über https an.',
  'embed.problem_invalid':
    'Gib eine Adresse ein, die mit http:// oder https:// beginnt und kein Passwort enthält.',
  'embed.problem_host': 'Dieser Host kann nicht eingebettet werden. IPv6-Adressen werden nicht unterstützt.',
  'embed.problem_own': 'Waylight kann nicht in sich selbst eingebettet werden.',
};
