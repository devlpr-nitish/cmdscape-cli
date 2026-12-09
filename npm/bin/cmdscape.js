#!/usr/bin/env node
const { spawn } = require("node:child_process");
const path = require("node:path");
const fs = require("node:fs");

const exe = process.platform === "win32" ? "cmdscape.exe" : "cmdscape";
const binary = path.join(__dirname, "..", "vendor", exe);

if (!fs.existsSync(binary)) {
  console.error(
    "cmdscape: binary not found. Reinstall the package (npm install -g cmdscape)."
  );
  process.exit(1);
}

const child = spawn(binary, process.argv.slice(2), { stdio: "inherit" });

child.on("error", (err) => {
  console.error(`cmdscape: ${err.message}`);
  process.exit(1);
});

child.on("exit", (code, signal) => {
  if (signal) {
    process.kill(process.pid, signal);
    return;
  }
  process.exit(code === null ? 1 : code);
});
