import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.dirname(fileURLToPath(import.meta.url));
const srcDir = path.join(root, "src");
fs.mkdirSync(srcDir, { recursive: true });

const LIGHT = {
  ink: "#10242c",
  sea: "#0b3a4a",
  fill: "#f0b429",
  soft: "#d5ebe4",
  paper: "transparent",
};
const DARK = {
  ink: "#e7f6f2",
  sea: "#f0b429",
  fill: "#145566",
  soft: "#1a4652",
  paper: "transparent",
};

let seq = 1;
function id(prefix) {
  seq += 1;
  return `${prefix}${seq}`;
}
function seedOf(text) {
  let n = 17;
  for (const ch of text) n = (n * 33 + ch.charCodeAt(0)) % 100000;
  return n + 1;
}

function base(partial) {
  return {
    angle: 0,
    strokeWidth: 2,
    strokeStyle: "solid",
    roughness: 1,
    opacity: 100,
    groupIds: [],
    seed: seedOf(partial.id),
    version: 1,
    versionNonce: seedOf(partial.id) + 9,
    isDeleted: false,
    boundElements: null,
    updated: 1,
    link: null,
    locked: false,
    ...partial,
  };
}

function box(label, x, y, w, h, fill, stroke, ink, fontSize) {
  const boxId = id("b");
  const textId = id("t");
  const rect = base({
    id: boxId,
    type: "rectangle",
    x, y, width: w, height: h,
    strokeColor: stroke,
    backgroundColor: fill,
    fillStyle: "hachure",
    roundness: { type: 3 },
    boundElements: [{ type: "text", id: textId }],
  });
  const text = base({
    id: textId,
    type: "text",
    x: x + 8,
    y: y + h / 2 - fontSize / 2,
    width: w - 16,
    height: fontSize + 8,
    strokeColor: ink,
    backgroundColor: "transparent",
    fillStyle: "solid",
    strokeWidth: 1,
    roughness: 0,
    roundness: null,
    text: label,
    fontSize,
    fontFamily: 1,
    textAlign: "center",
    verticalAlign: "middle",
    containerId: boxId,
    originalText: label,
    autoResize: true,
    lineHeight: 1.25,
  });
  return [rect, text];
}

function label(text, x, y, ink, fontSize) {
  return base({
    id: id("l"),
    type: "text",
    x, y,
    width: Math.max(40, text.length * fontSize * 0.55),
    height: fontSize + 6,
    strokeColor: ink,
    backgroundColor: "transparent",
    fillStyle: "solid",
    strokeWidth: 1,
    roughness: 0,
    roundness: null,
    text,
    fontSize,
    fontFamily: 1,
    textAlign: "left",
    verticalAlign: "top",
    containerId: null,
    originalText: text,
    autoResize: true,
    lineHeight: 1.25,
  });
}

function arrow(x, y, dx, dy, stroke) {
  return base({
    id: id("a"),
    type: "arrow",
    x, y,
    width: Math.abs(dx) || 1,
    height: Math.abs(dy) || 1,
    strokeColor: stroke,
    backgroundColor: "transparent",
    fillStyle: "solid",
    roundness: { type: 2 },
    points: [[0, 0], [dx, dy]],
    lastCommittedPoint: null,
    startBinding: null,
    endBinding: null,
    startArrowhead: null,
    endArrowhead: "arrow",
  });
}

function boatIcon(x, y, stroke, fill) {
  return [
    base({
      id: id("hull"),
      type: "line",
      x, y: y + 16,
      width: 36, height: 14,
      strokeColor: stroke,
      backgroundColor: fill,
      fillStyle: "solid",
      roundness: null,
      points: [[0, 0], [36, 0], [28, 14], [8, 14], [0, 0]],
      lastCommittedPoint: null,
      startBinding: null,
      endBinding: null,
      startArrowhead: null,
      endArrowhead: null,
    }),
    base({
      id: id("mast"),
      type: "line",
      x: x + 16, y,
      width: 1, height: 16,
      strokeColor: stroke,
      backgroundColor: "transparent",
      fillStyle: "solid",
      roundness: null,
      points: [[0, 16], [0, 0]],
      lastCommittedPoint: null,
      startBinding: null,
      endBinding: null,
      startArrowhead: null,
      endArrowhead: null,
    }),
  ];
}

function checkIcon(x, y, stroke) {
  return base({
    id: id("ck"),
    type: "line",
    x, y,
    width: 22, height: 16,
    strokeColor: stroke,
    backgroundColor: "transparent",
    fillStyle: "solid",
    roundness: null,
    points: [[0, 8], [8, 16], [22, 0]],
    lastCommittedPoint: null,
    startBinding: null,
    endBinding: null,
    startArrowhead: null,
    endArrowhead: null,
  });
}

function personIcon(x, y, stroke) {
  return [
    base({
      id: id("hd"),
      type: "ellipse",
      x: x + 6, y,
      width: 14, height: 14,
      strokeColor: stroke,
      backgroundColor: "transparent",
      fillStyle: "solid",
      roundness: null,
    }),
    base({
      id: id("bd"),
      type: "line",
      x, y: y + 16,
      width: 26, height: 16,
      strokeColor: stroke,
      backgroundColor: "transparent",
      fillStyle: "solid",
      roundness: null,
      points: [[13, 0], [13, 10], [0, 16], [13, 10], [26, 16]],
      lastCommittedPoint: null,
      startBinding: null,
      endBinding: null,
      startArrowhead: null,
      endArrowhead: null,
    }),
  ];
}

function coinIcon(x, y, stroke, fill) {
  return base({
    id: id("cn"),
    type: "ellipse",
    x, y,
    width: 28, height: 28,
    strokeColor: stroke,
    backgroundColor: fill,
    fillStyle: "hachure",
    roundness: null,
  });
}

function scene(elements) {
  return {
    type: "excalidraw",
    version: 2,
    source: "https://excalidraw.com",
    elements,
    appState: {
      viewBackgroundColor: "transparent",
      exportBackground: false,
      gridSize: null,
    },
    files: {},
  };
}

function flow(steps, palette, mobile) {
  const font = mobile ? 22 : 20;
  const elements = [];
  if (mobile) {
    let y = 16;
    steps.forEach((step, i) => {
      elements.push(...box(step, 24, y, 300, 64, i % 2 ? palette.soft : palette.fill, palette.sea, palette.ink, font));
      if (i < steps.length - 1) elements.push(arrow(174, y + 64, 0, 28, palette.sea));
      y += 92;
    });
  } else {
    const gap = 42;
    let x = 20;
    steps.forEach((step, i) => {
      const w = Math.max(176, step.length * 13 + 36);
      elements.push(...box(step, x, 52, w, 78, i % 2 ? palette.soft : palette.fill, palette.sea, palette.ink, font));
      if (i < steps.length - 1) elements.push(arrow(x + w, 91, gap, 0, palette.sea));
      x += w + gap;
    });
  }
  return elements;
}

const diagrams = {
  "core-loop": {
    title: "Core loop",
    steps: ["Task", "Writer Boat", "Checker Boat", "Two final checks", "Person approves"],
  },
  "writer-checker": {
    title: "Writer and checker",
    steps: ["Writer Boat", "Patch", "Checker Boat", "Tests"],
  },
  handoff: {
    title: "Handoff note",
    steps: ["Check fails", "Handoff note", "Next writer"],
  },
  "retry-backup": {
    title: "Retry and backup",
    steps: ["Writer slow", "Retry same Boat", "Backup writer", "First pass wins"],
  },
  "final-gate": {
    title: "Final gate",
    steps: ["Held patch", "Checker A", "Checker B", "Both must pass"],
  },
  promote: {
    title: "Human promote",
    steps: ["Receipt", "Person reads", "human-ok", "Apply"],
  },
  lessons: {
    title: "Lesson memory",
    steps: ["Person approves", "One lesson", "Later writer"],
  },
  hermetic: {
    title: "Hermetic inputs",
    steps: ["Commit", "Patch", "Test command", "Checker Boat"],
  },
  cache: {
    title: "Check cache",
    steps: ["Hash inputs", "Cache hit?", "Reuse or run", "Store result"],
  },
  remote: {
    title: "Remote Boats",
    steps: ["Your CLI", "Writer Boat", "Checker Boats", "Delete Boats"],
  },
  speculate: {
    title: "Backup writer",
    steps: ["Slow writer", "Backup Boat", "First pass", "Stop the other"],
  },
  lineage: {
    title: "Receipt lineage",
    steps: ["Commit", "Patch", "Two checks", "Receipt"],
  },
  tap: {
    title: "Independent check",
    steps: ["Writer patch", "Fresh checkers", "Person decides"],
  },
  grid: {
    title: "Grid fan-out",
    steps: ["Job queue", "One Boat each", "Collect results", "Delete Boats"],
  },
  cost: {
    title: "Cost per run",
    steps: ["Boat-seconds", "Divide by 3600", "Times hourly rate", "VM cost"],
  },
  install: {
    title: "Install channels",
    steps: ["brew", "npx", "scoop", "nix", "curl or irm"],
  },
  results: {
    title: "v12.3.0 results",
    steps: ["14/15 passed", "14 first try", "58 Boats", "1042 s"],
  },
  demos: {
    title: "Demo path",
    steps: ["Install", "Help", "Doctor", "Dry run", "Held runs"],
  },
};

for (const [name, spec] of Object.entries(diagrams)) {
  for (const mode of ["light", "dark"]) {
    const palette = mode === "dark" ? DARK : LIGHT;
    for (const layout of ["desktop", "mobile"]) {
      seq = 1;
      const elements = flow(spec.steps, palette, layout === "mobile");
      if (layout === "desktop") {
        elements.push(...boatIcon(28, 8, palette.sea, palette.fill));
        elements.push(checkIcon(200, 10, palette.sea));
        elements.push(...personIcon(360, 4, palette.sea));
        elements.push(coinIcon(520, 8, palette.sea, palette.fill));
      }
      const file = `${name}-${layout}-${mode}.excalidraw`;
      fs.writeFileSync(path.join(srcDir, file), JSON.stringify(scene(elements), null, 2));
    }
  }
}

fs.writeFileSync(
  path.join(root, "manifest.json"),
  JSON.stringify(Object.keys(diagrams), null, 2),
);
console.log(`wrote ${Object.keys(diagrams).length * 4} scenes`);
