import { useState } from "react";
import { usePoll } from "../api";
import { CamCard } from "../components/bits";
import { useI18n, type Key } from "../i18n";
import type { Rated, Webcam } from "../types";
import { sortRated, type SortKey } from "../util";

const KEYS: SortKey[] = ["score", "probability", "visibility", "temp"];

export function Webcams() {
  const { t } = useI18n();
  const [by, setBy] = useState<SortKey>("score");
  const { data, error } = usePoll<{ webcams: Webcam[] }>("/api/v1/webcams", 120);
  if (!data) return <p className="loading">{error ?? t("status.loading")}</p>;
  const cams = sortRated(data.webcams as Rated[], by, true) as Webcam[];
  return (
    <div className="webcams">
      <div className="toolbar toolbar-right">
        <span className="muted">{t("cams.sort")}</span>
        {KEYS.map((k) => (
          <button key={k} className={k === by ? "on" : ""} onClick={() => setBy(k)}>
            {t(`col.${k}` as Key)}
          </button>
        ))}
      </div>
      <div className="cam-grid">
        {cams.map((c) => (
          <CamCard key={c.id} cam={c} />
        ))}
      </div>
    </div>
  );
}
