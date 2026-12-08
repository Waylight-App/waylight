/** English UI texts of the Uptime Kuma feature (#965). */
export const en = {
  'widget.uptimekuma.title': 'Uptime Kuma',
  'widget.uptimekuma.description': 'The monitors of Uptime Kuma and whether they are up or down.',
  'uptimekuma.connect': 'The monitors of your Uptime Kuma.',
  'uptimekuma.empty': 'No monitors.',
  'uptimekuma.more': '{count} more',
  'uptimekuma.unreachable': '{name}: not reachable',
  'uptimekuma.down_count': '{count} of {total} down',
  'uptimekuma.all_up': 'All up: {count}',
  'uptimekuma.none_down': 'None down: {count}',
  'uptimekuma.state.down': 'Down',
  'uptimekuma.state.pending': 'Pending',
  'uptimekuma.state.maintenance': 'Maintenance',
  'uptimekuma.state.up': 'Up',
  'uptimekuma.api_key': 'API key',
  'uptimekuma.setup_step': 'In Uptime Kuma, add a key under Settings → API Keys and copy it.',
  'uptimekuma.setup_found': 'Monitors found: {count}',
  'uptimekuma.invalid_url': 'The address must start with http:// or https://.',
  'uptimekuma.key_required': 'Please enter the API key.',
} as const;

declare module '../../../shared/i18n/registry' {
  interface FeatureMessages extends Record<keyof typeof en, string> {}
}
