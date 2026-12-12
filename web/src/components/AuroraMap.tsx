import L from "leaflet";
import "leaflet/dist/leaflet.css";
import { useEffect, useRef } from "react";
import { nightPolygon } from "../geo";
import { pctColour } from "../series";
import type { OvationResponse, Rated, Webcam } from "../types";

interface Props {
  ovation: OvationResponse | null;
  locations?: Rated[];
  webcams?: Webcam[];
  interactive?: boolean;
  center?: [number, number];
  zoom?: number;
  labels?: { night: string };
}

export function AuroraMap({ ovation, locations, webcams, interactive = true, center = [64, 10], zoom = 3, labels }: Props) {
  const box = useRef<HTMLDivElement>(null);
  const map = useRef<L.Map | null>(null);
  const layer = useRef<L.LayerGroup | null>(null);

  useEffect(() => {
    if (!box.current) return;
    const m = L.map(box.current, {
      center, zoom, worldCopyJump: true, zoomControl: interactive, attributionControl: true,
      dragging: interactive, scrollWheelZoom: interactive, doubleClickZoom: interactive,
      boxZoom: interactive, keyboard: interactive, touchZoom: interactive, minZoom: 1,
      preferCanvas: true,
    });
    // Esri's dark grey canvas: free with attribution, no key (CARTO now wants one)
    L.tileLayer("https://server.arcgisonline.com/ArcGIS/rest/services/Canvas/World_Dark_Gray_Base/MapServer/tile/{z}/{y}/{x}", {
      maxZoom: 16,
      attribution: 'Tiles &copy; <a href="https://www.esri.com/">Esri</a> &mdash; Esri, HERE, Garmin, &copy; OpenStreetMap contributors',
    }).addTo(m);
    if (!interactive) m.fitBounds([[-60, -170], [82, 170]]); // the whole oval, both hemispheres
    layer.current = L.layerGroup().addTo(m);
    map.current = m;
    return () => {
      m.remove();
      map.current = null;
    };
    // the map is made once; data changes are drawn below
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const g = layer.current;
    if (!g) return;
    g.clearLayers();
    const r = L.canvas({ padding: 0.3 });
    L.polygon(nightPolygon(new Date()), {
      renderer: r, stroke: false, fillColor: "#000", fillOpacity: 0.35, interactive: false,
    }).addTo(g);
    for (const [lon, lat, v] of ovation?.cells ?? []) {
      if (v < 3) continue;
      L.rectangle([[lat - 0.5, lon - 0.5], [lat + 0.5, lon + 0.5]], {
        renderer: r, stroke: false, fillColor: pctColour(v), fillOpacity: Math.min(0.85, 0.15 + v / 60), interactive: false,
      }).addTo(g);
    }
    for (const l of locations ?? []) {
      L.circleMarker([l.lat, l.lon], { renderer: r, radius: 5, color: "#0b0f18", weight: 1, fillColor: pctColour(l.score * 2), fillOpacity: 1 })
        .bindTooltip(`${l.name} (${l.country}) · ${l.score.toFixed(1)}`)
        .addTo(g);
    }
    for (const c of webcams ?? []) {
      L.circleMarker([c.lat, c.lon], { renderer: r, radius: 4, color: "#e6ecf5", weight: 1.5, fillColor: "#7c6cf0", fillOpacity: 0.9 })
        .bindTooltip(`📷 ${c.name}`)
        .addTo(g);
    }
  }, [ovation, locations, webcams, labels]);

  return <div ref={box} className={interactive ? "map map-full" : "map map-mini"} />;
}
