import type { en } from './en';

/** German UI texts of the downloads feature (#964). */
export const de: Record<keyof typeof en, string> = {
  'widget.downloads.title': 'Downloads',
  'widget.downloads.description':
    'Die Download-Warteschlange von qBittorrent und SABnzbd mit Fortschritt und Geschwindigkeit.',
  'downloads.connect': 'Die Download-Warteschlange von qBittorrent oder SABnzbd.',
  'downloads.empty': 'Keine Downloads.',
  'downloads.more': '{count} weitere',
  'downloads.unreachable': 'Nicht erreichbar',
  'downloads.speed': '{value}/s',
  'downloads.time_left': 'noch {value}',
  'downloads.under_a_minute': 'noch unter 1 Minute',
  'downloads.state.downloading': 'Lädt',
  'downloads.state.checking': 'Wird vorbereitet',
  'downloads.state.stalled': 'Keine Quellen',
  'downloads.state.queued': 'Wartet',
  'downloads.state.paused': 'Angehalten',
  'downloads.client': 'Download-Programm',
  'downloads.username': 'Benutzername',
  'downloads.username_hint': 'Nur für qBittorrent. Bei SABnzbd leer lassen.',
  'downloads.secret': 'Passwort oder API-Schlüssel',
  'downloads.setup_step_qbittorrent':
    'qBittorrent: Benutzername und Passwort der Weboberfläche verwenden (Tools → Options → WebUI).',
  'downloads.setup_step_sabnzbd': 'SABnzbd: den API Key unter Config → General → Security kopieren.',
  'downloads.setup_found': 'Downloads in der Warteschlange: {count}',
  'downloads.invalid_url': 'Die Adresse muss mit http:// oder https:// beginnen.',
  'downloads.secret_required': 'Bitte das Passwort oder den API-Schlüssel eingeben.',
  'downloads.username_required': 'qBittorrent braucht einen Benutzernamen.',
};
