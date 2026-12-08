/** English UI texts of the reverse proxy feature (#966). */
export const en = {
  'widget.reverseproxy.title': 'Reverse proxy',
  'widget.reverseproxy.description': 'Hosts, errors and certificates of Traefik and Nginx Proxy Manager.',
  'reverseproxy.connect': 'The hosts and certificates of your reverse proxy.',
  'reverseproxy.empty': 'No hosts or routers.',
  'reverseproxy.failed': '{name}: could not be read',
  'reverseproxy.setup_unread': 'The connection works, but reading it failed. Please try again.',
  'reverseproxy.error_count': '{count} of {total} with errors',
  'reverseproxy.no_errors': 'No errors: {count}',
  'reverseproxy.more': '{count} more',
  'reverseproxy.state.error': 'Error',
  'reverseproxy.state.warning': 'Warning',
  'reverseproxy.state.ok': 'OK',
  'reverseproxy.state.disabled': 'Disabled',
  'reverseproxy.certificates': 'Expiring certificates',
  'reverseproxy.expired': 'Expired',
  'reverseproxy.days_left': 'Days left: {count}',
  'reverseproxy.more_certificates': 'Further expiring certificates: {count}',
  'reverseproxy.next_certificate': 'Days until the next certificate expires: {count}',
  'reverseproxy.no_certificates': '{name}: no certificate dates available',
  'reverseproxy.proxy': 'Reverse proxy',
  'reverseproxy.username': 'User name or email',
  'reverseproxy.username_hint': 'The email address for Nginx Proxy Manager. Empty for an open Traefik API.',
  'reverseproxy.password': 'Password',
  'reverseproxy.setup_step_traefik':
    'Traefik: enable the API. Enter user name and password only if basic auth protects it.',
  'reverseproxy.setup_step_nginxproxymanager':
    'Nginx Proxy Manager: use an account without two-factor sign-in. View permissions are enough.',
  'reverseproxy.setup_found': 'Hosts and routers found: {count}',
  'reverseproxy.invalid_url': 'The address must start with http:// or https://.',
  'reverseproxy.sign_in_required': 'Please enter the email address and the password.',
  'reverseproxy.sign_in_incomplete': 'Enter both the user name and the password, or neither.',
} as const;

declare module '../../../shared/i18n/registry' {
  interface FeatureMessages extends Record<keyof typeof en, string> {}
}
