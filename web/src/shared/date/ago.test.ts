import { describe, expect, it } from 'vitest';
import { agoText, lastReachableText } from './ago';

const now = new Date('2026-12-13T12:00:00Z');
const before = (seconds: number) => new Date(now.getTime() - seconds * 1000);

describe('agoText', () => {
  it('counts minutes, hours and days', () => {
    expect(agoText(before(10), now)).toBe('just now');
    expect(agoText(before(4 * 60 + 5), now)).toBe('4 min ago');
    expect(agoText(before(3 * 3600), now)).toBe('3 h ago');
    expect(agoText(before(3 * 86_400), now)).toBe('3 d ago');
  });

  it('treats a time in the future as just now', () => {
    expect(agoText(before(-120), now)).toBe('just now');
  });
});

describe('lastReachableText', () => {
  it('names when the service was last reachable', () => {
    expect(lastReachableText(before(4 * 60), now)).toBe('Last reachable 4 min ago');
  });
});
