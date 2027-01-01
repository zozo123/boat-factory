import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";
import * as esbuild from "esbuild";
import puppeteer from "puppeteer-core";

const root = path.dirname(fileURLToPath(import.meta.url));
const srcDir = path.join(root, "src");
const outDir = path.join(root, "svg");
fs.mkdirSync(outDir, { recursive: true });

const bundle = path.join(root, ".export-bundle.js");
await esbuild.build({
  stdin: {
    contents: 'import { exportToSvg } from "@excalidraw/excalidraw"; window.exportToSvg = exportToSvg;',
    resolveDir: root,
    sourcefile: "export-entry.js",
  },
  bundle: true,
  format: "esm",
  outfile: bundle,
  loader: { ".woff2": "file", ".woff": "file", ".ttf": "file" },
  logLevel: "error",
});

const pageHtml = `<!doctype html><html><body><script type="module" src="/.export-bundle.js"></script></body></html>`;
const server = http.createServer((req, res) => {
  if (req.url === "/.export-bundle.js") {
    res.writeHead(200, { "content-type": "text/javascript" });
    res.end(fs.readFileSync(bundle));
    return;
  }
  res.writeHead(200, { "content-type": "text/html" });
  res.end(pageHtml);
});
await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
const { port } = server.address();

const chromeCandidates = [
  process.env.CHROME_PATH,
  "/usr/bin/google-chrome-stable",
  "/usr/bin/google-chrome",
  "/usr/bin/chromium-browser",
  "/usr/bin/chromium",
].filter(Boolean);
const chrome = chromeCandidates.find((candidate) => fs.existsSync(candidate));
if (!chrome) throw new Error("Chrome is required to export Excalidraw SVGs");
const browser = await puppeteer.launch({
  executablePath: chrome,
  headless: true,
  args: ["--no-sandbox", "--disable-gpu"],
});
const page = await browser.newPage();
await page.goto(`http://127.0.0.1:${port}/`, { waitUntil: "networkidle0" });
await page.waitForFunction(() => typeof window.exportToSvg === "function");

const files = fs.readdirSync(srcDir).filter((name) => name.endsWith(".excalidraw")).sort();
for (const file of files) {
  const scene = JSON.parse(fs.readFileSync(path.join(srcDir, file), "utf8"));
  const svg = await page.evaluate(async (diagram) => {
    const el = await window.exportToSvg({
      elements: diagram.elements,
      appState: diagram.appState,
      files: diagram.files || {},
    });
    return el.outerHTML;
  }, scene);
  if (!svg.includes("@font-face") || !svg.includes("Virgil")) {
    throw new Error(`${file} export did not embed the Virgil font`);
  }
  const out = file.replace(/\.excalidraw$/, ".svg");
  fs.writeFileSync(path.join(outDir, out), svg);
  console.log("exported", out);
}

await browser.close();
server.close();
fs.rmSync(bundle, { force: true });
