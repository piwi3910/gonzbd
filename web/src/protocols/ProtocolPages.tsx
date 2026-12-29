import type { ReactNode } from "react";
import { Button, EmptyState } from "../ds/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";
import { navigate, type RouteKey } from "../router.ts";
import { Servers } from "../servers/Servers.tsx";
import { DebridRules } from "../settings/DebridRules.tsx";
import { DebridSection } from "../settings/DebridSection.tsx";
import { IndexersPane } from "../settings/IndexersPane.tsx";
import { RemoteSourcesSection } from "../settings/RemoteSourcesSection.tsx";
import { SeedingSection } from "../settings/SeedingSection.tsx";
import { TorrentNetworkSection } from "../settings/TorrentNetworkSection.tsx";
import {
  FailHopelessSection,
  PropagationSection,
} from "../settings/UsenetSections.tsx";
import { WebFilesSection } from "../settings/WebFilesSection.tsx";
import { PageHead } from "../shell/PageHead.tsx";
import { useToasts } from "../ui/toasts.tsx";
import { useProtocolSetup, type ProtocolRoute } from "./setup.tsx";

interface Kind {
  title: RouteKey;
  icon: string;
  sub: Extract<MessageKey, `protocols.sub.${string}`>;
  setup: Exclude<
    Extract<MessageKey, `protocols.setup.${string}`>,
    "protocols.setup.title"
  >;
}

const KINDS: Record<Exclude<ProtocolRoute, "usenet">, Kind> = {
  bittorrent: {
    title: "app.route.bittorrent",
    icon: "magnet",
    sub: "protocols.sub.bittorrent",
    setup: "protocols.setup.bittorrent",
  },
  debrid: {
    title: "app.route.debrid",
    icon: "cloud-download",
    sub: "protocols.sub.debrid",
    setup: "protocols.setup.debrid",
  },
  "remote-sources": {
    title: "app.route.remoteSources",
    icon: "folder-sync",
    sub: "protocols.sub.remoteSources",
    setup: "protocols.setup.remoteSources",
  },
  "web-sites": {
    title: "app.route.webSites",
    icon: "globe",
    sub: "protocols.sub.webSites",
    setup: "protocols.setup.webSites",
  },
};

/** What a page of a protocol that is not set up shows first: what the protocol is and what to do below. */
export function SetupPrompt({
  icon,
  protocol,
  description,
}: {
  icon: string;
  protocol: string;
  description: string;
}) {
  return (
    <section className="az-card gz-panel" data-testid="protocol-setup">
      <EmptyState
        icon={icon}
        title={t("protocols.setup.title", { protocol })}
        description={description}
      />
    </section>
  );
}

function ProtocolPage({
  kind,
  route,
  actions,
  children,
}: {
  kind: Kind;
  route: ProtocolRoute;
  actions?: ReactNode;
  children: (push: ReturnType<typeof useToasts>["push"]) => ReactNode;
}) {
  const own = useToasts();
  const setUp = useProtocolSetup()[route];
  return (
    <>
      <PageHead
        eyebrow={t("servers.page.eyebrow")}
        title={t(kind.title)}
        sub={t(kind.sub)}
        actions={actions}
      />
      {setUp === false && (
        <SetupPrompt
          icon={kind.icon}
          protocol={t(kind.title)}
          description={t(kind.setup)}
        />
      )}
      {children(own.push)}
      {own.node}
    </>
  );
}

/** Usenet: the servers and their tuning, the Newznab indexers, and what to do with articles that are gone or too new. */
export function UsenetPage() {
  const own = useToasts();
  return (
    <>
      <Servers>
        <IndexersPane push={own.push} type="newznab" />
        <FailHopelessSection push={own.push} />
        <PropagationSection push={own.push} />
      </Servers>
      {own.node}
    </>
  );
}

/** BitTorrent: where the traffic leaves from, seeding, and the Torznab indexers. */
export function BitTorrentPage() {
  return (
    <ProtocolPage
      kind={KINDS.bittorrent}
      route="bittorrent"
      actions={
        <Button
          variant="secondary"
          size="sm"
          icon="plug"
          onClick={() => navigate("settings", "integrations")}
        >
          {t("protocols.bittorrent.qbit")}
        </Button>
      }
    >
      {(push) => (
        <>
          <TorrentNetworkSection push={push} />
          <SeedingSection push={push} />
          <IndexersPane push={push} type="torznab" />
        </>
      )}
    </ProtocolPage>
  );
}

/** Debrid: the accounts. */
export function DebridPage() {
  return (
    <ProtocolPage kind={KINDS.debrid} route="debrid">
      {(push) => (
        <>
          <DebridSection push={push} />
          <DebridRules push={push} />
        </>
      )}
    </ProtocolPage>
  );
}

/** Remote sources: FTP, SFTP, WebDAV and S3 locations. */
export function RemoteSourcesPage() {
  return (
    <ProtocolPage kind={KINDS["remote-sources"]} route="remote-sources">
      {(push) => <RemoteSourcesSection push={push} />}
    </ProtocolPage>
  );
}

/** Web sites: how web files are downloaded, and the headers and cookie of each site. */
export function WebSitesPage() {
  return (
    <ProtocolPage kind={KINDS["web-sites"]} route="web-sites">
      {(push) => <WebFilesSection push={push} />}
    </ProtocolPage>
  );
}
