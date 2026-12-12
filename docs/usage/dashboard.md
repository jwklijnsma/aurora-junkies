# What the numbers mean

Charts on the dashboard show three days back and three days ahead. A vertical line marks now.

| Value | Unit | Source | What to look for |
| --- | --- | --- | --- |
| Bt | nT | NOAA SWPC real-time solar wind (DSCOVR/ACE at L1, about 30–60 minutes upstream of Earth) | Total interplanetary magnetic field strength. Higher is better. Above 10 is good, above 15 is strong. |
| Bz | nT | Same as Bt | North–south component of the IMF in GSM. Only the negative (southward) part matters. Below -3 helps, below -8 is good, below -12 is strong. Sustained southward Bz matters more than short dips. |
| Speed | km/s | Same as Bt | Solar wind speed. 450+ helps, 550+ is good, 700+ is strong. |
| Density | p/cm³ | Same as Bt | 5+ helps, 10+ is good, 20+ is strong. |
| Dyn. pressure | nPa | Computed from density and speed | Watch for sudden jumps. They mark shock arrivals. |
| X-ray flux | log10 W/m² and flare class (B, C, M, X) | GOES 0.1–0.8 nm | Says nothing directly about aurora. Big M and X flares can come with CMEs that arrive 1–3 days later. |
| HPI North / South | GW | OVATION model | Hemispheric power index. 30+ is fair, 50+ is good, 80+ is strong. |
| Dst | nT | Kyoto, hourly | Ring current index. Goes negative in storms: -30, -50 and -100 are the reference depths. |
| Est. Kp | 0–9 | NOAA estimated planetary K index, per minute | 5 is a G1 storm, 9 is G5. |
| Aurora max | % | OVATION model | Highest OVATION probability in the northern hemisphere. |
| Speed / Density (ahead) | km/s, p/cm³ | WSA-ENLIL model at Earth, dashed line | A model, not a measurement. Arrival times are often off by hours. |
| Probability (per place) | % | OVATION grid value nearest the place (1°) | The main number for a specific spot. |
| Darkness | 0–100 | Sun position, computed locally | 100 when the sun is below -12° (nautical twilight), 0 from sunrise. |
| Clear sky | 0–100 | MET Norway or Open-Meteo | 100 minus cloud cover and haze (haze from visibility, Open-Meteo only). |
| Storm level | Quiet … G5 | Computed from the values above | See [Storm alerts](../getting-started/configuration.md#storm-alerts). |
| Score | 0–100 | Probability × darkness × clear sky | One number to sort places and webcams by. |

Colours are the same everywhere: blue is quiet, green is good, yellow is strong, red is extreme. They always mean "how good is this for aurora", not "how large is this value". A red Bz is therefore very southward, which is a good thing.

## The pages

- **Dashboard**: every chart, the Sun and coronagraph images, the ENLIL model, the current values, the aurora oval and the ten best webcams right now.
- **History**: the same series over 24 hours up to 90 days, with min/avg/max. NOAA publishes about a day of real-time solar wind and a week of X-rays, Kp and Dst; anything older is history this install has kept itself.
- **Map**: the OVATION oval on a map with the night side shaded, every location (coloured by score) and every webcam.
- **Webcams**: every camera, sortable by score, probability, clear sky or temperature. The arrow links to the camera owner's site.
- **Locations**: every place in a table, sortable by any column.
- **Guide**: toxyl's guide from flare to northern lights: what to watch on each chart, and when (English and German).
