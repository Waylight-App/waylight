import { connectionIdsOf } from '../../../shared/connection/connection';
import { t } from '../../../shared/i18n';
import { formatUptime } from '../../../shared/ui/format';

/** Supported download clients (#964). */
export type DownloadClient = 'qbittorrent' | 'sabnzbd';

/** Every client, in the order of the setup. */
export const downloadClients: readonly DownloadClient[] = ['qbittorrent', 'sabnzbd'];

/** Product name of a client. */
export function clientName(c: DownloadClient): string {
  return { qbittorrent: 'qBittorrent', sabnzbd: 'SABnzbd' }[c];
}

/** What a download is doing. */
export type DownloadState = 'downloading' | 'checking' | 'stalled' | 'queued' | 'paused';

/** One asked client; speed is in bytes per second. */
export interface DownloadSource {
  name: string;
  speed: number;
  failed: boolean;
}

/** One entry of a queue; speed and time left are 0 when unknown. */
export interface Download {
  source: string;
  name: string;
  state: DownloadState;
  /** 0–100 */
  progress: number;
  size: number;
  speed: number;
  timeLeftSeconds: number;
}

/** Everything the widget shows; total includes downloads that are not listed. */
export interface DownloadQueue {
  sources: DownloadSource[];
  downloads: Download[];
  total: number;
}

/** "4m left"; below a minute the shared format would read "0m". */
export function timeLeftText(seconds: number): string {
  return seconds < 60
    ? t('downloads.under_a_minute')
    : t('downloads.time_left', { value: formatUptime(seconds) });
}

/** What the setup asks for: the secret is the password or the API key. */
export interface ClientSetup {
  client: DownloadClient;
  url: string;
  username: string;
  secret: string;
}

/** A new named connection of a client. */
export interface ConnectionDraft {
  service: DownloadClient;
  name: string;
  url: string;
  credential: Record<string, string>;
}

/** Validates the setup form and returns the problem, or null. */
export function validateSetup(s: ClientSetup): string | null {
  if (!/^https?:\/\/\S+$/i.test(s.url.trim())) return t('downloads.invalid_url');
  if (s.secret.trim() === '') return t('downloads.secret_required');
  if (s.client === 'qbittorrent' && s.username.trim() === '') return t('downloads.username_required');
  return null;
}

/** The connection for a setup, named after the product or numbered when that name is taken. */
export function connectionDraft(s: ClientSetup, taken: readonly string[]): ConnectionDraft {
  const used = new Set(taken.map((n) => n.toLowerCase()));
  const product = clientName(s.client);
  let name = product;
  for (let n = 2; used.has(name.toLowerCase()); n++) name = `${product} ${n}`;
  const secret = s.secret.trim();
  return {
    service: s.client,
    name,
    url: s.url.trim(),
    credential:
      s.client === 'sabnzbd' ? { apiKey: secret } : { username: s.username.trim(), password: secret },
  };
}

/** Reads the widget configuration: the connections to show, none for all. */
export function parseWidgetConfig(raw: Record<string, unknown>): { connectionIds: string[] } {
  return { connectionIds: connectionIdsOf(raw) };
}
