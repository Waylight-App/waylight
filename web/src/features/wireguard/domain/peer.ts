import { agoText } from '../../../shared/date/ago';
import { t } from '../../../shared/i18n';
/** A WireGuard peer. */
export interface Peer {
  publicKey: string;
  name: string;
  interface: string;
  endpoint: string;
  allowedIps: string;
  online: boolean;
  latestHandshake: Date | null;
  receivedBytes: number;
  sentBytes: number;
}

/** Peers with export metadata. */
export interface PeerList {
  peers: Peer[];
  online: number;
  updatedAt: Date;
  stale: boolean;
}

/** "just now", "5 min ago", "3 h ago", "2 d ago" or "never". */
export function handshakeAgo(d: Date | null, now: Date): string {
  if (!d) return t('time.never');
  return agoText(d, now);
}
