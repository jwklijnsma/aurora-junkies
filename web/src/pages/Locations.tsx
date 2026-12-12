import { useState } from "react";
import { usePoll } from "../api";
import { Pct, Temp } from "../components/bits";
import { useI18n, type Key } from "../i18n";
import type { Rated } from "../types";
import { sortRated, type SortKey } from "../util";

const COLS: { key: SortKey; label: Key }[] = [
  { key: "name", label: "col.name" },
  { key: "score", label: "col.score" },
  { key: "probability", label: "col.probability" },
  { key: "daylight", label: "col.daylight" },
  { key: "visibility", label: "col.visibility" },
  { key: "temp", label: "col.temp" },
  { key: "wind", label: "col.wind" },
  { key: "rain", label: "col.rain" },
];

export function Locations() {
  const { t } = useI18n();
  const [sort, setSort] = useState<{ by: SortKey; desc: boolean }>({ by: "score", desc: true });
  const { data, error } = usePoll<{ locations: Rated[] }>("/api/v1/locations", 300);
  if (!data) return <p className="loading">{error ?? t("status.loading")}</p>;
  const rows = sortRated(data.locations, sort.by, sort.desc);
  const click = (by: SortKey) => setSort((s) => ({ by, desc: s.by === by ? !s.desc : by !== "name" }));
  return (
    <div className="locations">
      <table className="loc-table">
        <thead>
          <tr>
            {COLS.map((c) => (
              <th key={c.key} onClick={() => click(c.key)} className={sort.by === c.key ? "sorted" : ""} aria-sort={sort.by === c.key ? (sort.desc ? "descending" : "ascending") : "none"}>
                {t(c.label)} {sort.by === c.key ? (sort.desc ? "▾" : "▴") : ""}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((l) => (
            <tr key={l.id}>
              <td className="loc-name">
                {l.name} <span className="muted">({l.country})</span>
              </td>
              <td><Pct v={l.score} digits={1} scale={2} /></td>
              <td><Pct v={l.probability} scale={2} /></td>
              <td><Pct v={100 - l.daylight} /></td>
              <td><Pct v={l.visibility} /></td>
              <td><Temp v={l.weather?.temp} /></td>
              <td className="num">{l.weather ? `${l.weather.wind.toFixed(1)} m/s` : "–"}</td>
              <td className="num">{l.weather ? `${l.weather.rain.toFixed(1)} mm` : "–"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
