// Small vignettes from the same desk as the main illustration. The paper
// stays warm while the book cloth, etched outlines and shadows follow the UI.
const paper = "#fff1d1";
const brass = "#e7ab55";
const cloth = "color-mix(in srgb, var(--brand) 82%, #28443e)";
const ink = "color-mix(in srgb, var(--brand) 25%, #142622)";

function Volumes() {
  return (
    <>
      <path fill={cloth} d="M164 90H58a14 14 0 0 0 0 28h106v-4h-3V94h3Z" />
      <path fill={paper} d="M161 94H65q-8 10 0 20h96q-5-10 0-20Z" />
      <path strokeWidth="1" d="M65 99h44m5 0h39m-90 4h72m-73 6h42m5 0h46" />
      <path fill={brass} d="M75 104v23l6-5 6 5v-23Z" />
      <path fill={paper} d="M64 70h102a10 10 0 0 1 0 20H64q6-10 0-20Z" />
      <path
        fill={brass}
        d="M56 68h111a11 11 0 0 1 0 22H56v-3h105q5-8 0-16H56Z"
      />
      <path strokeWidth="1" d="M69 75h67m-50 4h72m-90 4h39m6 0h45" />
    </>
  );
}
function Sprig() {
  return (
    <>
      <path fill={paper} d="M85 65q16-14 11-26h29q-6 14 9 26l-2 3H87Z" />
      <path fill={cloth} d="M94 38h33v5H94Zm-3 18h35l7 9H86Z" />
      <path d="M109 39q2-17-14-26m18 24q2-14 19-18" />
      <path
        fill={cloth}
        d="M106 27Q83 28 79 8q23 0 27 19Zm12 2q22 5 28-15-21-2-28 15Z"
      />
      <path stroke={paper} strokeWidth="1" d="m90 16 10 7m26 3 11-7" />
    </>
  );
}
function Tea() {
  return (
    <>
      <path fill={brass} d="M128 34c28-12 26 28-1 21v-6q17 2 15-9-2-6-14 0Z" />
      <path fill={paper} d="M78 30q1 33 20 37h13q19-5 20-37Z" />
      <ellipse cx="104.5" cy="30" rx="26.5" ry="5" fill={brass} />
      <path fill={cloth} d="M80 43q27 6 49 0l-4 10q-21 5-41 0Z" />
      <path d="m112 33 3 14m-6-31q-4-4 0-9m-10 15q-7-5 0-13" />
      <path fill={brass} d="m110 47 5-4 5 4v11h-10Z" />
      <path stroke={paper} d="M87 47l2 3 2-3m4 1 2 3 2-3" />
      <path fill={paper} d="M68 61h76l-12 7H80Z" />
    </>
  );
}
function Lens() {
  return (
    <g transform="rotate(-4 122 49)">
      <path fill={brass} d="m136 62 12-12 13 13-12 12Z" />
      <rect
        x="150"
        y="57"
        width="48"
        height="15"
        rx="7"
        fill={cloth}
        transform="rotate(45 150 57)"
      />
      <circle cx="118" cy="40" r="32" fill={brass} />
      <circle cx="118" cy="40" r="26" fill="var(--banner)" />
      <path stroke="var(--accent)" d="M101 39q0-11 12-15m-12 21v1" />
      <path stroke={brass} strokeWidth="3" d="m150 79 9-10m-6 13 10-10" />
    </g>
  );
}
function Globe() {
  return (
    <>
      <path fill={brass} d="M59 118q1-7 30-10l12-10h8l10 10q28 2 30 10Z" />
      <path
        fill={brass}
        d="M102 102V89h6v13ZM79 9a49 49 0 1 0 53 82l-3-5A43 43 0 1 1 83 14Z"
      />
      <g transform="rotate(-24 105 49)">
        <path d="M105 2v95" />
        <circle cx="105" cy="49" r="38" fill={cloth} />
        <g stroke={paper} strokeWidth="1.2">
          <ellipse cx="105" cy="49" rx="18" ry="38" />
          <path d="M67 49h76m-70-21q32 11 64 0m-64 42q32-11 64 0m-32-59v76" />
        </g>
        <path
          fill={brass}
          d="m82 31 12-9 19 3 1 7-15 3-4 9 6 6-5 3-9-7Zm42 15 8 3 4 9-8 1-12 14-6-3 1-11-5-6 4-8Z"
        />
      </g>
      <path stroke={paper} d="M92 113h13m6 0h10" />
      <path
        stroke="var(--accent)"
        d="M166 16a30 30 0 0 1 15 28m-20-19q11 6 10 17m-15-9 6 7"
      />
    </>
  );
}
const objects = { books: Sprig, reader: Tea, searching: Lens, network: Globe };

export function Illustration({ name }: { name: keyof typeof objects }) {
  const ObjectOnDesk = objects[name];
  return (
    <svg
      className="illustration"
      viewBox="0 0 212 136"
      width="212"
      height="136"
      aria-hidden="true"
      fill="none"
      stroke={ink}
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path
        stroke="var(--accent)"
        strokeWidth="1.5"
        d="M19 118h174m-159 5h21m47 0h65m-53 5h16m7 0h9"
        opacity=".58"
      />
      {name !== "network" && <Volumes />}
      <ObjectOnDesk />
    </svg>
  );
}
