import {DELETE, GET, POST} from '../../../../web_src/js/modules/fetch.ts';
import {localUserSettings} from '../../../../web_src/js/modules/user-settings.ts';

type Wallpaper = {scene: string, opacity: string, image: Blob | string};

function resultOf<T>(request: IDBRequest<T>) {
  return new Promise<T>((resolve, reject) => {
    request.addEventListener('success', () => resolve(request.result));
    request.addEventListener('error', () => reject(new Error('Wallpaper storage request failed', {cause: request.error})));
  });
}

async function openWallpaperStore() {
  const request = indexedDB.open('gitea-wallpapers', 1);
  request.addEventListener('upgradeneeded', () => request.result.createObjectStore('settings'));
  const db = await resultOf(request);
  db.addEventListener('versionchange', () => db.close());
  return db;
}

async function readWallpaper(db: IDBDatabase, key: string): Promise<Partial<Wallpaper>> {
  const store = db.transaction('settings').objectStore('settings');
  const [image, scene, opacity] = await Promise.all(['image', 'scene', 'opacity'].map((field) => resultOf(store.get(`${key}:${field}`))));
  return {image, scene, opacity};
}

function writeWallpaper(db: IDBDatabase, key: string, change: Partial<Wallpaper>) {
  return new Promise<void>((resolve, reject) => {
    const tx = db.transaction('settings', 'readwrite');
    tx.addEventListener('complete', () => resolve());
    tx.addEventListener('abort', () => reject(new Error('Saving wallpaper failed', {cause: tx.error})));
    const store = tx.objectStore('settings');
    for (const [field, value] of Object.entries(change)) store.put(value, `${key}:${field}`);
  });
}

async function resizeWallpaper(file: File) {
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type)) throw new Error('Unsupported file');
  const bitmap = await createImageBitmap(file);
  try {
    const canvas = document.createElement('canvas');
    const scale = Math.min(1, 1920 / Math.max(bitmap.width, bitmap.height));
    canvas.width = Math.max(1, Math.round(bitmap.width * scale));
    canvas.height = Math.max(1, Math.round(bitmap.height * scale));
    canvas.getContext('2d')!.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    return await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob((blob) => {
        if (blob) resolve(blob);
        else reject(new Error('Could not encode wallpaper'));
      }, 'image/webp', 0.82);
    });
  } finally {
    bitmap.close();
  }
}

export async function initWallpaper() {
  const dialog = document.querySelector<HTMLDialogElement>('#wallpaper-dialog');
  if (!dialog) return;
  const key = `cyber-wallpaper:${window.config.appSubUrl}:${dialog.getAttribute('data-user')}`;
  const custom = dialog.querySelector<HTMLElement>('.wallpaper-custom')!;
  const upload = dialog.querySelector<HTMLInputElement>('input[type=file]')!;
  const opacity = dialog.querySelector<HTMLInputElement>('input[type=range]')!;
  const output = dialog.querySelector('output')!;
  const choices = dialog.querySelectorAll<HTMLInputElement>('input[name=wallpaper]');
  const defaultChoice = dialog.querySelector<HTMLInputElement>('input[value=""]')!;
  const gallery = dialog.querySelector<HTMLElement>('.wallpaper-gallery')!;
  const remove = gallery.querySelector<HTMLButtonElement>('[data-confirm]');
  const [imageError, storageError, galleryError] = dialog.querySelectorAll<HTMLElement>('[role=alert]');
  const preview = custom.querySelector('img')!;
  const layer = document.createElement('div');
  layer.className = 'wallpaper-layer';
  const image = document.createElement('img');
  image.alt = '';
  layer.append(image);
  document.body.prepend(layer);

  let db: IDBDatabase | undefined;
  let stored: Partial<Wallpaper> = {};
  try {
    db = await openWallpaperStore();
    stored = await readWallpaper(db, key);
  } catch {
    storageError.hidden = false;
  }
  const wallpaper = {
    scene: stored.scene ?? localUserSettings.getString(`${key}:scene`),
    opacity: stored.opacity ?? localUserSettings.getString(`${key}:opacity`, opacity.value),
    image: stored.image ?? localUserSettings.getString(`${key}:image`),
  };

  function applyOpacity() {
    layer.style.opacity = String(Number(opacity.value) / 100);
    output.value = `${opacity.value}%`;
  }

  function applyChoice() {
    const choice = dialog!.querySelector<HTMLInputElement>('input[name=wallpaper]:checked')!;
    const src = choice.closest('label')!.querySelector('img')?.src;
    if (remove) remove.hidden = !gallery.contains(choice);
    layer.hidden = !src;
    layer.setAttribute('data-scene', choice.value);
    if (src) image.src = src;
    else image.removeAttribute('src');
    opacity.disabled = !src;
    imageError.hidden = true;
  }

  function showPreview(data: Wallpaper['image']) {
    if (preview.src.startsWith('blob:')) URL.revokeObjectURL(preview.src);
    if (data instanceof Blob) preview.src = URL.createObjectURL(data);
    else if (data.startsWith('data:image/')) preview.src = data;
    else preview.removeAttribute('src');
    custom.hidden = !preview.hasAttribute('src');
  }

  async function save(change: Partial<Wallpaper>) {
    if (!db) return false;
    try {
      await writeWallpaper(db, key, change);
    } catch {
      storageError.hidden = false;
      return false;
    }
    if (change.image !== undefined && localUserSettings.getString(`${key}:image`)) {
      localUserSettings.setString(`${key}:image`, '');
    }
    storageError.hidden = true;
    return true;
  }

  showPreview(wallpaper.image);
  for (const choice of choices) {
    if (choice.value === wallpaper.scene && !(choice.value === 'custom' && custom.hidden)) choice.checked = true;
  }
  dialog.addEventListener('change', (event) => {
    const input = event.target;
    if (input instanceof HTMLInputElement && input.name === 'wallpaper') {
      applyChoice();
      save({scene: input.value});
    }
  });
  opacity.value = wallpaper.opacity;
  applyOpacity();
  applyChoice();
  opacity.addEventListener('input', applyOpacity);
  opacity.addEventListener('change', () => save({opacity: opacity.value}));
  const list = gallery.querySelector('.wallpaper-choices')!;
  const form = gallery.querySelector<HTMLFormElement>('form');
  const publicURL = `${window.config.appSubUrl}/-/web-theme/wallpapers`;
  const adminURL = `${window.config.appSubUrl}/-/admin/wallpapers`;
  function addShared(name: string) {
    const label = document.createElement('label');
    const thumbnail = document.createElement('img');
    thumbnail.loading = 'lazy';
    thumbnail.alt = '';
    thumbnail.src = `${publicURL}/${encodeURIComponent(name)}`;
    const radio = document.createElement('input');
    radio.type = 'radio';
    radio.name = 'wallpaper';
    radio.value = `shared:${name}`;
    label.append(thumbnail, radio, name.replace(/-[a-f0-9]{12}\.jpg$/, '').replaceAll('_', ' '));
    list.append(label);
    return radio;
  }

  async function loadGallery() {
    try {
      const response = await GET(publicURL);
      if (!response.ok) throw new Error('Gallery unavailable');
      const names: string[] = await response.json();
      const selected = layer.getAttribute('data-scene')!;
      list.replaceChildren();
      for (const name of names) {
        const radio = addShared(name);
        if (radio.value === selected) radio.checked = true;
      }
      if (!dialog!.querySelector('input[name=wallpaper]:checked')) defaultChoice.checked = true;
      applyChoice();
      gallery.hidden = !form && !names.length;
      galleryError.hidden = true;
    } catch {
      gallery.hidden = false;
      galleryError.hidden = false;
    }
  }

  document.querySelector('#wallpaper-dialog-open')!.addEventListener('click', () => {
    dialog.showModal();
    loadGallery();
  });
  if (wallpaper.scene.startsWith('shared:')) {
    const radio = addShared(wallpaper.scene.slice('shared:'.length));
    radio.checked = true;
    applyChoice();
    image.addEventListener('error', () => {
      if (layer.getAttribute('data-scene')?.startsWith('shared:')) defaultChoice.click();
    });
  }

  form?.addEventListener('submit', async (event) => {
    event.preventDefault();
    const submit = form.querySelector('button')!;
    submit.disabled = true;
    try {
      const data = new FormData(form);
      data.set('title', form.querySelector<HTMLInputElement>('input[name=title]')!.value.trim().replaceAll(' ', '_'));
      const file = form.querySelector<HTMLInputElement>('input[type=file]')!.files![0];
      data.set('file', await resizeWallpaper(file), 'wallpaper.webp');
      const response = await POST(adminURL, {data});
      if (response.status !== 201) throw new Error('Publishing failed');
      const name: string = await response.json();
      await loadGallery();
      for (const radio of list.querySelectorAll('input')) {
        if (radio.value === `shared:${name}`) radio.click();
      }
      form.reset();
      form.closest('details')!.open = false;
    } catch {
      galleryError.hidden = false;
    } finally {
      submit.disabled = false;
    }
  });
  remove?.addEventListener('click', async () => {
    const radio = list.querySelector<HTMLInputElement>('input:checked');
    if (!radio || !window.confirm(remove.getAttribute('data-confirm')!)) return;
    remove.disabled = true;
    try {
      const response = await DELETE(`${adminURL}/${encodeURIComponent(radio.value.slice('shared:'.length))}`);
      if (response.status !== 204) throw new Error('Removal failed');
      if (radio.checked) defaultChoice.click();
      await loadGallery();
    } catch {
      galleryError.hidden = false;
    } finally {
      remove.disabled = false;
    }
  });

  const customChoice = custom.querySelector('input')!;
  upload.addEventListener('change', async () => {
    const file = upload.files![0];
    if (!file) return;
    upload.disabled = true;
    imageError.hidden = true;
    try {
      const data = await resizeWallpaper(file);
      if (!await save({image: data, scene: 'custom'})) return;
      showPreview(data);
      customChoice.checked = true;
      applyChoice();
    } catch {
      imageError.hidden = false;
    } finally {
      upload.value = '';
      upload.disabled = false;
    }
  });
  custom.querySelector('button')!.addEventListener('click', async () => {
    if (!await save(customChoice.checked ? {image: '', scene: ''} : {image: ''})) return;
    if (customChoice.checked) defaultChoice.checked = true;
    showPreview('');
    applyChoice();
  });
}
