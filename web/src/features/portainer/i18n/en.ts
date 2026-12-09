/** English UI texts of the Portainer feature (#968). */
export const en = {
  'widget.portainer.title': 'Portainer',
  'widget.portainer.description': 'Environments and the state of their containers.',
  'portainer.connect': 'The containers of the hosts your Portainer manages.',
  'portainer.failed': '{name}: could not be read',
  'portainer.setup_unread': 'The connection works, but reading it failed. Please try again.',
  'portainer.no_environments': 'No environments. The user of the token may not have access to any.',
  'portainer.running': '{count} running',
  'portainer.stopped': '{count} stopped',
  'portainer.unhealthy': '{count} unhealthy',
  'portainer.state.down': 'Not reachable',
  'portainer.state.unreadable': 'Containers could not be read',
  'portainer.state.nodata': 'No snapshot yet',
  'portainer.state.unsupported': 'Containers are not shown for this kind of environment',
  'portainer.counts_only': 'Edge environment: counts of the last snapshot',
  'portainer.more_containers': 'Further containers: {count}',
  'portainer.more_environments': 'Further environments: {count}',
  'portainer.url_hint': 'Usually https on port 9443. Over http the token is sent unencrypted.',
  'portainer.token': 'Access token',
  'portainer.fingerprint': 'Certificate fingerprint (SHA-256, optional)',
  'portainer.fingerprint_hint': 'Needed for the self-signed certificate Portainer comes with.',
  'portainer.setup_step_account': 'In Portainer, open your user name and then My account.',
  'portainer.setup_step_token': 'Under Access tokens, add a token and copy it.',
  'portainer.setup_found': 'Environments found: {count}',
  'portainer.invalid_url': 'The address must start with https:// or http://.',
  'portainer.token_required': 'Please enter the access token.',
  'portainer.invalid_fingerprint': 'A SHA-256 fingerprint has 64 hexadecimal characters.',
  'portainer.fingerprint_needs_https': 'A certificate fingerprint needs an https:// address.',
} as const;

declare module '../../../shared/i18n/registry' {
  interface FeatureMessages extends Record<keyof typeof en, string> {}
}
