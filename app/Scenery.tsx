export default function Scenery() {
  return (
    <svg
      className="scene"
      viewBox="0 0 1440 360"
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <defs>
        <g id="pine">
          <path
            d="M-2 0v-24h4V0 M0-85l-14 34h6l-12 24h9l-13 21h48L11-27h9L8-51h6Z"
            fill="currentColor"
          />
        </g>
        <path
          id="cloud"
          d="M0 0q2-14 22-14c4-29 53-31 58 2q26-3 30 12"
          fill="#fff"
          opacity=".86"
        />
      </defs>

      <use href="#cloud" transform="translate(1040 175) scale(.8)" />
      <use href="#cloud" x="202" y="119" />
      <use href="#cloud" transform="translate(1300 87) scale(.7)" />
      <path
        d="M350 148q10-2 15 7q4-11 14-12m3-18q8-1 11 5q3-7 10-8M1260 158q9-2 13 5q4-9 11-10"
        stroke="#568885"
        strokeWidth="3"
        fill="none"
        strokeLinecap="round"
      />
      <path
        fill="#cae6df"
        d="M0 169Q102 106 240 197T525 246L760 287Q970 260 1135 177Q1205 143 1280 189L1440 129V360H0"
      />
      <path
        fill="#a7d7cb"
        d="M0 219Q128 238 265 189T551 276L931 268Q1060 170 1191 219T1440 172V360H0"
      />
      <path
        fill="#79bcad"
        d="M0 169Q152 197 302 266L1053 308Q1262 191 1440 207V360H0"
      />
      <g transform="translate(189 231)">
        <path fill="#fff3d6" d="M0 0v-38l24-22 23 22V0Z" />
        <path fill="#e7c594" d="M47 0v-38h56V0" />
        <path fill="#356865" d="M-7-36l30-29h56l31 29H44L23-56 0-36Z" />
        <path
          fill="#32625d"
          d="M17 0v-23h13V0m29-14v-12h11v12m11 0v-12h11v12"
        />
      </g>
      <g color="#519d8a">
        {[10, 57, 124, 159, 315, 1220, 1262, 1361, 1410].map((x, i) => (
          <use
            key={x}
            href="#pine"
            transform={`translate(${x} ${i < 4 ? 223 : 257}) scale(${0.6 + (i % 3) * 0.28})`}
          />
        ))}
      </g>
      <path
        fill="#559f90"
        d="M0 260Q171 196 353 257L1044 319Q1307 197 1440 230V360H0"
      />
      <g color="#317c73">
        {[14, 68, 102, 1326, 1382, 1430].map((x, i) => (
          <use
            key={x}
            href="#pine"
            transform={`translate(${x} 299) scale(${1 + Math.cos(i) * 0.5})`}
          />
        ))}
      </g>
      <path
        fill="#f5f8f7"
        d="M0 277Q146 254 361 306H1042Q1292 267 1440 284V360H0"
      />
    </svg>
  );
}
