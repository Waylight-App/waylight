/** How the services widget draws its tiles. */
export type ServicesView = 'list' | 'map';

/** The widget options of the services widget. */
export interface ServicesConfig {
  view: ServicesView;
}

/** Reads the saved widget options; anything unknown is the list. */
export function parseServicesConfig(config: Record<string, unknown>): ServicesConfig {
  return { view: config['view'] === 'map' ? 'map' : 'list' };
}

/** Drawing area of the map, in SVG units. */
export const MAP_WIDTH = 320;
export const MAP_HEIGHT = 240;
/** More nodes would overlap their labels; the rest is named below the map. */
export const MAP_MAX_NODES = 12;
/** Below this width of the widget the list is shown instead of the map. */
export const MAP_MIN_WIDTH_PX = 300;

const RADIUS_X = 110;
const RADIUS_Y = 80;

/** A point in the drawing area. */
export interface MapPoint {
  x: number;
  y: number;
}

/** Positions of the service nodes on an ellipse around the centre, starting at the top and going clockwise. */
export function nodePositions(count: number): MapPoint[] {
  const cx = MAP_WIDTH / 2;
  const cy = MAP_HEIGHT / 2;
  return Array.from({ length: count }, (_, i) => {
    const angle = (2 * Math.PI * i) / count - Math.PI / 2;
    return { x: Math.round(cx + Math.cos(angle) * RADIUS_X), y: Math.round(cy + Math.sin(angle) * RADIUS_Y) };
  });
}

/** Splits the services into the ones drawn as nodes and the number left out. */
export function mapNodes<T>(items: readonly T[]): { shown: T[]; hidden: number } {
  return { shown: items.slice(0, MAP_MAX_NODES), hidden: Math.max(0, items.length - MAP_MAX_NODES) };
}

/** Longest label drawn under a node; the full name stays in the link text. */
export const MAP_LABEL_MAX = 14;

/** Shortens a name so the label stays inside the drawing area. */
export function mapLabel(name: string): string {
  return name.length > MAP_LABEL_MAX ? `${name.slice(0, MAP_LABEL_MAX - 1)}…` : name;
}
