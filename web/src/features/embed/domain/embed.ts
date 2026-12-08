/** Settings of the embed widget (#990). */
export interface EmbedConfig {
  url: string;
  title: string;
}

/** The server's limit (internal/modules/embed/domain). */
export const MAX_URL = 2048;

/** What the framed page may do; the server's frame document allows the same. */
export const SANDBOX =
  'allow-scripts allow-same-origin allow-forms allow-popups allow-popups-to-escape-sandbox';

/** Why an address cannot be embedded. */
export type AddressProblem = 'invalid' | 'own' | 'host';

/** Reads a stored widget configuration. */
export function parseEmbedConfig(raw: Record<string, unknown>): EmbedConfig {
  return {
    url: typeof raw['url'] === 'string' ? raw['url'] : '',
    title: typeof raw['title'] === 'string' ? raw['title'] : '',
  };
}

/**
 * Checks an address like the server does and returns it in its ASCII form,
 * which turns international host names into the one the server accepts.
 * ownHost is the host Waylight is open under.
 */
export function checkAddress(raw: string, ownHost: string): { url: string } | { problem: AddressProblem } {
  let u: URL;
  try {
    u = new URL(raw.trim());
  } catch {
    return { problem: 'invalid' };
  }
  if ((u.protocol !== 'http:' && u.protocol !== 'https:') || u.username || u.password) {
    return { problem: 'invalid' };
  }
  if (u.href.length > MAX_URL) return { problem: 'invalid' };
  if (!/^[a-z0-9.-]+$/.test(u.hostname)) return { problem: 'host' };
  const canonical = (host: string) =>
    host
      .toLowerCase()
      .replace(/:(80|443)$/, '')
      .replace(/\.$/, '');
  if (canonical(u.host) === canonical(ownHost)) return { problem: 'own' };
  return { url: u.href };
}

/**
 * A short key of the address that reloads the frame after a change. The
 * address itself stays out of the request: it may carry an access token that
 * a proxy would log.
 */
export function reloadKey(url: string): string {
  let hash = 0;
  for (let i = 0; i < url.length; i++) hash = (Math.imul(hash, 31) + url.charCodeAt(i)) >>> 0;
  return hash.toString(36);
}

/** A browser refuses to show a page over http inside a page over https. */
export function blockedAsMixedContent(url: string, ownProtocol: string): boolean {
  return ownProtocol === 'https:' && url.startsWith('http:');
}
