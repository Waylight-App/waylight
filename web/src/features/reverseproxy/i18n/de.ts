import type { en } from './en';

/** German UI texts of the reverse proxy feature (#966). */
export const de: Record<keyof typeof en, string> = {
  'widget.reverseproxy.title': 'Reverse-Proxy',
  'widget.reverseproxy.description': 'Hosts, Fehler und Zertifikate von Traefik und Nginx Proxy Manager.',
  'reverseproxy.connect': 'Die Hosts und Zertifikate deines Reverse-Proxys.',
  'reverseproxy.empty': 'Keine Hosts oder Router.',
  'reverseproxy.failed': '{name}: konnte nicht gelesen werden',
  'reverseproxy.setup_unread':
    'Die Verbindung funktioniert, aber das Auslesen schlug fehl. Bitte erneut versuchen.',
  'reverseproxy.error_count': '{count} von {total} mit Fehlern',
  'reverseproxy.no_errors': 'Keine Fehler: {count}',
  'reverseproxy.more': '{count} weitere',
  'reverseproxy.state.error': 'Fehler',
  'reverseproxy.state.warning': 'Warnung',
  'reverseproxy.state.ok': 'In Ordnung',
  'reverseproxy.state.disabled': 'Deaktiviert',
  'reverseproxy.certificates': 'Ablaufende Zertifikate',
  'reverseproxy.expired': 'Abgelaufen',
  'reverseproxy.days_left': 'Resttage: {count}',
  'reverseproxy.more_certificates': 'Weitere ablaufende Zertifikate: {count}',
  'reverseproxy.next_certificate': 'Tage bis zum nächsten Zertifikatsablauf: {count}',
  'reverseproxy.no_certificates': '{name}: keine Ablaufdaten der Zertifikate verfügbar',
  'reverseproxy.proxy': 'Reverse-Proxy',
  'reverseproxy.username': 'Benutzername oder E-Mail',
  'reverseproxy.username_hint': 'Bei Nginx Proxy Manager die E-Mail-Adresse. Leer bei offener Traefik-API.',
  'reverseproxy.password': 'Passwort',
  'reverseproxy.setup_step_traefik':
    'Traefik: die API aktivieren. Benutzername und Passwort nur eingeben, wenn Basic Auth sie schützt.',
  'reverseproxy.setup_step_nginxproxymanager':
    'Nginx Proxy Manager: ein Konto ohne Zwei-Faktor-Anmeldung verwenden. Leserechte genügen.',
  'reverseproxy.setup_found': 'Gefundene Hosts und Router: {count}',
  'reverseproxy.invalid_url': 'Die Adresse muss mit http:// oder https:// beginnen.',
  'reverseproxy.sign_in_required': 'Bitte E-Mail-Adresse und Passwort eingeben.',
  'reverseproxy.sign_in_incomplete': 'Benutzername und Passwort beide eingeben oder beide leer lassen.',
};
