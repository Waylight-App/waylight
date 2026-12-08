import { connectionIdsOf } from '../../../shared/connection/connection';
import { t } from '../../../shared/i18n';

/** One asked system. */
export interface TrueNasSource {
  name: string;
  failed: boolean;
}

/** A storage pool; sizeBytes is 0 when unknown. */
export interface TrueNasPool {
  source: string;
  name: string;
  status: string;
  state: 'error' | 'warning' | 'ok';
  sizeBytes: number;
  usedBytes: number;
}

/** An active alert in the words of TrueNAS. */
export interface TrueNasAlert {
  source: string;
  severity: 'error' | 'warning' | 'info';
  text: string;
}

/** Everything the widget shows; the totals include entries that are not listed. */
export interface TrueNasOverview {
  sources: TrueNasSource[];
  /** Troubled pools first. */
  pools: TrueNasPool[];
  poolTotal: number;
  troubled: number;
  /** The most serious first. */
  alerts: TrueNasAlert[];
  alertTotal: number;
}

const statusKeys = {
  DEGRADED: 'truenas.status.degraded',
  FAULTED: 'truenas.status.faulted',
  OFFLINE: 'truenas.status.offline',
  UNAVAIL: 'truenas.status.unavailable',
  REMOVED: 'truenas.status.removed',
} as const;

/** What is wrong with a pool, empty when nothing is. */
export function poolProblem(p: TrueNasPool): string {
  if (p.state === 'ok') return '';
  if (p.status === 'ONLINE') return t(p.state === 'warning' ? 'truenas.warning' : 'truenas.unhealthy');
  return p.status in statusKeys ? t(statusKeys[p.status as keyof typeof statusKeys]) : p.status;
}

/** How full a pool is, 0 to 100, or null when TrueNAS does not say. */
export function usagePercent(p: TrueNasPool): number | null {
  return p.sizeBytes > 0 ? (p.usedBytes / p.sizeBytes) * 100 : null;
}

/** What the setup asks for. */
export interface TrueNasSetup {
  url: string;
  username: string;
  apiKey: string;
  fingerprint: string;
}

/** A new named TrueNAS connection. */
export interface ConnectionDraft {
  service: 'truenas';
  name: string;
  url: string;
  credential: Record<string, string>;
}

/** Validates the setup form and returns the problem, or null. */
export function validateSetup(s: TrueNasSetup): string | null {
  // TrueNAS revokes a key that arrives without encryption.
  if (!/^https:\/\/\S+$/i.test(s.url.trim())) return t('truenas.invalid_url');
  if (!s.username.trim() || !s.apiKey.trim()) return t('truenas.sign_in_required');
  const fingerprint = s.fingerprint.trim().replaceAll(':', '');
  if (fingerprint && !/^[0-9a-f]{64}$/i.test(fingerprint)) return t('truenas.invalid_fingerprint');
  return null;
}

/** Cuts a pasted address of the web interface down to the system behind it. */
function systemAddress(url: string): string {
  try {
    const u = new URL(url);
    const parts = u.pathname.split('/');
    const ui = parts.indexOf('ui');
    return ui < 0 ? url : u.origin + parts.slice(0, ui).join('/');
  } catch {
    // The server names what is wrong with it.
    return url;
  }
}

/** The connection for a setup, named after the product or numbered when that name is taken. */
export function connectionDraft(s: TrueNasSetup, taken: readonly string[]): ConnectionDraft {
  const used = new Set(taken.map((n) => n.toLowerCase()));
  let name = 'TrueNAS';
  for (let n = 2; used.has(name.toLowerCase()); n++) name = `TrueNAS ${n}`;
  const credential: Record<string, string> = { username: s.username.trim(), apiKey: s.apiKey.trim() };
  const fingerprint = s.fingerprint.trim();
  if (fingerprint) credential['fingerprint'] = fingerprint;
  return { service: 'truenas', name, url: systemAddress(s.url.trim()), credential };
}

/** Why the first read of a new connection shows nothing, or null. */
export function readProblem(o: TrueNasOverview): string | null {
  return o.sources.some((s) => s.failed) ? t('truenas.setup_unread') : null;
}

/** Reads the widget configuration: the connections to show, none for all. */
export function parseWidgetConfig(raw: Record<string, unknown>): { connectionIds: string[] } {
  return { connectionIds: connectionIdsOf(raw) };
}
