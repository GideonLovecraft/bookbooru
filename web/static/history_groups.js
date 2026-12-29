(function () {
  "use strict";

  var sourceLabels = {
    ao3: "AO3",
    ffn: "FanFiction.net",
    wattpad: "Wattpad",
    ficbook: "Ficbook",
    ranobelib: "RanobeLIB",
    fanficfare: "FanFicFare"
  };
  var page = document.querySelector(".download-page");
  var csrf = page ? page.getAttribute("data-csrf") || "" : "";
  var lists = document.querySelectorAll(".download-history-list");
  if (!lists.length) return;

  function sourceLabel(source) {
    return sourceLabels[source] || source || "Download";
  }

  function shortURL(raw) {
    if (!raw) return "";
    try {
      var u = new URL(raw, window.location.origin);
      return u.hostname + u.pathname + u.search;
    } catch (e) {
      return raw;
    }
  }

  function post(url, params) {
    var body = new URLSearchParams();
    Object.keys(params || {}).forEach(function (key) { body.set(key, params[key]); });
    return fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
      body: body.toString()
    }).then(async function (response) {
      var data = {};
      try { data = await response.json(); } catch (e) {}
      if (!response.ok || !data.ok) throw new Error(data.error || "Request failed.");
      return data;
    });
  }

  function setStatus(el, text, kind) {
    if (!el) return;
    el.textContent = text || "";
    el.className = "history-group-status" + (kind ? " " + kind : "");
  }

  function setBusy(group, busy) {
    group.el.querySelectorAll("[data-history-action]").forEach(function (button) {
      button.disabled = busy;
    });
  }

  function actionButton(label, action, group) {
    var button = document.createElement("button");
    button.type = "button";
    button.className = "btn-secondary";
    button.setAttribute("data-history-action", action);
    button.setAttribute("data-source", group.source);
    button.setAttribute("data-batch", group.batch);
    button.textContent = label;
    return button;
  }

  function groupSummary(group) {
    var summary = document.createElement("summary");
    summary.className = "history-group-summary";
    var title = document.createElement("span");
    title.className = "history-group-title";
    title.textContent = group.legacy ? "Earlier " + sourceLabel(group.source) + " downloads" : sourceLabel(group.source) + " request";
    summary.appendChild(title);
    var count = document.createElement("span");
    count.className = "history-group-count";
    count.textContent = group.cards.length + (group.cards.length === 1 ? " work" : " works");
    summary.appendChild(count);
    if (group.at) {
      var at = document.createElement("span");
      at.className = "history-group-date";
      at.textContent = group.at;
      summary.appendChild(at);
    }
    if (group.url) {
      var url = document.createElement("span");
      url.className = "history-group-url";
      url.textContent = shortURL(group.url);
      url.title = group.url;
      summary.appendChild(url);
    }
    return summary;
  }

  function buildGroup(group, open) {
    var details = document.createElement("details");
    details.className = "history-group";
    details.setAttribute("data-history-group", group.key);
    details.open = open;
    group.el = details;
    details._historyGroup = group;
    details.appendChild(groupSummary(group));

    var body = document.createElement("div");
    body.className = "history-group-body";
    var toolbar = document.createElement("div");
    toolbar.className = "history-group-toolbar";
    var actions = document.createElement("div");
    actions.className = "history-group-actions";

    if (group.url) {
      var source = document.createElement("a");
      source.className = "btn-secondary";
      source.href = group.url;
      source.target = "_blank";
      source.rel = "noopener";
      source.textContent = "Open source";
      actions.appendChild(source);
    }
    var queue = document.createElement("a");
    queue.className = "btn-secondary";
    queue.href = "/downloads/queue";
    queue.textContent = "Download queue";
    actions.appendChild(queue);
    if (group.source === "ao3") {
      actions.appendChild(actionButton("Sync tags", "sync-tags", group));
      actions.appendChild(actionButton("Check updates", "check-updates", group));
    }
    actions.appendChild(actionButton("Redownload all", "redownload-all", group));
    actions.appendChild(actionButton("Delete from history", "delete-group", group));
    toolbar.appendChild(actions);
    var status = document.createElement("span");
    status.className = "history-group-status";
    status.setAttribute("role", "status");
    toolbar.appendChild(status);
    body.appendChild(toolbar);
    group.cards.forEach(function (card) { body.appendChild(card); });
    details.appendChild(body);
    return details;
  }

  function groupCards(list) {
    var cards = [];
    Array.prototype.forEach.call(list.children, function (child) {
      if (child && child.matches && child.matches("[data-history-batch]")) cards.push(child);
    });
    if (!cards.length) return;
    var groups = [];
    var byKey = {};
    cards.forEach(function (card) {
      var source = card.getAttribute("data-history-source") || "";
      var batch = card.getAttribute("data-history-batch") || "legacy-" + source;
      var key = source + "|" + batch;
      var group = byKey[key];
      if (!group) {
        group = {
          key: key, source: source, batch: batch,
          url: card.getAttribute("data-history-url") || "",
          at: card.getAttribute("data-history-at") || "",
          legacy: batch.indexOf("legacy-") === 0,
          cards: []
        };
        byKey[key] = group;
        groups.push(group);
      }
      group.cards.push(card);
      if (!group.url) group.url = card.getAttribute("data-history-url") || "";
    });
    var only = groups.length === 1;
    groups.forEach(function (group) {
      list.appendChild(buildGroup(group, only));
    });
  }

  lists.forEach(groupCards);

  function groupOf(element) {
    return element.closest ? element.closest(".history-group") : null;
  }

  function statusOf(group) {
    return group && group.el ? group.el.querySelector(".history-group-status") : null;
  }

  async function syncTags(group, button) {
    var status = statusOf(group);
    var ids = [];
    group.el.querySelectorAll("[data-ao3-work]").forEach(function (card) {
      var id = card.getAttribute("data-ao3-work");
      if (id) ids.push(id);
    });
    if (!ids.length) { setStatus(status, "No AO3 works in this group.", "error"); return; }
    setBusy(group, true);
    setStatus(status, "Starting AO3 tag sync for " + ids.length + " work" + (ids.length === 1 ? "" : "s") + "…");
    try {
      var body = new URLSearchParams();
      ids.forEach(function (id) { body.append("work_id", id); });
      var response = await fetch("/downloads/ao3/history/retry", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
        body: body.toString()
      });
      var data = {};
      try { data = await response.json(); } catch (e) {}
      if (!response.ok || !data.ok) throw new Error(data.error || "Could not start tag sync.");
      setStatus(status, "AO3 tag sync started for " + ids.length + " work" + (ids.length === 1 ? "" : "s") + ". Progress updates on the work cards.");
    } catch (error) {
      setBusy(group, false);
      setStatus(status, error.message, "error");
    }
  }

  async function checkUpdates(group, button) {
    var status = statusOf(group);
    var cards = Array.prototype.slice.call(group.el.querySelectorAll("[data-ao3-work]"));
    if (!cards.length) { setStatus(status, "No AO3 works in this group.", "error"); return; }
    setBusy(group, true);
    var queued = 0, upToDate = 0;
    try {
      for (var i = 0; i < cards.length; i++) {
        var card = cards[i];
        var id = card.getAttribute("data-ao3-work");
        var title = (card.querySelector(".download-history-title") || {}).textContent || ("AO3 " + id);
        setStatus(status, "Checking updates " + (i + 1) + "/" + cards.length + ": " + title + "…");
        var result = await post("/downloads/ao3/history/update", { work_id: id });
        if (result.queued) queued++;
        else upToDate++;
      }
      setStatus(status, "Checked " + cards.length + " work" + (cards.length === 1 ? "" : "s") + ": " + queued + " queued, " + upToDate + " up to date.", "ok");
    } catch (error) {
      setStatus(status, "Stopped at " + (upToDate + queued + 1) + "/" + cards.length + ": " + error.message, "error");
    } finally {
      setBusy(group, false);
    }
  }

  function rowRedownload(group, card) {
    if (group.source === "ao3") {
      var ao3 = card.querySelector("[data-redownload-ao3]");
      if (!ao3) return Promise.resolve(null);
      return post("/downloads/ao3/history/redownload", {
        work_id: ao3.getAttribute("data-work-id"),
        format: ao3.getAttribute("data-format") || ""
      });
    }
    if (group.source === "ranobelib") {
      var ranobe = card.querySelector("[data-redownload-ranobe]");
      if (!ranobe) return Promise.resolve(null);
      return post("/downloads/ranobelib/history/redownload", { key: ranobe.getAttribute("data-key") });
    }
    var attr = {
      ffn: "data-ffn-history-redownload",
      wattpad: "data-wattpad-history-redownload",
      ficbook: "data-ficbook-history-redownload",
      fanficfare: "data-fanficfare-history-redownload"
    }[group.source];
    if (!attr) return Promise.resolve(null);
    var button = card.querySelector("[" + attr + "]");
    if (!button) return Promise.resolve(null);
    var fileID = button.getAttribute(attr);
    return fetch("/books/" + encodeURIComponent(fileID) + "/redownload", {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
      body: ""
    }).then(async function (response) {
      var data = {};
      try { data = await response.json(); } catch (e) {}
      if (!response.ok || !data.ok) throw new Error(data.error || "Could not start redownload.");
      return data;
    });
  }

  async function redownloadAll(group, button) {
    var status = statusOf(group);
    var cards = Array.prototype.slice.call(group.el.querySelectorAll(".download-history-card"));
    var targets = cards;
    if (!targets.length) { setStatus(status, "No works in this group.", "error"); return; }
    showConfirm("Redownload all " + targets.length + " work" + (targets.length === 1 ? "" : "s") + " in this history group? Existing library files will be replaced.", async function () {
      setBusy(group, true);
      var queued = 0;
      try {
        for (var i = 0; i < targets.length; i++) {
          setStatus(status, "Queueing redownload " + (i + 1) + "/" + targets.length + "…");
          var result = await rowRedownload(group, targets[i]);
          if (result) queued++;
        }
        setStatus(status, "Queueing finished for " + targets.length + " work" + (targets.length === 1 ? "" : "s") + ". Open Download queue to follow the downloads.", "ok");
      } catch (error) {
        setStatus(status, "Stopped at " + (queued + 1) + "/" + targets.length + ": " + error.message, "error");
      } finally {
        setBusy(group, false);
      }
    });
  }

  async function deleteGroup(group, button) {
    var status = statusOf(group);
    showConfirm("Remove this request group (" + group.cards.length + " work" + (group.cards.length === 1 ? "" : "s") + ") from history? Books, tags and source links stay.", async function () {
      try {
        setBusy(group, true);
        await post("/downloads/history/delete-group", { source: group.source, batch: group.batch });
        window.location.reload();
      } catch (error) {
        setBusy(group, false);
        setStatus(status, error.message, "error");
      }
    });
  }

  document.addEventListener("click", function (event) {
    var button = event.target.closest ? event.target.closest("[data-history-action]") : null;
    if (!button) return;
    var groupEl = groupOf(button);
    if (!groupEl) return;
    var group = groupEl._historyGroup;
    if (!group) return;
    var action = button.getAttribute("data-history-action");
    if (action === "sync-tags") syncTags(group, button);
    else if (action === "check-updates") checkUpdates(group, button);
    else if (action === "redownload-all") redownloadAll(group, button);
    else if (action === "delete-group") deleteGroup(group, button);
  });
})();
