import { usePoll } from "../api";
import { AuroraMap } from "../components/AuroraMap";
import { CamCard, Thumb, utc } from "../components/bits";
import { Chart } from "../components/Chart";
import { useI18n, type Key } from "../i18n";
import { colour, fmt, flareClass, SERIES } from "../series";
import type { NowResponse, OvationResponse, SeriesResponse, Webcam } from "../types";

// two columns of charts, in reading order
const LEFT = ["bt", "bz", "hpi_north", "hpi_south", "dst"];
const RIGHT = ["xray", "speed", "density", "pressure", "kp"];
const TABLE = ["xray", "speed", "density", "bt", "bz", "hpi_north", "hpi_south", "dst", "kp", "pressure", "aurora_max", "speed_ahead", "density_ahead"];

export function Dashboard({ refresh }: { refresh: number }) {
  const { t } = useI18n();
  const series = usePoll<SeriesResponse>("/api/v1/series?range=3d&ahead=3d&points=400", refresh);
  const now = usePoll<NowResponse>("/api/v1/now", refresh);
  const ovation = usePoll<OvationResponse>("/api/v1/ovation?min=3", 300);
  const cams = usePoll<{ webcams: Webcam[] }>("/api/v1/webcams", 120);
  const s = series.data;
  if (!s) return <p className="loading">{series.error ?? t("status.loading")}</p>;

  const chart = (k: string) => (
    <Chart
      key={k}
      meta={SERIES[k]}
      label={t(`s.${k}` as Key)}
      points={s.series[k]?.points ?? []}
      from={s.from}
      to={s.to}
      now={s.now}
      value={now.data?.values[k]?.v ?? null}
    />
  );
  const ahead = (k: string) => (
    <Chart
      key={k}
      meta={SERIES[k]}
      label={t(`s.${k}` as Key)}
      points={[]}
      forecast={s.forecast[k]?.points ?? []}
      from={s.from}
      to={s.to}
      now={s.now}
      value={now.data?.values[k]?.v ?? null}
    />
  );
  const best = now.data?.best_location;

  return (
    <div className="dash">
      <div className="dash-title">
        {t("dash.window", { from: utc(s.from), to: utc(s.to) })}
        {best && best.score > 0 ? (
          <span className="dash-best"> · {t("dash.best", { name: `${best.name} (${best.country})`, score: best.score.toFixed(1) })}</span>
        ) : (
          <span className="dash-best"> · {t("dash.none")}</span>
        )}
      </div>
      <section className="dash-charts">
        <div className="col">{LEFT.map(chart)}</div>
        <div className="col">{RIGHT.map(chart)}</div>
      </section>
      <section className="dash-mid">
        <div className="pair">
          <Thumb src="/api/v1/images/space/sun" alt={t("img.sun")} label={t("img.sun")} />
          <Thumb src="/api/v1/images/space/coronagraph" alt={t("img.coronagraph")} label={t("img.coronagraph")} />
        </div>
        <div className="pair">
          <Thumb src="/api/v1/images/space/enlil" alt={t("img.enlil")} label={t("img.enlil")} className="wide" />
          <table className="values">
            <tbody>
              {TABLE.map((k) => {
                const v = now.data?.values[k]?.v;
                return (
                  <tr key={k}>
                    <th>{t(`s.${k}` as Key)}</th>
                    <td style={{ color: v === undefined ? undefined : colour(SERIES[k], v) }}>
                      {k === "xray" && v !== undefined ? flareClass(v) : fmt(SERIES[k], v)}
                    </td>
                    <td className="unit">{k === "xray" ? "" : SERIES[k].unit}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
        <div className="pair">
          {ahead("speed_ahead")}
          {ahead("density_ahead")}
        </div>
        <figure className="thumb">
          <AuroraMap ovation={ovation.data} interactive={false} center={[62, 0]} zoom={1} />
          <figcaption>{t("img.ovation")}</figcaption>
        </figure>
      </section>
      <section className="dash-cams">
        {(cams.data?.webcams ?? []).filter((c) => c.available).slice(0, 10).map((c) => (
          <CamCard key={c.id} cam={c} compact />
        ))}
      </section>
    </div>
  );
}
