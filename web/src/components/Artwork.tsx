export function Artwork() {
  return (
    <svg
      className="artwork"
      viewBox="0 0 460 600"
      fill="none"
      aria-hidden="true"
      preserveAspectRatio="xMidYMid slice"
    >
      <defs>
        <linearGradient id="bo-space" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#050816" />
          <stop offset="55%" stopColor="#0b1536" />
          <stop offset="100%" stopColor="#071228" />
        </linearGradient>
        <radialGradient id="bo-nebula-1" cx="0.28" cy="0.26" r="0.65">
          <stop offset="0%" stopColor="#22d3ee" stopOpacity="0.26" />
          <stop offset="55%" stopColor="#2563eb" stopOpacity="0.14" />
          <stop offset="100%" stopColor="#06091a" stopOpacity="0" />
        </radialGradient>
        <radialGradient id="bo-nebula-2" cx="0.78" cy="0.74" r="0.58">
          <stop offset="0%" stopColor="#38bdf8" stopOpacity="0.24" />
          <stop offset="100%" stopColor="#06091a" stopOpacity="0" />
        </radialGradient>
        <linearGradient id="bo-orbit" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#60a5fa" stopOpacity="0.75" />
          <stop offset="52%" stopColor="#22d3ee" stopOpacity="0.9" />
          <stop offset="100%" stopColor="#34d399" stopOpacity="0.7" />
        </linearGradient>
        <linearGradient id="bo-shelf" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#0f1c3a" />
          <stop offset="100%" stopColor="#050918" />
        </linearGradient>
      </defs>

      <rect width="460" height="600" fill="url(#bo-space)" />
      <rect width="460" height="600" fill="url(#bo-nebula-1)" />
      <rect width="460" height="600" fill="url(#bo-nebula-2)" />

      {/* Subtle starfield */}
      {[
        [52, 84, 1.4, 0.75],
        [118, 54, 1, 0.55],
        [182, 118, 1.6, 0.8],
        [248, 72, 1.1, 0.65],
        [334, 96, 1.8, 0.9],
        [398, 62, 1.2, 0.6],
        [88, 174, 1.1, 0.5],
        [412, 188, 1.5, 0.75],
        [66, 294, 1.3, 0.6],
        [374, 290, 1.2, 0.65],
        [156, 204, 0.9, 0.45],
        [292, 166, 1.1, 0.55],
      ].map(([cx, cy, r, op], i) => (
        <circle key={i} cx={cx} cy={cy} r={r} fill="#e0f2fe" opacity={op} />
      ))}

      {/* Orbital rings */}
      <g transform="translate(230 250)">
        <ellipse
          rx="168"
          ry="64"
          transform="rotate(-22)"
          stroke="url(#bo-orbit)"
          strokeWidth="1.4"
          strokeDasharray="6 6"
          opacity="0.5"
        />
        <ellipse
          rx="132"
          ry="132"
          stroke="#60a5fa"
          strokeWidth="1"
          strokeOpacity="0.22"
        />
        <ellipse
          rx="96"
          ry="96"
          stroke="#22d3ee"
          strokeWidth="1.2"
          strokeOpacity="0.35"
        />
        {/* Glowing planet / book core */}
        <circle cx="0" cy="0" r="44" fill="#0d1d42" stroke="#22d3ee" strokeOpacity="0.55" strokeWidth="1.5" />
        <path
          d="M-19 -14h14c3 0 5 2 5 5v22c-2-2-4-3-7-3h-12V-14Zm38 0H25c-3 0-5 2-5 5v22c2-2 4-3 7-3h12V-14Z"
          stroke="#7dd3fc"
          strokeWidth="2.2"
          strokeLinejoin="round"
        />
        {/* Orbiting node */}
        <circle cx="136" cy="-48" r="5" fill="#22d3ee" />
        <circle cx="-118" cy="52" r="3.5" fill="#34d399" />
      </g>

      {/* Stylized shelf foreground */}
      <path d="M0 470H460V600H0Z" fill="url(#bo-shelf)" />
      <path d="M0 470H460" stroke="#38bdf8" strokeOpacity="0.32" strokeWidth="1.5" />

      {/* Books resting on shelf */}
      <g transform="translate(46 418)">
        <rect x="0" y="20" width="156" height="32" rx="7" fill="#1d4ed8" />
        <rect x="14" y="25" width="128" height="22" rx="4" fill="#0f296e" />
        <rect x="18" y="-12" width="144" height="30" rx="7" fill="#0891b2" />
        <rect x="30" y="-6" width="114" height="18" rx="4" fill="#064e63" />
      </g>
      <g transform="translate(278 338) rotate(10)">
        <rect width="38" height="132" rx="4" fill="#164e63" stroke="#22d3ee" strokeOpacity="0.45" />
        <path d="M8 16H30M8 22H30M8 112H30" stroke="#67e8f9" strokeWidth="2" />
      </g>
      <rect x="328" y="346" width="32" height="124" rx="4" fill="#1e3a8a" stroke="#60a5fa" strokeOpacity="0.4" />
      <rect x="366" y="324" width="38" height="146" rx="4" fill="#0f766e" stroke="#34d399" strokeOpacity="0.45" />
      <path d="M375 344H395M375 352H395M375 448H395" stroke="#a7f3d0" strokeWidth="2" />
    </svg>
  );
}
