import { describe, expect, it } from 'vitest';
import { serviceDots, SLOW_RESPONSE_MS } from './serviceDots';

const NOW = new Date('2026-12-14T10:00:00Z');
const online = {
  state: 'online' as const,
  latencyMs: 40,
  httpStatus: 200,
  certExpiresAt: new Date('2027-06-01T00:00:00Z'),
  certExpiresSoon: false,
};
const levels = (s: Parameters<typeof serviceDots>[0]) => serviceDots(s, NOW).map((d) => d.level);

describe('serviceDots', () => {
  it('is all ok for a healthy service', () => {
    expect(levels(online)).toEqual(['ok', 'ok', 'ok', 'ok']);
  });

  it('warns about a slow answer, an expiring certificate and a client error', () => {
    expect(levels({ ...online, latencyMs: SLOW_RESPONSE_MS + 1 })[1]).toBe('warning');
    expect(levels({ ...online, certExpiresSoon: true })[2]).toBe('warning');
    expect(levels({ ...online, httpStatus: 404 })[3]).toBe('warning');
  });

  it('fails on an expired certificate and a server error', () => {
    expect(levels({ ...online, certExpiresAt: new Date('2026-12-01T00:00:00Z') })[2]).toBe('failed');
    expect(levels({ ...online, httpStatus: 503 })[3]).toBe('failed');
  });

  it('marks an offline service and leaves the response dot unjudged', () => {
    expect(levels({ ...online, state: 'offline', latencyMs: 0, httpStatus: 0, certExpiresAt: null })).toEqual(
      ['failed', 'stopped', 'stopped', 'stopped'],
    );
  });

  it('leaves everything unjudged before the first check', () => {
    expect(levels({ ...online, state: 'unknown' })).toEqual(['stopped', 'stopped', 'stopped', 'stopped']);
  });

  it('treats a service without certificate as unjudged for that dot only', () => {
    expect(levels({ ...online, certExpiresAt: null })).toEqual(['ok', 'ok', 'stopped', 'ok']);
  });
});
