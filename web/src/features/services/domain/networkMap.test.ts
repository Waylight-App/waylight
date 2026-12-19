import { describe, expect, it } from 'vitest';
import {
  MAP_LABEL_MAX,
  MAP_MIN_WIDTH_PX,
  mapLabel,
  mapSize,
  nodePositions,
  parseServicesConfig,
} from './networkMap';

const WIDTH = 640;

describe('parseServicesConfig', () => {
  it('defaults to the list', () => {
    expect(parseServicesConfig({})).toEqual({ view: 'list' });
    expect(parseServicesConfig({ view: 'other' })).toEqual({ view: 'list' });
    expect(parseServicesConfig({ view: 'map' })).toEqual({ view: 'map' });
  });
});

describe('nodePositions', () => {
  it('starts at the top and stays inside the drawing area', () => {
    const { height, radiusY } = mapSize(8, WIDTH);
    const nodes = nodePositions(8, WIDTH);
    expect(nodes[0]).toMatchObject({ x: WIDTH / 2, y: height / 2 - radiusY, anchor: 'middle' });
    for (const n of nodes) {
      expect(n.x).toBeGreaterThan(0);
      expect(n.x).toBeLessThan(WIDTH);
      expect(n.y).toBeGreaterThan(0);
      expect(n.y).toBeLessThan(height);
    }
    expect(new Set(nodes.map((n) => `${n.x},${n.y}`)).size).toBe(8);
  });

  it('puts labels outside, right on the right half and left on the left half', () => {
    const nodes = nodePositions(12, WIDTH);
    expect(nodes[3]).toMatchObject({ anchor: 'start' });
    expect(nodes[9]).toMatchObject({ anchor: 'end' });
    expect(nodes[3]?.labelX ?? 0).toBeGreaterThan(nodes[3]?.x ?? 0);
    expect(nodes[9]?.labelX ?? 0).toBeLessThan(nodes[9]?.x ?? 0);
    expect(nodes[6]).toMatchObject({ anchor: 'middle' });
    expect(nodes[6]?.labelY ?? 0).toBeGreaterThan(nodes[6]?.y ?? 0);
    expect(nodes[1]).toMatchObject({ anchor: 'start' });
    expect(nodes[1]?.labelY ?? 0).toBeLessThan(nodes[1]?.y ?? 0);
  });

  it('keeps labels on the sides a row apart for many services', () => {
    const nodes = nodePositions(40, WIDTH).filter((n) => n.anchor === 'start' && n.labelY === n.y);
    const ys = nodes.map((n) => n.y).sort((a, b) => a - b);
    const gaps = ys.slice(1).map((y, i) => y - (ys[i] ?? 0));
    expect(Math.min(...gaps)).toBeGreaterThanOrEqual(16);
  });

  it('copes with no and one service', () => {
    expect(nodePositions(0, WIDTH)).toEqual([]);
    expect(nodePositions(1, WIDTH)).toHaveLength(1);
  });

  it('grows taller, not smaller, with more services', () => {
    expect(mapSize(30, WIDTH).height).toBeGreaterThan(mapSize(5, WIDTH).height);
    expect(MAP_MIN_WIDTH_PX).toBeGreaterThan(0);
  });
});

describe('mapLabel', () => {
  it('shortens only long names', () => {
    expect(mapLabel('Grafana')).toBe('Grafana');
    expect(mapLabel('A very long service name')).toHaveLength(MAP_LABEL_MAX);
    expect(mapLabel('A very long service name').endsWith('…')).toBe(true);
  });
});
