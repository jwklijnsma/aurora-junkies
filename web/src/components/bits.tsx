import { useState } from "react";
import { fresh } from "../api";
import { useI18n } from "../i18n";
import { goodColour, pctColour } from "../series";
import type { Webcam } from "../types";

export function utc(t: number | string | null | undefined, withDate = true): string {
  if (t === null || t === undefined) return "–";
  const d = typeof t === "number" ? new Date(t * 1000) : new Date(t);
  if (Number.isNaN(d.getTime())) return "–";
  const iso = d.toISOString();
  return withDate ? `${iso.slice(0, 10)} ${iso.slice(11, 16)}` : iso.slice(11, 16);
}

export function Pct({ v, digits = 0, scale = 1 }: { v: number | null | undefined; digits?: number; scale?: number }) {
  if (v === null || v === undefined) return <span className="pill pill-none">–</span>;
  const c = (a: number) => goodColour(v * scale, a);
  return (
    <span className="pill" style={{ background: c(0.16), color: c(1), borderColor: c(0.45) }}>
      {v.toFixed(digits)}
    </span>
  );
}

export function Temp({ v }: { v: number | null | undefined }) {
  if (v === null || v === undefined) return <span className="pill pill-none">–</span>;
  // cold is blue, mild is grey, warm is orange
  const hue = v < -15 ? 200 : v < -5 ? 190 : v < 5 ? 210 : 30;
  const sat = v < 5 && v > -5 ? 15 : 70;
  return (
    <span className="pill" style={{ background: `hsla(${hue},${sat}%,45%,0.2)`, color: `hsl(${hue},${sat}%,72%)` }}>
      {v.toFixed(1)}°C
    </span>
  );
}

export function Thumb({ src, alt, label, className }: { src: string; alt: string; label: string; className?: string }) {
  const { t } = useI18n();
  const [broken, setBroken] = useState(false);
  return (
    <figure className={`thumb ${className ?? ""}`}>
      {broken ? (
        <div className="thumb-missing">{t("cams.unavailable")}</div>
      ) : (
        <img src={fresh(src)} alt={alt} loading="lazy" onError={() => setBroken(true)} onLoad={() => setBroken(false)} />
      )}
      <figcaption>{label}</figcaption>
    </figure>
  );
}

export function CamCard({ cam, compact = false }: { cam: Webcam; compact?: boolean }) {
  const { t } = useI18n();
  return (
    <article className={compact ? "cam cam-compact" : "cam"}>
      <div className="cam-score" style={{ background: pctColour(cam.score * 2, 0.85) }}>
        {cam.probability}%
      </div>
      <Thumb src={cam.image} alt={cam.name} label={`${cam.name} (${cam.country})`} />
      {!compact && (
        <div className="cam-meta">
          <Temp v={cam.weather?.temp} />
          <span title={t("col.visibility")}>☁ {cam.weather ? `${cam.weather.cloud_cover}%` : "–"}</span>
          <span title={t("col.wind")}>{cam.weather ? `${cam.weather.wind.toFixed(1)} m/s` : "–"}</span>
          <a href={cam.source} target="_blank" rel="noreferrer" title={t("cams.source")}>
            ↗
          </a>
        </div>
      )}
    </article>
  );
}
