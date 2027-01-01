(() => {
  const root = document.documentElement;
  const themeButton = document.querySelector("[data-theme-toggle]");
  const key = "boatfactory-theme";
  const systemDark = matchMedia("(prefers-color-scheme: dark)");
  let choice;
  try { choice = localStorage.getItem(key); } catch { /* Storage is optional. */ }

  function applyTheme() {
    const theme = choice || (systemDark.matches ? "dark" : "light");
    root.dataset.theme = theme;
    if (themeButton) {
      themeButton.hidden = false;
      themeButton.setAttribute("aria-label", theme === "dark" ? "Light mode" : "Dark mode");
    }
  }
  applyTheme();
  systemDark.addEventListener("change", applyTheme);
  themeButton?.addEventListener("click", () => {
    choice = root.dataset.theme === "dark" ? "light" : "dark";
    try { localStorage.setItem(key, choice); } catch { /* Apply for this page only. */ }
    applyTheme();
  });

  const menu = document.querySelector(".menu-btn");
  const nav = document.querySelector(".nav");
  if (menu && nav) {
    menu.hidden = false;
    menu.addEventListener("click", () => {
      const open = nav.classList.toggle("open");
      menu.setAttribute("aria-expanded", String(open));
    });
  }

  for (const button of document.querySelectorAll("[data-copy]")) {
    const source = document.getElementById(button.dataset.copy);
    if (!source) continue;
    button.hidden = false;
    button.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(source.textContent.trim());
        button.textContent = "Copied";
      } catch {
        button.textContent = "Copy failed";
      }
      setTimeout(() => { button.textContent = "Copy"; }, 1600);
    });
  }

  const tabs = document.querySelector("[data-install-tabs]");
  if (tabs) {
    const buttons = [...tabs.querySelectorAll("[data-install]")];
    const panels = [...document.querySelectorAll("[data-install-panel]")];
    const show = id => {
      for (const button of buttons) button.setAttribute("aria-selected", String(button.dataset.install === id));
      for (const panel of panels) panel.hidden = panel.dataset.installPanel !== id;
    };
    for (const button of buttons) button.addEventListener("click", () => show(button.dataset.install));
    const guess = /Windows/i.test(navigator.userAgent) ? "windows" : "unix";
    show(guess);
  }

  const demo = document.querySelector(".demo");
  const demoVideo = demo && demo.querySelector("video");
  const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
  function syncDemo() {
    if (!demo || !demoVideo) return;
    if (reducedMotion.matches) {
      demoVideo.pause();
      demo.classList.remove("is-playing");
      return;
    }
    demoVideo.muted = true;
    const play = demoVideo.play();
    if (play && play.catch) play.catch(() => { demo.classList.remove("is-playing"); });
  }
  if (demoVideo) {
    const showVideo = () => {
      if (!reducedMotion.matches && demoVideo.currentTime >= 4) demo.classList.add("is-playing");
    };
    demoVideo.addEventListener("playing", showVideo);
    demoVideo.addEventListener("seeked", showVideo);
    demoVideo.addEventListener("timeupdate", () => {
      if (demoVideo.currentTime < 4) demo.classList.remove("is-playing");
    });
    demoVideo.addEventListener("loadeddata", () => {
      if (demoVideo.currentTime < 5) demoVideo.currentTime = 5;
    });
    reducedMotion.addEventListener("change", syncDemo);
    syncDemo();
  }

  function showRelease(tag) {
    const version = tag.startsWith("v") ? tag : "v" + tag;
    for (const el of document.querySelectorAll("[data-release-version]")) el.textContent = version;
  }
  fetch("https://api.github.com/repos/zozo123/boat-factory/releases/latest")
    .then(response => response.ok ? response.json() : null)
    .then(release => { if (release && release.tag_name) showRelease(release.tag_name); })
    .catch(() => { /* The page already names the version shipped with this site. */ });
})();
