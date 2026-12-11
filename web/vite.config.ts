import react from "@vitejs/plugin-react";
import { writeFileSync } from "node:fs";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [
    react(),
    {
      // O build apaga a pasta dist inteira; o .gitkeep volta para o Go compilar mesmo sem a interface
      name: "manter-gitkeep",
      closeBundle() {
        writeFileSync("dist/.gitkeep", "");
      },
    },
  ],
  // No npm run dev, a API vem do atalho rodando no Docker (compose)
  server: { proxy: { "/api": "http://127.0.0.1:8092" } },
});
