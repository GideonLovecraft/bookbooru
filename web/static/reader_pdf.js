(function () {
  "use strict";

  var cfg = window.BOOKBOORU_READER;
  if (!cfg || cfg.type !== "pdf") return;

  if (typeof pdfjsLib === "undefined") {
    var stage = document.getElementById("pdf-stage");
    if (stage) stage.textContent = "PDF.js failed to load.";
    return;
  }
  pdfjsLib.GlobalWorkerOptions.workerSrc = "/static/vendor/pdf.worker.min.js";

  var canvas = document.getElementById("pdf-canvas");
  var ctx = canvas.getContext("2d");
  var stageEl = document.getElementById("pdf-stage");
  var pageLabel = document.getElementById("pdf-page");
  var progressLabel = document.getElementById("reader-progress");
  var doc = null;
  var pageNum = 1;
  var numPages = 0;
  var renderTask = null;
  var renderToken = 0;

  function initialPage() {
    if (cfg.locatorType === "page") {
      var n = parseInt(cfg.locator, 10);
      if (n > 0) return n;
    }
    if (cfg.percent > 0 && numPages > 0) {
      return Math.max(1, Math.round(cfg.percent * numPages));
    }
    return 1;
  }

  function saveProgress(keepalive) {
    if (!numPages) return;
    var pct = pageNum / numPages;
    var body = JSON.stringify({
      locator_type: "page",
      locator: String(pageNum),
      percent: pct
    });
    if (keepalive && navigator.sendBeacon) {
      navigator.sendBeacon(cfg.endpoints.progress, new Blob([body], { type: "application/json" }));
      return;
    }
    fetch(cfg.endpoints.progress, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: body
    }).catch(function () {});
  }

  function updateChrome() {
    if (pageLabel) pageLabel.textContent = pageNum + " / " + numPages;
    if (progressLabel) progressLabel.textContent = Math.round((pageNum / numPages) * 100) + "%";
  }

  function render(n) {
    if (!doc) return;
    n = Math.min(Math.max(n, 1), numPages);
    pageNum = n;
    updateChrome();
    var token = ++renderToken;
    if (renderTask) {
      try { renderTask.cancel(); } catch (e) {}
      renderTask = null;
    }
    doc.getPage(n).then(function (page) {
      if (token !== renderToken) return;
      var base = page.getViewport({ scale: 1 });
      var availableW = Math.max(240, (stageEl ? stageEl.clientWidth : window.innerWidth) - 32);
      var availableH = Math.max(240, (stageEl ? stageEl.clientHeight : window.innerHeight) - 32);
      var scale = Math.max(0.4, Math.min(3, availableW / base.width, availableH / base.height));
      var viewport = page.getViewport({ scale: scale });
      var dpr = window.devicePixelRatio || 1;
      canvas.width = Math.floor(viewport.width * dpr);
      canvas.height = Math.floor(viewport.height * dpr);
      canvas.style.width = viewport.width + "px";
      canvas.style.height = viewport.height + "px";
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      renderTask = page.render({ canvasContext: ctx, viewport: viewport });
      return renderTask.promise;
    }).then(function () {
      if (token === renderToken) saveProgress(false);
    }).catch(function () {});
  }

  pdfjsLib.getDocument(cfg.file).promise.then(function (loaded) {
    doc = loaded;
    numPages = doc.numPages;
    requestAnimationFrame(function () { render(initialPage()); });
  }).catch(function () {
    if (stageEl) stageEl.textContent = "This PDF could not be opened.";
  });

  var prev = document.getElementById("pdf-prev");
  var next = document.getElementById("pdf-next");
  if (prev) prev.addEventListener("click", function () { render(pageNum - 1); });
  if (next) next.addEventListener("click", function () { render(pageNum + 1); });

  document.addEventListener("keydown", function (e) {
    if (e.target && /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
    if (e.key === "ArrowRight" || e.key === "PageDown") render(pageNum + 1);
    else if (e.key === "ArrowLeft" || e.key === "PageUp") render(pageNum - 1);
  });

  var resizeTimer = null;
  window.addEventListener("resize", function () {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(function () { render(pageNum); }, 200);
  });

  window.addEventListener("beforeunload", function () { saveProgress(true); });

  function bookmarkPage(bookmark) {
    if (bookmark.locator_type === "page") {
      var n = parseInt(bookmark.locator, 10);
      if (n > 0) return n;
    }
    var pct = parseFloat(bookmark.locator);
    if (!isNaN(pct) && numPages > 0) return Math.max(1, Math.round(pct * numPages));
    return 0;
  }

  var dialog = document.getElementById("bookmarks-dialog");
  var list = document.getElementById("bookmark-list");
  var add = document.getElementById("bookmark-add");
  var open = document.getElementById("bookmarks-btn");
  var close = document.getElementById("bookmarks-close");

  function renderBookmarks(bookmarks) {
    if (!list) return;
    list.innerHTML = "";
    if (!bookmarks.length) {
      var empty = document.createElement("p");
      empty.className = "reader-msg";
      empty.textContent = "No bookmarks yet.";
      list.appendChild(empty);
      return;
    }
    bookmarks.forEach(function (bookmark) {
      var row = document.createElement("div");
      row.className = "bookmark-row";
      var go = document.createElement("button");
      go.type = "button";
      go.className = "bookmark-go";
      var page = bookmarkPage(bookmark);
      go.textContent = page > 0 ? "p. " + page : "Go";
      go.addEventListener("click", function () {
        if (page > 0) render(page);
        if (dialog) dialog.close();
      });
      var note = document.createElement("span");
      note.className = "bookmark-note";
      note.textContent = bookmark.note || bookmark.created_at || "";
      var del = document.createElement("button");
      del.type = "button";
      del.className = "bookmark-del";
      del.textContent = "×";
      del.addEventListener("click", function () {
        fetch(cfg.endpoints.bookmarks + "/" + bookmark.id, { method: "DELETE" }).then(loadBookmarks);
      });
      row.appendChild(go);
      row.appendChild(note);
      row.appendChild(del);
      list.appendChild(row);
    });
  }

  function loadBookmarks() {
    fetch(cfg.endpoints.bookmarks)
      .then(function (r) { return r.json(); })
      .then(renderBookmarks)
      .catch(function () {});
  }

  if (list) {
    loadBookmarks();
    if (add) add.addEventListener("click", function () {
      fetch(cfg.endpoints.bookmarks, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ locator_type: "page", locator: String(pageNum), note: "" })
      }).then(loadBookmarks);
    });
    if (open) open.addEventListener("click", function () {
      loadBookmarks();
      dialog.showModal();
    });
    if (close) close.addEventListener("click", function () { dialog.close(); });
  }
})();
