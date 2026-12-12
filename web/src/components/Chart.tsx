import { useEffect, useRef } from "react";
import { colour, fmt, type SeriesMeta } from "../series";
import type { Pair } from "../types";

export interface ChartProps {
  meta: SeriesMeta;
  label: string;
  points: Pair[];
  forecast?: Pair[];
  from: number;
  to: number;
  now: number;
  value?: number | null; // shown bottom right; default: last point
  height?: number;
}

/** Y range: the series' usual range, widened to fit the data. */
export function yRange(meta: SeriesMeta, pts: Pair[]): [number, number] {
  let lo = meta.min, hi = meta.max;
  for (const [, v] of pts) {
    if (v < lo) lo = v;
    if (v > hi) hi = v;
  }
  const pad = (hi - lo) * 0.04 || 1;
  return [lo - pad, hi + pad];
}

/** The y-axis labels: the series' levels and ticks that fall inside the range. */
export function yLabels(meta: SeriesMeta, lo: number, hi: number): { v: number; label: string }[] {
  const out = (meta.ticks ?? meta.levels.map((v) => ({ v, label: String(v) }))).filter((t) => t.v >= lo && t.v <= hi);
  if (meta.invert && 0 >= lo && 0 <= hi && !out.some((t) => t.v === 0)) out.push({ v: 0, label: "0" });
  return out;
}

export function Chart({ meta, label, points, forecast, from, to, now, value, height = 120 }: ChartProps) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const cv = ref.current;
    if (!cv) return;
    const draw = () => {
      const dpr = window.devicePixelRatio || 1;
      const w = cv.clientWidth, h = cv.clientHeight;
      if (!w || !h) return;
      cv.width = Math.round(w * dpr);
      cv.height = Math.round(h * dpr);
      const g = cv.getContext("2d");
      if (!g) return;
      g.setTransform(dpr, 0, 0, dpr, 0, 0);
      g.clearRect(0, 0, w, h);

      const right = 34; // room for the y labels
      const pw = w - right;
      const all = forecast ? points.concat(forecast) : points;
      const [lo, hi] = yRange(meta, all);
      const x = (t: number) => ((t - from) / (to - from)) * pw;
      const y = (v: number) => h - 2 - ((v - lo) / (hi - lo)) * (h - 4);

      // day bands
      g.fillStyle = "rgba(255,255,255,0.025)";
      const day = 86400;
      for (let d = Math.floor(from / day) * day; d < to; d += day) {
        if (Math.floor(d / day) % 2 === 0) g.fillRect(x(d), 0, x(d + day) - x(d), h);
      }

      // levels and labels
      g.font = "10px ui-monospace, SFMono-Regular, Menlo, monospace";
      g.textAlign = "right";
      g.textBaseline = "middle";
      for (const t of yLabels(meta, lo, hi)) {
        const yy = Math.round(y(t.v)) + 0.5;
        g.strokeStyle = colour(meta, t.v, 0.35);
        g.setLineDash([2, 3]);
        g.beginPath();
        g.moveTo(0, yy);
        g.lineTo(pw, yy);
        g.stroke();
        g.setLineDash([]);
        g.fillStyle = colour(meta, t.v, 0.95);
        g.fillText(t.label, w - 3, yy);
      }

      const line = (pts: Pair[], dashed: boolean) => {
        if (pts.length === 0) return;
        g.lineWidth = 1.4;
        g.setLineDash(dashed ? [4, 3] : []);
        // area
        g.beginPath();
        g.moveTo(x(pts[0][0]), h);
        for (const [t, v] of pts) g.lineTo(x(t), y(v));
        g.lineTo(x(pts[pts.length - 1][0]), h);
        g.closePath();
        g.fillStyle = dashed ? "rgba(120,140,200,0.05)" : "rgba(90,130,220,0.08)";
        g.fill();
        // coloured segments; a gap of more than an hour is not bridged
        for (let i = 1; i < pts.length; i++) {
          const [t0, v0] = pts[i - 1], [t1, v1] = pts[i];
          if (t1 - t0 > 3600 * (dashed ? 6 : 1)) continue;
          g.strokeStyle = colour(meta, (v0 + v1) / 2);
          g.beginPath();
          g.moveTo(x(t0), y(v0));
          g.lineTo(x(t1), y(v1));
          g.stroke();
        }
        g.setLineDash([]);
      };
      line(points, false);
      if (forecast) line(forecast, true);

      // now
      if (now > from && now < to) {
        g.strokeStyle = "rgba(230,236,245,0.55)";
        g.beginPath();
        g.moveTo(Math.round(x(now)) + 0.5, 0);
        g.lineTo(Math.round(x(now)) + 0.5, h);
        g.stroke();
      }
    };
    draw();
    const ro = new ResizeObserver(draw);
    ro.observe(cv);
    return () => ro.disconnect();
  }, [meta, points, forecast, from, to, now]);

  const last = value !== undefined ? value : points.length ? points[points.length - 1][1] : null;
  return (
    <figure className="chart">
      <canvas ref={ref} style={{ height }} aria-label={`${label} chart`} role="img" />
      <figcaption>
        <span>{label}</span>
        <span style={{ color: last === null ? undefined : colour(meta, last) }}>
          {fmt(meta, last)} {meta.unit}
        </span>
      </figcaption>
    </figure>
  );
}
