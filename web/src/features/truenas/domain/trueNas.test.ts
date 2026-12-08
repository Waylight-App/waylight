import { describe, expect, it } from 'vitest';
import {
  type TrueNasPool,
  connectionDraft,
  poolProblem,
  readProblem,
  usagePercent,
  validateSetup,
} from './trueNas';

const pool: TrueNasPool = {
  source: 'NAS',
  name: 'tank',
  status: 'ONLINE',
  state: 'ok',
  sizeBytes: 200,
  usedBytes: 50,
};
const setup = { url: 'https://nas.example.lan', username: 'monitor', apiKey: '1-key', fingerprint: '' };

describe('TrueNAS pools', () => {
  it('names what is wrong', () => {
    expect(poolProblem(pool)).toBe('');
    expect(poolProblem({ ...pool, state: 'warning' })).not.toBe('');
    expect(poolProblem({ ...pool, state: 'error' })).not.toBe('');
    expect(poolProblem({ ...pool, state: 'error', status: 'DEGRADED' })).toBe('Degraded');
    expect(poolProblem({ ...pool, state: 'error', status: 'SPLIT' })).toBe('SPLIT');
  });

  it('knows no usage without a size', () => {
    expect(usagePercent(pool)).toBe(25);
    expect(usagePercent({ ...pool, sizeBytes: 0 })).toBeNull();
  });
});

describe('TrueNAS setup', () => {
  it('asks for https, a sign-in and a whole fingerprint', () => {
    expect(validateSetup(setup)).toBeNull();
    expect(validateSetup({ ...setup, fingerprint: 'AB:'.repeat(31) + 'AB' })).toBeNull();
    for (const wrong of [
      { url: 'http://nas.example.lan' },
      { username: ' ' },
      { apiKey: '' },
      { fingerprint: 'abcd' },
    ]) {
      expect(validateSetup({ ...setup, ...wrong })).not.toBeNull();
    }
  });

  it('numbers a taken name and leaves an empty fingerprint out', () => {
    const draft = connectionDraft(setup, ['truenas']);
    expect(draft.name).toBe('TrueNAS 2');
    expect(draft.credential).toEqual({ username: 'monitor', apiKey: '1-key' });
  });

  it('cuts a pasted address of the web interface', () => {
    const address = (url: string) => connectionDraft({ ...setup, url }, []).url;
    expect(address('https://nas.example.lan/ui/storage?pool=1')).toBe('https://nas.example.lan');
    expect(address('https://home.example.lan/nas/ui/')).toBe('https://home.example.lan/nas');
    expect(address('https://home.example.lan/uix')).toBe('https://home.example.lan/uix');
  });

  it('reports a failed first read', () => {
    const o = { sources: [], pools: [], poolTotal: 0, troubled: 0, alerts: [], alertTotal: 0 };
    expect(readProblem(o)).toBeNull();
    expect(readProblem({ ...o, sources: [{ name: 'NAS', failed: true }] })).not.toBeNull();
  });
});
