import { describe, expect, it, vi } from 'vitest';
import { UptimeKumaUseCases, type UptimeKumaGateway } from './uptimeKumaUseCases';

const overview = { sources: [], monitors: [], total: 0, down: 0 };
const setup = { url: 'http://status.example.lan', apiKey: 'uk1_key' };

function gateway(over: Partial<UptimeKumaGateway> = {}): UptimeKumaGateway {
  return {
    monitors: vi.fn().mockResolvedValue(overview),
    connectionNames: vi.fn().mockResolvedValue([]),
    addConnection: vi.fn().mockResolvedValue('c1'),
    checkConnection: vi.fn().mockResolvedValue(undefined),
    removeConnection: vi.fn().mockResolvedValue(undefined),
    ...over,
  };
}

describe('UptimeKumaUseCases', () => {
  it('keeps a working connection and reads its monitors', async () => {
    const g = gateway();
    await expect(new UptimeKumaUseCases(g).connect(setup)).resolves.toBe(overview);
    expect(g.monitors).toHaveBeenCalledWith(['c1']);
    expect(g.removeConnection).not.toHaveBeenCalled();
  });

  it('removes a connection Uptime Kuma does not accept, keeping the reason', async () => {
    const g = gateway({
      checkConnection: vi.fn().mockRejectedValue(new Error('refused')),
      removeConnection: vi.fn().mockRejectedValue(new Error('offline')),
    });
    await expect(new UptimeKumaUseCases(g).connect(setup)).rejects.toThrow('refused');
    expect(g.removeConnection).toHaveBeenCalledWith('c1');
  });

  it('saves nothing for an incomplete form', async () => {
    const g = gateway();
    await expect(new UptimeKumaUseCases(g).connect({ ...setup, apiKey: '' })).rejects.toThrow();
    expect(g.addConnection).not.toHaveBeenCalled();
  });
});
