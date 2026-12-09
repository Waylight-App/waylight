import { describe, expect, it, vi } from 'vitest';
import { PaperlessUseCases, type PaperlessGateway } from './paperlessUseCases';

const inbox = { sources: [], documents: [], count: 0 };
const setup = { url: 'http://paperless.example.lan:8000', token: 'abc' };

function gateway(over: Partial<PaperlessGateway> = {}): PaperlessGateway {
  return {
    inbox: vi.fn().mockResolvedValue(inbox),
    search: vi.fn().mockResolvedValue({ documents: [], failed: [] }),
    connectionNames: vi.fn().mockResolvedValue([]),
    addConnection: vi.fn().mockResolvedValue('c1'),
    checkConnection: vi.fn().mockResolvedValue(undefined),
    removeConnection: vi.fn().mockResolvedValue(undefined),
    ...over,
  };
}

describe('PaperlessUseCases', () => {
  it('keeps a working connection and reads it', async () => {
    const g = gateway();
    await expect(new PaperlessUseCases(g).connect(setup)).resolves.toBe(inbox);
    expect(g.inbox).toHaveBeenCalledWith(['c1']);
    expect(g.removeConnection).not.toHaveBeenCalled();
  });

  it('removes a connection that is not accepted and keeps the reason', async () => {
    const g = gateway({
      checkConnection: vi.fn().mockRejectedValue(new Error('refused')),
      removeConnection: vi.fn().mockRejectedValue(new Error('offline')),
    });
    await expect(new PaperlessUseCases(g).connect(setup)).rejects.toThrow('refused');
    expect(g.removeConnection).toHaveBeenCalledWith('c1');
  });

  it('does not report success when the first read fails', async () => {
    const failed = { ...inbox, sources: [{ name: 'Paperless-ngx', failed: true }] };
    for (const read of [vi.fn().mockResolvedValue(failed), vi.fn().mockRejectedValue(new Error('offline'))]) {
      const g = gateway({ inbox: read });
      await expect(new PaperlessUseCases(g).connect(setup)).rejects.toThrow();
      expect(g.removeConnection).toHaveBeenCalledWith('c1');
    }
  });

  it('saves nothing without a token', async () => {
    const g = gateway();
    await expect(new PaperlessUseCases(g).connect({ ...setup, token: '' })).rejects.toThrow();
    expect(g.addConnection).not.toHaveBeenCalled();
  });
});
