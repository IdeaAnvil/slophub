export function initSloppy() {
  const sloppy = document.querySelector<HTMLElement>('.sloppy');
  if (!sloppy) return;

  const lines = document.querySelectorAll<HTMLElement>('.sloppy-speech span');
  let current = 0;
  sloppy.addEventListener('click', () => {
    lines[current].hidden = true;
    current = (current + 1) % lines.length;
    lines[current].hidden = false;
  });

  const motion = window.matchMedia('(prefers-reduced-motion: no-preference)');
  function look(x: number, y: number) {
    sloppy!.style.setProperty('--look-x', `${x * 5}%`);
    sloppy!.style.setProperty('--look-y', `${y * 4}%`);
    sloppy!.style.setProperty('--lean', `${x * 4}deg`);
  }

  document.addEventListener('pointermove', (event) => {
    if (!motion.matches || event.pointerType === 'touch') return;
    const rect = sloppy.getBoundingClientRect();
    const x = event.clientX - rect.left - rect.width / 2;
    const y = event.clientY - rect.top - rect.width / 2;
    const distance = Math.max(rect.width, Math.hypot(x, y));
    look(x / distance, y / distance);
  });
  document.documentElement.addEventListener('pointerleave', () => look(0, 0));
}
