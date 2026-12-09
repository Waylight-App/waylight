/** English UI texts of the Paperless-ngx feature (#969). */
export const en = {
  'widget.paperless.title': 'Paperless-ngx',
  'widget.paperless.description': 'The document inbox with its newest documents.',
  'app.group.paperless': 'Paperless-ngx',
  'paperless.connect': 'What is waiting in the inbox of your Paperless-ngx.',
  'paperless.failed': '{name}: could not be read',
  'paperless.setup_unread': 'The connection works, but reading it failed. Please try again.',
  'paperless.in_inbox': '{count} in the inbox',
  'paperless.empty': 'The inbox is empty.',
  'paperless.more': 'Further documents: {count}',
  'paperless.search_failed': 'Documents could not be searched in {names}.',
  'paperless.url_hint': 'Usually port 8000. Over http the token is sent unencrypted.',
  'paperless.token': 'API token',
  'paperless.setup_step_user':
    'Everyone signed in to Waylight, except guests and kiosk displays, sees what the user of the token can see. Best use a user that may only view.',
  'paperless.setup_step_profile': 'In Paperless-ngx, open your user menu and then My Profile.',
  'paperless.setup_step_token': 'Copy the API Auth Token; create one first if there is none.',
  'paperless.setup_found': 'Documents in the inbox: {count}',
  'paperless.invalid_url': 'The address must start with http:// or https://.',
  'paperless.token_required': 'Please enter the API token.',
} as const;

declare module '../../../shared/i18n/registry' {
  interface FeatureMessages extends Record<keyof typeof en, string> {}
}
