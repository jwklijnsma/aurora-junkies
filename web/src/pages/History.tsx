import { useState } from "react";
import { usePoll } from "../api";
import { utc } from "../components/bits";
import { Chart } from "../components/Chart";
import { useI18n, type Key } from "../i18n";
import { colour, fmt, flareClass, SERIES } from "../series";
import type { SeriesResponse } from "../types";

export const RANGES = ["90d", "60d", "30d", "14d", "7d", "3d", "24h"] as const;
const ORDER = ["bt", "xray", "bz", "speed", "hpi_north", "density", "hpi_south", "pressure", "dst", "kp", "aurora_max"];

export function History({ refresh, since }: { refresh: number; since: string | null }) {
  const { t } = useI18n();
  const [range, setRange] = useState<(typeof RANGES)[number]>("7d");
  const { data, error } = usePoll<SeriesResponse>(`/api/v1/series?range=${range}&ahead=0&points=700`, refresh * 5);

  const show = (k: string, v: number | undefined) =>
    k === "xray" && v !== undefined ? flareClass(v) : fmt(SERIES[k], v);

  return (
    <div className="history">
      <div className="toolbar">
        {RANGES.map((r) => (
          <button key={r} className={r === range ? "on" : ""} onClick={() => setRange(r)}>
            {t("hist.range", { range: r })}
          </button>
        ))}
      </div>
      {!data ? (
        <p className="loading">{error ?? t("status.loading")}</p>
      ) : (
        <>
          <div className="dash-title">
            {t("hist.window", { from: utc(data.from), to: utc(data.now) })}
            {since && <> · {t("hist.since", { date: utc(since) })}</>}
          </div>
          <div className="history-grid">
            <section className="history-charts">
              {ORDER.map((k) => (
                <Chart
                  key={k}
                  meta={SERIES[k]}
                  label={t(`s.${k}` as Key)}
                  points={data.series[k]?.points ?? []}
                  from={data.from}
                  to={data.now}
                  now={data.now}
                  height={130}
                />
              ))}
            </section>
            <table className="stats">
              <thead>
                <tr>
                  <th />
                  <th>{t("stat.min")}</th>
                  <th>{t("stat.avg")}</th>
                  <th>{t("stat.max")}</th>
                  <th>{t("stat.last")}</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {ORDER.map((k) => {
                  const st = data.series[k]?.stats;
                  const cell = (v: number | undefined) => (
                    <td style={{ color: st?.count && v !== undefined ? colour(SERIES[k], v) : undefined }}>
                      {st?.count ? show(k, v) : "–"}
                    </td>
                  );
                  return (
                    <tr key={k}>
                      <th>{t(`s.${k}` as Key)}</th>
                      {cell(st?.min)}
                      {cell(st?.avg)}
                      {cell(st?.max)}
                      {cell(st?.last)}
                      <td className="unit">{k === "xray" ? "" : SERIES[k].unit}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}
