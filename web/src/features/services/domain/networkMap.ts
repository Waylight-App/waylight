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

/** Node and host sizes, in px. */
export const MAP_NODE_RADIUS = 10;
export const MAP_HOST_RADIUS = 14;
/** Longest label drawn next to a node; the full name stays in the link text. */
export const MAP_LABEL_MAX = 14;
/** Approximate width of one label character at the small text size. */
const LABEL_CHAR_PX = 7;
const LABEL_GAP_PX = 8;
/** Line height of a label; adjacent nodes keep at least this much vertical room. */
const LABEL_ROW_PX = 20;
const MIN_RADIUS_X = 48;
const MIN_RADIUS_Y = 80;
/** Nodes whose horizontal share of the direction from the centre is below this get their label above or below. */
const SIDE_THRESHOLD = 0.5;
/** Nodes within this share of the vertical axis keep a centred label. */
const AXIS_THRESHOLD = 0.05;

const LABEL_SPACE_PX = MAP_NODE_RADIUS + LABEL_GAP_PX + MAP_LABEL_MAX * LABEL_CHAR_PX;

/** Below this width of the widget the list is shown instead of the map. */
export const MAP_MIN_WIDTH_PX = 2 * (LABEL_SPACE_PX + MIN_RADIUS_X);

/** Where a label sits relative to its node. */
export type LabelAnchor = 'start' | 'middle' | 'end';

/** A service node with its label position, in px. */
export interface MapNode {
  x: number;
  y: number;
  labelX: number;
  labelY: number;
  anchor: LabelAnchor;
}

/** Size of the drawing area for the given number of nodes and available width. */
export function mapSize(
  count: number,
  width: number,
): { width: number; height: number; radiusX: number; radiusY: number } {
  const radiusX = Math.max(MIN_RADIUS_X, width / 2 - LABEL_SPACE_PX);
  // Side labels stay a row apart: the vertical gap of neighbours is at least radiusY * step * SIDE_THRESHOLD.
  const radiusY = Math.max(MIN_RADIUS_Y, Math.ceil((LABEL_ROW_PX * count) / (2 * Math.PI * SIDE_THRESHOLD)));
  const margin = MAP_NODE_RADIUS + LABEL_ROW_PX;
  return { width, radiusX, radiusY, height: 2 * (radiusY + margin) };
}

/** Nodes on an ellipse around the centre, starting at the top and going clockwise. Labels point away from the centre. */
export function nodePositions(count: number, width: number): MapNode[] {
  const { radiusX, radiusY, height } = mapSize(count, width);
  const cx = width / 2;
  const cy = height / 2;
  return Array.from({ length: count }, (_, i) => {
    const angle = (2 * Math.PI * i) / count - Math.PI / 2;
    const cos = Math.cos(angle);
    const sin = Math.sin(angle);
    const x = Math.round(cx + cos * radiusX);
    const y = Math.round(cy + sin * radiusY);
    const reach = MAP_NODE_RADIUS + LABEL_GAP_PX;
    if (cos > SIDE_THRESHOLD) return { x, y, labelX: x + reach, labelY: y, anchor: 'start' };
    if (cos < -SIDE_THRESHOLD) return { x, y, labelX: x - reach, labelY: y, anchor: 'end' };
    const labelY = y + (sin < 0 ? -reach : reach + LABEL_GAP_PX);
    // Off-axis labels grow away from the top or bottom node's centred label.
    if (cos > AXIS_THRESHOLD) return { x, y, labelX: x - MAP_NODE_RADIUS, labelY, anchor: 'start' };
    if (cos < -AXIS_THRESHOLD) return { x, y, labelX: x + MAP_NODE_RADIUS, labelY, anchor: 'end' };
    return { x, y, labelX: x, labelY, anchor: 'middle' };
  });
}

/** Shortens a name so the label stays inside the drawing area. */
export function mapLabel(name: string): string {
  return name.length > MAP_LABEL_MAX ? `${name.slice(0, MAP_LABEL_MAX - 1)}…` : name;
}
