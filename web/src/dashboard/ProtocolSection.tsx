import type { ReactNode } from "react";
import { Icon } from "../ds/index.ts";
import { t, type PlainKey } from "../i18n/index.ts";
import { sourcesHref, type SourcesTab } from "../router.ts";
import type { SectionDef } from "./sections.ts";

const PAGE_TITLE: Record<SourcesTab, PlainKey> = {
  usenet: "app.route.usenet",
  bittorrent: "app.route.bittorrent",
  debrid: "app.route.debrid",
  "remote-sources": "app.route.remoteSources",
  "web-sites": "app.route.webSites",
};

/**
 * One protocol of the dashboard (GONZBD-281): a heading that links to the page of the protocol, and
 * its cards below. A section of two protocols (web and remote files) also links to the second page.
 */
export function ProtocolSection({
  def,
  routes,
  children,
}: {
  def: SectionDef;
  /** The pages of the protocols of the section that are in use; the first is the heading's link. */
  routes: SourcesTab[];
  children: ReactNode;
}) {
  const id = `dash-section-${def.id}`;
  return (
    <section
      className="gz-protosection"
      aria-labelledby={id}
      data-section={def.id}
    >
      <div className="gz-protosection__head">
        <h2 id={id} className="gz-protosection__title">
          <Icon name={def.icon} size={16} />
          <a href={sourcesHref(routes[0]!)}>{t(def.title)}</a>
        </h2>
        {routes.length > 1 &&
          routes.map((r) => {
            const key = PAGE_TITLE[r];
            return key ? (
              <a
                key={r}
                href={sourcesHref(r)}
                className="gz-protosection__link"
              >
                {t(key)}
              </a>
            ) : null;
          })}
      </div>
      {children}
    </section>
  );
}
