import { usePoll } from "../api";
import { AuroraMap } from "../components/AuroraMap";
import { CamCard } from "../components/bits";
import { useI18n } from "../i18n";
import { pctColour } from "../series";
import type { OvationResponse, Rated, Webcam } from "../types";

export function MapPage() {
  const { t } = useI18n();
  const ovation = usePoll<OvationResponse>("/api/v1/ovation?min=3", 300);
  const locs = usePoll<{ locations: Rated[] }>("/api/v1/locations", 300);
  const cams = usePoll<{ webcams: Webcam[] }>("/api/v1/webcams", 120);
  return (
    <div className="mappage">
      <div className="mapwrap">
        <AuroraMap
          ovation={ovation.data}
          locations={locs.data?.locations}
          webcams={cams.data?.webcams}
          labels={{ night: t("map.night") }}
        />
        <div className="legend">
          <span>{t("map.legend")}</span>
          {[5, 15, 30, 50, 80].map((v) => (
            <span key={v} className="legend-swatch" style={{ background: pctColour(v, 0.85) }}>
              {v}%
            </span>
          ))}
          <span className="legend-swatch legend-night">{t("map.night")}</span>
        </div>
      </div>
      <aside className="map-cams">
        {(cams.data?.webcams ?? []).map((c) => (
          <CamCard key={c.id} cam={c} />
        ))}
      </aside>
    </div>
  );
}
