import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
// Styles first so the shell's own CSS (imported with App) comes after them.
import "./ds/ds.css";
import "./styles.css";
import App from "./App.tsx";
import { listenForInstallPrompt } from "./pwa/install.ts";
import { registerServiceWorker } from "./pwa/update.ts";
import { applyStoredTheme } from "./theme.ts";

applyStoredTheme();
// The install prompt can fire before Settings is open, so listen from the start.
listenForInstallPrompt();
// The built app caches its shell and offers updates; the dev server does not.
if (import.meta.env.PROD) void registerServiceWorker();

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
