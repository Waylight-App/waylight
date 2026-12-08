import { describe, expect, it } from 'vitest';
import {
  certificateText,
  connectionDraft,
  parseWidgetConfig,
  summaryText,
  validateSetup,
  type ProxySetup,
} from './reverseProxy';

const npm: ProxySetup = {
  proxy: 'nginxproxymanager',
  url: ' http://proxy.example.lan:81 ',
  username: ' admin@example.lan ',
  password: ' pw ',
};

describe('reverse proxy setup', () => {
  it('requires a sign-in for Nginx Proxy Manager and a complete one for Traefik', () => {
    expect(validateSetup(npm)).toBeNull();
    expect(validateSetup({ ...npm, url: 'proxy.example.lan' })).not.toBeNull();
    expect(validateSetup({ ...npm, password: '' })).not.toBeNull();
    const traefik: ProxySetup = { ...npm, proxy: 'traefik' };
    expect(validateSetup({ ...traefik, username: '', password: '' })).toBeNull();
    expect(validateSetup({ ...traefik, password: '' })).not.toBeNull();
    expect(validateSetup({ ...traefik, username: '' })).not.toBeNull();
  });

  it('builds the connection under a free name and leaves an empty sign-in out', () => {
    expect(connectionDraft(npm, ['nginx proxy manager'])).toEqual({
      service: 'nginxproxymanager',
      name: 'Nginx Proxy Manager 2',
      url: 'http://proxy.example.lan:81',
      credential: { username: 'admin@example.lan', password: ' pw ' },
    });
    expect(connectionDraft({ ...npm, proxy: 'traefik', username: '', password: '' }, []).credential).toEqual(
      {},
    );
  });

  it('shows every connection unless some are chosen', () => {
    expect(parseWidgetConfig({}).connectionIds).toEqual([]);
    expect(parseWidgetConfig({ connectionIds: ['a'] }).connectionIds).toEqual(['a']);
  });
});

describe('reverse proxy texts', () => {
  const o = { sources: [], hosts: [], total: 4, errors: 0, certificates: [], expiring: 0 };

  it('names the errors only when there are some', () => {
    expect(summaryText(o)).toBe('No errors: 4');
    expect(summaryText({ ...o, errors: 1 })).toBe('1 of 4 with errors');
  });

  it('tells how long a certificate is valid', () => {
    const c = { source: 'a', name: 'a', validity: 'expiring' as const, daysLeft: 3 };
    expect(certificateText(c)).toBe('Days left: 3');
    expect(certificateText({ ...c, validity: 'expired', daysLeft: 0 })).toBe('Expired');
  });
});
