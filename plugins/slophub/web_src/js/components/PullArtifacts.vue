<script setup lang="ts">
import {onMounted, onUnmounted, shallowRef} from 'vue';
import SvgIcon from '../../../../../web_src/js/components/SvgIcon.vue';
import ArchifyPreview from './ArchifyPreview.vue';
import {parseArchitecture, type Architecture} from '../modules/archify.ts';
import {GET} from '../../../../../web_src/js/modules/fetch.ts';

const props = defineProps<{
  locale: Record<string, string>,
  root: string,
  commit: string,
  files: {name: string, blob: string}[],
}>();

const maxHTML = 8 * 1024 * 1024;
const policy = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; media-src data: blob:; font-src data:; base-uri 'none'; form-action 'none'";
const picker = shallowRef<HTMLInputElement>();
const viewer = shallowRef<HTMLElement>();
const fullscreen = shallowRef(false);
const selected = shallowRef(0);
const loading = shallowRef(false);
const invalid = shallowRef(false);
const name = shallowRef('');
const html = shallowRef('');
const graph = shallowRef<Architecture>();
const node = shallowRef('');
const mode = shallowRef<'before' | 'diff' | 'after'>('diff');
const modes = ['before', 'diff', 'after'] as const;
const revision = shallowRef(0);
let pending: AbortController | undefined;

function clearPreview() {
  pending?.abort();
  invalid.value = false;
  loading.value = false;
  graph.value = undefined;
  html.value = '';
  name.value = '';
  mode.value = 'diff';
}

async function openFile(local?: File) {
  clearPreview();
  const controller = new AbortController();
  pending = controller;
  loading.value = true;
  try {
    let source: string;
    const filename = local ? local.name : props.files[selected.value].name;
    const json = filename.toLowerCase().endsWith('.json');
    if (local) {
      if ((!json && !/\.html?$/i.test(filename)) || local.size > (json ? 512 * 1024 : maxHTML)) throw new Error('Unsupported file');
      source = await local.text();
    } else {
      const response = await GET(props.root + props.files[selected.value].blob, {signal: controller.signal, redirect: 'error'});
      if (!response.ok || !response.body) throw new Error('Download failed');
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      source = '';
      let size = 0;
      while (true) {
        const {done, value} = await reader.read();
        if (done) break;
        size += value.byteLength;
        if (size > maxHTML) {
          await reader.cancel();
          throw new Error('File too large');
        }
        source += decoder.decode(value, {stream: true});
      }
      source += decoder.decode();
    }
    if (controller.signal.aborted) return;
    if (!source.trim()) throw new Error('Empty artifact');
    if (json) {
      graph.value = parseArchitecture(source);
      node.value = graph.value.components[0].id;
    } else {
      html.value = `<!doctype html><meta http-equiv="Content-Security-Policy" content="${policy}"><meta name="referrer" content="no-referrer">${source}`;
    }
    name.value = filename;
  } catch {
    if (!controller.signal.aborted) invalid.value = true;
  } finally {
    if (!controller.signal.aborted) loading.value = false;
  }
}

function pickFile() {
  const file = picker.value!.files![0];
  if (file) void openFile(file);
  picker.value!.value = '';
}

function dropFile(event: DragEvent) {
  const file = event.dataTransfer?.files[0];
  if (file) void openFile(file);
}

function toggleFullscreen() {
  if (fullscreen.value) void document.exitFullscreen();
  else void viewer.value!.requestFullscreen();
}

function closePreview() {
  if (fullscreen.value) void document.exitFullscreen();
  clearPreview();
}

function syncFullscreen() {
  fullscreen.value = document.fullscreenElement === viewer.value;
}
onMounted(() => document.addEventListener('fullscreenchange', syncFullscreen));
onUnmounted(() => {
  pending?.abort();
  document.removeEventListener('fullscreenchange', syncFullscreen);
});
</script>

<template>
  <section ref="viewer" class="artifact-viewer" :aria-label="locale.title" @dragover.prevent @drop.prevent="dropFile">
    <div class="artifact-toolbar flex-text-block tw-flex-wrap">
      <SvgIcon name="octicon-package" :size="18"/>
      <strong class="tw-break-all">{{ name || locale.title }}</strong>
      <template v-if="!name && files.length">
        <select v-model="selected" class="ui dropdown" :aria-label="locale.title" @change="clearPreview">
          <option v-for="(file, index) in files" :key="file.name" :value="index">{{ file.name }}</option>
        </select>
        <code>{{ commit.slice(0, 8) }}</code>
      </template>
      <input ref="picker" hidden type="file" accept=".htm,.html,.json" @change="pickFile">
      <div class="flex-text-block tw-ml-auto">
        <button v-if="html" class="btn interact-bg tw-p-2" :title="locale.restart" :aria-label="locale.restart" @click="revision++"><SvgIcon name="octicon-sync"/></button>
        <button v-if="name" class="btn interact-bg tw-p-2" :title="fullscreen ? locale.exit : locale.fullscreen" :aria-label="fullscreen ? locale.exit : locale.fullscreen" @click="toggleFullscreen"><SvgIcon name="octicon-screen-full"/></button>
        <button v-if="name" class="btn interact-bg tw-p-2" :title="locale.close" :aria-label="locale.close" @click="closePreview"><SvgIcon name="octicon-x"/></button>
        <button v-if="name || files.length" class="ui small basic button" @click="picker!.click()">{{ locale.local }}</button>
      </div>
    </div>
    <iframe v-if="html" :key="revision" sandbox="allow-scripts" referrerpolicy="no-referrer" :title="name" :srcdoc="html"/>
    <div v-else-if="graph" class="tw-p-4">
      <div class="ui small basic buttons">
        <button v-for="key in modes" :key="key" class="ui button" :class="{active: key === mode}" @click="mode = key">{{ key === 'diff' ? 'Diff' : locale[key] }}</button>
      </div>
      <ArchifyPreview v-model="node" :graph="graph" :mode="mode"/>
    </div>
    <div v-else class="artifact-start">
      <div class="artifact-symbols">
        <SvgIcon name="octicon-code" :size="24"/>
        <SvgIcon name="octicon-git-branch" :size="34"/>
        <SvgIcon name="octicon-file-code" :size="24"/>
      </div>
      <h2>{{ files.length ? files[selected].name : locale.empty }}</h2>
      <p>{{ files.length ? locale.warning : locale.drop }}</p>
      <p v-if="invalid" role="alert" class="tw-text-red">{{ locale.invalid }}</p>
      <button class="ui primary button" :disabled="loading" @click="files.length ? openFile() : picker!.click()">
        <SvgIcon :name="files.length ? 'octicon-play' : 'octicon-plus'"/>
        {{ loading ? locale.loading : files.length ? locale.run : locale.local }}
      </button>
      <p v-if="!files.length" class="artifact-share">{{ locale.share }} <code>.slophub/artifacts/</code></p>
    </div>
  </section>
</template>

<style scoped>
.artifact-viewer {
  display: flex;
  flex-direction: column;
  min-height: max(460px, 65dvh);
  margin-bottom: 24px;
  background: var(--color-box-body);
  border: 1px solid var(--color-secondary);
  border-radius: 8px;
  overflow: hidden;
}

.artifact-viewer:fullscreen {
  overflow: auto;
  border: 0;
  border-radius: 0;
}

.artifact-toolbar {
  padding: 10px 16px;
  background: var(--color-box-header);
  border-bottom: 1px solid var(--color-secondary);
}

.artifact-toolbar select {
  max-width: min(60vw, 480px);
}

.artifact-viewer iframe {
  border: 0;
  width: 100%;
  height: 78dvh;
  flex: auto;
  background: var(--color-white);
}

.artifact-start {
  display: flex;
  flex: 1;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  padding: 36px 16px;
  text-align: center;
  overflow-wrap: anywhere;
  background: radial-gradient(var(--color-secondary) 1px, transparent 1px) center / 20px 20px;
}

.artifact-symbols {
  display: flex;
  align-items: center;
  gap: 20px;
  color: var(--color-text-light);
}

.artifact-symbols :nth-child(2) {
  box-sizing: content-box;
  padding: 16px;
  color: var(--color-primary);
  background: var(--color-box-header);
  border: 1px solid var(--color-primary-alpha-40);
  border-radius: 16px;
}

.artifact-start h2 {
  margin: 20px 0 10px;
}

.artifact-start p {
  max-width: 480px;
  margin-bottom: 20px;
  color: var(--color-text-light);
}

.artifact-start .artifact-share {
  font-size: 13px;
  margin: 28px 0 0;
}
</style>
