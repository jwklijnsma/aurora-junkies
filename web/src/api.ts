import { useEffect, useState } from "react";

export async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const r = await fetch(path, { signal, headers: { Accept: "application/json" } });
  if (!r.ok) {
    let msg = `HTTP ${r.status}`;
    try {
      msg = (await r.json()).error ?? msg;
    } catch {
      /* not json */
    }
    throw new Error(msg);
  }
  return r.json() as Promise<T>;
}

/** Fetch path now and every `every` seconds; keeps the last good data on errors. */
export function usePoll<T>(path: string | null, every: number): { data: T | null; error: string | null; tick: number } {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [tick, setTick] = useState(0);
  useEffect(() => {
    if (!path) return;
    let ctl = new AbortController();
    const load = () => {
      ctl.abort();
      ctl = new AbortController();
      getJSON<T>(path, ctl.signal)
        .then((d) => {
          setData(d);
          setError(null);
          setTick((t) => t + 1);
        })
        .catch((e: Error) => {
          if (e.name !== "AbortError") setError(e.message);
        });
    };
    load();
    const id = window.setInterval(load, every * 1000);
    return () => {
      window.clearInterval(id);
      ctl.abort();
    };
  }, [path, every]);
  return { data, error, tick };
}

/** Image URL that changes every `minutes`, so the browser reloads it. */
export function fresh(url: string, minutes = 2): string {
  const slot = Math.floor(Date.now() / (minutes * 60000));
  return `${url}${url.includes("?") ? "&" : "?"}t=${slot}`;
}
