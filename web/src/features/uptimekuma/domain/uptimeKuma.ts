import { connectionIdsOf } from '../../../shared/connection/connection';
import { t } from '../../../shared/i18n';

/** How a monitor is doing (#965). */
export type MonitorState = 'down' | 'pending' | 'maintenance' | 'up';

/** One asked Uptime Kuma instance. */
export interface MonitorSource {
  name: string;
  failed: boolean;
}

/** One monitor. */
export interface Monitor {
  source: string;
  name: string;
  state: MonitorState;
}

/** Everything the widget shows; total and down include monitors that are not listed. */
export interface MonitorOverview {
  sources: MonitorSource[];
  monitors: Monitor[];
  total: number;
  down: number;
}

/** The line above the list. "Up" is only claimed when every monitor is. */
export function summaryText(o: MonitorOverview): string {
  if (o.down > 0) return t('uptimekuma.down_count', { count: o.down, total: o.total });
  // The listed monitors are sorted with everything that is not up first.
  return o.monitors.every((m) => m.state === 'up')
    ? t('uptimekuma.all_up', { count: o.total })
    : t('uptimekuma.none_down', { count: o.total });
}

/** What the setup asks for. */
export interface MonitoringSetup {
  url: string;
  apiKey: string;
}

/** A new named Uptime Kuma connection. */
export interface ConnectionDraft {
  service: 'uptimekuma';
  name: string;
  url: string;
  credential: Record<string, string>;
}

/** Validates the setup form and returns the problem, or null. */
export function validateSetup(s: MonitoringSetup): string | null {
  if (!/^https?:\/\/\S+$/i.test(s.url.trim())) return t('uptimekuma.invalid_url');
  if (s.apiKey.trim() === '') return t('uptimekuma.key_required');
  return null;
}

/** The connection for a setup, named after the product or numbered when that name is taken. */
export function connectionDraft(s: MonitoringSetup, taken: readonly string[]): ConnectionDraft {
  const used = new Set(taken.map((n) => n.toLowerCase()));
  const product = 'Uptime Kuma';
  let name = product;
  for (let n = 2; used.has(name.toLowerCase()); n++) name = `${product} ${n}`;
  return { service: 'uptimekuma', name, url: s.url.trim(), credential: { apiKey: s.apiKey.trim() } };
}

/** Reads the widget configuration: the connections to show, none for all. */
export function parseWidgetConfig(raw: Record<string, unknown>): { connectionIds: string[] } {
  return { connectionIds: connectionIdsOf(raw) };
}
