/** Sub-solar point (lat, lon in degrees) for a time; accurate to ~1°, plenty for a map. */
export function subsolar(date: Date): [number, number] {
  const d = date.getTime() / 86400000 + 2440587.5 - 2451545;
  const g = ((357.529 + 0.98560028 * d) * Math.PI) / 180;
  const q = 280.459 + 0.98564736 * d;
  const lam = ((q + 1.915 * Math.sin(g) + 0.02 * Math.sin(2 * g)) * Math.PI) / 180;
  const e = ((23.439 - 0.00000036 * d) * Math.PI) / 180;
  const decl = Math.asin(Math.sin(e) * Math.sin(lam));
  const ra = Math.atan2(Math.cos(e) * Math.sin(lam), Math.cos(lam));
  const wrap = (a: number) => ((((a + 180) % 360) + 360) % 360) - 180;
  const eqt = wrap(q - (ra * 180) / Math.PI); // equation of time, in degrees
  const utcH = date.getUTCHours() + date.getUTCMinutes() / 60 + date.getUTCSeconds() / 3600;
  const lon = wrap(-15 * (utcH - 12) - eqt);
  return [(decl * 180) / Math.PI, lon];
}

/** Polygon covering the night side of the Earth. */
export function nightPolygon(date: Date): [number, number][] {
  const [dec, slon] = subsolar(date);
  const tanD = Math.tan((dec * Math.PI) / 180) || 1e-6;
  const pts: [number, number][] = [];
  for (let lon = -180; lon <= 180; lon += 2) {
    const ha = ((lon - slon) * Math.PI) / 180;
    pts.push([(Math.atan(-Math.cos(ha) / tanD) * 180) / Math.PI, lon]);
  }
  const pole = dec > 0 ? -90 : 90; // the dark pole
  return [[pole, -180], ...pts, [pole, 180]];
}
