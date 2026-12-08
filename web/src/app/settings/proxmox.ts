import { defineSettingsSection } from '../settingsKit';

export const section = defineSettingsSection({
  id: 'proxmox',
  label: 'settings.section.proxmox',
  module: 'proxmox',
  homelab: true,
  load: () => import('../../features/proxmox').then((m) => m.ProxmoxSettings),
  needs: ['proxmox'],
  props: (c) => ({ proxmox: c.proxmox }),
});
