const styles = {
  classic: {
    background: '#17243b',
    hat: '',
  },
  fedora: {
    background: '#86ddd4',
    hat: `<g transform="rotate(-9 96 32)">
      <path d="M37 24 48-24Q50-35 62-33L95-25 128-33Q139-36 143-24L154 24Z" fill="#222338"/>
      <path d="M40 11H151L154 26H37Z" fill="#ff685c"/>
      <rect x="7" y="24" width="176" height="17" rx="8" fill="#15162a"/>
    </g>`,
  },
  beanie: {
    background: '#32305b',
    hat: `<g transform="rotate(-12 96 32)">
      <circle cx="97" cy="-32" r="18" fill="#fff5df"/>
      <path d="M30 30Q34-22 96-22T162 30" fill="#f84964"/>
      <path d="M64 24Q65-3 85-17M128 24Q127-3 107-17" stroke="#bd2451" stroke-width="7" fill="none"/>
      <rect x="22" y="17" width="148" height="30" rx="11" fill="#ff7280"/>
      <rect x="83" y="22" width="26" height="20" rx="4" fill="#fff5df"/>
    </g>`,
  },
  helmet: {
    background: '#14475a',
    hat: `<path d="M27 32C30-43 162-43 165 32Z" fill="#ffe558"/>
      <path d="M59 6V25M133 6V25" stroke="#eaa82c" stroke-width="10" stroke-linecap="round"/>
      <rect x="82" y="-29" width="28" height="61" rx="9" fill="#fff5a4"/>
      <rect x="13" y="26" width="166" height="18" rx="9" fill="#fff17a"/>
      <path d="M22 44H170" stroke="#633413" stroke-width="5" stroke-linecap="round"/>`,
  },
  wizard: {
    background: '#422462',
    hat: `<g transform="rotate(8 96 32)">
      <path d="M32 29 78-32Q87-47 104-42L151-22 111-17 151 29Z" fill="#987bff"/>
      <path d="M87-18 92-7 104-3 92 1 87 13 83 1 71-3 83-7Z" fill="#fff5a4"/>
      <ellipse cx="93" cy="31" rx="90" ry="14" fill="#b9a2ff"/>
    </g>`,
  },
  cap: {
    background: '#ffb2a1',
    hat: `<g transform="rotate(8 96 32)">
      <path d="M27 34C25-41 160-41 165 34Z" fill="#2352bb"/>
      <path d="M27 34Q31-14 92-22 124-9 122 34Z" fill="#3c82ff"/>
      <path d="M69 3 55 14 69 25M83 3 97 14 83 25" stroke="white" stroke-width="6" fill="none"/>
      <path d="M-1 48Q-6 28 47 28H123L107 41Z" fill="#132d71"/>
    </g>`,
  },
};

export function sloppyAvatars(logo: string) {
  const shape = logo.slice(logo.indexOf('>') + 1, logo.lastIndexOf('</svg>'));
  return Object.entries(styles).map(([name, {background, hat}]) => ({
    name,
    svg: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 280 280">
      <rect width="280" height="280" fill="${background}"/>
      <g transform="translate(40 ${hat ? 64 : 40})">
        <rect x="49" y="65" width="79" height="66" rx="18" fill="#101426"/>
        ${shape}
        ${hat}
      </g>
    </svg>`,
  }));
}
