// Shim so the runner treats this as a JavaScript action: picks the prebuilt Go
// binary for the current OS/arch and runs it, passing stdio and exit code through.
const { spawnSync } = require("node:child_process");
const path = require("node:path");

const OS = { linux: "linux", darwin: "darwin", win32: "windows" };
const ARCH = { x64: "amd64", arm64: "arm64" };

const os = OS[process.platform];
const arch = ARCH[process.arch];
if (!os || !arch) {
  console.error(`::error::Unsupported platform ${process.platform}/${process.arch}`);
  process.exit(1);
}

const bin = path.join(__dirname, "bin", `enforce-label-${os}-${arch}${os === "windows" ? ".exe" : ""}`);
const result = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });

if (result.error) {
  console.error(`::error::Failed to run ${bin}: ${result.error.message}`);
  process.exit(1);
}
process.exit(result.status ?? 1);
