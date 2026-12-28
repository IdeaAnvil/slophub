#!/usr/bin/env node
import {initWasm, Resvg} from '@resvg/resvg-wasm';
import {optimize} from 'svgo';
import {readFile, writeFile} from 'node:fs/promises';
import {sloppyAvatars} from './sloppy-avatars.ts';

const sourceDir = new URL('../assets/', import.meta.url);
const imgDir = new URL('../public/assets/img/', import.meta.url);

async function generate(svg: string, name: string, {size, bg}: {size: number, bg?: boolean}) {
  if (name.endsWith('.svg')) {
    const {data} = optimize(svg, {
      plugins: [
        'preset-default',
        'removeDimensions',
        {
          name: 'addAttributesToSVGElement',
          params: {attributes: [{width: String(size)}, {height: String(size)}]},
        },
      ],
    });
    await writeFile(new URL(name, imgDir), data);
    return;
  }
  const resvg = new Resvg(svg, {
    fitTo: {mode: 'width', value: size},
    ...(bg && {background: 'white'}),
  });
  await writeFile(new URL(name, imgDir), Buffer.from(resvg.render().asPng()));
}

async function main() {
  const logo = await readFile(new URL('logo.svg', sourceDir), 'utf8');
  const favicon = await readFile(new URL('favicon.svg', sourceDir), 'utf8');
  await initWasm(await readFile(new URL(import.meta.resolve('@resvg/resvg-wasm/index_bg.wasm'))));
  await Promise.all([
    ...sloppyAvatars(logo).map(({name, svg}) => generate(svg, `sloppy-${name}.png`, {size: 384})),
    generate(logo, 'logo.svg', {size: 32}),
    generate(logo, 'logo.png', {size: 512}),
    generate(favicon, 'favicon.svg', {size: 32}),
    generate(favicon, 'favicon.png', {size: 180}),
    generate(logo, 'avatar_default.png', {size: 200}),
    generate(logo, 'apple-touch-icon.png', {size: 180, bg: true}),
  ]);
}

await main();
