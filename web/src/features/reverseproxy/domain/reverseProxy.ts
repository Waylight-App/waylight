import { connectionIdsOf } from '../../../shared/connection/connection';
import { t } from '../../../shared/i18n';

/** The reverse proxies Waylight reads (#966), named like their connection services. */
export const proxies = ['traefik', 'nginxproxymanager'] as const;
export type ProxyKind = (typeof proxies)[number];

/** The product name in its own spelling. */
export function proxyName(p: ProxyKind): string {
  return p === 'traefik' ? 'Traefik' : 'Nginx Proxy Manager';
}

/** One asked proxy. */
export interface ProxySource {
  name: string;
  failed: boolean;
  noCertificates: boolean;
}

/** A proxy host or router. */
export interface ProxyHost {
  source: string;
  name: string;
  state: 'error' | 'warning' | 'ok' | 'disabled';
}

/** A certificate and how close it is to its end. */
export interface ProxyCertificate {
  source: string;
  name: string;
  validity: 'valid' | 'expiring' | 'expired';
  daysLeft: number;
}

/** Everything the widget shows; the counts include entries that are not listed. */
export interface ProxyOverview {
  sources: ProxySource[];
  hosts: ProxyHost[];
  total: number;
  errors: number;
  /** The next to end first, so expired and expiring ones lead. */
  certificates: ProxyCertificate[];
  expiring: number;
}

/** The line above the lists. */
export function summaryText(o: ProxyOverview): string {
  return o.errors > 0
    ? t('reverseproxy.error_count', { count: o.errors, total: o.total })
    : t('reverseproxy.no_errors', { count: o.total });
}

/** When a certificate ends, in words. */
export function certificateText(c: ProxyCertificate): string {
  return c.validity === 'expired'
    ? t('reverseproxy.expired')
    : t('reverseproxy.days_left', { count: c.daysLeft });
}

/** What the setup asks for. */
export interface ProxySetup {
  proxy: ProxyKind;
  url: string;
  username: string;
  password: string;
}

/** A new named reverse proxy connection. */
export interface ConnectionDraft {
  service: ProxyKind;
  name: string;
  url: string;
  credential: Record<string, string>;
}

/** Validates the setup form and returns the problem, or null. */
export function validateSetup(s: ProxySetup): string | null {
  if (!/^https?:\/\/\S+$/i.test(s.url.trim())) return t('reverseproxy.invalid_url');
  const named = s.username.trim() !== '';
  const password = s.password !== '';
  if (s.proxy === 'nginxproxymanager' && !(named && password)) return t('reverseproxy.sign_in_required');
  if (named !== password) return t('reverseproxy.sign_in_incomplete');
  return null;
}

/** The connection for a setup, named after the product or numbered when that name is taken. */
export function connectionDraft(s: ProxySetup, taken: readonly string[]): ConnectionDraft {
  const used = new Set(taken.map((n) => n.toLowerCase()));
  const product = proxyName(s.proxy);
  let name = product;
  for (let n = 2; used.has(name.toLowerCase()); n++) name = `${product} ${n}`;
  const username = s.username.trim();
  // The password is sent as typed; spaces may be part of it.
  const credential: Record<string, string> = username ? { username, password: s.password } : {};
  return { service: s.proxy, name, url: s.url.trim(), credential };
}

/** Why the first read of a new connection shows nothing, or null. */
export function readProblem(o: ProxyOverview): string | null {
  return o.sources.some((s) => s.failed) ? t('reverseproxy.setup_unread') : null;
}

/** Reads the widget configuration: the connections to show, none for all. */
export function parseWidgetConfig(raw: Record<string, unknown>): { connectionIds: string[] } {
  return { connectionIds: connectionIdsOf(raw) };
}
