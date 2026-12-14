import { describe, expect, it } from 'vitest';
import {
  MAP_HEIGHT,
  MAP_LABEL_MAX,
  MAP_MAX_NODES,
  MAP_WIDTH,
  mapLabel,
  mapNodes,
  nodePositions,
  parseServicesConfig,
} from './networkMap';

describe('parseServicesConfig', () => {
  it('defaults to the list', () => {
    expect(parseServicesConfig({})).toEqual({ view: 'list' });
    expect(parseServicesConfig({ view: 'other' })).toEqual({ view: 'list' });
    expect(parseServicesConfig({ view: 'map' })).toEqual({ view: 'map' });
  });
});

describe('nodePositions', () => {
  it('starts at the top and stays inside the drawing area', () => {
    const points = nodePositions(8);
    expect(points[0]).toEqual({ x: MAP_WIDTH / 2, y: MAP_HEIGHT / 2 - 80 });
    for (const p of points) {
      expect(p.x).toBeGreaterThan(0);
      expect(p.x).toBeLessThan(MAP_WIDTH);
      expect(p.y).toBeGreaterThan(0);
      expect(p.y).toBeLessThan(MAP_HEIGHT);
    }
    expect(new Set(points.map((p) => `${p.x},${p.y}`)).size).toBe(8);
  });

  it('copes with no and one service', () => {
    expect(nodePositions(0)).toEqual([]);
    expect(nodePositions(1)).toHaveLength(1);
  });
});

describe('mapNodes', () => {
  it('keeps the first nodes and counts the rest', () => {
    const items = Array.from({ length: MAP_MAX_NODES + 3 }, (_, i) => i);
    const { shown, hidden } = mapNodes(items);
    expect(shown).toHaveLength(MAP_MAX_NODES);
    expect(hidden).toBe(3);
    expect(mapNodes([1, 2]).hidden).toBe(0);
  });
});

describe('mapLabel', () => {
  it('shortens only long names', () => {
    expect(mapLabel('Grafana')).toBe('Grafana');
    expect(mapLabel('A very long service name')).toHaveLength(MAP_LABEL_MAX);
    expect(mapLabel('A very long service name').endsWith('…')).toBe(true);
  });
});
