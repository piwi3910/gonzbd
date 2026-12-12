import { hrefFor } from "../router.ts";
import { ApiKeysSection } from "./ApiKeysSection.tsx";
import { BackupSection } from "./BackupSection.tsx";
import { CategoriesSection } from "./CategoriesSection.tsx";
import { DownloadsSection } from "./DownloadsSection.tsx";
import { ImportSection } from "./ImportSection.tsx";
import { NotificationsSection } from "./NotificationsSection.tsx";
import { Section } from "./shared.tsx";
import { StorageSection } from "./StorageSection.tsx";
import "./settings.css";

const SECTIONS = [
  { id: "storage", label: "Storage" },
  { id: "categories", label: "Categories" },
  { id: "scheduling", label: "Scheduling" },
  { id: "downloads", label: "Downloads" },
  { id: "servers", label: "Servers" },
  { id: "api-keys", label: "API keys" },
  { id: "notifications", label: "Notifications" },
  { id: "import", label: "Import" },
  { id: "backup", label: "Backup" },
];

/** Moves to a section without changing the hash route. */
function jump(id: string) {
  const el = document.getElementById(id);
  el?.scrollIntoView?.({ block: "start" });
  el?.querySelector<HTMLElement>("h2, h3")?.focus();
}

export function Settings() {
  return (
    <>
      <div className="page-head">
        <h1>Settings</h1>
      </div>
      <nav aria-label="Settings sections" className="settings-nav">
        <ul>
          {SECTIONS.map((s) => (
            <li key={s.id}>
              <button type="button" onClick={() => jump(s.id)}>
                {s.label}
              </button>
            </li>
          ))}
        </ul>
      </nav>
      <StorageSection />
      <CategoriesSection />
      <Section id="scheduling" title="Scheduling">
        <p>
          Rules that pause downloads, limit the speed or pause post-processing
          by time of day are managed on the{" "}
          <a href={hrefFor("scheduler")}>Scheduler</a> page.
        </p>
      </Section>
      <DownloadsSection />
      <Section id="servers" title="Servers and credentials">
        <p>
          Provider host names, logins and connection limits are managed on the{" "}
          <a href={hrefFor("servers")}>Servers</a> page. Passwords are hidden
          there and only sent when you change them.
        </p>
      </Section>
      <ApiKeysSection />
      <NotificationsSection />
      <ImportSection />
      <BackupSection />
    </>
  );
}
