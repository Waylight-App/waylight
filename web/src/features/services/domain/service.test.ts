import { describe, expect, it } from 'vitest';
import {
  canWake,
  certificateDaysLeft,
  emptyServiceInput,
  isImageIcon,
  lastReachable,
  statusText,
  validateServiceInput,
  type Service,
} from './service';

const base: Service = {
  ...emptyServiceInput(),
  id: '1',
  name: 'NAS',
  url: 'https://nas',
  position: 0,
  state: 'online',
  httpStatus: 200,
  latencyMs: 12,
  checkedAt: null,
  error: '',
  certExpiresAt: null,
  certExpiresSoon: false,
  lastOnlineAt: null,
  container: '',
  hidden: false,
  example: false,
  mac: '',
};

describe('services domain', () => {
  it('validates input', () => {
    expect(validateServiceInput({ ...emptyServiceInput(), url: 'https://x' })).toMatch(/name/);
    expect(validateServiceInput({ ...emptyServiceInput(), name: 'x', url: 'ftp://x' })).toMatch(/address/);
    expect(validateServiceInput({ ...emptyServiceInput(), name: 'x', url: 'http://x:8080' })).toBeNull();
  });
  it('says when an unreachable service was last reachable and stays silent otherwise (#1105)', () => {
    const now = new Date('2026-12-13T12:00:00Z');
    const seen = new Date('2026-12-13T11:56:00Z');
    expect(lastReachable({ state: 'offline', lastOnlineAt: seen }, now)).toBe('Last reachable 4 min ago');
    expect(lastReachable({ state: 'online', lastOnlineAt: seen }, now)).toBeNull();
    expect(lastReachable({ state: 'offline', lastOnlineAt: null }, now)).toBeNull();
  });

  it('detects image icons', () => {
    expect(isImageIcon('https://x/icon.png')).toBe(true);
    expect(isImageIcon('🖥️')).toBe(false);
  });
  it('describes the status', () => {
    expect(statusText(base)).toContain('12 ms');
    expect(statusText({ ...base, state: 'offline', error: 'timeout' })).toBe('Offline: timeout');
  });
  it('computes days until certificate expiry', () => {
    const now = new Date('2026-11-11T00:00:00Z');
    expect(certificateDaysLeft({ certExpiresAt: new Date('2026-11-21T12:00:00Z') }, now)).toBe(10);
    expect(certificateDaysLeft({ certExpiresAt: null }, now)).toBeNull();
  });
  it('validates MAC addresses and offers wake only when not online', () => {
    const input = { ...emptyServiceInput(), name: 'NAS', url: 'http://nas' };
    expect(validateServiceInput({ ...input, mac: 'AA-BB-CC-DD-EE-FF' })).toBeNull();
    expect(validateServiceInput({ ...input, mac: 'aabb.ccdd.eeff' })).toBeNull();
    expect(validateServiceInput({ ...input, mac: 'aa:bb' })).toMatch(/MAC/);
    expect(canWake({ mac: 'aa:bb:cc:dd:ee:ff', state: 'offline' })).toBe(true);
    expect(canWake({ mac: 'aa:bb:cc:dd:ee:ff', state: 'online' })).toBe(false);
    expect(canWake({ mac: '', state: 'offline' })).toBe(false);
  });
});
