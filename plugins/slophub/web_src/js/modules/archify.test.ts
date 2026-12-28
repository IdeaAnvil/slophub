import {parseArchitecture} from './archify.ts';

const component = {id: 'svc', label: 'Service', pos: [0, 0], size: [120, 60]};
const diagram = {schema_version: 1, diagram_type: 'architecture', components: [component, {...component, id: 'db', change: 'removed'}], connections: [{from: 'svc', to: 'db'}]};

test('architecture preview accepts linked components and retains change markers', () => {
  expect(parseArchitecture(JSON.stringify(diagram)).components[1].change).toBe('removed');
});

test('architecture preview rejects invalid layouts and links', () => {
  for (const override of [
    {diagram_type: 'erd'}, {components: [component, component]}, {components: [component]},
    {components: [{...component, size: [1, -1]}, diagram.components[1]]}, {connections: new Array(301).fill(diagram.connections[0])},
  ]) {
    expect(() => parseArchitecture(JSON.stringify({...diagram, ...override}))).toThrow();
  }
});
