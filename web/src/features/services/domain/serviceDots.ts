import type { StatusLevel } from '../../../shared/ui/StatusDot.svelte';
import { certificateDaysLeft, type Service } from './service';

/** The four checks a service tile reports as dots. */
export type ServiceDotKey = 'reachable' | 'response' | 'certificate' | 'http';

/** One dot: what it checks and how it stands; `stopped` means there is nothing to judge yet. */
export interface ServiceDot {
  key: ServiceDotKey;
  level: StatusLevel;
}

/** A response slower than this reads as a warning. */
export const SLOW_RESPONSE_MS = 1000;

const HTTP_REDIRECT_MAX = 399;
const HTTP_CLIENT_ERROR_MAX = 499;

type DotInput = Pick<Service, 'state' | 'latencyMs' | 'httpStatus' | 'certExpiresAt' | 'certExpiresSoon'>;

function certificateLevel(s: DotInput, now: Date): StatusLevel {
  const days = certificateDaysLeft(s, now);
  if (days === null) return 'stopped';
  if (days < 0) return 'failed';
  return s.certExpiresSoon ? 'warning' : 'ok';
}

function httpLevel(status: number): StatusLevel {
  if (status <= 0) return 'stopped';
  if (status <= HTTP_REDIRECT_MAX) return 'ok';
  return status <= HTTP_CLIENT_ERROR_MAX ? 'warning' : 'failed';
}

/** The four dots of a service, in a fixed order; they use only data the health check already stores. */
export function serviceDots(s: DotInput, now: Date): ServiceDot[] {
  const online = s.state === 'online';
  const answered = s.state !== 'unknown';
  return [
    { key: 'reachable', level: s.state === 'online' ? 'ok' : s.state === 'offline' ? 'failed' : 'stopped' },
    { key: 'response', level: online ? (s.latencyMs > SLOW_RESPONSE_MS ? 'warning' : 'ok') : 'stopped' },
    { key: 'certificate', level: answered ? certificateLevel(s, now) : 'stopped' },
    { key: 'http', level: answered ? httpLevel(s.httpStatus) : 'stopped' },
  ];
}
