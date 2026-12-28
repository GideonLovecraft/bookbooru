(function () {
  "use strict";
  var flash = document.getElementById("ffn-flash");
  var results = document.getElementById("ffn-results");
  if (!flash || !results) return;
  var csrf = document.getElementById("ffn-page").getAttribute("data-csrf") || "";
  var FFN_STORAGE = "bookbooru_ffn_loader";
  var state = { page: null, pages: [], rootURL: "", url: "", selected: {} };
  var authMessage = document.getElementById("ffn-auth-msg");
  var authStatus = document.getElementById("ffn-auth-status");
  var authTimer = null;
  var $ = function (id) { return document.getElementById(id); };

  function showTextNotice(text, kind) {
    if (!text || !window.showActionFlash) return false;
    var html = window.escapeHTML ? escapeHTML(text) : text;
    showActionFlash(html, kind === "error" ? "err" : kind === "warn" ? "warn" : "ok");
    return true;
  }

  function setFlash(text, kind) {
    if (flash) flash.textContent = "";
    if (showTextNotice(text, kind)) return;
    if (!flash) return;
    flash.textContent = text || "";
    flash.className = "ffn-flash" + (kind ? " " + kind : "");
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
      localStorage.setItem(FFN_STORAGE, JSON.stringify({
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
    var el = $("ffn-summary");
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
    var bar = $("ffn-pages");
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
      button.className = "ffn-page-btn" + (state.page && state.page.url === p.url ? " active" : "");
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
    var el = $("ffn-count");
    var selected = Object.keys(state.selected).length;
    if (el) el.textContent = selected + " selected (across loaded pages)";
    var boxes = Array.prototype.slice.call(document.querySelectorAll("#ffn-results input[data-ffn-id]"));
    var all = $("ffn-all");
    if (all) all.checked = boxes.length > 0 && boxes.every(function (cb) { return cb.checked; });
  }

  function bitsFor(w) {
    var bits = [];
    if (w.author) bits.push("by " + w.author);
    if (w.rating) bits.push(w.rating);
    if (w.status === "complete") bits.push("Complete");
    if (w.words) bits.push(w.words.toLocaleString() + " words");
    if (w.chapter_count) bits.push(w.chapter_count + " chapters");
    if (w.reviews) bits.push(w.reviews.toLocaleString() + " reviews");
    if (w.favs) bits.push(w.favs.toLocaleString() + " favs");
    if (w.updated) bits.push("updated " + w.updated);
    return bits.join(" · ");
  }

  function render(page) {
    state.page = page;
    results.textContent = "";
    var hasWorks = !!(page && page.works && page.works.length);
    $("ffn-controls").hidden = !hasWorks;
    $("ffn-prev").disabled = !page || !page.prev_url;
    $("ffn-next").disabled = !page || !page.next_url;
    if (!hasWorks) {
      var empty = document.createElement("p");
      empty.className = "ffn-hint";
      empty.textContent = page ? "No FFN results found." : "";
      results.appendChild(empty);
      updateCount();
      updateSummary();
      return;
    }
    page.works.forEach(function (w) {
      var row = document.createElement("div");
      row.className = "ffn-work";
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.dataset.ffnId = String(w.id);
      cb.checked = !!state.selected[String(w.id)];
      cb.addEventListener("change", function () {
        if (cb.checked) state.selected[String(w.id)] = w;
        else delete state.selected[String(w.id)];
        updateCount();
        saveState();
      });
      var main = document.createElement("div");
      main.className = "ffn-work-main";
      var h = document.createElement("h3");
      var a = document.createElement("a");
      a.href = w.url;
      a.target = "_blank";
      a.rel = "noopener";
      a.textContent = w.title || ("FFN story " + w.id);
      h.appendChild(a);
      main.appendChild(h);
      var meta = document.createElement("div");
      meta.className = "ffn-work-meta";
      meta.textContent = bitsFor(w);
      main.appendChild(meta);
      var tags = document.createElement("div");
      tags.className = "ffn-work-tags";
      [].concat(w.fandoms || [], w.genres || [], w.characters || [], w.relationships || []).forEach(function (name) {
        var tag = document.createElement("span");
        tag.className = "ffn-tag";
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
    state.selected = {};
    results.textContent = "";
    var pages = $("ffn-pages");
    if (pages) { pages.textContent = ""; pages.hidden = true; }
    var summary = $("ffn-summary");
    if (summary) summary.textContent = "";
    var controls = $("ffn-controls");
    if (controls) controls.hidden = true;
  }

  async function getPage(url) {
    var cached = findLoadedURL(url);
    if (cached) return cached;
    var data = await post("/downloads/ffn/search", new URLSearchParams({ url: url }));
    rememberPage(data.page);
    return data.page;
  }

  async function walkAllPages(onPage) {
    var start = state.rootURL || (state.page && state.page.url);
    if (!start) throw new Error("Load an FFN search first.");
    var seen = {}, url = start, count = 0;
    while (url && !seen[url]) {
      seen[url] = true;
      if (!findLoadedURL(url)) setFlash("Loading FFN result page " + (state.pages.length + 1) + "…", "");
      var page = await getPage(url);
      count++;
      await onPage(page, count);
      url = page.next_url;
    }
    renderPagesBar();
    return count;
  }

  async function load(url, resetSelection) {
    if (!url) { setFlash("Paste an FFN URL.", "error"); return; }
    if (resetSelection) resetLoaded();
    var button = $("ffn-load");
    button.disabled = true;
    setFlash("Loading FFN…", "");
    try {
      var data = await post("/downloads/ffn/search", new URLSearchParams({ url: url }));
      state.url = url;
      if (resetSelection || !state.rootURL) state.rootURL = data.page.url || url;
      rememberPage(data.page);
      state.page = data.page;
      $("ffn-url").value = url;
      render(data.page);
      renderPagesBar();
      saveState();
      setFlash("Loaded FFN results.", "ok");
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
    var formatEl = $("ffn-format");
    var params = { format: formatEl ? formatEl.value : "epub", id: [], url: [], title: [], chapters: [] };
    works.forEach(function (w) {
      params.id.push(String(w.id));
      params.url.push(w.url || "");
      params.title.push(w.title || "");
      params.chapters.push(String(w.chapter_count || ""));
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
    if (!works.length) { setFlash("Select at least one FFN story.", "error"); return; }
    var button = $("ffn-queue");
    button.disabled = true;
    try {
      var data = await post("/downloads/ffn/queue", bodyFor(queueParams(works)));
      setFlash("Queued " + data.queued + " FFN stor" + (data.queued === 1 ? "y" : "ies") +
        (data.skipped ? "; skipped " + data.skipped + " already present/queued" : "") +
        ". Open Download queue to track it.", "ok");
    } catch (error) {
      setFlash(error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  function loadAllPages() {
    if (!state.page) { setFlash("Load an FFN page first.", "error"); return; }
    showConfirm("Load every FFN result page? This does not queue any downloads.", doLoadAllPages);
  }

  async function doLoadAllPages() {
    if (!state.page) { setFlash("Load an FFN page first.", "error"); return; }
    var button = $("ffn-load-all");
    button.disabled = true;
    try {
      var count = await walkAllPages(async function () {});
      if (state.pages.length && !findLoadedURL(state.page && state.page.url)) state.page = state.pages[0];
      if (state.page) render(state.page);
      renderPagesBar();
      saveState();
      setFlash("Loaded " + state.pages.length + " FFN page" + (state.pages.length === 1 ? "" : "s") +
        " (" + loadedWorkCount() + " unique stories).", "ok");
    } catch (error) {
      setFlash("Stopped after " + state.pages.length + " page" + (state.pages.length === 1 ? "" : "s") + ": " + error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  function queueAllPages() {
    if (!state.page) { setFlash("Load an FFN page first.", "error"); return; }
    showConfirm("Queue every story in this FFN search? This loads any missing result pages from the start and queues all stories.", doQueueAllPages);
  }

  async function doQueueAllPages() {
    if (!state.page) { setFlash("Load an FFN page first.", "error"); return; }
    var button = $("ffn-queue-all");
    button.disabled = true;
    var queued = 0, skipped = 0, queuedPages = 0;
    try {
      await walkAllPages(async function (page) {
        var works = page.works || [];
        if (!works.length) return;
        setFlash("Queueing FFN page " + (page.page || (queuedPages + 1)) + " (" + works.length + " stories)…", "");
        var r = await post("/downloads/ffn/queue", bodyFor(queueParams(works)));
        queued += r.queued || 0;
        skipped += r.skipped || 0;
        queuedPages++;
      });
      renderPagesBar();
      saveState();
      setFlash("Queued " + queued + " FFN stor" + (queued === 1 ? "y" : "ies") +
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
    try { raw = localStorage.getItem(FFN_STORAGE); } catch (e) { return; }
    if (!raw) return;
    try {
      var s = JSON.parse(raw);
      if (!s || !s.page || !s.page.works) return;
      state.page = s.page;
      state.pages = Array.isArray(s.pages) ? s.pages : [s.page];
      state.rootURL = s.rootURL || (state.pages[0] && state.pages[0].url) || s.page.url || s.url || "";
      state.url = s.url || s.page.url || "";
      state.selected = s.selected || {};
      $("ffn-url").value = state.url;
      render(state.page);
      renderPagesBar();
    } catch (e) { /* ignore stale FFN state */ }
  }

  var lastAuthNotice = "";
  function showAuth(text, kind) {
    text = text || "";
    if (authMessage) authMessage.textContent = "";
    if (!text || text === lastAuthNotice) return;
    lastAuthNotice = text;
    if (showTextNotice(text, kind)) return;
    if (!authMessage) return;
    authMessage.textContent = text;
    authMessage.className = "ffn-flash" + (kind ? " " + kind : "");
  }

  function pollFFNAuth() {
    fetch("/downloads/ffn/auth/window/status", { cache: "no-store" }).then(function (r) { return r.json(); }).then(function (st) {
      if (st.error) { showAuth(st.error, "error"); return; }
      if (st.connected) {
        showAuth("FFN background browser session is connected.", "ok");
        if (authStatus) {
          authStatus.textContent = "Connected" + (st.session_user ? " as " + st.session_user : "") + ".";
          authStatus.classList.add("dl-ok");
        }
        authTimer = setTimeout(pollFFNAuth, 2500);
        return;
      }
      if (st.running) {
        showAuth("Waiting for FanFiction.net to load in its browser window…", "");
        authTimer = setTimeout(pollFFNAuth, 1000);
      } else if (authStatus) {
        authStatus.textContent = "Not connected. Connect FFN browser to start a session.";
        authStatus.classList.remove("dl-ok");
      }
    }).catch(function () { authTimer = setTimeout(pollFFNAuth, 1500); });
  }

  var connect = $("ffn-connect");
  if (connect) connect.addEventListener("click", async function () {
    connect.disabled = true;
    showAuth("Opening FFN browser window…", "");
    if (authTimer) { clearTimeout(authTimer); authTimer = null; }
    try {
      await post("/downloads/ffn/auth/window/start", new URLSearchParams());
      pollFFNAuth();
    } catch (error) {
      showAuth(error.message, "error");
      connect.disabled = false;
    }
  });
  var clear = $("ffn-clear");
  if (clear) clear.addEventListener("click", async function () {
    try {
      await post("/downloads/ffn/auth/clear", new URLSearchParams());
      window.location.reload();
    } catch (error) {
      showAuth(error.message, "error");
    }
  });

  $("ffn-load").addEventListener("click", function () { load($("ffn-url").value.trim(), true); });
  $("ffn-prev").addEventListener("click", function () {
    if (state.page && state.page.prev_url) navigate(state.page.prev_url);
  });
  $("ffn-next").addEventListener("click", function () {
    if (state.page && state.page.next_url) navigate(state.page.next_url);
  });
  $("ffn-all").addEventListener("change", function () {
    var on = this.checked;
    results.querySelectorAll("input[data-ffn-id]").forEach(function (cb) {
      cb.checked = on;
      cb.dispatchEvent(new Event("change"));
    });
  });
  $("ffn-queue").addEventListener("click", queueSelected);
  $("ffn-load-all").addEventListener("click", loadAllPages);
  $("ffn-queue-all").addEventListener("click", queueAllPages);
  $("ffn-queue-all-url").addEventListener("click", async function () {
    var url = $("ffn-url").value.trim();
    if (!url) { setFlash("Paste an FFN URL.", "error"); return; }
    var params = { source: "ffn", url: url, format: $("ffn-format").value || "epub" };
    Object.assign(params, window.downloadScopeFields ? window.downloadScopeFields() : {});
    this.disabled = true;
    try {
      await post("/downloads/queue-all", bodyFor(params));
      setFlash("Downloading every FFN result page in the background. Stories will appear in Download → Queue.", "ok");
    } catch (error) { setFlash(error.message, "error"); }
    finally { this.disabled = false; }
  });
  if (window.location.hash) $("ffn-url").value = decodeURIComponent(window.location.hash.slice(1));
  restore();
})();
