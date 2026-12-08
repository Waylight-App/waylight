import { expect, test } from '@playwright/test';
import { password } from '../support';

// #906: the response time line of a service tile is whole at the default width.
// The service worker would answer instead of page.route.
test.use({ serviceWorkers: 'block' });

const service = (id: number) => ({
  id: `s${id}`,
  name: `Service ${id}`,
  url: 'http://192.168.1.20',
  state: 'online',
  latencyMs: 1234,
});

test('caption and value of the response time stay whole', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.route('**/api/services', (route) => route.fulfill({ json: [1, 2, 3, 4].map(service) }));
  await page.route('**/api/services/history*', (route) => {
    const point = { at: new Date().toISOString(), online: true, latencyMs: 1234 };
    route.fulfill({ json: Object.fromEntries([1, 2, 3, 4].map((id) => [`s${id}`, [point, point]])) });
  });
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  const status = await (await page.request.get('/api/auth/status')).json();
  const headers = { 'X-CSRF-Token': status.csrfToken as string };
  const tab = await (
    await page.request.post('/api/dashboard/tabs', { headers, data: { name: 'Latency' } })
  ).json();
  const added = await page.request.post(`/api/dashboard/tabs/${tab.id}/widgets`, {
    headers,
    data: { kind: 'services', w: 8, h: 4 },
  });
  expect(added.ok()).toBeTruthy();
  try {
    await page.reload();
    await page.getByRole('button', { name: 'Latency', exact: true }).click();
    const charts = page.getByRole('img', { name: /^Response time of Service/ });
    await expect(charts).toHaveCount(4);
    await expect(charts.first()).toHaveAttribute('title', 'Response time, 24 h');
    const cut = await charts.evaluateAll((all) =>
      all
        .flatMap((chart) => [...chart.querySelectorAll<HTMLElement>('.caption > span')])
        .filter((part) => part.scrollWidth > part.clientWidth)
        .map((part) => part.textContent),
    );
    expect(cut).toEqual([]);
    await expect(charts.first().getByText('1234 ms')).toBeVisible();
  } finally {
    await page.request.delete(`/api/dashboard/tabs/${tab.id}`, { headers });
  }
});
