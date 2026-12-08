import { describe, expect, it, vi } from 'vitest';
import { ReverseProxyUseCases, type ReverseProxyGateway } from './reverseProxyUseCases';

const overview = { sources: [], hosts: [], total: 0, errors: 0, certificates: [], expiring: 0 };
const setup = {
  proxy: 'traefik' as const,
  url: 'http://proxy.example.lan:8080',
  username: '',
  password: '',
};

function gateway(over: Partial<ReverseProxyGateway> = {}): ReverseProxyGateway {
  return {
    overview: vi.fn().mockResolvedValue(overview),
    connectionNames: vi.fn().mockResolvedValue([]),
    addConnection: vi.fn().mockResolvedValue('c1'),
    checkConnection: vi.fn().mockResolvedValue(undefined),
    removeConnection: vi.fn().mockResolvedValue(undefined),
    ...over,
  };
}

describe('ReverseProxyUseCases', () => {
  it('keeps a working connection and reads it', async () => {
    const g = gateway();
    await expect(new ReverseProxyUseCases(g).connect(setup)).resolves.toBe(overview);
    expect(g.overview).toHaveBeenCalledWith(['c1']);
    expect(g.removeConnection).not.toHaveBeenCalled();
  });

  it('removes a connection the proxy does not accept and keeps the reason', async () => {
    const g = gateway({
      checkConnection: vi.fn().mockRejectedValue(new Error('refused')),
      removeConnection: vi.fn().mockRejectedValue(new Error('offline')),
    });
    await expect(new ReverseProxyUseCases(g).connect(setup)).rejects.toThrow('refused');
    expect(g.removeConnection).toHaveBeenCalledWith('c1');
  });

  it('does not report success when the first read fails', async () => {
    const failed = { ...overview, sources: [{ name: 'Traefik', failed: true, noCertificates: false }] };
    for (const read of [vi.fn().mockResolvedValue(failed), vi.fn().mockRejectedValue(new Error('offline'))]) {
      const g = gateway({ overview: read });
      await expect(new ReverseProxyUseCases(g).connect(setup)).rejects.toThrow();
      expect(g.removeConnection).toHaveBeenCalledWith('c1');
    }
  });

  it('saves nothing for an incomplete form', async () => {
    const g = gateway();
    await expect(new ReverseProxyUseCases(g).connect({ ...setup, url: '' })).rejects.toThrow();
    expect(g.addConnection).not.toHaveBeenCalled();
  });
});
