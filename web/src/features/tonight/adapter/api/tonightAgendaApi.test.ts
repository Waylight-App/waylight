import { describe, expect, it } from 'vitest';
import type { HttpClient } from '../../../../shared/api-client/http';
import { TonightAgendaApi } from './tonightAgendaApi';

describe('TonightAgendaApi', () => {
  it('maps the agenda of the server', async () => {
    const asked: string[] = [];
    const http = {
      get: (path: string) => {
        asked.push(path);
        return Promise.resolve({
          events: [{ title: 'Dentist', start: '2026-12-03T07:30:00Z' }],
          todos: [{ title: 'Taxes', due: '2026-12-03' }],
          collections: [{ label: 'Paper', days: ['2026-12-03'] }],
          servicesDown: ['NAS'],
        });
      },
    } as unknown as HttpClient;
    expect(await new TonightAgendaApi(http).plans()).toEqual({
      events: [{ title: 'Dentist', start: new Date('2026-12-03T07:30:00Z') }],
      todos: [{ title: 'Taxes', due: '2026-12-03' }],
      waste: [{ label: 'Paper', days: ['2026-12-03'] }],
      servicesDown: ['NAS'],
    });
    expect(asked).toEqual(['/api/weather/tonight/agenda']);
  });
});
