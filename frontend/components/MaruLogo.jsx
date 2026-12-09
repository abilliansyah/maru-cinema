export function MaruIcon({ className = 'w-8 h-8' }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 256 256"
      className={className}
      aria-hidden="true"
    >
      <path
        fill="#e11d48"
        d="M 96 22 A 110 110 0 0 0 96 234 L 100 223 A 98 98 0 0 1 100 33 Z"
      />
      <path
        fill="#e11d48"
        d="M 160 22 A 110 110 0 0 1 160 234 L 156 223 A 98 98 0 0 0 156 33 Z"
      />
      <path fill="#ffffff" d="M 128 14 L 135 24 L 128 34 L 121 24 Z" />
      <path fill="#ffffff" d="M 128 222 L 135 232 L 128 242 L 121 232 Z" />
      <path
        fill="#9f1239"
        d="M 58 68 L 96 68 L 96 74 L 86 76 L 86 180 L 98 182 L 98 188 L 58 188 L 58 182 L 70 180 L 70 76 L 58 74 Z"
      />
      <path
        fill="#e11d48"
        d="M 158 68 L 198 68 L 198 74 L 186 76 L 186 180 L 198 182 L 198 188 L 158 188 L 158 182 L 170 180 L 170 76 L 158 74 Z"
      />
      <path
        fill="#e11d48"
        d="M 70 68 L 98 68 L 132 146 L 166 68 L 186 68 L 186 80 L 133 184 L 123 184 L 70 76 Z"
      />
      <path fill="#ffffff" d="M 128 156 L 166 68 L 174 68 L 131 168 Z" />
    </svg>
  );
}

export function MaruWordmark({ className = 'h-6 w-auto' }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 468 128"
      className={className}
      aria-hidden="true"
    >
      <path
        fill="#ffffff"
        d="M 14 20 L 42 20 L 42 25 L 35 27 L 35 99 L 44 101 L 44 106 L 14 106 L 14 101 L 23 99 L 23 27 L 14 25 Z"
      />
      <path
        fill="#e11d48"
        d="M 26 20 L 49 20 L 75 79 L 101 20 L 128 20 L 128 25 L 118 27 L 118 99 L 128 101 L 128 106 L 94 106 L 94 101 L 104 99 L 104 40 L 76 102 L 70 102 L 35 30 L 35 20 Z"
      />
      <path
        fill="#e11d48"
        d="M 179 18 L 189 18 L 226 99 L 234 101 L 234 106 L 200 106 L 200 101 L 208 99 L 184 40 L 160 99 L 170 101 L 170 106 L 134 106 L 134 101 L 143 99 Z"
      />
      <path fill="#ffffff" d="M 184 68 L 194 90 L 174 90 Z" />
      <path
        fill="#e11d48"
        fillRule="evenodd"
        d="M 244 20 L 296 20 A 25 25 0 0 1 296 70 L 290 70 L 319 99 L 328 101 L 328 106 L 298 106 L 270 70 L 270 99 L 280 101 L 280 106 L 244 106 L 244 101 L 254 99 L 254 27 L 244 25 Z M 270 28 L 270 62 L 292 62 A 17 17 0 0 0 292 28 Z"
      />
      <path
        fill="#e11d48"
        d="M 338 20 L 370 20 L 370 25 L 360 27 L 360 72 A 22 22 0 0 0 404 72 L 404 27 L 394 25 L 394 20 L 426 20 L 426 25 L 416 27 L 416 72 A 34 34 0 0 1 348 72 L 348 27 L 338 25 Z"
      />
      <path fill="#ffffff" d="M 447 92 L 454 99 L 447 106 L 440 99 Z" />
    </svg>
  );
}

const SIZE_MAP = {
  sm: { icon: 'w-6 h-6', wordmark: 'h-5 w-auto', gap: 'gap-2' },
  md: { icon: 'w-8 h-8', wordmark: 'h-[26px] w-auto', gap: 'gap-2.5' },
  lg: { icon: 'w-10 h-10', wordmark: 'h-8 w-auto', gap: 'gap-3' },
};

export default function MaruLogo({ variant = 'lockup', size = 'md', className = '' }) {
  const s = SIZE_MAP[size] || SIZE_MAP.md;

  if (variant === 'icon') {
    return (
      <span className={`inline-flex items-center shrink-0 ${className}`}>
        <MaruIcon className={s.icon} />
        <span className="sr-only">MARU</span>
      </span>
    );
  }

  if (variant === 'wordmark') {
    return (
      <span className={`inline-flex items-center shrink-0 ${className}`}>
        <MaruWordmark className={s.wordmark} />
        <span className="sr-only">MARU</span>
      </span>
    );
  }

  return (
    <span className={`inline-flex items-center shrink-0 ${s.gap} ${className}`}>
      <MaruIcon className={s.icon} />
      <MaruWordmark className={s.wordmark} />
      <span className="sr-only">MARU</span>
    </span>
  );
}
