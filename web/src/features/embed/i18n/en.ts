/** English UI texts of the embed widget (#990). */
export const en = {
  'widget.embed.title': 'Web page',
  'widget.embed.description':
    'Another web page inside a widget, such as a graph panel, a camera view or a map.',
  'embed.address': 'Address',
  'embed.title': 'Title (optional)',
  'embed.hint':
    'Only load pages you trust. Some sites forbid being shown inside another page; their widget stays empty.',
  'embed.not_set_up': 'Open the widget settings to enter an address.',
  'embed.stays_empty': 'Stays empty if the page forbids embedding.',
  'embed.open': 'Open in a new tab',
  'embed.mixed_content': 'Browsers do not show a page over http inside Waylight over https.',
  'embed.problem_invalid': 'Enter an address that starts with http:// or https:// and contains no password.',
  'embed.problem_host': 'This host cannot be embedded. IPv6 addresses are not supported.',
  'embed.problem_own': 'Waylight cannot be embedded in itself.',
};

declare module '../../../shared/i18n/registry' {
  interface FeatureMessages extends Record<keyof typeof en, string> {}
}
