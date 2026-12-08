import { connectionIdsOf } from '../../../shared/connection/connection';
import { t } from '../../../shared/i18n';

/** One asked Portainer. */
export interface PortainerSource {
  name: string;
  failed: boolean;
}

/** A container of an environment. */
export interface PortainerContainer {
  name: string;
  state: string;
  status: string;
  health: 'none' | 'healthy' | 'unhealthy' | 'starting';
  needsAttention: boolean;
}

/** An environment; countsOnly marks an edge environment without a container list. */
export interface PortainerEnvironment {
  source: string;
  name: string;
  state: 'down' | 'unreadable' | 'ok' | 'nodata' | 'unsupported';
  countsOnly: boolean;
  running: number;
  stopped: number;
  unhealthy: number;
  /** Troubled ones first; not all of them when there are very many. */
  containers: PortainerContainer[];
}

/** Everything the widget shows. */
export interface PortainerOverview {
  sources: PortainerSource[];
  environments: PortainerEnvironment[];
  omittedEnvironments: number;
}

/** Visual status of a container, like in the Docker widget. */
export function indicator(c: PortainerContainer): 'ok' | 'warning' | 'failed' | 'stopped' {
  if (c.needsAttention) return 'failed';
  if (c.state !== 'running') return 'stopped';
  return c.health === 'starting' ? 'warning' : 'ok';
}

/** The counts of an environment, or why there are none. */
export function environmentSummary(e: PortainerEnvironment): string {
  if (e.state !== 'ok') return t(`portainer.state.${e.state}`);
  const parts = [t('portainer.running', { count: e.running }), t('portainer.stopped', { count: e.stopped })];
  if (e.unhealthy) parts.push(t('portainer.unhealthy', { count: e.unhealthy }));
  return parts.join(' · ');
}

/** How many containers of an environment are not listed. */
export function unlistedContainers(e: PortainerEnvironment): number {
  return e.countsOnly || e.state !== 'ok' ? 0 : Math.max(e.running + e.stopped - e.containers.length, 0);
}

/** What the setup asks for. */
export interface PortainerSetup {
  url: string;
  token: string;
  fingerprint: string;
}

/** A new named Portainer connection. */
export interface ConnectionDraft {
  service: 'portainer';
  name: string;
  url: string;
  credential: Record<string, string>;
}

/** Validates the setup form and returns the problem, or null. */
export function validateSetup(s: PortainerSetup): string | null {
  const url = s.url.trim();
  if (!/^https?:\/\/\S+$/i.test(url)) return t('portainer.invalid_url');
  if (!s.token.trim()) return t('portainer.token_required');
  const fingerprint = s.fingerprint.trim().replaceAll(':', '');
  if (!fingerprint) return null;
  if (!/^[0-9a-f]{64}$/i.test(fingerprint)) return t('portainer.invalid_fingerprint');
  return /^https:/i.test(url) ? null : t('portainer.fingerprint_needs_https');
}

/** Cuts a pasted address of the web interface down to the Portainer behind it. */
function portainerAddress(url: string): string {
  try {
    const u = new URL(url);
    u.hash = '';
    u.search = '';
    return u.href.replace(/\/+$/, '');
  } catch {
    // The server names what is wrong with it.
    return url;
  }
}

/** The connection for a setup, named after the product or numbered when that name is taken. */
export function connectionDraft(s: PortainerSetup, taken: readonly string[]): ConnectionDraft {
  const used = new Set(taken.map((n) => n.toLowerCase()));
  let name = 'Portainer';
  for (let n = 2; used.has(name.toLowerCase()); n++) name = `Portainer ${n}`;
  const credential: Record<string, string> = { token: s.token.trim() };
  const fingerprint = s.fingerprint.trim();
  if (fingerprint) credential['fingerprint'] = fingerprint;
  return { service: 'portainer', name, url: portainerAddress(s.url.trim()), credential };
}

/** Why the first read of a new connection shows nothing, or null. */
export function readProblem(o: PortainerOverview): string | null {
  const unread =
    o.sources.some((s) => s.failed) ||
    (o.environments.some((e) => e.state === 'unreadable') && !o.environments.some((e) => e.state === 'ok'));
  return unread ? t('portainer.setup_unread') : null;
}

/** Reads the widget configuration: the connections to show, none for all. */
export function parseWidgetConfig(raw: Record<string, unknown>): { connectionIds: string[] } {
  return { connectionIds: connectionIdsOf(raw) };
}
