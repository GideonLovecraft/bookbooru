(function () {
  "use strict";
  var pageRoot = document.getElementById("wattpad-page");
  var results = document.getElementById("wattpad-results");
  if (!pageRoot || !results) return;
  var csrf = pageRoot.getAttribute("data-csrf") || "";
  var WATTPAD_STORAGE = "bookbooru_wattpad_loader";
  var state = { page: null, pages: [], rootURL: "", url: "", selected: {} };
  var $ = function (id) { return document.getElementById(id); };

  function setFlash(text, kind) {
    if (!window.showActionFlash) return;
    var html = window.escapeHTML ? escapeHTML(text || "") : (text || "");
    showActionFlash(html, kind === "error" ? "err" : kind === "warn" ? "warn" : "ok");
  }

  async function post(url, body) {
    var response = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
      body: body.toString()
    });
    var data = {};
    try { data = await response.json(); } catch (e) {}
    if (!response.ok || !data.ok) throw new Error(data.error || "Request failed.");
    return data;
  }

  function saveState() {
    try {
      localStorage.setItem(WATTPAD_STORAGE, JSON.stringify({
        page: state.page, pages: state.pages, rootURL: state.rootURL,
        url: state.url, selected: state.selected
      }));
    } catch (e) { /* selection just won't survive reload */ }
  }

  function findLoadedURL(url) {
    if (!url) return null;
    for (var i = 0; i < state.pages.length; i++) {
      if (state.pages[i].url === url) return state.pages[i];
    }
    return null;
  }

  function rememberPage(page) {
    if (!page) return;
    var found = false;
    for (var i = 0; i < state.pages.length; i++) {
      if ((page.page && String(state.pages[i].page) === String(page.page)) ||
          (page.url && state.pages[i].url === page.url)) {
        state.pages[i] = page;
        found = true;
        break;
      }
    }
    if (!found) state.pages.push(page);
    state.pages.sort(function (a, b) { return (Number(a.page) || 0) - (Number(b.page) || 0); });
  }

  function loadedWorkCount() {
    var seen = {}, count = 0;
    state.pages.forEach(function (p) {
      (p.works || []).forEach(function (w) {
        var key = String(w.id);
        if (!seen[key]) { seen[key] = true; count++; }
      });
    });
    return count;
  }

  function updateSummary() {
    var el = $("wattpad-summary");
    if (!el) return;
    var page = state.page;
    if (!page) { el.textContent = ""; return; }
    var text = "Found " + (page.total || 0) + " stor" + (page.total === 1 ? "y" : "ies") +
      " · page " + (page.page || 1);
    if (page.works && page.works.length) text += " · showing " + page.works.length;
    text += " · " + state.pages.length + " page" + (state.pages.length === 1 ? "" : "s") +
      " loaded (" + loadedWorkCount() + " unique stories)";
    el.textContent = text;
  }

  function renderPagesBar() {
    var bar = $("wattpad-pages");
    if (!bar) return;
    bar.textContent = "";
    if (!state.pages.length) {
      bar.hidden = true;
      updateSummary();
      return;
    }
    bar.hidden = false;
    state.pages.forEach(function (p, index) {
      var button = document.createElement("button");
      button.type = "button";
      button.className = "wattpad-page-btn" + (state.page && state.page.url === p.url ? " active" : "");
      if (state.page && state.page.url === p.url) button.setAttribute("aria-current", "page");
      button.textContent = "Page " + (p.page || index + 1) + (p.works && p.works.length ? " · " + p.works.length : "");
      button.title = "Show this loaded result page" + (p.url ? " — " + p.url : "");
      button.addEventListener("click", function () { showPage(p); });
      bar.appendChild(button);
    });
    updateSummary();
  }

  function showPage(page) {
    if (!page) return;
    state.page = page;
    render(page);
    renderPagesBar();
    saveState();
  }

  function updateCount() {
    var el = $("wattpad-count");
    var selected = Object.keys(state.selected).length;
    if (el) el.textContent = selected + " selected (across loaded pages)";
    var boxes = Array.prototype.slice.call(document.querySelectorAll("#wattpad-results input[data-wattpad-id]"));
    var all = $("wattpad-all");
    if (all) all.checked = boxes.length > 0 && boxes.every(function (cb) { return cb.checked; });
  }

  function partCount(w) {
    return Number(w.numParts || w.partCount || (w.parts && w.parts.length) || 0);
  }

  function bitsFor(w) {
    var bits = [];
    if (w.author) bits.push("by " + w.author);
    if (w.mature) bits.push("Mature");
    else if (w.rating) bits.push(w.rating);
    if (w.status === "complete") bits.push("Complete");
    if (w.length) bits.push(w.length.toLocaleString() + " chars");
    var parts = partCount(w);
    if (parts) bits.push(parts + " parts");
    if (w.readCount) bits.push(w.readCount.toLocaleString() + " reads");
    if (w.voteCount) bits.push(w.voteCount.toLocaleString() + " votes");
    if (w.commentCount) bits.push(w.commentCount.toLocaleString() + " comments");
    if (w.language) bits.push(w.language);
    return bits.join(" · ");
  }

  function render(page) {
    state.page = page;
    results.textContent = "";
    var hasWorks = !!(page && page.works && page.works.length);
    $("wattpad-controls").hidden = !hasWorks;
    $("wattpad-prev").disabled = !page || !page.prev_url;
    $("wattpad-next").disabled = !page || !page.next_url;
    if (!hasWorks) {
      var empty = document.createElement("p");
      empty.className = "wattpad-hint";
      empty.textContent = page ? "No Wattpad results found." : "";
      results.appendChild(empty);
      updateCount();
      updateSummary();
      return;
    }
    page.works.forEach(function (w) {
      var row = document.createElement("div");
      row.className = "wattpad-work";
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.dataset.wattpadId = String(w.id);
      cb.checked = !!state.selected[String(w.id)];
      cb.addEventListener("change", function () {
        if (cb.checked) state.selected[String(w.id)] = w;
        else delete state.selected[String(w.id)];
        updateCount();
        saveState();
      });
      var main = document.createElement("div");
      main.className = "wattpad-work-main";
      var h = document.createElement("h3");
      var a = document.createElement("a");
      a.href = w.url;
      a.target = "_blank";
      a.rel = "noopener";
      a.textContent = w.title || ("Wattpad story " + w.id);
      h.appendChild(a);
      main.appendChild(h);
      var meta = document.createElement("div");
      meta.className = "wattpad-work-meta";
      meta.textContent = bitsFor(w);
      main.appendChild(meta);
      var tags = document.createElement("div");
      tags.className = "wattpad-work-tags";
      [].concat(w.categories || [], w.tags || []).forEach(function (name) {
        var tag = document.createElement("span");
        tag.className = "wattpad-tag";
        tag.textContent = name;
        tags.appendChild(tag);
      });
      main.appendChild(tags);
      row.appendChild(cb);
      row.appendChild(main);
      results.appendChild(row);
    });
    updateCount();
    updateSummary();
  }

  function resetLoaded() {
    state.page = null;
    state.pages = [];
    state.rootURL = "";
    state.url = "";
    state.selected = {};
    results.textContent = "";
    var pages = $("wattpad-pages");
    if (pages) { pages.textContent = ""; pages.hidden = true; }
    var summary = $("wattpad-summary");
    if (summary) summary.textContent = "";
    var controls = $("wattpad-controls");
    if (controls) controls.hidden = true;
  }

  async function getPage(url) {
    var cached = findLoadedURL(url);
    if (cached) return cached;
    var data = await post("/downloads/wattpad/search", new URLSearchParams({ url: url }));
    rememberPage(data.page);
    return data.page;
  }

  async function walkAllPages(onPage) {
    var start = state.rootURL || (state.page && state.page.url);
    if (!start) throw new Error("Load a Wattpad search first.");
    var seen = {}, url = start, count = 0;
    while (url && !seen[url]) {
      seen[url] = true;
      if (!findLoadedURL(url)) setFlash("Loading Wattpad result page " + (state.pages.length + 1) + "…", "");
      var page = await getPage(url);
      count++;
      await onPage(page, count);
      url = page.next_url;
    }
    renderPagesBar();
    return count;
  }

  async function load(url, resetSelection) {
    if (!url) { setFlash("Paste a Wattpad query or URL.", "error"); return; }
    if (resetSelection) resetLoaded();
    var button = $("wattpad-load");
    button.disabled = true;
    setFlash("Loading Wattpad…", "");
    try {
      var data = await post("/downloads/wattpad/search", new URLSearchParams({ url: url }));
      if (resetSelection) {
        state.url = url;
        $("wattpad-url").value = url;
      }
      if (resetSelection || !state.rootURL) state.rootURL = data.page.url || url;
      rememberPage(data.page);
      state.page = data.page;
      render(data.page);
      renderPagesBar();
      saveState();
      setFlash("Loaded Wattpad results.", "ok");
    } catch (error) {
      setFlash(error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  function navigate(url) {
    if (!url) return;
    var cached = findLoadedURL(url);
    if (cached) showPage(cached);
    else load(url, false);
  }

  function queueParams(works) {
    var formatEl = $("wattpad-format");
    var params = { format: formatEl ? formatEl.value : "epub", id: [], title: [], chapters: [] };
    works.forEach(function (w) {
      params.id.push(String(w.id));
      params.title.push(w.title || "");
      params.chapters.push(String(partCount(w) || ""));
    });
    Object.assign(params, window.downloadScopeFields ? window.downloadScopeFields() : {});
    return params;
  }

  function bodyFor(params) {
    var body = new URLSearchParams();
    Object.keys(params).forEach(function (key) {
      var value = params[key];
      if (Array.isArray(value)) value.forEach(function (item) { body.append(key, item || ""); });
      else body.set(key, value == null ? "" : String(value));
    });
    return body;
  }

  async function queueSelected() {
    var works = Object.keys(state.selected).map(function (k) { return state.selected[k]; });
    if (!works.length) { setFlash("Select at least one Wattpad story.", "error"); return; }
    var button = $("wattpad-queue");
    button.disabled = true;
    try {
      var data = await post("/downloads/wattpad/queue", bodyFor(queueParams(works)));
      setFlash("Queued " + data.queued + " Wattpad stor" + (data.queued === 1 ? "y" : "ies") +
        (data.skipped ? "; skipped " + data.skipped + " already present/queued" : "") +
        ". Open Download queue to track it.", "ok");
    } catch (error) {
      setFlash(error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  function loadAllPages() {
    if (!state.page) { setFlash("Load a Wattpad page first.", "error"); return; }
    showConfirm("Load every Wattpad result page? This does not queue any downloads.", doLoadAllPages);
  }

  async function doLoadAllPages() {
    if (!state.page) { setFlash("Load a Wattpad page first.", "error"); return; }
    var button = $("wattpad-load-all");
    button.disabled = true;
    try {
      await walkAllPages(async function () {});
      if (state.pages.length && !findLoadedURL(state.page && state.page.url)) state.page = state.pages[0];
      if (state.page) render(state.page);
      renderPagesBar();
      saveState();
      setFlash("Loaded " + state.pages.length + " Wattpad page" + (state.pages.length === 1 ? "" : "s") +
        " (" + loadedWorkCount() + " unique stories).", "ok");
    } catch (error) {
      setFlash("Stopped after " + state.pages.length + " page" + (state.pages.length === 1 ? "" : "s") + ": " + error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  function queueAllPages() {
    if (!state.page) { setFlash("Load a Wattpad page first.", "error"); return; }
    showConfirm("Queue every story in this Wattpad search? This loads any missing result pages from the start and queues all stories.", doQueueAllPages);
  }

  async function doQueueAllPages() {
    if (!state.page) { setFlash("Load a Wattpad page first.", "error"); return; }
    var button = $("wattpad-queue-all");
    button.disabled = true;
    var queued = 0, skipped = 0, queuedPages = 0;
    try {
      await walkAllPages(async function (page) {
        var works = page.works || [];
        if (!works.length) return;
        setFlash("Queueing Wattpad page " + (page.page || (queuedPages + 1)) + " (" + works.length + " stories)…", "");
        var r = await post("/downloads/wattpad/queue", bodyFor(queueParams(works)));
        queued += r.queued || 0;
        skipped += r.skipped || 0;
        queuedPages++;
      });
      renderPagesBar();
      saveState();
      setFlash("Queued " + queued + " Wattpad stor" + (queued === 1 ? "y" : "ies") +
        (skipped ? "; skipped " + skipped + " already present/queued" : "") + " from " +
        state.pages.length + " loaded page" + (state.pages.length === 1 ? "" : "s") + ".",
        "ok");
    } catch (error) {
      setFlash("Stopped after queueing " + queued + " stor" + (queued === 1 ? "y" : "ies") + " from " +
        queuedPages + " page" + (queuedPages === 1 ? "" : "s") + ": " + error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  function restore() {
    var raw;
    try { raw = localStorage.getItem(WATTPAD_STORAGE); } catch (e) { return; }
    if (!raw) return;
    try {
      var s = JSON.parse(raw);
      if (!s || !s.page || !s.page.works) return;
      state.page = s.page;
      state.pages = Array.isArray(s.pages) ? s.pages : [s.page];
      state.rootURL = s.rootURL || (state.pages[0] && state.pages[0].url) || s.page.url || s.url || "";
      state.url = s.url || s.page.url || "";
      state.selected = s.selected || {};
      $("wattpad-url").value = state.url;
      render(state.page);
      renderPagesBar();
    } catch (e) { /* ignore stale Wattpad state */ }
  }

  $("wattpad-load").addEventListener("click", function () {
    load($("wattpad-url").value.trim(), true);
  });
  $("wattpad-prev").addEventListener("click", function () {
    if (state.page && state.page.prev_url) navigate(state.page.prev_url);
  });
  $("wattpad-next").addEventListener("click", function () {
    if (state.page && state.page.next_url) navigate(state.page.next_url);
  });
  $("wattpad-all").addEventListener("change", function () {
    var on = this.checked;
    results.querySelectorAll("input[data-wattpad-id]").forEach(function (cb) {
      cb.checked = on;
      cb.dispatchEvent(new Event("change"));
    });
  });
  $("wattpad-queue").addEventListener("click", queueSelected);
  $("wattpad-load-all").addEventListener("click", loadAllPages);
  $("wattpad-queue-all").addEventListener("click", queueAllPages);
  $("wattpad-queue-all-url").addEventListener("click", async function () {
    var url = $("wattpad-url").value.trim();
    if (!url) { setFlash("Paste a Wattpad URL.", "error"); return; }
    var params = { source: "wattpad", url: url, format: $("wattpad-format").value || "epub" };
    Object.assign(params, window.downloadScopeFields ? window.downloadScopeFields() : {});
    this.disabled = true;
    try {
      await post("/downloads/queue-all", bodyFor(params));
      setFlash("Downloading every Wattpad result page in the background. Stories will appear in Download → Queue.", "ok");
    } catch (error) { setFlash(error.message, "error"); }
    finally { this.disabled = false; }
  });
  if (window.location.hash) $("wattpad-url").value = decodeURIComponent(window.location.hash.slice(1));
  restore();
})();
