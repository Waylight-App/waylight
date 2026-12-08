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
          calendarMissing: false,
          events: [
            { title: 'Dentist', start: '2026-12-03T07:30:00Z', end: '2026-12-03T08:00:00Z', allDay: false },
            { title: 'Fair', start: '2026-12-03', end: '2026-12-04', allDay: true },
          ],
          todos: [{ title: 'Taxes', due: '2026-12-03' }],
          collections: [{ label: 'Paper', days: ['2026-12-03'] }],
          servicesDown: ['NAS'],
        });
      },
    } as unknown as HttpClient;
    expect(await new TonightAgendaApi(http).plans()).toEqual({
      calendarMissing: false,
      events: [
        { title: 'Dentist', start: new Date('2026-12-03T07:30:00Z'), end: new Date('2026-12-03T08:00:00Z') },
        {
          title: 'Fair',
          start: new Date('2026-12-03T00:00:00'),
          end: new Date('2026-12-04T00:00:00'),
          days: { from: '2026-12-03', until: '2026-12-04' },
        },
      ],
      todos: [{ title: 'Taxes', due: '2026-12-03' }],
      waste: [{ label: 'Paper', days: ['2026-12-03'] }],
      servicesDown: ['NAS'],
    });
    expect(asked).toEqual(['/api/weather/tonight/agenda']);
  });
});
