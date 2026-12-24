type Change = 'added' | 'modified' | 'removed' | undefined;
type Component = {
  id: string;
  label: string;
  sublabel?: string;
  sourcePath?: string;
  change: Change;
  pos: [number, number];
  size: [number, number];
};
type Connection = {from: string, to: string, label?: string, change: Change};
export type Architecture = {components: Component[], connections: Connection[]};

function validPair(pair: number[], min: number) {
  return Array.isArray(pair) && pair.length === 2 && pair.every((n) => Number.isFinite(n) && n >= min && n <= 8192);
}

function validChange(value: unknown) {
  return value === undefined || value === 'added' || value === 'removed' || value === 'modified';
}

export function parseArchitecture(source: string): Architecture {
  const data = JSON.parse(source);
  if (data?.schema_version !== 1 || data.diagram_type !== 'architecture' ||
      !Array.isArray(data.components) || !data.components.length || data.components.length > 100 ||
      !Array.isArray(data.connections) || data.connections.length > 300) throw new Error('Unsupported architecture');

  const ids = new Set<string>();
  for (const component of data.components) {
    if (!component || typeof component.id !== 'string' || !component.id || ids.has(component.id) ||
        (component.sourcePath !== undefined && typeof component.sourcePath !== 'string') ||
        typeof component.label !== 'string' || (component.sublabel !== undefined && typeof component.sublabel !== 'string') ||
        !validPair(component.pos, -8192) || !validPair(component.size, 1) || !validChange(component.change)) throw new Error('Invalid component');
    ids.add(component.id);
  }
  for (const edge of data.connections) {
    if (!edge || !ids.has(edge.from) || !ids.has(edge.to) || !validChange(edge.change) ||
        (edge.label !== undefined && typeof edge.label !== 'string')) throw new Error('Invalid connection');
  }
  return {components: data.components, connections: data.connections};
}
