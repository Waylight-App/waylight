import { defineSettingsSection } from '../settingsKit';

export const section = defineSettingsSection({
  id: 'grafana',
  label: 'settings.section.grafana',
  module: 'grafana',
  homelab: true,
  load: () => import('../../features/grafana').then((m) => m.GrafanaSettings),
  needs: ['grafana'],
  props: (c) => ({ grafana: c.grafana }),
});
