const fs = require("node:fs");
const path = require("node:path");
const https = require("node:https");
const { URL } = require("node:url");

const REPO = "devlpr-nitish/cmdscape-cli";
const pkg = require("./package.json");

const platformMap = { darwin: "darwin", linux: "linux", win32: "windows" };
const archMap = { x64: "amd64", arm64: "arm64" };

function fail(message) {
  console.error(`cmdscape: ${message}`);
  process.exit(1);
}

if (process.env.CMDSCAPE_SKIP_DOWNLOAD) {
  console.log("cmdscape: skipping binary download (CMDSCAPE_SKIP_DOWNLOAD set)");
  process.exit(0);
}

const os = platformMap[process.platform];
const arch = archMap[process.arch];
if (!os || !arch) {
  fail(`unsupported platform ${process.platform}/${process.arch}`);
}

const ext = os === "windows" ? ".exe" : "";
const base = `https://github.com/${REPO}/releases/download/v${pkg.version}`;
const candidates = [
  `${base}/cmdscape_${os}_${arch}${ext}`,
  `${base}/cmdscape_${os}_${arch}`,
];

const destination = path.join(__dirname, "vendor", `cmdscape${ext}`);

function download(url, redirects = 0) {
  return new Promise((resolve, reject) => {
    const req = https.get(
      url,
      { headers: { "User-Agent": "cmdscape-npm" } },
      (res) => {
        const status = res.statusCode || 0;
        if (status >= 300 && status < 400 && res.headers.location) {
          if (redirects >= 5) {
            res.resume();
            return reject(new Error("too many redirects"));
          }
          res.resume();
          const next = new URL(res.headers.location, url).toString();
          return download(next, redirects + 1).then(resolve, reject);
        }
        if (status !== 200) {
          res.resume();
          return reject(new Error(`HTTP ${status} for ${url}`));
        }
        resolve(res);
      }
    );
    req.on("error", reject);
    req.setTimeout(60000, () => req.destroy(new Error("download timed out")));
  });
}

(async () => {
  fs.mkdirSync(path.dirname(destination), { recursive: true });

  let lastError;
  for (const url of candidates) {
    try {
      const res = await download(url);
      await new Promise((resolve, reject) => {
        const out = fs.createWriteStream(destination);
        out.on("finish", resolve);
        out.on("error", reject);
        res.on("error", reject);
        res.pipe(out);
      });
      fs.chmodSync(destination, 0o755);
      console.log(`cmdscape: installed ${os}/${arch} binary`);
      return;
    } catch (err) {
      lastError = err;
    }
  }

  fail(
    `failed to download binary (${lastError && lastError.message}). ` +
      `Set CMDSCAPE_SKIP_DOWNLOAD=1 and use a system-installed cmdscape if needed.`
  );
})();
