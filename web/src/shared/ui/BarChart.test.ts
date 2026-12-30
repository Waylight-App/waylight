import { describe, expect, it } from 'vitest';
import { render } from 'svelte/server';
import BarChart from './BarChart.svelte';

const labels = ['Mon: 12 checks', 'Tue: none', 'Wed: 40 checks'];

function chartBody() {
  return render(BarChart, {
    props: {
      values: [12, null, 40],
      labels,
      ticks: ['Mon', 'Tue', 'Wed'],
      label: 'Checks per day',
    },
  }).body;
}

describe('BarChart', () => {
  it('renders every label as text content inside its bar', () => {
    const body = chartBody();
    for (const label of labels) {
      expect(body).toContain(`>${label}</span>`);
    }
  });

  it('keeps the tooltip on every bar', () => {
    const body = chartBody();
    for (const label of labels) {
      expect(body).toContain(`title="${label}"`);
    }
  });
});
