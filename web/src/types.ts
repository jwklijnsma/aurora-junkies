export type Pair = [number, number]; // unix seconds, value

export interface Stats {
  min: number;
  avg: number;
  max: number;
  last: number;
  count: number;
}

export interface SeriesResponse {
  range: string;
  from: number;
  now: number;
  to: number;
  series: Record<string, { points: Pair[]; stats: Stats }>;
  forecast: Record<string, { points: Pair[] }>;
}

export interface NowResponse {
  time: string;
  values: Record<string, { t: number; v: number }>;
  ovation?: { observed: string; forecast: string; north_max: number; south_max: number };
  best_location?: Rated;
  storm?: { level: number; name: string; score: number; since: string; last_alert: string };
}

export interface Weather {
  cloud_cover: number;
  temp: number;
  feels_like: number;
  wind: number;
  rain: number;
  fog?: number;
  source?: string;
  at: number;
}

export interface Rated {
  id: string;
  name: string;
  country: string;
  lat: number;
  lon: number;
  probability: number;
  daylight: number;
  visibility: number | null;
  score: number;
  weather?: Weather;
}

export interface Webcam extends Rated {
  source: string;
  allsky: boolean;
  image: string;
  available: boolean;
}

export interface OvationResponse {
  observed: string;
  forecast: string;
  north_max: number;
  south_max: number;
  cells: [number, number, number][];
}

export interface Info {
  name: string;
  version: string;
  refresh: number;
  status: {
    last_space_weather: string | null;
    last_weather: string | null;
    ovation_observed: string | null;
    history_from: string | null;
    errors: Record<string, string>;
    demo: boolean;
  };
  images: { ID: string; Name: string }[];
}
