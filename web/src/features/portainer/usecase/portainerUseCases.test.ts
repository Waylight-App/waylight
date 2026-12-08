import { describe, expect, it, vi } from 'vitest';
import { PortainerUseCases, type PortainerGateway } from './portainerUseCases';

const overview = { sources: [], environments: [], omittedEnvironments: 0 };
const setup = { url: 'https://portainer.example.lan:9443', token: 'ptr_x', fingerprint: '' };

function gateway(over: Partial<PortainerGateway> = {}): PortainerGateway {
  return {
    overview: vi.fn().mockResolvedValue(overview),
    connectionNames: vi.fn().mockResolvedValue([]),
    addConnection: vi.fn().mockResolvedValue('c1'),
    checkConnection: vi.fn().mockResolvedValue(undefined),
    removeConnection: vi.fn().mockResolvedValue(undefined),
    ...over,
  };
}

describe('PortainerUseCases', () => {
  it('keeps a working connection and reads it', async () => {
    const g = gateway();
    await expect(new PortainerUseCases(g).connect(setup)).resolves.toBe(overview);
    expect(g.overview).toHaveBeenCalledWith(['c1']);
    expect(g.removeConnection).not.toHaveBeenCalled();
  });

  it('removes a connection Portainer does not accept and keeps the reason', async () => {
    const g = gateway({
      checkConnection: vi.fn().mockRejectedValue(new Error('refused')),
      removeConnection: vi.fn().mockRejectedValue(new Error('offline')),
    });
    await expect(new PortainerUseCases(g).connect(setup)).rejects.toThrow('refused');
    expect(g.removeConnection).toHaveBeenCalledWith('c1');
  });

  it('does not report success when the first read fails', async () => {
    const failed = { ...overview, sources: [{ name: 'Portainer', failed: true }] };
    for (const read of [vi.fn().mockResolvedValue(failed), vi.fn().mockRejectedValue(new Error('offline'))]) {
      const g = gateway({ overview: read });
      await expect(new PortainerUseCases(g).connect(setup)).rejects.toThrow();
      expect(g.removeConnection).toHaveBeenCalledWith('c1');
    }
  });

  it('saves nothing without a token', async () => {
    const g = gateway();
    await expect(new PortainerUseCases(g).connect({ ...setup, token: '' })).rejects.toThrow();
    expect(g.addConnection).not.toHaveBeenCalled();
  });
});
