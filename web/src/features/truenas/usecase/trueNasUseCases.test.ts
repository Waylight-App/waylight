import { describe, expect, it, vi } from 'vitest';
import { TrueNasUseCases, type TrueNasGateway } from './trueNasUseCases';

const overview = { sources: [], pools: [], poolTotal: 0, troubled: 0, alerts: [], alertTotal: 0 };
const setup = { url: 'https://nas.example.lan', username: 'monitor', apiKey: '1-key', fingerprint: '' };

function gateway(over: Partial<TrueNasGateway> = {}): TrueNasGateway {
  return {
    overview: vi.fn().mockResolvedValue(overview),
    connectionNames: vi.fn().mockResolvedValue([]),
    addConnection: vi.fn().mockResolvedValue('c1'),
    checkConnection: vi.fn().mockResolvedValue(undefined),
    removeConnection: vi.fn().mockResolvedValue(undefined),
    ...over,
  };
}

describe('TrueNasUseCases', () => {
  it('keeps a working connection and reads it', async () => {
    const g = gateway();
    await expect(new TrueNasUseCases(g).connect(setup)).resolves.toBe(overview);
    expect(g.overview).toHaveBeenCalledWith(['c1']);
    expect(g.removeConnection).not.toHaveBeenCalled();
  });

  it('removes a connection TrueNAS does not accept and keeps the reason', async () => {
    const g = gateway({
      checkConnection: vi.fn().mockRejectedValue(new Error('refused')),
      removeConnection: vi.fn().mockRejectedValue(new Error('offline')),
    });
    await expect(new TrueNasUseCases(g).connect(setup)).rejects.toThrow('refused');
    expect(g.removeConnection).toHaveBeenCalledWith('c1');
  });

  it('does not report success when the first read fails', async () => {
    const failed = { ...overview, sources: [{ name: 'TrueNAS', failed: true }] };
    for (const read of [vi.fn().mockResolvedValue(failed), vi.fn().mockRejectedValue(new Error('offline'))]) {
      const g = gateway({ overview: read });
      await expect(new TrueNasUseCases(g).connect(setup)).rejects.toThrow();
      expect(g.removeConnection).toHaveBeenCalledWith('c1');
    }
  });

  it('saves nothing for a plain http address', async () => {
    const g = gateway();
    await expect(
      new TrueNasUseCases(g).connect({ ...setup, url: 'http://nas.example.lan' }),
    ).rejects.toThrow();
    expect(g.addConnection).not.toHaveBeenCalled();
  });
});
