import "@fontsource-variable/figtree/wght.css";
import "@fontsource-variable/schibsted-grotesk/wght.css";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { connect } from "./store";
import "./style.css";

connect();
createRoot(document.getElementById("root")!).render(<App />);
