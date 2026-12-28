<script setup lang="ts">
import {computed, shallowRef} from 'vue';
import type {Architecture} from '../modules/archify.ts';
import SvgIcon from '../../../../../web_src/js/components/SvgIcon.vue';

const props = defineProps<{graph: Architecture, mode: 'before' | 'after' | 'diff'}>();
const selection = defineModel<string>({required: true});
const zoom = shallowRef(1);
const bounds = computed(() => {
  const nodes = props.graph.components;
  const x = Math.min(...nodes.map((n) => n.pos[0])) - 16;
  const y = Math.min(...nodes.map((n) => n.pos[1])) - 16;
  const width = Math.max(...nodes.map((n) => n.pos[0] + n.size[0])) - x + 16;
  const height = Math.max(...nodes.map((n) => n.pos[1] + n.size[1])) - y + 16;
  return {x, y, width, height};
});

function visible(item: {change?: string}) {
  return !(props.mode === 'before' && item.change === 'added' || props.mode === 'after' && item.change === 'removed');
}

const nodes = computed(() => new Map(props.graph.components.filter(visible).map((node) => [node.id, node])));
const edges = computed(() => props.graph.connections.filter((edge) => visible(edge) && nodes.value.has(edge.from) && nodes.value.has(edge.to)));
const active = computed(() => nodes.value.get(selection.value));

function center(id: string, axis: 0 | 1) {
  const node = nodes.value.get(id)!;
  return node.pos[axis] + node.size[axis] / 2;
}
</script>

<template>
  <div class="graph-controls flex-text-block">
    <strong>Archify</strong>
    <button class="btn interact-bg tw-ml-auto tw-p-1" :disabled="zoom <= 0.5" aria-label="−" @click="zoom -= 0.25"><SvgIcon name="octicon-zoom-out"/></button>
    <button class="btn" @click="zoom = 1">{{ zoom * 100 }}%</button>
    <button class="btn interact-bg tw-p-1" :disabled="zoom >= 2" aria-label="+" @click="zoom += 0.25"><SvgIcon name="octicon-zoom-in"/></button>
  </div>
  <div class="graph-canvas">
    <svg :width="bounds.width * zoom" :height="bounds.height * zoom" :viewBox="[bounds.x, bounds.y, bounds.width, bounds.height].join(' ')">
      <line
        v-for="(edge, index) in edges" :key="index" :x1="center(edge.from, 0)" :y1="center(edge.from, 1)"
        :x2="center(edge.to, 0)" :y2="center(edge.to, 1)" :class="mode === 'diff' && edge.change"
      />
      <g
        v-for="node in nodes.values()" :key="node.id" role="button" tabindex="0" :aria-pressed="node === active"
        :transform="'translate(' + node.pos.join(' ') + ')'" :class="mode === 'diff' && node.change"
        @click="selection = node.id" @keydown.enter="selection = node.id" @keydown.space.prevent="selection = node.id"
      >
        <rect :width="node.size[0]" :height="node.size[1]" rx="7"/>
        <text :x="node.size[0] / 2" :y="node.size[1] / 2" text-anchor="middle" dominant-baseline="middle">{{ node.label }}</text>
      </g>
    </svg>
  </div>
  <div v-if="active" class="tw-mt-3">
    <strong>{{ active.label }}</strong> {{ active.sublabel }}
    <template v-for="(edge, index) in edges" :key="index">
      <div v-if="edge.from === selection || edge.to === selection" class="tw-mt-1">
        {{ nodes.get(edge.from)!.label }} → {{ nodes.get(edge.to)!.label }} · {{ edge.label }}
      </div>
    </template>
  </div>
</template>

<style scoped>
.graph-controls {
  margin-bottom: 8px;
}

.graph-canvas {
  overflow: auto;
  max-height: 72dvh;
}

.graph-canvas svg {
  display: block;
  margin: auto;
  max-width: none;
}

.graph-canvas g {
  cursor: pointer;
}

.graph-canvas line,
.graph-canvas rect {
  stroke: var(--color-secondary-dark-2);
  stroke-width: 2;
  fill: var(--color-box-body);
}

.graph-canvas .added,
.graph-canvas .added rect {
  stroke: var(--color-diff-added-fg);
}

.graph-canvas .removed,
.graph-canvas .removed rect {
  stroke: var(--color-diff-removed-fg);
  stroke-dasharray: 6 4;
}

.graph-canvas .modified rect,
.graph-canvas g:hover rect {
  stroke: var(--color-primary);
}

.graph-canvas g[aria-pressed="true"] rect {
  fill: var(--color-primary);
}

.graph-canvas text {
  stroke: none;
  fill: var(--color-text);
  font-size: 13px;
}

.graph-canvas g[aria-pressed="true"] text {
  fill: var(--color-primary-contrast);
}
</style>
