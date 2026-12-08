import { defineSettingsSection } from '../settingsKit';

export const section = defineSettingsSection({
  id: 'media',
  label: 'settings.section.media',
  module: 'media',
  homelab: true,
  load: () => import('../../features/media').then((m) => m.MediaSettings),
  needs: ['media'],
  props: (c) => ({ media: c.media }),
});
