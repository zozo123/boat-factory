(() => {
  const root = document.documentElement;
  const byId = id => document.getElementById(id);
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
      themeButton.title = theme === "dark" ? "Light mode" : "Dark mode";
      themeButton.setAttribute("aria-label", themeButton.title);
    }
    // Keep native responsive image selection and override only the dark sources.
    for (const source of document.querySelectorAll('[data-diagram] source[srcset$="-dark.svg"]')) {
      if (!source.dataset.media) source.dataset.media = source.media;
      source.media = theme === "light" ? "not all" :
        source.dataset.media.replace(/(?: and )?\(prefers-color-scheme: dark\)/, "") || "all";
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
  if (menu) {
    menu.hidden = false;
    const expanded = () => menu.getAttribute("aria-expanded") === "true";
    const setOpen = open => menu.setAttribute("aria-expanded", String(open));
    menu.addEventListener("click", () => setOpen(!expanded()));
    document.addEventListener("keydown", event => {
      if (event.key === "Escape" && expanded()) {
        setOpen(false);
        menu.focus();
      }
    });
    document.addEventListener("click", event => {
      if (event.target !== menu) setOpen(false);
    });
  }

  for (const button of document.querySelectorAll(".copy-btn")) {
    const source = byId(button.dataset.copyTarget) || button.parentElement.querySelector("code");
    const label = button.getAttribute("aria-label") || "Copy " + button.parentElement.querySelector("strong").textContent;
    let timer;
    button.hidden = false;
    button.setAttribute("aria-label", label);
    button.setAttribute("aria-live", "polite");
    button.addEventListener("click", async () => {
      let copied = false;
      try {
        await navigator.clipboard.writeText(source.textContent);
        copied = true;
      } catch {
        // Leave the command selected for manual copy on restricted origins.
        const selection = window.getSelection();
        selection.selectAllChildren(source);
        copied = document.execCommand("copy");
        if (copied) selection.removeAllRanges();
      }
      clearTimeout(timer);
      button.textContent = copied ? "Copied" : "Copy selection";
      button.setAttribute("aria-label", button.textContent);
      button.toggleAttribute("data-copied", copied);
      timer = setTimeout(() => {
        button.textContent = "Copy";
        button.setAttribute("aria-label", label);
        button.removeAttribute("data-copied");
      }, 1800);
    });
  }

  const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
  for (const image of document.querySelectorAll(".demo-grid img")) {
    const button = document.createElement("button");
    button.type = "button";
    const toggle = play => {
      image.hidden = !play;
      button.textContent = play ? "Hide animation" : "Play animation";
      button.setAttribute("aria-expanded", String(play));
    };
    image.after(button);
    toggle(!reducedMotion.matches);
    button.addEventListener("click", () => toggle(image.hidden));
    reducedMotion.addEventListener("change", () => toggle(!reducedMotion.matches));
  }

  const form = document.querySelector("[data-cost-form]");
  if (!form) return;
  const fields = form.elements;
  const sliders = form.querySelectorAll("[data-slider]");
  const out = document.querySelector("[data-cost-out]");

  function duration(seconds) {
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor(seconds / 60) % 60;
    const rest = seconds % 60;
    return [hours && hours + "h", minutes && minutes + "m", rest && rest + "s"].filter(Boolean).join(" ");
  }

  function estimate() {
    const invalid = form.querySelector(":invalid");
    if (invalid) {
      byId("assumption").textContent = "Enter a whole number from " + invalid.min + " to " + invalid.max + ".";
      out.querySelectorAll("dd, strong").forEach(value => value.textContent = "—");
      out.style.setProperty("--share", "0%");
      byId("preview").textContent = "Check your inputs to see the command.";
      document.querySelector(".preview button").disabled = true;
      return;
    }

    const tasks = fields.tasks.valueAsNumber;
    const parallel = fields.parallel.valueAsNumber;
    const size = fields.size.selectedOptions[0];
    const effort = fields.effort.selectedOptions[0].dataset;
    const boats = tasks * Number(effort.boats);
    const seconds = fields.seconds.valueAsNumber;
    const total = boats * seconds;
    const batches = Math.ceil(tasks / parallel);
    const wall = batches * effort.boats * seconds;
    const cost = total / 3600 * Number(size.dataset.rate);
    const flag = effort.flag ? " --effort " + effort.flag : "";

    byId("boats").textContent = boats;
    byId("duration").textContent = total.toLocaleString("en-US");
    byId("price").textContent = "$" + cost.toFixed(5).replace(/0$/, "");
    byId("wall").textContent = duration(wall);
    byId("serial").textContent = duration(total);
    byId("speed").textContent = Number((total / wall).toFixed(2)) + "×";
    out.style.setProperty("--share", (wall / total * 100) + "%");
    byId("assumption").textContent = effort.boats + " Boats per task · " + batches +
      (batches === 1 ? " batch" : " batches") + " of up to " + Math.min(tasks, parallel) + " at once." +
      (size.value === "xlarge" ? " Planning rate only. Boat lists $0.200/hr." : "");
    byId("preview").textContent = 'boatfactory run --tasks jobs.txt --workspace . --verify-cmd "pytest -q" --parallel ' +
      parallel + " --size " + size.value + flag + " --dry";
    document.querySelector(".preview button").disabled = false;
    byId("instructions").textContent = "Put " + tasks + (tasks === 1 ? " task" : " tasks") +
      ' in jobs.txt, one per line. Replace "pytest -q" with your test command.';
  }

  form.addEventListener("input", event => {
    const slider = event.target.dataset.slider;
    if (slider) fields[slider].value = event.target.value;
    for (const control of sliders) {
      const field = fields[control.dataset.slider];
      if (field.validity.valid) control.value = field.value;
    }
    estimate();
  });
  form.addEventListener("submit", event => event.preventDefault());
  estimate();
})();
