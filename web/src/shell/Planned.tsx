import { Callout, EmptyState } from "../ds/index.ts";
import { hrefFor, type Route } from "../router.ts";
import { PageHead } from "./PageHead.tsx";

const COPY: Partial<
  Record<Route, { title: string; text: string; icon: string }>
> = {
  statistics: {
    title: "Statistics",
    icon: "chart-column",
    text: "Long-term volume, speed and article health charts arrive with the statistics screen.",
  },
  activity: {
    title: "Activity log",
    icon: "scroll-text",
    text: "A chronological log of what gonzbd did and why arrives with the activity screen.",
  },
  "settings-users": {
    title: "Users",
    icon: "users",
    text: "Managing several users and their sign-in options arrives with the users screen.",
  },
  "settings-webhooks": {
    title: "Webhooks",
    icon: "webhook",
    text: "Outgoing notifications on job events arrive with the webhooks screen.",
  },
  customize: {
    title: "Customize dashboard",
    icon: "layers",
    text: "Choosing and ordering dashboard panels arrives with the customize screen.",
  },
};

/** Stand-in for design screens whose data does not exist in the backend yet. */
export function Planned({ route }: { route: Route }) {
  const c = COPY[route] ?? {
    title: route,
    icon: "construction",
    text: "This screen is not built yet.",
  };
  return (
    <>
      <PageHead eyebrow="Planned" title={c.title} />
      <div className="az-card gz-empty-frame">
        <EmptyState
          icon={c.icon}
          title="Not available yet"
          description={c.text}
          action={<a href={hrefFor("dashboard")}>Back to the dashboard</a>}
        />
      </div>
      <Callout kind="note" title="Nothing is lost">
        Everything gonzbd does today is reachable from the other screens in the
        sidebar.
      </Callout>
    </>
  );
}
