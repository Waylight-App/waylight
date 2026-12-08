import { t } from '../../shared/i18n';
import { choicesOf, lazy, type WidgetDefinition } from '../widgetKit';

/** The download queue widget. */
export const widgets: WidgetDefinition[] = [
  {
    type: {
      kind: 'downloads',
      category: 'server',
      keywords: ['qbittorrent', 'sabnzbd', 'torrent', 'usenet', 'queue'],
      get title() {
        return t('widget.downloads.title');
      },
      get description() {
        return t('widget.downloads.description');
      },
      defaultSize: { w: 4, h: 6 },
    },
    icon: 'download',
    view: lazy(
      () => import('../../features/downloads/ui/DownloadsWidget.svelte'),
      (config, c) => ({ config, downloads: c.downloads }),
      'downloads',
    ),
    settings: lazy(
      () => import('../../features/downloads/ui/DownloadsWidgetSettings.svelte'),
      (config, c) => ({ config, connections: choicesOf(c) }),
    ),
  },
];
