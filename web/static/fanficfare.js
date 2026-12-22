(function () {
  "use strict";
  var root = document.getElementById("fanficfare-page");
  if (!root) return;
  var csrf = root.getAttribute("data-csrf") || "";
  var $ = function (id) { return document.getElementById(id); };
  var timer = null;
  var busy = false;

  async function post(path, values) {
    var response = await fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
      body: new URLSearchParams(values || {}).toString()
    });
    var data = {};
    try { data = await response.json(); } catch (error) {}
    if (!response.ok || data.ok === false) throw new Error(data.error || "Request failed.");
    return data;
  }

  function message(el, text, ok) {
    if (!el) return;
    el.textContent = text || "";
    el.className = "fanficfare-msg" + (text ? (ok ? " dl-ok" : " dl-error") : "");
  }

  function field(container, label, value) {
    if (!value) return;
    var row = document.createElement("div");
    row.className = "fanficfare-preview-field";
    var strong = document.createElement("strong");
    strong.textContent = label + ": ";
    row.appendChild(strong);
    row.appendChild(document.createTextNode(String(value)));
    container.appendChild(row);
  }

  function showPreview(view) {
    var body = $("fff-preview-body");
    body.textContent = "";
    field(body, "Title", view.title);
    field(body, "Author", view.author);
    field(body, "Site", (view.site_abbrev || "") + (view.site ? " (" + view.site + ")" : ""));
    field(body, "Story ID", view.story_id);
    field(body, "Status", view.status);
    field(body, "Rating", view.rating);
    field(body, "Language", view.language);
    field(body, "Chapters", view.chapters);
    field(body, "Words", view.words);
    field(body, "Published", view.published);
    field(body, "Updated", view.updated);
    field(body, "Series", view.series);
    field(body, "Summary", view.summary);
    if (view.existing_file_id) field(body, "Existing download", "#" + view.existing_file_id + (view.existing_format ? " (" + view.existing_format + ")" : ""));
    if (view.tags && view.tags.length) {
      var tags = document.createElement("div");
      tags.className = "fanficfare-tag-list";
      view.tags.forEach(function (tag) {
        var span = document.createElement("span");
        span.className = "fanficfare-tag";
        span.appendChild(document.createTextNode(tag.name));
        var cat = document.createElement("small");
        cat.textContent = tag.category || "";
        span.appendChild(cat);
        tags.appendChild(span);
      });
      body.appendChild(tags);
    }
    $("fff-preview").hidden = false;
  }

  function schedule(ms) {
    clearTimeout(timer);
    if (busy || ms) timer = setTimeout(poll, ms || 1000);
  }

  function render(status) {
    var rt = status.runtime || {};
    var ready = !!rt.ready;
    busy = !!(rt.installing || status.running || status.queue_count);
    var statusEl = $("fff-runtime-status");
    if (statusEl) {
      statusEl.textContent = rt.installing ? "Installing or checking FanFicFare…" :
        ready ? "FanFicFare " + rt.version + " is ready." :
        rt.error ? "FanFicFare is not ready: " + rt.error : "FanFicFare is not installed yet.";
      statusEl.className = "dl-hint" + (ready && !rt.installing ? " dl-ok" : "");
    }
    if ($("fff-auto-update")) $("fff-auto-update").checked = !!rt.auto_update;
    if ($("fff-install")) $("fff-install").disabled = !!rt.installing;
    if ($("fff-submit")) $("fff-submit").disabled = !ready || !!rt.installing;
    if ($("fff-preview-btn")) $("fff-preview-btn").disabled = !ready || !!rt.installing;
    if ($("fff-list-load")) $("fff-list-load").disabled = !ready || !!rt.installing;
    if ($("fff-runtime-log") && typeof rt.log === "string") {
      var rlog = $("fff-runtime-log");
      rlog.textContent = rt.log;
      if (rt.installing && rlog.parentElement) rlog.parentElement.open = true;
    }
    if (rt.installing) message($("fff-runtime-msg"), "Downloading/checking the official FanFicFare package…", true);
    else if (rt.error) message($("fff-runtime-msg"), rt.error, false);
    else if (ready) message($("fff-runtime-msg"), "", true);

    var stateEl = $("fff-job-state");
    if (stateEl) {
      if (status.running) stateEl.textContent = "Running" + (status.title ? ": " + status.title : "") + (status.message ? " — " + status.message : "");
      else if (status.status && status.status !== "idle") stateEl.textContent = "Last run: " + status.status + (status.title ? " — " + status.title : "") + (status.error ? " — " + status.error : "");
      else if (status.queue_count) stateEl.textContent = "Queued downloads: " + status.queue_count;
      else stateEl.textContent = "Idle";
    }
    if ($("fff-cancel")) $("fff-cancel").hidden = !status.running;
    if ($("fff-job-log") && typeof status.log === "string") $("fff-job-log").textContent = status.log;
  }

  async function poll() {
    try {
      var response = await fetch("/downloads/fanficfare/status");
      if (!response.ok) throw new Error("status HTTP " + response.status);
      var status = await response.json();
      render(status);
      schedule(busy ? 1000 : 0);
    } catch (error) {
      schedule(2500);
    }
  }

  async function install(manual) {
    try {
      if (manual) message($("fff-runtime-msg"), "Checking the official FanFicFare release…", true);
      await post("/downloads/fanficfare/install", {});
      busy = true;
      schedule(500);
    } catch (error) {
      message($("fff-runtime-msg"), error.message, false);
    }
  }

  $("fff-install").addEventListener("click", function () { install(true); });
  $("fff-auto-update").addEventListener("change", async function () {
    try {
      await post("/downloads/fanficfare/settings", { auto_update: this.checked ? "on" : "" });
      message($("fff-runtime-msg"), this.checked ? "Automatic update checks enabled." : "Automatic update checks disabled.", true);
      if (this.checked) install(false);
    } catch (error) {
      message($("fff-runtime-msg"), error.message, false);
    }
  });
  $("fff-format").addEventListener("change", function () {
    var epub = this.value === "epub";
    $("fff-update").disabled = !epub || $("fff-range-toggle").checked;
    if (!epub) $("fff-update").checked = false;
  });
  function rangeEnabled(on) {
    $("fff-range-row").hidden = !on;
    $("fff-begin").disabled = !on;
    $("fff-end").disabled = !on;
    if (!on) { $("fff-begin").value = ""; $("fff-end").value = ""; }
  }
  rangeEnabled(false);
  $("fff-range-toggle").addEventListener("change", function () {
    rangeEnabled(this.checked);
    if (this.checked) {
      $("fff-update").checked = false;
      $("fff-update").disabled = true;
    } else {
      $("fff-update").disabled = $("fff-format").value !== "epub";
    }
  });
  $("fff-update").addEventListener("change", function () {
    if (this.checked) {
      $("fff-force").checked = false;
      $("fff-range-toggle").checked = false;
      rangeEnabled(false);
    }
  });
  $("fff-force").addEventListener("change", function () { if (this.checked) $("fff-update").checked = false; });
  $("fff-preview-btn").addEventListener("click", async function () {
    var button = this;
    if (!$("fff-url").reportValidity()) return;
    button.disabled = true;
    message($("fff-msg"), "Fetching metadata preview (no chapters)…", true);
    try {
      var data = await post("/downloads/fanficfare/preview", {
        url: $("fff-url").value, cookies: $("fff-cookies").value, debug: $("fff-debug").checked ? "on" : ""
      });
      showPreview(data.preview);
      message($("fff-msg"), "Metadata preview loaded. No chapters were downloaded.", true);
    } catch (error) {
      message($("fff-msg"), error.message, false);
    } finally {
      button.disabled = false;
    }
  });
  $("fff-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    if (!this.reportValidity()) return;
    var body = new URLSearchParams();
    new FormData(this).forEach(function (value, key) { body.append(key, value); });
    try {
      $("fff-submit").disabled = true;
      message($("fff-msg"), "Queueing FanFicFare download…", true);
      var data = await post("/downloads/fanficfare/queue", body);
      if (data.redirect) {
        message($("fff-msg"), "FanFiction.net uses Bookbooru's native FFN loader automatically. Opening FFN…", true);
        window.location.href = data.redirect;
        return;
      }
      message($("fff-msg"), data.queued ? "Queued behind the current download." : "FanFicFare download started.", true);
      busy = true;
      schedule(500);
    } catch (error) {
      message($("fff-msg"), error.message, false);
    } finally {
      $("fff-submit").disabled = false;
    }
  });
  $("fff-cancel").addEventListener("click", async function () {
    try {
      await post("/downloads/cancel", {});
      schedule(300);
    } catch (error) {
      message($("fff-msg"), error.message, false);
    }
  });

  var listURLs = [];
  function renderList(urls) {
    listURLs = urls;
    var results = $("fff-list-results");
    results.textContent = "";
    urls.forEach(function (url) {
      var row = document.createElement("label");
      row.className = "fanficfare-list-result";
      var box = document.createElement("input");
      box.type = "checkbox";
      box.checked = true;
      box.value = url;
      row.appendChild(box);
      row.appendChild(document.createTextNode(url));
      results.appendChild(row);
    });
    $("fff-list-queue").hidden = urls.length === 0;
  }
  $("fff-list-load").addEventListener("click", async function () {
    var lines = $("fff-list-input").value.split(/\r?\n/).map(function (s) { return s.trim(); }).filter(Boolean);
    if (!lines.length) { message($("fff-list-msg"), "Paste a supported list-page URL or one story URL per line.", false); return; }
    var button = this;
    button.disabled = true;
    message($("fff-list-msg"), "Loading list…", true);
    try {
      if (lines.length > 1) {
        renderList(lines.filter(function (s) { return /^https?:\/\//i.test(s); }));
        message($("fff-list-msg"), "Loaded " + listURLs.length + " pasted URLs.", true);
      } else {
        var data = await post("/downloads/fanficfare/list", {
          url: lines[0], cookies: $("fff-cookies").value,
          normalize: $("fff-list-normalize").checked ? "on" : "",
          debug: $("fff-debug").checked ? "on" : ""
        });
        renderList(data.urls || []);
        message($("fff-list-msg"), data.name ? data.name + " — " + listURLs.length + " stories found." : "Found " + listURLs.length + " story URLs.",
          listURLs.length > 0);
      }
    } catch (error) {
      message($("fff-list-msg"), error.message, false);
    } finally {
      button.disabled = false;
    }
  });
  $("fff-list-queue").addEventListener("click", async function () {
    var checked = Array.prototype.slice.call($("fff-list-results").querySelectorAll("input[type=checkbox]:checked")).map(function (box) { return box.value; });
    if (!checked.length) { message($("fff-list-msg"), "Select at least one story.", false); return; }
    var button = this;
    button.disabled = true;
    var queued = 0;
    var redirect = "";
    try {
      for (var i = 0; i < checked.length; i++) {
        var body = new URLSearchParams();
        new FormData($("fff-form")).forEach(function (value, key) { if (key !== "url") body.append(key, value); });
        body.set("url", checked[i]);
        try {
          var data = await post("/downloads/fanficfare/queue", body);
          if (data.redirect) redirect = data.redirect;
          queued++;
        } catch (error) {
          message($("fff-list-msg"), "Queued " + queued + " of " + checked.length + ". " + error.message, queued > 0);
          button.disabled = false;
          return;
        }
      }
      message($("fff-list-msg"), "Queued " + queued + " stories.", true);
      if (redirect) { window.location.href = redirect; return; }
      busy = true;
      schedule(500);
    } finally {
      button.disabled = false;
    }
  });

  var boot = $("fff-boot");
  if (boot && (boot.getAttribute("data-installing") === "true" ||
      (boot.getAttribute("data-auto-update") === "true" && boot.getAttribute("data-needs-check") === "true"))) {
    install(false);
  }
  poll();
})();
