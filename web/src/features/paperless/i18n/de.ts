import type { en } from './en';

/** German UI texts of the Paperless-ngx feature (#969). */
export const de: Record<keyof typeof en, string> = {
  'widget.paperless.title': 'Paperless-ngx',
  'widget.paperless.description': 'Der Posteingang für Dokumente mit den neuesten Einträgen.',
  'app.group.paperless': 'Paperless-ngx',
  'paperless.connect': 'Was im Posteingang deines Paperless-ngx liegt.',
  'paperless.failed': '{name}: konnte nicht gelesen werden',
  'paperless.setup_unread':
    'Die Verbindung funktioniert, aber das Lesen ist fehlgeschlagen. Bitte versuche es erneut.',
  'paperless.in_inbox': '{count} im Posteingang',
  'paperless.empty': 'Der Posteingang ist leer.',
  'paperless.more': 'Weitere Dokumente: {count}',
  'paperless.search_failed': 'In {names} konnten keine Dokumente gesucht werden.',
  'paperless.url_hint': 'Meist Port 8000. Über http wird das Token unverschlüsselt gesendet.',
  'paperless.token': 'API-Token',
  'paperless.setup_step_user':
    'Alle bei Waylight Angemeldeten, außer Gästen und Kiosk-Anzeigen, sehen, was der Benutzer des Tokens sieht. Nimm am besten einen Benutzer, der nur ansehen darf.',
  'paperless.setup_step_profile': 'Öffne in Paperless-ngx das Benutzermenü und dann „Mein Profil“.',
  'paperless.setup_step_token':
    'Kopiere das API-Authentifizierungstoken; erzeuge zuerst eines, falls keines da ist.',
  'paperless.setup_found': 'Dokumente im Posteingang: {count}',
  'paperless.invalid_url': 'Die Adresse muss mit http:// oder https:// beginnen.',
  'paperless.token_required': 'Bitte gib das API-Token ein.',
};
