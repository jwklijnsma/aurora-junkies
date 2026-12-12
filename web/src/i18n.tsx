import { createContext, useContext, useState, type ReactNode } from "react";

const en = {
  "nav.dashboard": "Dashboard",
  "nav.history": "History",
  "nav.map": "Map",
  "nav.webcams": "Webcams",
  "nav.locations": "Locations",
  "s.bt": "Bt",
  "s.bz": "Bz",
  "s.speed": "Speed",
  "s.density": "Density",
  "s.pressure": "Dyn. pressure",
  "s.xray": "X-ray flux",
  "s.hpi_north": "HPI North",
  "s.hpi_south": "HPI South",
  "s.dst": "Dst",
  "s.kp": "Est. Kp",
  "s.aurora_max": "Aurora max",
  "s.speed_ahead": "Speed (ahead)",
  "s.density_ahead": "Density (ahead)",
  "img.sun": "Sun",
  "img.coronagraph": "Coronagraph",
  "img.enlil": "ENLIL model",
  "img.ovation": "Aurora oval (OVATION)",
  "col.name": "Name",
  "col.score": "Score",
  "col.probability": "Probability",
  "col.daylight": "Darkness",
  "col.visibility": "Clear sky",
  "col.temp": "Temp",
  "col.feels": "Feels like",
  "col.wind": "Wind",
  "col.rain": "Rain",
  "stat.min": "Min",
  "stat.avg": "Avg",
  "stat.max": "Max",
  "stat.last": "Last",
  "hist.range": "Last {range}",
  "hist.window": "{from} to {to} UTC",
  "hist.since": "History kept since {date}",
  "dash.window": "Past 3 days and 3 days ahead, {from} to {to} UTC",
  "dash.best": "Best spot now: {name} ({score})",
  "dash.none": "No good spot right now",
  "cams.sort": "Sort by",
  "cams.source": "Camera owner",
  "cams.unavailable": "Image not available",
  "map.legend": "Aurora probability",
  "map.night": "Night side",
  "status.loading": "Loading…",
  "status.demo": "Demo data — not real measurements",
  "status.updated": "Updated {time}",
  "status.errors": "{count} data source(s) failing: {list}",
  "status.nodata": "No data yet",
  "footer.data": "Data: NOAA SWPC, NASA SDO, SOHO, Open-Meteo, camera owners",
  "nav.guide": "Guide",
  "guide.credit": "Guide by toxyl, from the original aurora-junkies.net project.",
  "storm.title": "Storm level from Bz, Dst, Kp, speed, Bt, pressure and hemispheric power (score {score})",
  "storm.0": "Quiet",
  "storm.1": "Active",
  "storm.2": "Storm watch",
  "storm.3": "G1 storm",
  "storm.4": "G2 storm",
  "storm.5": "G3 storm",
  "storm.6": "G4 storm",
  "storm.7": "G5 storm",
  "lang": "Language",
};

export type Key = keyof typeof en;
type Messages = Record<Key, string>;

const nl: Messages = {
  "nav.dashboard": "Dashboard",
  "nav.history": "Geschiedenis",
  "nav.map": "Kaart",
  "nav.webcams": "Webcams",
  "nav.locations": "Locaties",
  "s.bt": "Bt",
  "s.bz": "Bz",
  "s.speed": "Snelheid",
  "s.density": "Dichtheid",
  "s.pressure": "Dyn. druk",
  "s.xray": "Röntgenflux",
  "s.hpi_north": "HPI noord",
  "s.hpi_south": "HPI zuid",
  "s.dst": "Dst",
  "s.kp": "Gesch. Kp",
  "s.aurora_max": "Aurora max",
  "s.speed_ahead": "Snelheid (verwacht)",
  "s.density_ahead": "Dichtheid (verwacht)",
  "img.sun": "Zon",
  "img.coronagraph": "Coronagraaf",
  "img.enlil": "ENLIL-model",
  "img.ovation": "Poollichtovaal (OVATION)",
  "col.name": "Naam",
  "col.score": "Score",
  "col.probability": "Kans",
  "col.daylight": "Duisternis",
  "col.visibility": "Heldere lucht",
  "col.temp": "Temp",
  "col.feels": "Gevoel",
  "col.wind": "Wind",
  "col.rain": "Regen",
  "stat.min": "Min",
  "stat.avg": "Gem.",
  "stat.max": "Max",
  "stat.last": "Laatst",
  "hist.range": "Laatste {range}",
  "hist.window": "{from} tot {to} UTC",
  "hist.since": "Geschiedenis bewaard sinds {date}",
  "dash.window": "Afgelopen 3 dagen en 3 dagen vooruit, {from} tot {to} UTC",
  "dash.best": "Beste plek nu: {name} ({score})",
  "dash.none": "Nu geen goede plek",
  "cams.sort": "Sorteer op",
  "cams.source": "Eigenaar camera",
  "cams.unavailable": "Beeld niet beschikbaar",
  "map.legend": "Kans op poollicht",
  "map.night": "Nachtzijde",
  "status.loading": "Laden…",
  "status.demo": "Demogegevens — geen echte metingen",
  "status.updated": "Bijgewerkt {time}",
  "status.errors": "{count} gegevensbron(nen) werken niet: {list}",
  "status.nodata": "Nog geen gegevens",
  "footer.data": "Gegevens: NOAA SWPC, NASA SDO, SOHO, Open-Meteo, eigenaren van de camera's",
  "nav.guide": "Gids",
  "guide.credit": "Gids door toxyl, uit het oorspronkelijke aurora-junkies.net-project.",
  "storm.title": "Stormniveau uit Bz, Dst, Kp, snelheid, Bt, druk en hemisferisch vermogen (score {score})",
  "storm.0": "Rustig",
  "storm.1": "Actief",
  "storm.2": "Stormwacht",
  "storm.3": "G1-storm",
  "storm.4": "G2-storm",
  "storm.5": "G3-storm",
  "storm.6": "G4-storm",
  "storm.7": "G5-storm",
  "lang": "Taal",
};

const fy: Messages = {
  "nav.dashboard": "Dashboard",
  "nav.history": "Skiednis",
  "nav.map": "Kaart",
  "nav.webcams": "Webcams",
  "nav.locations": "Plakken",
  "s.bt": "Bt",
  "s.bz": "Bz",
  "s.speed": "Faasje",
  "s.density": "Tichtens",
  "s.pressure": "Dyn. druk",
  "s.xray": "Röntgenflux",
  "s.hpi_north": "HPI noard",
  "s.hpi_south": "HPI súd",
  "s.dst": "Dst",
  "s.kp": "Rûs. Kp",
  "s.aurora_max": "Noarderljocht max",
  "s.speed_ahead": "Faasje (ferwachte)",
  "s.density_ahead": "Tichtens (ferwachte)",
  "img.sun": "Sinne",
  "img.coronagraph": "Koronagraaf",
  "img.enlil": "ENLIL-model",
  "img.ovation": "Noarderljochtovaal (OVATION)",
  "col.name": "Namme",
  "col.score": "Skoare",
  "col.probability": "Kâns",
  "col.daylight": "Tsjusterens",
  "col.visibility": "Helder loft",
  "col.temp": "Temp",
  "col.feels": "Fielt as",
  "col.wind": "Wyn",
  "col.rain": "Rein",
  "stat.min": "Min",
  "stat.avg": "Gem.",
  "stat.max": "Max",
  "stat.last": "Lêste",
  "hist.range": "Lêste {range}",
  "hist.window": "{from} oant {to} UTC",
  "hist.since": "Skiednis bewarre sûnt {date}",
  "dash.window": "Ôfrûne 3 dagen en 3 dagen foarút, {from} oant {to} UTC",
  "dash.best": "Bêste plak no: {name} ({score})",
  "dash.none": "No gjin goed plak",
  "cams.sort": "Sortearje op",
  "cams.source": "Eigner kamera",
  "cams.unavailable": "Byld net beskikber",
  "map.legend": "Kâns op noarderljocht",
  "map.night": "Nachtkant",
  "status.loading": "Lade…",
  "status.demo": "Demogegevens — gjin echte mjittingen",
  "status.updated": "Bywurke {time}",
  "status.errors": "{count} gegevensboarne(n) wurkje net: {list}",
  "status.nodata": "Noch gjin gegevens",
  "footer.data": "Gegevens: NOAA SWPC, NASA SDO, SOHO, Open-Meteo, eigners fan de kamera's",
  "nav.guide": "Gids",
  "guide.credit": "Gids fan toxyl, út it oarspronklike aurora-junkies.net-projekt.",
  "storm.title": "Stoarmnivo út Bz, Dst, Kp, faasje, Bt, druk en hemisfearysk fermogen (skoare {score})",
  "storm.0": "Rêstich",
  "storm.1": "Aktyf",
  "storm.2": "Stoarmwacht",
  "storm.3": "G1-stoarm",
  "storm.4": "G2-stoarm",
  "storm.5": "G3-stoarm",
  "storm.6": "G4-stoarm",
  "storm.7": "G5-stoarm",
  "lang": "Taal",
};

export const MESSAGES = { en: en as Messages, nl, fy };
export type Lang = keyof typeof MESSAGES;
export const LANGS: { code: Lang; label: string }[] = [
  { code: "en", label: "English" },
  { code: "nl", label: "Nederlands" },
  { code: "fy", label: "Frysk" },
];

export function translate(lang: Lang, key: Key, vars?: Record<string, string | number>): string {
  let s = MESSAGES[lang][key] ?? MESSAGES.en[key] ?? key;
  for (const [k, v] of Object.entries(vars ?? {})) s = s.replaceAll(`{${k}}`, String(v));
  return s;
}

export function pickLang(saved: string | null, browser: readonly string[]): Lang {
  if (saved && saved in MESSAGES) return saved as Lang;
  for (const b of browser) {
    const c = b.toLowerCase().split("-")[0];
    if (c in MESSAGES) return c as Lang;
  }
  return "en";
}

function savedLang(): string | null {
  try {
    return localStorage.getItem("lang");
  } catch {
    return null;
  }
}

type Ctx = { lang: Lang; setLang: (l: Lang) => void; t: (k: Key, v?: Record<string, string | number>) => string };
const I18n = createContext<Ctx>({ lang: "en", setLang: () => {}, t: (k, v) => translate("en", k, v) });

export function I18nProvider({ children }: { children: ReactNode }) {
  const [lang, set] = useState<Lang>(() => pickLang(savedLang(), typeof navigator === "undefined" ? [] : navigator.languages));
  const setLang = (l: Lang) => {
    set(l);
    try {
      localStorage.setItem("lang", l);
    } catch {
      /* private mode */
    }
    document.documentElement.lang = l;
  };
  return <I18n.Provider value={{ lang, setLang, t: (k, v) => translate(lang, k, v) }}>{children}</I18n.Provider>;
}

export const useI18n = () => useContext(I18n);
