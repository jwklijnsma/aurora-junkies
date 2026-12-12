import { marked } from "marked";
import { useMemo, useState } from "react";
import de from "../guide/de.json";
import en from "../guide/en.json";
import { useI18n } from "../i18n";

interface Column {
  type: "text" | "image";
  markdown?: string;
  src?: string;
  alt?: string;
  caption?: string;
}
interface Guide {
  lang: string;
  title: string;
  subtitle?: string;
  sections: { id: string; title: string; blocks: { columns: Column[] }[] }[];
}

const GUIDES: Record<string, Guide> = { en: en as Guide, de: de as Guide };

/** Markdown to HTML; links open in a new tab. The guide text is part of this repo. */
export function renderMarkdown(md: string): string {
  const html = marked.parse(md, { async: false, gfm: true, breaks: false }) as string;
  return html.replaceAll("<a href=", '<a target="_blank" rel="noreferrer" href=');
}

export function Guide() {
  const { t, lang } = useI18n();
  const [gl, setGl] = useState<string>(lang === "fy" || lang === "nl" ? "en" : lang in GUIDES ? lang : "en");
  const g = GUIDES[gl];
  const html = useMemo(
    () => g.sections.map((s) => s.blocks.map((b) => b.columns.map((c) => (c.type === "text" ? renderMarkdown(c.markdown ?? "") : "")))),
    [g],
  );
  return (
    <div className="guide">
      <aside className="guide-toc">
        <div className="toolbar">
          {Object.keys(GUIDES).map((k) => (
            <button key={k} className={k === gl ? "on" : ""} onClick={() => setGl(k)}>
              {k.toUpperCase()}
            </button>
          ))}
        </div>
        <nav>
          {g.sections.map((s) => (
            <a key={s.id} href={`#guide/${s.id}`} onClick={(e) => {
              e.preventDefault();
              document.getElementById(`g-${s.id}`)?.scrollIntoView({ behavior: "smooth" });
            }}>
              {s.title}
            </a>
          ))}
        </nav>
        <p className="muted guide-credit">{t("guide.credit")}</p>
      </aside>
      <article className="guide-body">
        <h1>{g.title}</h1>
        {g.subtitle && <p className="guide-sub">{g.subtitle}</p>}
        {g.sections.map((s, si) => (
          <section key={s.id} id={`g-${s.id}`}>
            <h2>{s.title}</h2>
            {s.blocks.map((b, bi) => (
              <div key={bi} className={`guide-block cols-${b.columns.length}`}>
                {b.columns.map((c, ci) =>
                  c.type === "image" ? (
                    <figure key={ci}>
                      <img src={c.src} alt={c.alt ?? ""} loading="lazy" />
                      {c.caption && <figcaption>{c.caption}</figcaption>}
                    </figure>
                  ) : (
                    <div key={ci} className="prose" dangerouslySetInnerHTML={{ __html: html[si][bi][ci] }} />
                  ),
                )}
              </div>
            ))}
          </section>
        ))}
      </article>
    </div>
  );
}
