import type { en } from './en';

/** German UI texts of the Uptime Kuma feature (#965). */
export const de: Record<keyof typeof en, string> = {
  'widget.uptimekuma.title': 'Uptime Kuma',
  'widget.uptimekuma.description': 'Die Monitore von Uptime Kuma und ob sie erreichbar sind.',
  'uptimekuma.connect': 'Die Monitore deines Uptime Kuma.',
  'uptimekuma.empty': 'Keine Monitore.',
  'uptimekuma.more': '{count} weitere',
  'uptimekuma.unreachable': '{name}: nicht erreichbar',
  'uptimekuma.down_count': '{count} von {total} ausgefallen',
  'uptimekuma.all_up': 'Alle erreichbar: {count}',
  'uptimekuma.none_down': 'Keiner ausgefallen: {count}',
  'uptimekuma.state.down': 'Ausgefallen',
  'uptimekuma.state.pending': 'Wird geprüft',
  'uptimekuma.state.maintenance': 'Wartung',
  'uptimekuma.state.up': 'Erreichbar',
  'uptimekuma.api_key': 'API-Schlüssel',
  'uptimekuma.setup_step': 'In Uptime Kuma unter Settings → API Keys einen Schlüssel anlegen und kopieren.',
  'uptimekuma.setup_found': 'Gefundene Monitore: {count}',
  'uptimekuma.invalid_url': 'Die Adresse muss mit http:// oder https:// beginnen.',
  'uptimekuma.key_required': 'Bitte den API-Schlüssel eingeben.',
};
