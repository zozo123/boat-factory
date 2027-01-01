(function () {
  var root = document.documentElement;
  var KEY = "boatfactory-theme";
  var btn = document.querySelector("[data-theme-toggle]");

  function current() {
    var stored = localStorage.getItem(KEY);
    if (stored === "light" || stored === "dark") return stored;
    return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }

  function apply(theme) {
    root.setAttribute("data-theme", theme);
    if (btn) btn.textContent = theme === "dark" ? "Light mode" : "Dark mode";
    syncDiagrams(theme);
  }

  function syncDiagrams(theme) {
    var mobile = window.matchMedia("(max-width: 720px)").matches;
    document.querySelectorAll("picture[data-diagram]").forEach(function (picture) {
      var name = picture.getAttribute("data-diagram");
      var img = picture.querySelector("img");
      if (!img) return;
      var current = img.getAttribute("src") || "";
      var prefix = current.split("diagrams/svg/")[0];
      var layout = mobile ? "mobile" : "desktop";
      var mode = theme === "dark" ? "dark" : "light";
      picture.querySelectorAll("source").forEach(function (source) { source.remove(); });
      img.src = prefix + "diagrams/svg/" + name + "-" + layout + "-" + mode + ".svg";
    });
  }

  apply(current());
  syncDiagrams(current());
  document.querySelectorAll("[data-copy]").forEach(function (button) {
    button.hidden = false;
    button.addEventListener("click", function () {
      var text = button.getAttribute("data-copy") || "";
      if (!navigator.clipboard) return;
      navigator.clipboard.writeText(text).then(function () {
        var old = button.textContent;
        button.textContent = "Copied";
        button.setAttribute("data-copied", "true");
        setTimeout(function () {
          button.textContent = old;
          button.removeAttribute("data-copied");
        }, 1200);
      });
    });
  });
  if (btn) {
    btn.hidden = false;
    btn.addEventListener("click", function () {
      var next = current() === "dark" ? "light" : "dark";
      localStorage.setItem(KEY, next);
      apply(next);
    });
  }

  var table = document.querySelector("[data-install-table]");
  if (table) {
    fetch("https://api.github.com/repos/zozo123/boat-factory/releases/latest")
      .then(function (res) { return res.ok ? res.json() : Promise.reject(); })
      .then(function (rel) {
        var tag = rel.tag_name || "";
        var assets = {};
        (rel.assets || []).forEach(function (a) { assets[a.name] = a.browser_download_url; });
        table.querySelectorAll("[data-asset]").forEach(function (cell) {
          var name = cell.getAttribute("data-asset");
          var url = assets[name];
          if (!url) return;
          var link = cell.querySelector("a");
          if (link) {
            link.href = url;
            link.textContent = name;
          }
        });
        var label = document.querySelector("[data-release-label]");
        if (label && tag) label.textContent = tag;
        var latest = document.querySelectorAll("[data-latest-release]");
        latest.forEach(function (el) {
          if (rel.html_url) el.href = rel.html_url;
        });
      })
      .catch(function () {});
  }

  var form = document.querySelector("[data-cost-form]");
  if (!form) return;

  var RATES = {
    small: 0.018,
    default: 0.036,
    large: 0.072,
    xlarge: 0.2
  };
  var BOATS = { low: 4, normal: 4, max: 18 };

  function money(n) {
    if (!isFinite(n)) return "—";
    if (n < 1) return "$" + n.toFixed(4);
    return "$" + n.toFixed(2);
  }

  function update() {
    var tasks = Number(form.tasks.value);
    var effort = form.effort.value;
    var size = form.size.value;
    var seconds = Number(form.seconds.value);
    var price = form.price.value === "" ? RATES[size] : Number(form.price.value);
    var boats = BOATS[effort] || 4;
    var out = document.querySelector("[data-cost-out]");
    if (!out) return;
    if (!(tasks > 0) || !(seconds > 0) || !(price >= 0)) {
      out.innerHTML = "<p>Enter tasks per day and Boat-seconds per task. Boat-seconds are the total time Boats stay alive during one task.</p>";
      return;
    }
    var perTask = (seconds / 3600) * price;
    var perDay = perTask * tasks;
    var perMonth = perDay * 30;
    out.innerHTML =
      "<p><strong>Estimate only.</strong> This is not a bill.</p>" +
      "<p>Effort <code>" + effort + "</code> budgets up to <strong>" + boats +
      "</strong> Boats per task on the documented schedule. The calculator uses the Boat-seconds you enter, not that budget.</p>" +
      "<p>One task: <strong>" + money(perTask) + "</strong> of Boat VM time.</p>" +
      "<p>" + tasks + " tasks/day: <strong>" + money(perDay) + "</strong> per day, about <strong>" +
      money(perMonth) + "</strong> over 30 days.</p>" +
      "<p class=\"small muted\">Formula: (Boat-seconds ÷ 3600) × hourly rate × tasks. Model API charges are extra and are not in this estimate. A Boat plan starts at $20/month and includes VM time; see the pricing source below.</p>";
  }

  form.size.addEventListener("change", function () {
    form.price.value = String(RATES[form.size.value]);
    update();
  });
  form.addEventListener("input", update);
  form.price.value = String(RATES[form.size.value]);
  update();
})();
