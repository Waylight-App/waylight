import { describe, expect, it, vi } from 'vitest';
import { DownloadsUseCases, type DownloadsGateway } from './downloadsUseCases';

const queue = { sources: [], downloads: [], total: 0 };
const setup = {
  client: 'sabnzbd' as const,
  url: 'http://downloads.example.lan',
  username: '',
  secret: 'key',
};

function gateway(over: Partial<DownloadsGateway> = {}): DownloadsGateway {
  return {
    queue: vi.fn().mockResolvedValue(queue),
    connectionNames: vi.fn().mockResolvedValue([]),
    addConnection: vi.fn().mockResolvedValue('c1'),
    checkConnection: vi.fn().mockResolvedValue(undefined),
    removeConnection: vi.fn().mockResolvedValue(undefined),
    ...over,
  };
}

describe('DownloadsUseCases', () => {
  it('keeps a working connection and reads its queue', async () => {
    const g = gateway();
    await expect(new DownloadsUseCases(g).connect(setup)).resolves.toBe(queue);
    expect(g.queue).toHaveBeenCalledWith(['c1']);
    expect(g.removeConnection).not.toHaveBeenCalled();
  });

  it('removes a connection the client does not accept', async () => {
    const g = gateway({ checkConnection: vi.fn().mockRejectedValue(new Error('refused')) });
    await expect(new DownloadsUseCases(g).connect(setup)).rejects.toThrow('refused');
    expect(g.removeConnection).toHaveBeenCalledWith('c1');
  });

  it('keeps the reason of the check when removing fails too', async () => {
    const g = gateway({
      checkConnection: vi.fn().mockRejectedValue(new Error('refused')),
      removeConnection: vi.fn().mockRejectedValue(new Error('offline')),
    });
    await expect(new DownloadsUseCases(g).connect(setup)).rejects.toThrow('refused');
  });

  it('saves nothing for an incomplete form', async () => {
    const g = gateway();
    await expect(new DownloadsUseCases(g).connect({ ...setup, secret: '' })).rejects.toThrow();
    expect(g.addConnection).not.toHaveBeenCalled();
  });
});
