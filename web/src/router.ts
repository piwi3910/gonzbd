import { useEffect, useState } from "react";

// A hash router is enough for four views and works under any base path
// without server support for deep links.

export type Route =
  "queue" | "add" | "history" | "servers" | "diagnostics" | "settings";

export const ROUTES: { route: Route; label: string }[] = [
  { route: "queue", label: "Queue" },
  { route: "add", label: "Add" },
  { route: "history", label: "History" },
  { route: "servers", label: "Servers" },
  { route: "diagnostics", label: "Diagnostics" },
  { route: "settings", label: "Settings" },
];

export function parseHash(hash: string): Route {
  const name = hash.replace(/^#\/?/, "").split(/[/?]/)[0];
  return ROUTES.find((r) => r.route === name)?.route ?? "queue";
}

export const hrefFor = (r: Route) => `#/${r}`;

export function useRoute(): Route {
  const [route, setRoute] = useState<Route>(() =>
    parseHash(window.location.hash),
  );
  useEffect(() => {
    const on = () => setRoute(parseHash(window.location.hash));
    window.addEventListener("hashchange", on);
    return () => window.removeEventListener("hashchange", on);
  }, []);
  return route;
}
