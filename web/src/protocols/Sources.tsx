import { useRef, type KeyboardEvent } from "react";
import { t } from "../i18n/index.ts";
import {
  isSourcesTab,
  navigate,
  SOURCE_TAB_LABEL,
  SOURCE_TABS,
  type SourcesTab,
} from "../router.ts";
import {
  BitTorrentPage,
  DebridPage,
  RemoteSourcesPage,
  UsenetPage,
  WebSitesPage,
} from "./ProtocolPages.tsx";
import { NotSetUp, useProtocolSetup } from "./setup.tsx";

const PAGES: Record<SourcesTab, () => React.JSX.Element> = {
  usenet: UsenetPage,
  bittorrent: BitTorrentPage,
  debrid: DebridPage,
  "remote-sources": RemoteSourcesPage,
  "web-sites": WebSitesPage,
};

const tabId = (tab: SourcesTab) => `sources-tab-${tab}`;
const panelId = (tab: SourcesTab) => `sources-panel-${tab}`;

/**
 * The Sources page (GONZBD-288): one tab per protocol, in a fixed order, each holding the page the
 * protocol had before. An address without a tab opens the first protocol that is set up, Usenet when
 * none is. A protocol that is not set up carries its mark on the tab.
 */
export function Sources({ param }: { param: string }) {
  const setup = useProtocolSetup();
  const first = SOURCE_TABS.find((p) => setup[p] === true) ?? "usenet";
  const active: SourcesTab = isSourcesTab(param) ? param : first;
  const list = useRef<HTMLDivElement>(null);

  const open = (tab: SourcesTab, focus = false) => {
    navigate("sources", tab);
    if (focus)
      list.current?.querySelector<HTMLElement>(`#${tabId(tab)}`)?.focus();
  };
  // Arrow keys move between the tabs and open the one reached; Home and End jump to the ends.
  const onKeyDown = (e: KeyboardEvent) => {
    // From the tab that has the focus: it is ahead of the address while keys come fast.
    const at = SOURCE_TABS.find(
      (x) => tabId(x) === (e.target as HTMLElement).id,
    );
    const i = SOURCE_TABS.indexOf(at ?? active);
    const to =
      e.key === "ArrowRight"
        ? SOURCE_TABS[(i + 1) % SOURCE_TABS.length]
        : e.key === "ArrowLeft"
          ? SOURCE_TABS[(i + SOURCE_TABS.length - 1) % SOURCE_TABS.length]
          : e.key === "Home"
            ? SOURCE_TABS[0]
            : e.key === "End"
              ? SOURCE_TABS[SOURCE_TABS.length - 1]
              : undefined;
    if (!to) return;
    e.preventDefault();
    open(to, true);
  };

  const Page = PAGES[active];
  return (
    <>
      <div
        ref={list}
        className="az-tabs gz-sources__tabs"
        role="tablist"
        aria-label={t("protocols.sources.aria")}
        onKeyDown={onKeyDown}
      >
        {SOURCE_TABS.map((tab) => (
          <button
            key={tab}
            id={tabId(tab)}
            type="button"
            role="tab"
            aria-selected={tab === active}
            aria-controls={panelId(tab)}
            tabIndex={tab === active ? 0 : -1}
            className={"az-tab" + (tab === active ? " az-tab--active" : "")}
            onClick={() => open(tab)}
          >
            {t(SOURCE_TAB_LABEL[tab])}
            {setup[tab] === false && <NotSetUp />}
          </button>
        ))}
      </div>
      <div
        id={panelId(active)}
        role="tabpanel"
        aria-labelledby={tabId(active)}
        className="gz-sources__panel"
      >
        <Page />
      </div>
    </>
  );
}
