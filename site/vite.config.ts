import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The addresses are relative, so the page works in any folder of a host.
export default defineConfig({ base: "./", plugins: [react()] });
