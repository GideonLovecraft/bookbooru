(function () {
  "use strict";

  var page = document.querySelector(".download-page");
  if (!page) return;
  var source = page.getAttribute("data-source") || "";
  var scannable = ["ao3", "ffn", "wattpad", "ficbook"];
  if (source && scannable.indexOf(source) === -1) return;
  var csrf = page.getAttribute("data-csrf") || "";
  var panel = null;
  var list = null;
  var timer = null;
  var lastRendered = "";

  function sourceLabel(value) {
    switch (value) {
      case "ao3": return "AO3";
      case "ffn": return "FanFiction.net";
      case "wattpad": return "Wattpad";
      case "ficbook": return "Ficbook";
      default: return value || "Download";
    }
  }

  function plural(n, one, many) {
    return n + " " + (n === 1 ? one : many);
  }

  function elapsed(iso) {
    if (!iso) return "";
    var then = new Date(iso);
    if (isNaN(then.getTime())) return "";
    var seconds = Math.max(0, Math.floor((Date.now() - then.getTime()) / 1000));
    if (seconds < 5) return "just now";
    if (seconds < 60) return seconds + "s ago";
    var minutes = Math.floor(seconds / 60);
    if (minutes < 60) return minutes + "m ago";
    return Math.floor(minutes / 60) + "h ago";
  }

  function ensurePanel() {
    if (panel) return;
    panel = document.createElement("section");
    panel.id = "background-scans";
    panel.className = "dl-card dl-scan-card";
    panel.setAttribute("aria-live", "polite");
    panel.hidden = true;

    var head = document.createElement("div");
    head.className = "dl-scan-head";
    var title = document.createElement("h2");
    title.textContent = "Background scans";
    head.appendChild(title);
    var queue = document.createElement("a");
    queue.className = "dl-scan-queue-link";
    queue.href = "/downloads/queue";
    queue.textContent = "Download queue";
    if (window.location.pathname === "/downloads/queue") queue.hidden = true;
    head.appendChild(queue);
    panel.appendChild(head);
    list = document.createElement("div");
    list.className = "dl-scan-list";
    panel.appendChild(list);

    var header = page.querySelector(".download-header");
    if (header && header.parentNode) header.insertAdjacentElement("afterend", panel);
    else page.insertBefore(panel, page.firstChild);
  }

  async function cancelScan(id, button) {
    button.disabled = true;
    button.textContent = "Cancelling…";
    try {
      var body = new URLSearchParams();
      body.set("id", String(id));
      var res = await fetch("/downloads/scans/cancel", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
        body: body.toString()
      });
      var data = {};
      try { data = await res.json(); } catch (e) {}
      if (!res.ok || !data.ok) throw new Error(data.error || "Could not cancel the scan.");
      poll();
    } catch (err) {
      button.disabled = false;
      button.textContent = "Cancel scan";
      if (window.showActionFlash) {
        var message = err.message || "Could not cancel the scan.";
        window.showActionFlash(window.escapeHTML ? escapeHTML(message) : message, "err");
      }
      poll();
    }
  }

  function makeRow(scan) {
    var row = document.createElement("div");
    row.className = "dl-scan-row" + (scan.running ? " is-running" : "");

    var dot = document.createElement("span");
    dot.className = "dl-scan-dot";
    dot.setAttribute("aria-hidden", "true");
    row.appendChild(dot);

    var main = document.createElement("div");
    main.className = "dl-scan-main";
    var line = document.createElement("div");
    line.className = "dl-scan-line";
    var name = document.createElement("strong");
    name.textContent = sourceLabel(scan.source);
    line.appendChild(name);
    var state = document.createElement("span");
    state.className = "dl-scan-state";
    var stateText = "";
    if (scan.running) {
      if (scan.phase === "cancelling") stateText = "cancelling";
      else if (scan.phase === "waiting") stateText = "waiting for rate limit";
      else if (scan.phase === "queueing") stateText = "queueing page " + (scan.pages + 1);
      else if (scan.phase === "starting") stateText = "starting";
      else stateText = "scanning";
    } else if (scan.phase === "failed") stateText = "failed";
    else if (scan.phase === "cancelled") stateText = "cancelled";
    else stateText = "finished";
    state.textContent = stateText;
    line.appendChild(state);
    if (scan.format) {
      var format = document.createElement("span");
      format.className = "dl-scan-format";
      format.textContent = scan.format.toUpperCase();
      line.appendChild(format);
    }
    main.appendChild(line);

    var counts = document.createElement("div");
    counts.className = "dl-scan-counts";
    counts.textContent = plural(scan.pages || 0, "page", "pages") + " · " +
      plural(scan.queued || 0, "queued", "queued") + " · " +
      plural(scan.skipped || 0, "skipped", "skipped") +
      (!scan.running && scan.finished_at ? " · " + elapsed(scan.finished_at)
        : scan.started_at ? " · started " + elapsed(scan.started_at) : "");
    main.appendChild(counts);

    if (scan.url) {
      var url = document.createElement("div");
      url.className = "dl-scan-url";
      url.textContent = scan.url;
      main.appendChild(url);
    }
    if (scan.error) {
      var error = document.createElement("div");
      error.className = "dl-error dl-scan-error";
      error.textContent = scan.error;
      main.appendChild(error);
    }
    row.appendChild(main);

    if (scan.running) {
      var actions = document.createElement("div");
      actions.className = "dl-scan-actions";
      var cancel = document.createElement("button");
      cancel.type = "button";
      cancel.className = "btn-secondary";
      cancel.textContent = scan.phase === "cancelling" ? "Cancelling…" : "Cancel scan";
      cancel.disabled = scan.phase === "cancelling";
      cancel.addEventListener("click", function () { cancelScan(scan.id, cancel); });
      actions.appendChild(cancel);
      row.appendChild(actions);
    }
    return row;
  }

  function relevant(scans) {
    return scans.filter(function (scan) {
      return !source || scan.source === source;
    }).sort(function (a, b) {
      if (a.running !== b.running) return a.running ? -1 : 1;
      return String(b.started_at || "").localeCompare(String(a.started_at || ""));
    });
  }

  function render(scans) {
    var rows = relevant(scans || []);
    var active = rows.filter(function (scan) { return scan.running; });
    var recent = rows.filter(function (scan) { return !scan.running; }).slice(0, 2);
    var shown = active.concat(recent);
    if (!shown.length) {
      if (panel) panel.hidden = true;
      return;
    }
    ensurePanel();
    var fingerprint = shown.map(function (scan) {
      return [scan.id, scan.running, scan.phase, scan.pages, scan.queued, scan.skipped, scan.error].join("|");
    }).join(";");
    panel.hidden = false;
    if (fingerprint === lastRendered) return;
    lastRendered = fingerprint;
    list.textContent = "";
    shown.forEach(function (scan) { list.appendChild(makeRow(scan)); });
  }

  function schedule(active) {
    if (timer) clearTimeout(timer);
    timer = setTimeout(poll, active ? 800 : 2500);
  }

  function poll() {
    fetch("/downloads/scans", { cache: "no-store" })
      .then(function (res) { return res.json(); })
      .then(function (data) {
        var scans = (data && data.scans) || [];
        render(scans);
        schedule(relevant(scans).some(function (scan) { return scan.running; }));
      })
      .catch(function () { schedule(false); });
  }

  poll();
})();
