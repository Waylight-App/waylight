import { describe, expect, it } from 'vitest';
import { blockedAsMixedContent, checkAddress, parseEmbedConfig, reloadKey } from './embed';

describe('embed widget (#990)', () => {
  it('accepts web addresses and returns their ASCII form', () => {
    expect(checkAddress(' https://Grafana.lan/d?x=1 ', 'home.lan')).toEqual({
      url: 'https://grafana.lan/d?x=1',
    });
    expect(checkAddress('http://bücher.example', 'home.lan')).toEqual({
      url: 'http://xn--bcher-kva.example/',
    });
  });

  it('rejects other schemes, passwords, IPv6 literals and its own host', () => {
    expect(checkAddress('javascript:alert(1)', 'home.lan')).toEqual({ problem: 'invalid' });
    expect(checkAddress('grafana.lan', 'home.lan')).toEqual({ problem: 'invalid' });
    expect(checkAddress('https://a:b@example.org', 'home.lan')).toEqual({ problem: 'invalid' });
    expect(checkAddress('http://[::1]/', 'home.lan')).toEqual({ problem: 'host' });
    expect(checkAddress('http://HOME.lan:80/x', 'home.lan')).toEqual({ problem: 'own' });
    expect(checkAddress('http://home.lan:3000', 'home.lan:8090')).toEqual({ url: 'http://home.lan:3000/' });
  });

  it('keeps the address out of the reload key', () => {
    expect(reloadKey('https://cam.lan/?pwd=secret')).not.toContain('secret');
    expect(reloadKey('https://a.example/')).not.toBe(reloadKey('https://b.example/'));
  });

  it('knows which pages a browser blocks', () => {
    expect(blockedAsMixedContent('http://cam.lan/', 'https:')).toBe(true);
    expect(blockedAsMixedContent('https://cam.lan/', 'https:')).toBe(false);
    expect(blockedAsMixedContent('http://cam.lan/', 'http:')).toBe(false);
  });

  it('reads a configuration', () => {
    expect(parseEmbedConfig({ url: 1 })).toEqual({ url: '', title: '' });
  });
});
