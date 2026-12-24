import {createApp} from 'vue';

export async function initPullArtifacts() {
  const root = document.querySelector<HTMLElement>('#pull-artifacts');
  if (!root) return;

  const {default: PullArtifacts} = await import('../components/PullArtifacts.vue');
  createApp(PullArtifacts, {
    locale: JSON.parse(root.getAttribute('data-locale')!),
    root: root.getAttribute('data-root')!,
    commit: root.getAttribute('data-commit')!,
    files: JSON.parse(root.getAttribute('data-files')!),
  }).mount(root);
}
