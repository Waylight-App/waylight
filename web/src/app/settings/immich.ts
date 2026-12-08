import { defineSettingsSection } from '../settingsKit';

export const section = defineSettingsSection({
  id: 'immich',
  label: 'settings.section.immich',
  module: 'immich',
  homelab: true,
  load: () => import('../../features/immich').then((m) => m.ImmichSettings),
  needs: ['immich'],
  props: (c) => ({ immich: c.immich }),
});
