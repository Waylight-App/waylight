import { describe, expect, it } from 'vitest';
import {
  connectionDraft,
  parseWidgetConfig,
  timeLeftText,
  validateSetup,
  type ClientSetup,
} from './downloads';

const qb: ClientSetup = {
  client: 'qbittorrent',
  url: ' http://downloads.example.lan:8080 ',
  username: ' admin ',
  secret: ' pw ',
};

describe('download client setup', () => {
  it('requires an address, a secret and for qBittorrent a user name', () => {
    expect(validateSetup(qb)).toBeNull();
    expect(validateSetup({ ...qb, url: 'downloads.example.lan' })).not.toBeNull();
    expect(validateSetup({ ...qb, secret: ' ' })).not.toBeNull();
    expect(validateSetup({ ...qb, username: '' })).not.toBeNull();
    expect(validateSetup({ ...qb, client: 'sabnzbd', username: '' })).toBeNull();
  });

  it('builds the credential of the client under a free name', () => {
    expect(connectionDraft(qb, [])).toEqual({
      service: 'qbittorrent',
      name: 'qBittorrent',
      url: 'http://downloads.example.lan:8080',
      credential: { username: 'admin', password: 'pw' },
    });
    const sab = connectionDraft({ ...qb, client: 'sabnzbd' }, ['sabnzbd', 'SABnzbd 2']);
    expect(sab.name).toBe('SABnzbd 3');
    expect(sab.credential).toEqual({ apiKey: 'pw' });
  });

  it('shows every connection unless some are chosen', () => {
    expect(parseWidgetConfig({}).connectionIds).toEqual([]);
    expect(parseWidgetConfig({ connectionIds: ['a'] }).connectionIds).toEqual(['a']);
  });
});

describe('time left', () => {
  it('never reads as zero minutes', () => {
    expect(timeLeftText(59)).toBe('Under a minute left');
    expect(timeLeftText(60)).toBe('1m left');
  });
});
