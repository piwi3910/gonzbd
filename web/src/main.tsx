import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
// Styles first so the shell's own CSS (imported with App) comes after them.
import "./ds/ds.css";
import "./styles.css";
import App from "./App.tsx";
import { applyStoredTheme } from "./theme.ts";

applyStoredTheme();

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
