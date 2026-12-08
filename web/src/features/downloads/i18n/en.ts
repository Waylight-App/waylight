/** English UI texts of the downloads feature (#964). */
export const en = {
  'widget.downloads.title': 'Downloads',
  'widget.downloads.description': 'The download queue of qBittorrent and SABnzbd with progress and speed.',
  'downloads.connect': 'The download queue of qBittorrent or SABnzbd.',
  'downloads.empty': 'No downloads.',
  'downloads.more': '{count} more',
  'downloads.unreachable': 'Not reachable',
  'downloads.speed': '{value}/s',
  'downloads.time_left': '{value} left',
  'downloads.under_a_minute': 'Under a minute left',
  'downloads.state.downloading': 'Downloading',
  'downloads.state.checking': 'Preparing',
  'downloads.state.stalled': 'No sources',
  'downloads.state.queued': 'Queued',
  'downloads.state.paused': 'Paused',
  'downloads.client': 'Download client',
  'downloads.username': 'User name',
  'downloads.username_hint': 'Only for qBittorrent. Leave it empty for SABnzbd.',
  'downloads.secret': 'Password or API key',
  'downloads.setup_step_qbittorrent':
    'qBittorrent: use the user name and password of the web interface (Tools → Options → WebUI).',
  'downloads.setup_step_sabnzbd': 'SABnzbd: copy the API Key under Config → General → Security.',
  'downloads.setup_found': 'Downloads in the queue: {count}',
  'downloads.invalid_url': 'The address must start with http:// or https://.',
  'downloads.secret_required': 'Please enter the password or API key.',
  'downloads.username_required': 'qBittorrent needs a user name.',
} as const;

declare module '../../../shared/i18n/registry' {
  interface FeatureMessages extends Record<keyof typeof en, string> {}
}
