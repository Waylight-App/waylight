import { describe, expect, it, vi } from 'vitest';
import type { HttpClient } from '../../../../shared/api-client/http';
import { WeatherApi } from './weatherApi';

const base = {
  lat: 53.14,
  lon: 8.21,
  timezone: 'Europe/Berlin',
  temperature: 7,
  apparentTemperature: 5,
  humidity: 80,
  windSpeed: 10,
  weatherCode: 3,
  isDay: true,
  days: [],
  updatedAt: '2026-11-10T08:00:00Z',
};

const apiWith = (get: ReturnType<typeof vi.fn>) => new WeatherApi({ get } as unknown as HttpClient);

describe('WeatherApi', () => {
  it('maps the hours and the rain notice', async () => {
    const get = vi.fn().mockResolvedValue({
      ...base,
      hours: [
        {
          time: '2026-11-10T08:00:00Z',
          temperature: 7.4,
          weatherCode: 61,
          precipitationProbability: 70,
          precipitation: 0.4,
        },
      ],
      rainNotice: { from: '2026-11-10T14:00:00Z', kind: 'snow', ongoing: false },
    });
    const f = await apiWith(get).forecast(53.14, 8.21);
    expect(f.hours).toEqual([
      {
        time: new Date('2026-11-10T08:00:00Z'),
        temperature: 7.4,
        code: 61,
        precipitationProbability: 70,
        precipitation: 0.4,
      },
    ]);
    expect(f.rainNotice).toEqual({ from: new Date('2026-11-10T14:00:00Z'), kind: 'snow', ongoing: false });
  });

  it('reads a missing rain notice as null', async () => {
    const get = vi.fn().mockResolvedValue({ ...base, hours: [] });
    expect((await apiWith(get).forecast(53.14, 8.21)).rainNotice).toBeNull();
  });

  it('asks for place names in the interface language', async () => {
    const get = vi.fn().mockResolvedValue([]);
    await apiWith(get).searchPlaces('Oldenburg');
    expect(get).toHaveBeenCalledWith(
      expect.stringMatching(/^\/api\/weather\/places\?q=Oldenburg&lang=(en|de)$/),
    );
  });
});
