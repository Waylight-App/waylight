import { describe, expect, it } from 'vitest';
import {
  type PortainerContainer,
  type PortainerEnvironment,
  connectionDraft,
  environmentSummary,
  indicator,
  readProblem,
  unlistedContainers,
  validateSetup,
} from './portainer';

const container: PortainerContainer = {
  name: 'web',
  state: 'running',
  status: 'Up 1 hour',
  health: 'none',
  needsAttention: false,
};
const environment: PortainerEnvironment = {
  source: 'Portainer',
  name: 'local',
  state: 'ok',
  countsOnly: false,
  running: 2,
  stopped: 1,
  unhealthy: 0,
  containers: [container],
};
const setup = { url: 'https://portainer.example.lan:9443', token: 'ptr_x', fingerprint: '' };

describe('Portainer environments', () => {
  it('marks containers like the Docker widget', () => {
    expect(indicator(container)).toBe('ok');
    expect(indicator({ ...container, health: 'starting' })).toBe('warning');
    expect(indicator({ ...container, state: 'exited' })).toBe('stopped');
    expect(indicator({ ...container, state: 'dead', needsAttention: true })).toBe('failed');
  });

  it('sums up or says why not', () => {
    expect(environmentSummary(environment)).toBe('2 running · 1 stopped');
    expect(environmentSummary({ ...environment, unhealthy: 1 })).toContain('1 unhealthy');
    expect(environmentSummary({ ...environment, state: 'down' })).toBe('Not reachable');
  });

  it('counts what is not listed', () => {
    expect(unlistedContainers(environment)).toBe(2);
    expect(unlistedContainers({ ...environment, countsOnly: true, containers: [] })).toBe(0);
    expect(unlistedContainers({ ...environment, state: 'down' })).toBe(0);
  });
});

describe('Portainer setup', () => {
  it('asks for an address, a token and a whole fingerprint', () => {
    expect(validateSetup(setup)).toBeNull();
    expect(validateSetup({ ...setup, url: 'http://portainer.example.lan:9000' })).toBeNull();
    for (const wrong of [
      { url: 'portainer.example.lan' },
      { token: ' ' },
      { fingerprint: 'abcd' },
      { url: 'http://portainer.example.lan', fingerprint: 'ab'.repeat(32) },
    ]) {
      expect(validateSetup({ ...setup, ...wrong })).not.toBeNull();
    }
  });

  it('numbers a taken name and cuts a pasted address', () => {
    const draft = connectionDraft({ ...setup, url: 'https://home.example.lan/portainer/#!/home' }, [
      'portainer',
    ]);
    expect(draft.name).toBe('Portainer 2');
    expect(draft.url).toBe('https://home.example.lan/portainer');
    expect(draft.credential).toEqual({ token: 'ptr_x' });
  });

  it('reports a failed first read', () => {
    const o = { sources: [], environments: [environment], omittedEnvironments: 0 };
    expect(readProblem(o)).toBeNull();
    expect(readProblem({ ...o, sources: [{ name: 'Portainer', failed: true }] })).not.toBeNull();
    const unreadable = { ...environment, state: 'unreadable' as const };
    expect(readProblem({ ...o, environments: [unreadable] })).not.toBeNull();
    expect(readProblem({ ...o, environments: [unreadable, environment] })).toBeNull();
    expect(readProblem({ ...o, environments: [{ ...environment, state: 'nodata' }] })).toBeNull();
  });
});
