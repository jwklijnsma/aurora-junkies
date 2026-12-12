import type { Rated } from "./types";

export type SortKey = "name" | "score" | "probability" | "daylight" | "visibility" | "temp" | "wind" | "rain";

function val(r: Rated, k: SortKey): number | string | null {
  switch (k) {
    case "name":
      return r.name.toLowerCase();
    case "temp":
      return r.weather?.temp ?? null;
    case "wind":
      return r.weather?.wind ?? null;
    case "rain":
      return r.weather?.rain ?? null;
    case "daylight":
      return 100 - r.daylight; // "darkness": sorting high first puts dark places on top
    default:
      return r[k] ?? null;
  }
}

/** Sort places; missing values always go last. Ties are broken by score. */
export function sortRated(rows: Rated[], by: SortKey, desc: boolean): Rated[] {
  return [...rows].sort((a, b) => {
    const x = val(a, by), y = val(b, by);
    if (x === null && y === null) return b.score - a.score;
    if (x === null) return 1;
    if (y === null) return -1;
    if (x === y) return b.score - a.score;
    const c = x < y ? -1 : 1;
    return desc ? -c : c;
  });
}

export const PAGES = ["dashboard", "history", "map", "webcams", "locations", "guide"] as const;
export type Page = (typeof PAGES)[number];

/** #history -> "history"; anything unknown is the dashboard. */
export function parseRoute(hash: string): Page {
  const p = hash.replace(/^#\/?/, "").split(/[/?]/)[0];
  return (PAGES as readonly string[]).includes(p) ? (p as Page) : "dashboard";
}
