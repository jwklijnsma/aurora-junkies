import { describe, expect, it } from "vitest";
import { yLabels, yRange } from "./components/Chart";
import { nightPolygon, subsolar } from "./geo";
import { LANGS, MESSAGES, pickLang, translate } from "./i18n";
import { colour, flareClass, intensity, SERIES, stormColour } from "./series";
import { renderMarkdown } from "./pages/Guide";
import type { Rated } from "./types";
import { parseRoute, sortRated } from "./util";

const codes = LANGS.map((l) => l.code);
const enKeys = Object.keys(MESSAGES.en).sort();

describe("translations", () => {
  it.each(codes)("%s has every key", (c) => {
    expect(Object.keys(MESSAGES[c]).sort()).toEqual(enKeys);
  });
  it.each(codes)("%s keeps the placeholders", (c) => {
    for (const k of enKeys) {
      const ph = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort();
      expect(ph(MESSAGES[c][k as keyof typeof MESSAGES.en]), `${c} ${k}`).toEqual(ph(MESSAGES.en[k as keyof typeof MESSAGES.en]));
    }
  });
  it("fills placeholders and picks a language", () => {
    expect(translate("fy", "hist.range", { range: "7d" })).toBe("Lêste 7d");
    expect(pickLang(null, ["nl-NL", "en"])).toBe("nl");
    expect(pickLang("fy", ["en"])).toBe("fy");
    expect(pickLang("xx", ["de"])).toBe("en");
  });
});

describe("series colours", () => {
  it("rates values for aurora", () => {
    expect(intensity(SERIES.bz, 5)).toBeLessThan(1); // northward Bz: quiet
    expect(intensity(SERIES.bz, -10)).toBeGreaterThan(2); // southward: strong
    expect(intensity(SERIES.speed, 800)).toBe(3);
    expect(colour(SERIES.kp, 0)).toMatch(/^rgba\(62,110,230/);
    expect(colour(SERIES.kp, 9)).toMatch(/^rgba\(235,64,64/);
  });
  it("names flare classes", () => {
    expect(flareClass(-6)).toBe("C1.0");
    expect(flareClass(Math.log10(5e-5))).toBe("M5.0");
    expect(flareClass(-3.5)).toMatch(/^X/);
  });
});

describe("chart axes", () => {
  it("widens the range to fit the data", () => {
    const [lo, hi] = yRange(SERIES.speed, [[0, 250], [1, 900]]);
    expect(lo).toBeLessThan(250);
    expect(hi).toBeGreaterThan(900);
  });
  it("labels the levels in range", () => {
    expect(yLabels(SERIES.kp, 0, 9).map((l) => l.label)).toEqual(["G1", "G2", "G3", "G4", "G5"]);
    expect(yLabels(SERIES.bz, -15, 15).some((l) => l.v === 0)).toBe(true);
  });
});

describe("day and night", () => {
  it("puts the sun overhead near Greenwich at noon UTC on the equinox", () => {
    const [lat, lon] = subsolar(new Date(Date.UTC(2026, 2, 20, 12, 7)));
    expect(Math.abs(lat)).toBeLessThan(1);
    expect(Math.abs(lon)).toBeLessThan(2);
  });
  it("darkens the north pole in December", () => {
    const poly = nightPolygon(new Date(Date.UTC(2026, 11, 21, 12)));
    expect(poly[0][0]).toBe(90);
  });
});

describe("routing and sorting", () => {
  it("parses routes", () => {
    expect(parseRoute("#history")).toBe("history");
    expect(parseRoute("#/map?x=1")).toBe("map");
    expect(parseRoute("#nope")).toBe("dashboard");
    expect(parseRoute("")).toBe("dashboard");
  });
  const base = { country: "NO", lat: 0, lon: 0, daylight: 0 };
  const rows: Rated[] = [
    { ...base, id: "a", name: "Alta", probability: 10, visibility: 50, score: 5, weather: { cloud_cover: 50, temp: -3, feels_like: -5, wind: 2, rain: 0, at: 0 } },
    { ...base, id: "b", name: "bodø", probability: 30, visibility: null, score: 30 },
    { ...base, id: "c", name: "Kiruna", probability: 20, visibility: 90, score: 18, weather: { cloud_cover: 10, temp: -20, feels_like: -25, wind: 1, rain: 0, at: 0 } },
  ];
  it("sorts and keeps missing values last", () => {
    expect(sortRated(rows, "score", true).map((r) => r.id)).toEqual(["b", "c", "a"]);
    expect(sortRated(rows, "visibility", true).map((r) => r.id)).toEqual(["c", "a", "b"]);
    expect(sortRated(rows, "temp", false).map((r) => r.id)).toEqual(["c", "a", "b"]);
    expect(sortRated(rows, "name", false).map((r) => r.id)).toEqual(["a", "b", "c"]);
  });
});

describe("guide and storm", () => {
  it("renders guide markdown with links in a new tab", () => {
    const html = renderMarkdown("**Bz** see [NOAA](https://www.swpc.noaa.gov)");
    expect(html).toContain("<strong>Bz</strong>");
    expect(html).toContain('target="_blank"');
  });
  it("colours storm levels from blue to red", () => {
    expect(stormColour(0)).toMatch(/^rgba\(62,110,230/);
    expect(stormColour(7)).toMatch(/^rgba\(235,64,64/);
  });
});
