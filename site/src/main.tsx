import { createRoot, hydrateRoot } from "react-dom/client";
import { App } from "./App";
import "./style.css";
import "./scene.css";

const root = document.getElementById("root")!;
// The built page has its HTML already. The dev server starts with an empty page.
if (root.firstElementChild) hydrateRoot(root, <App />);
else createRoot(root).render(<App />);
