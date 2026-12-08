import { describe, expect, it } from 'vitest';
import { connectionDraft, type MonitorOverview, summaryText, validateSetup } from './uptimeKuma';

const overview = (over: Partial<MonitorOverview>): MonitorOverview => ({
  sources: [],
  monitors: [],
  total: 2,
  down: 0,
  ...over,
});

describe('summaryText', () => {
  it('counts the monitors that are down', () => {
    expect(summaryText(overview({ down: 1 }))).toBe('1 of 2 down');
  });

  it('claims all up only when they are', () => {
    const monitor = { source: 'a', name: 'NAS' };
    expect(summaryText(overview({ monitors: [{ ...monitor, state: 'up' }] }))).toBe('All up: 2');
    expect(summaryText(overview({ monitors: [{ ...monitor, state: 'pending' }] }))).toBe('None down: 2');
  });
});

describe('setup', () => {
  const setup = { url: ' http://status.example.lan:3001 ', apiKey: ' uk1_key ' };

  it('asks for an address and a key', () => {
    expect(validateSetup(setup)).toBeNull();
    expect(validateSetup({ ...setup, url: 'status.example.lan' })).not.toBeNull();
    expect(validateSetup({ ...setup, apiKey: ' ' })).not.toBeNull();
  });

  it('numbers a second connection', () => {
    expect(connectionDraft(setup, ['uptime kuma'])).toEqual({
      service: 'uptimekuma',
      name: 'Uptime Kuma 2',
      url: 'http://status.example.lan:3001',
      credential: { apiKey: 'uk1_key' },
    });
  });
});
