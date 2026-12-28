import {initWallpaper} from './wallpaper.ts';
import {initPullArtifacts} from './pull-artifacts.ts';
import {initSloppy} from './sloppy.ts';

async function init() {
  initSloppy();
  await Promise.all([initWallpaper(), initPullArtifacts()]);
}

async function start() {
  try {
    await init();
  } catch (error) {
    console.error('Slophub plugin initialization failed', error);
  }
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', start, {once: true});
} else {
  start();
}
