// What each series is and how to colour it. Colours run from quiet (blue)
// through good (green) and strong (yellow) to extreme (red), always in terms of
// "how good is this for aurora".

export interface SeriesMeta {
  key: string;
  unit: string;
  decimals: number;
  min: number; // default axis range
  max: number;
  levels: number[]; // value where blue->green, green->yellow, yellow->red
  invert?: boolean; // lower is better (Bz, Dst)
  ticks?: { v: number; label: string }[];
}

export const SERIES: Record<string, SeriesMeta> = {
  bt: { key: "bt", unit: "nT", decimals: 1, min: 0, max: 20, levels: [5, 10, 15] },
  bz: { key: "bz", unit: "nT", decimals: 1, min: -15, max: 15, levels: [-3, -8, -12], invert: true },
  speed: { key: "speed", unit: "km/s", decimals: 0, min: 300, max: 800, levels: [450, 550, 700] },
  density: { key: "density", unit: "p/cm³", decimals: 1, min: 0, max: 20, levels: [5, 10, 20] },
  pressure: { key: "pressure", unit: "nPa", decimals: 1, min: 0, max: 10, levels: [2, 5, 10] },
  xray: {
    key: "xray", unit: "log W/m²", decimals: 1, min: -8, max: -3, levels: [-6, -5, -4],
    ticks: [{ v: -7, label: "B" }, { v: -6, label: "C" }, { v: -5, label: "M" }, { v: -4, label: "X" }],
  },
  hpi_north: { key: "hpi_north", unit: "GW", decimals: 0, min: 0, max: 100, levels: [30, 50, 80] },
  hpi_south: { key: "hpi_south", unit: "GW", decimals: 0, min: 0, max: 100, levels: [30, 50, 80] },
  dst: { key: "dst", unit: "nT", decimals: 0, min: -150, max: 20, levels: [-30, -50, -100], invert: true },
  kp: {
    key: "kp", unit: "", decimals: 1, min: 0, max: 9, levels: [4, 5, 7],
    ticks: [{ v: 5, label: "G1" }, { v: 6, label: "G2" }, { v: 7, label: "G3" }, { v: 8, label: "G4" }, { v: 9, label: "G5" }],
  },
  aurora_max: { key: "aurora_max", unit: "%", decimals: 0, min: 0, max: 100, levels: [20, 40, 70] },
  speed_ahead: { key: "speed_ahead", unit: "km/s", decimals: 0, min: 300, max: 800, levels: [450, 550, 700] },
  density_ahead: { key: "density_ahead", unit: "p/cm³", decimals: 1, min: 0, max: 20, levels: [5, 10, 20] },
};

const STOPS: [number, number, number][] = [
  [62, 110, 230], // quiet blue
  [56, 224, 140], // green
  [240, 210, 60], // yellow
  [235, 64, 64], // red
];

/** 0..3: where v sits between the levels (fractional). */
export function intensity(meta: SeriesMeta, v: number): number {
  const [a, b, c] = meta.levels;
  const s = meta.invert ? -1 : 1;
  const x = s * v;
  const la = s * a, lb = s * b, lc = s * c;
  if (x <= la) return Math.max(0, 1 - (la - x) / Math.max(1e-9, Math.abs(lb - la)));
  if (x <= lb) return 1 + (x - la) / (lb - la);
  if (x <= lc) return 2 + (x - lb) / (lc - lb);
  return 3;
}

/** Colour for a value: quiet values are blue, strong ones red. */
export function colour(meta: SeriesMeta, v: number, alpha = 1): string {
  const i = Math.min(3, Math.max(0, intensity(meta, v)));
  const lo = Math.min(2, Math.floor(i));
  const f = i - lo;
  const a = STOPS[lo], b = STOPS[lo + 1];
  const mix = (k: number) => Math.round(a[k] + (b[k] - a[k]) * f);
  return `rgba(${mix(0)},${mix(1)},${mix(2)},${alpha})`;
}

/** Colour for a percentage 0..100 (probability, score, visibility). */
export function pctColour(p: number, alpha = 1): string {
  return colour({ key: "", unit: "%", decimals: 0, min: 0, max: 100, levels: [10, 35, 70] }, p, alpha);
}

export function fmt(meta: SeriesMeta | undefined, v: number | undefined | null): string {
  if (v === undefined || v === null || Number.isNaN(v)) return "–";
  return v.toFixed(meta?.decimals ?? 1);
}

/** GOES flare class for a log10 flux, e.g. -5.3 -> "M5.0". */
export function flareClass(log: number): string {
  const classes = ["A", "B", "C", "M", "X"];
  const exp = Math.floor(log);
  const idx = Math.min(4, Math.max(0, exp + 8));
  const mant = Math.pow(10, log - (idx - 8));
  return `${classes[idx]}${mant.toFixed(1)}`;
}

/** Colour for "more is better" percentages in tables: grey-blue (0) to green (100). */
export function goodColour(p: number, alpha = 1): string {
  const x = Math.min(100, Math.max(0, p)) / 100;
  const hue = 220 - 85 * x;
  const sat = 25 + 50 * x;
  const light = 55 + 10 * x;
  return `hsla(${hue.toFixed(0)},${sat.toFixed(0)}%,${light.toFixed(0)}%,${alpha})`;
}

/** Colour for a storm level 0 (quiet) .. 7 (G5). */
export function stormColour(level: number, alpha = 1): string {
  return colour(SERIES.kp, [1, 3, 4.2, 5, 6, 7, 8, 9][Math.min(7, Math.max(0, level))], alpha);
}
