import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
// Styles first so the shell's own CSS (imported with App) comes after them.
import "./ds/ds.css";
import "./styles.css";
import App from "./App.tsx";
import "./mobile/touch.css";
import { listenForInstallPrompt } from "./pwa/install.ts";
import { registerServiceWorker } from "./pwa/update.ts";
import { LanguageBoundary } from "./i18n/Boundary.tsx";
import { initLanguage } from "./i18n/index.ts";
import { applyStoredTheme } from "./theme.ts";

applyStoredTheme();
// The install prompt can fire before Settings is open, so listen from the start.
listenForInstallPrompt();
// The built app caches its shell and offers updates; the dev server does not.
if (import.meta.env.PROD) void registerServiceWorker();

// The catalogue of the remembered language is in before the first draw, so the
// page never opens in English and then switches.
void initLanguage().then(() => {
  createRoot(document.getElementById("root")!).render(
    <StrictMode>
      <LanguageBoundary>
        <App />
      </LanguageBoundary>
    </StrictMode>,
  );
});
