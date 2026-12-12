import { useEffect, useState } from "react";
import { usePoll } from "./api";
import { utc } from "./components/bits";
import { LANGS, useI18n, type Key, type Lang } from "./i18n";
import { Dashboard } from "./pages/Dashboard";
import { Guide } from "./pages/Guide";
import { History } from "./pages/History";
import { Locations } from "./pages/Locations";
import { MapPage } from "./pages/MapPage";
import { Webcams } from "./pages/Webcams";
import { stormColour } from "./series";
import type { Info, NowResponse } from "./types";
import { PAGES, parseRoute, type Page } from "./util";

export function App() {
  const { t, lang, setLang } = useI18n();
  const [page, setPage] = useState<Page>(() => parseRoute(window.location.hash));
  const info = usePoll<Info>("/api/v1/info", 60);
  const refresh = Math.max(30, info.data?.refresh ?? 60);
  const now = usePoll<NowResponse>("/api/v1/now", refresh);
  const storm = now.data?.storm;

  useEffect(() => {
    const on = () => setPage(parseRoute(window.location.hash));
    window.addEventListener("hashchange", on);
    return () => window.removeEventListener("hashchange", on);
  }, []);

  const st = info.data?.status;
  const errs = Object.keys(st?.errors ?? {});
  return (
    <div className="app">
      <header className="top">
        <nav>
          {PAGES.map((p) => (
            <a key={p} href={`#${p}`} className={p === page ? "on" : ""}>
              {t(`nav.${p}` as Key)}
            </a>
          ))}
        </nav>
        <div className="top-right">
          {st?.demo && <span className="badge badge-demo">{t("status.demo")}</span>}
          {storm && (
            <span className="badge badge-storm" title={t("storm.title", { score: storm.score }) + (storm.last_alert ? "\n\n" + storm.last_alert : "")}
              style={{ background: stormColour(storm.level, 0.18), color: stormColour(storm.level), borderColor: stormColour(storm.level, 0.5) }}>
              {t(`storm.${Math.min(7, Math.max(0, storm.level))}` as Key)}
            </span>
          )}
          {errs.length > 0 && (
            <span className="badge badge-warn" title={Object.entries(st!.errors).map(([k, v]) => `${k}: ${v}`).join("\n")}>
              {t("status.errors", { count: errs.length, list: errs.map((e) => e.replace(/^swpc:\/?/, "").split("/").pop()).join(", ") })}
            </span>
          )}
          <span className="muted">
            {st?.last_space_weather ? t("status.updated", { time: utc(st.last_space_weather, false) + " UTC" }) : t("status.nodata")}
          </span>
          <select aria-label={t("lang")} value={lang} onChange={(e) => setLang(e.target.value as Lang)}>
            {LANGS.map((l) => (
              <option key={l.code} value={l.code}>
                {l.label}
              </option>
            ))}
          </select>
        </div>
      </header>
      <main>
        {page === "dashboard" && <Dashboard refresh={refresh} />}
        {page === "history" && <History refresh={refresh} since={st?.history_from ?? null} />}
        {page === "map" && <MapPage />}
        {page === "webcams" && <Webcams />}
        {page === "locations" && <Locations />}
        {page === "guide" && <Guide />}
      </main>
      <footer>
        {t("footer.data")} · aurora-junkies {info.data?.version ?? ""} ·{" "}
        <a href="https://github.com/jwklijnsma/aurora-junkies" target="_blank" rel="noreferrer">
          GitHub
        </a>
      </footer>
    </div>
  );
}
