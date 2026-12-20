const paper = "#fff1d1";
const brass = "#e7ab55";
const ink = "color-mix(in srgb, var(--accent) 26%, #172420)";
const cloth = "color-mix(in srgb, var(--accent) 78%, #32433a)";

function ReadingDesk() {
  return (
    <g stroke={ink} strokeWidth="2.45">
      <path
        stroke="color-mix(in srgb, var(--accent), #b28a52)"
        d="M10 237h400M42 243h122m8 0h87m38 0h96M97 250h125m51-1h58"
      />
      {/* Raised bands on the bindings */}
      <g transform="translate(320 68)">
        <path fill={cloth} d="M0 169V5Q11 0 27 4v165Z" />
        <path stroke={brass} d="M4 16h19M4 22h19M4 151h19M4 155h19" />
        <path
          stroke={paper}
          strokeWidth="1.3"
          d="M6 37h15v43H6zM13 47v23m-4-13h9"
        />
        <path fill={paper} d="M27 169V22q9-4 18 0v147Z" />
        <path d="M28 32h16m-16 5h16M34 49v48m4-48v29m-9 76h15" />
        <g transform="rotate(-11 70 168)">
          <path fill={brass} d="M69 169V42q12-4 24 0v127Z" />
          <path d="M70 52h22m-22 5h22m-22 91h22m-22 8h22M81 69l5 10-5 10-5-10Z" />
          <path strokeWidth="1.1" d="M89 62v81m-3-36v27" />
        </g>
      </g>
      {/* Brass gooseneck and pleated shade */}
      <path
        fill={brass}
        d="M62 221V74C62 22 117 7 147 38l-5 5C112 16 69 35 69 75v146Z"
      />
      <path
        fill={brass}
        d="M59 83h13v7H59zM58 181h15v8H58zM23 236l2-9q30-3 34-20h13q5 17 33 20l3 9Z"
      />
      <path d="M26 228h78m-53-11h29M62 193v11" />
      <path stroke={paper} d="M66 97v76M41 232h34" />
      <g transform="rotate(18 152 62)">
        <path
          className="lamp-light"
          fill="#f5ba51"
          opacity=".16"
          stroke="none"
          d="M101 91h104l47 119H80Z"
        />
        <path fill={brass} d="M143 41v-9q9-5 18 0v9" />
        <path
          fill={cloth}
          d="M98 92q12-10 20-33 8-21 34-21t34 21q8 23 20 33Z"
        />
        <path
          stroke={paper}
          strokeWidth="1.45"
          d="M112 86c15-19 11-34 29-42m-13 39q6-33 18-39m1 38 4-38m15 39-9-38m31 40q-8-9-11-21"
        />
        <ellipse cx="152" cy="92" rx="55" ry="9" fill={brass} />
        <path fill={paper} d="M138 91q14-3 28 0c0 23-28 23-28 0Z" />
        <g className="lamp-pull">
          <path strokeWidth="1.4" d="M113 96v29" />
          <circle cx="113" cy="128" r="3" fill={brass} />
        </g>
      </g>
      {/* A dictionary, fore edge facing out */}
      <path fill={cloth} d="M333 185H113c-28 0-29 51 0 51h220v-7h-5v-37h5Z" />
      <path fill={paper} d="M328 192H124q-11 18 0 37h204q-6-19 0-37Z" />
      <path
        strokeWidth="1.15"
        d="M122 198h151m8 0h41M122 203h62m33 0h64m-156 6h22m-24 10h124m-96 5h163M128 195q-9 16 0 30m4-30q-7 9-5 20"
      />
      <path fill={brass} d="M197 209h18l-4 43-8-8-11 6Z" />
      <path
        stroke={paper}
        strokeWidth="1.4"
        d="M107 192q-16 15-4 33m8-30q-13 13-4 31"
      />
      {/* Sleeping tabby, with the tail curled over the edge */}
      <path
        fill={paper}
        d="M150 180q9-31 61-46c29-9 47-34 84-23 29 9 41 42 23 63q-10 12-41 12H153Z"
      />
      <path
        fill={ink}
        stroke="none"
        d="M191 145c55-17 63-53 111-31q25 15 22 44-12-25-33-25-19 0-38 17-15 14-32 10Z"
      />
      <path
        stroke={paper}
        strokeWidth="1.35"
        d="M253 120q10-4 17-4m-28 13q15-9 30-10m-40 19q19-12 32-14m-30 19q12-7 21-10m36-16q13 3 21 18m-20-13q8 2 13 10"
      />
      <path
        fill={brass}
        d="M283 161c40-17 70 3 67 33-3 33-34 46-62 32-13-7-7-23 5-19 24 9 37-3 33-17-3-11-20-12-39-6"
      />
      <path
        fill={ink}
        d="M317 157q-9 10-6 23l8 2q-2-14 7-22ZM345 174q-16 2-20 12l2 6q9-9 22-7ZM346 208q-11-1-21-9l-5 8q6 11 17 13ZM302 230q6-9 4-21l-13-2c-18-4-17 21 9 23Z"
      />
      <path
        fill={paper}
        d="M295 157c-10-25-52-10-47 17-20-1-25 11-13 12h44q15 0 21-12M206 162q-6 10-26 11l-30 2q-32-5-34 9c0 9 9 10 32 8l52-5q22-1 31-17"
      />
      <path
        strokeWidth="1.4"
        d="M124 191q-2-5 3-8m4 9q-1-5 3-8m102 2 3-5m5 5 2-5m19-32q-8 4-11 13m11-8-7 10m7-5-4 7"
      />
      <path
        fill={brass}
        d="M134 154q-6-10-5-36 10 2 24 15 14-5 29 0 10-13 23-17 3 14-3 36c13 39-74 45-68 2Z"
      />
      <path
        fill={ink}
        d="m136 130 4 14 6-6Zm62-2-10 10 6 5ZM162 132l5 13 5-13Zm-9 3 7 9-2-10Zm23-2-2 11 7-10Z"
      />
      <path
        fill={paper}
        stroke="none"
        d="M142 170q16-2 25-17 11 15 31 14-4 13-30 15-18 0-26-12"
      />
      <path d="M146 155q5 6 12 1m19 0q6 5 12-2m-26 10h8l-4 4Z" />
      <path
        strokeWidth="1.5"
        d="m149 164-26-3m26 7-24 4m61-9 27-5m-27 9 28 2"
      />
    </g>
  );
}

function LibraryWindow() {
  return (
    <g stroke={paper} strokeWidth="1.85">
      {/* Arch, fanlight and a moonlit row of roofs */}
      <path d="M109 227V119a101 101 0 0 1 202 0v108M116 227V119a94 94 0 0 1 188 0v108" />
      <path
        stroke={brass}
        d="M124 224V119a86 86 0 0 1 172 0v105M118 119h184m-172 6h160M210 34v85m-62-60 62 60 61-60M172 119a38 38 0 0 1 76 0M210 125v82"
      />
      <path
        className="window-moon"
        fill={paper}
        d="M255 136a19 19 0 1 0 19 25q-22 5-19-25Z"
      />
      <path d="M125 189l28-22 12 10v-22l8-22 8 22v25l9-8 20 16 16-10 17 13 19-14 10 9v-12h6v16l18 15M127 195l26-20 14 11m-2-30h16m-8 6v7m63 31 26-16 25 18" />
      <path
        stroke={brass}
        className="window-lights"
        strokeWidth="3.5"
        d="M145 191v4m9-4v4m20-10v4m16 1v4m71 2v4m9-4v4"
      />
      <path
        strokeWidth="1"
        d="M124 108l19-41m-16 49 20-43m-12 43 16-37m-8 37 13-31m-4 31 9-26m0 26 5-18M220 37l-6 19m13-17-13 35m20-34-13 36m20-33-11 31m17-28-7 20"
      />
      {/* Shelves flanking the window */}
      {[false, true].map((right) => (
        <g
          key={String(right)}
          transform={right ? "translate(420) scale(-1 1)" : undefined}
        >
          <path d="M22 138h90v6H19m7 0v87M19 230h95M101 228V104q0-40 29-66" />
          <path
            stroke={brass}
            d="M32 138V73h15v65m-15-56h15m-15 5h15m-15 39h15M68 138V57h22v81M68 69h22M68 74h22M68 125h22m-22 5h22M79 85l5 9-5 9-5-9Z"
          />
          <path d="M49 138V85h13v53m-7-45v25M34 230v-53h11v53m0 0v-71h19v71m-19-60h19m-19 5h19m-19 42h19m0 13v-62h10v62m16 0-15-76 13-3 14 75Z" />
          <path
            strokeWidth="1"
            d="M86 80v39m-14-34v26m-34 72v37m12-38v26m4-26v17m33-29 9 49"
          />
        </g>
      ))}
      {/* Open folio and ribbon */}
      <path
        fill={ink}
        stroke={brass}
        strokeWidth="3"
        d="M210 224q-50-24-105-15l-35 42h124q16 13 32 0h124l-35-42q-55-9-105 15Z"
      />
      <path
        fill={paper}
        stroke={ink}
        d="M210 222q-29-27-92-23l-35 46q67-8 127 4 58-12 127-4l-35-46q-63-4-92 23Z"
      />
      <path
        stroke={ink}
        d="M210 223v26M91 237q69-8 119 12 51-20 119-12M99 228q61-5 98 12m24 0q35-16 99-12"
      />
      <path
        stroke={ink}
        strokeWidth="1.2"
        d="M124 205q46 0 75 17m-81-11q50-2 79 15m-83-10q47-1 72 10m35-4q29-17 75-17m-73 21q29-17 79-15m-68 15q26-11 72-10"
      />
      <path
        fill={brass}
        stroke={ink}
        d="M239 232q22 0 43 37l3-10 12 3q-27-35-47-33Z"
      />
      <path stroke={brass} d="M18 252h45m295 0h44m-330 7h97m145 0h50" />
    </g>
  );
}

export function Artwork({ login = false }: { login?: boolean }) {
  return (
    <svg
      className="artwork"
      viewBox="0 0 420 280"
      fill="none"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {login ? <LibraryWindow /> : <ReadingDesk />}
    </svg>
  );
}
