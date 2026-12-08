import type { en } from './en';

/** German UI texts of the Portainer feature (#968). */
export const de: Record<keyof typeof en, string> = {
  'widget.portainer.title': 'Portainer',
  'widget.portainer.description': 'Umgebungen und der Zustand ihrer Container.',
  'portainer.connect': 'Die Container der Hosts, die dein Portainer verwaltet.',
  'portainer.failed': '{name}: konnte nicht gelesen werden',
  'portainer.setup_unread':
    'Die Verbindung funktioniert, aber das Auslesen schlug fehl. Bitte erneut versuchen.',
  'portainer.no_environments': 'Keine Umgebungen. Der Benutzer des Tokens hat vielleicht auf keine Zugriff.',
  'portainer.running': '{count} laufen',
  'portainer.stopped': '{count} gestoppt',
  'portainer.unhealthy': '{count} fehlerhaft',
  'portainer.state.down': 'Nicht erreichbar',
  'portainer.state.unreadable': 'Container konnten nicht gelesen werden',
  'portainer.state.nodata': 'Noch kein Snapshot',
  'portainer.state.unsupported': 'Für diese Art von Umgebung werden keine Container angezeigt',
  'portainer.counts_only': 'Edge-Umgebung: Zahlen des letzten Snapshots',
  'portainer.more_containers': 'Weitere Container: {count}',
  'portainer.more_environments': 'Weitere Umgebungen: {count}',
  'portainer.url_hint': 'Meist https auf Port 9443. Über http geht das Token unverschlüsselt raus.',
  'portainer.token': 'Zugriffstoken',
  'portainer.fingerprint': 'Zertifikat-Fingerabdruck (SHA-256, optional)',
  'portainer.fingerprint_hint':
    'Nötig für das selbstsignierte Zertifikat, mit dem Portainer ausgeliefert wird.',
  'portainer.setup_step_account': 'Öffne in Portainer deinen Benutzernamen und dann „My account“.',
  'portainer.setup_step_token': 'Lege unter „Access tokens“ ein Token an und kopiere es.',
  'portainer.setup_found': 'Gefundene Umgebungen: {count}',
  'portainer.invalid_url': 'Die Adresse muss mit https:// oder http:// beginnen.',
  'portainer.token_required': 'Bitte das Zugriffstoken eingeben.',
  'portainer.invalid_fingerprint': 'Ein SHA-256-Fingerabdruck hat 64 Hexadezimalzeichen.',
  'portainer.fingerprint_needs_https': 'Ein Zertifikat-Fingerabdruck braucht eine https://-Adresse.',
};
