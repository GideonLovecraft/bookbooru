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
  var canvas2 = document.getElementById("pdf-canvas2");
  var ctx2 = canvas2 ? canvas2.getContext("2d") : null;
  var page2 = document.getElementById("pdf-page2");
  var textLayer = document.getElementById("pdf-text-layer");
  var textLayer2 = document.getElementById("pdf-text-layer2");
  var stageEl = document.getElementById("pdf-stage");
  var pageLabel = document.getElementById("pdf-page");
  var progressLabel = document.getElementById("reader-progress");
  var pageInput = document.getElementById("page-input");
  var pageForm = document.getElementById("page-form");
  var findForm = document.getElementById("find-form");
  var findInput = document.getElementById("find-input");
  var spreadBtn = document.getElementById("spread-btn");
  var doc = null;
  var pageNum = 1;
  var numPages = 0;
  var renderToken = 0;
  var twoPages = false;
  var findLockUntil = 0;
  var zoom = 1;
  var fontFamily = document.getElementById("font-family");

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
    var shown = pageNum;
    if (twoPages && pageNum < numPages) shown = pageNum + 1;
    var pct = Math.round((pageNum / numPages) * 100);
    if (pageLabel) {
      pageLabel.textContent = (shown === pageNum ? String(pageNum) : pageNum + "–" + shown) + " / " + numPages + " · " + pct + "%";
    }
    if (pageInput) pageInput.value = String(pageNum);
    if (progressLabel && Date.now() >= findLockUntil) {
      progressLabel.textContent = pct + "%";
    }
  }

  function step(delta) {
    render(pageNum + delta * (twoPages ? 2 : 1));
  }

  function drawHighlights(page, viewport, context, query) {
    if (!query) return;
    page.getTextContent().then(function (content) {
      context.save();
      context.fillStyle = "rgba(255, 213, 79, .55)";
      content.items.forEach(function (item) {
        if (!item.str || item.str.toLowerCase().indexOf(query) < 0) return;
        var tx = pdfjsLib.Util.transform(viewport.transform, item.transform);
        var height = Math.hypot(tx[2], tx[3]);
        var width = item.width * viewport.scale;
        context.fillRect(tx[4], tx[5] - height, width, height * 1.15);
      });
      context.restore();
    }).catch(function () {});
  }

  function renderPage(page, target, context, width, height, highlight, layer) {
    var base = page.getViewport({ scale: 1 });
    var scale = Math.max(0.4, Math.min(3, width / base.width, height / base.height)) * zoom;
    var viewport = page.getViewport({ scale: scale });
    var dpr = window.devicePixelRatio || 1;
    target.width = Math.floor(viewport.width * dpr);
    target.height = Math.floor(viewport.height * dpr);
    target.style.width = viewport.width + "px";
    target.style.height = viewport.height + "px";
    target.hidden = false;
    context.setTransform(dpr, 0, 0, dpr, 0, 0);
    if (layer) {
      layer.innerHTML = "";
      layer.style.setProperty("--scale-factor", viewport.scale);
    }
    var paint = page.render({ canvasContext: context, viewport: viewport }).promise.then(function () {
      drawHighlights(page, viewport, context, highlight);
    });
    var text = layer
      ? page.getTextContent().then(function (content) {
          return pdfjsLib.renderTextLayer({
            textContentSource: content,
            container: layer,
            viewport: viewport,
            textDivs: [],
          }).promise;
        })
      : Promise.resolve();
    return Promise.all([paint, text]);
  }

  function render(n, highlight) {
    if (!doc || isNaN(n)) return;
    n = Math.min(Math.max(n, 1), numPages);
    pageNum = n;
    updateChrome();
    var token = ++renderToken;
    var pages = twoPages && n < numPages ? [n, n + 1] : [n];
    var availableW = Math.max(240, (stageEl ? stageEl.clientWidth : window.innerWidth) - 32);
    var availableH = Math.max(240, (stageEl ? stageEl.clientHeight : window.innerHeight) - 32);
    var perPageW = Math.max(200, (availableW - (pages.length - 1) * 14) / pages.length);
    var second = pages.length > 1;
    if (canvas2) canvas2.hidden = !second;
    if (page2) page2.hidden = !second;
    if (textLayer2) textLayer2.innerHTML = "";
    var work = pages.map(function (pn, idx) {
      return doc.getPage(pn).then(function (page) {
        if (token !== renderToken) return;
        return renderPage(
          page,
          idx === 0 ? canvas : canvas2,
          idx === 0 ? ctx : ctx2,
          perPageW,
          availableH,
          idx === 0 ? highlight : "",
          idx === 0 ? textLayer : textLayer2
        );
      });
    });
    Promise.all(work).then(function () {
      if (token === renderToken) saveProgress(false);
    }).catch(function () {});
  }

  pdfjsLib.getDocument(cfg.file).promise.then(function (loaded) {
    doc = loaded;
    numPages = doc.numPages;
    if (pageInput) { pageInput.max = String(numPages); pageInput.value = String(initialPage()); }
    requestAnimationFrame(function () { render(initialPage()); });
  }).catch(function () {
    if (stageEl) stageEl.textContent = "This PDF could not be opened.";
  });

  var prev = document.getElementById("pdf-prev");
  var next = document.getElementById("pdf-next");
  if (prev) prev.addEventListener("click", function () { step(-1); });
  if (next) next.addEventListener("click", function () { step(1); });

  if (pageForm) pageForm.addEventListener("submit", function (e) {
    e.preventDefault();
    render(parseInt(pageInput.value, 10));
  });

  var fontDec = document.getElementById("font-dec");
  var fontInc = document.getElementById("font-inc");
  if (fontInc) fontInc.addEventListener("click", function () {
    zoom = Math.min(2.5, zoom + 0.15);
    render(pageNum);
  });
  if (fontDec) fontDec.addEventListener("click", function () {
    zoom = Math.max(0.5, zoom - 0.15);
    render(pageNum);
  });
  if (spreadBtn) spreadBtn.addEventListener("click", function () {
    twoPages = !twoPages;
    spreadBtn.textContent = twoPages ? "1 page" : "2 pages";
    render(pageNum);
  });

  function findText(query) {
    query = (query || "").trim().toLowerCase();
    if (!query || !doc) return;
    if (progressLabel) progressLabel.textContent = "Searching…";
    var order = [];
    var i;
    for (i = pageNum; i <= numPages; i++) order.push(i);
    for (i = 1; i < pageNum; i++) order.push(i);
    var at = 0;
    function nextPage() {
      if (at >= order.length) {
        if (progressLabel) {
          findLockUntil = Date.now() + 2200;
          progressLabel.textContent = "Not found";
          setTimeout(updateChrome, 2200);
        }
        return;
      }
      var p = order[at++];
      doc.getPage(p).then(function (page) { return page.getTextContent(); }).then(function (content) {
        var text = content.items.map(function (item) { return item.str; }).join(" ").toLowerCase();
        if (text.indexOf(query) >= 0) {
          findLockUntil = Date.now() + 2200;
          if (progressLabel) progressLabel.textContent = "Found";
          render(p, query);
        } else nextPage();
      }).catch(nextPage);
    }
    nextPage();
  }

  if (findForm) findForm.addEventListener("submit", function (e) {
    e.preventDefault();
    findText(findInput.value);
  });

  if (stageEl) stageEl.addEventListener("wheel", function (e) {
    e.preventDefault();
    step(e.deltaY > 0 ? 1 : -1);
  }, { passive: false });

  document.addEventListener("keydown", function (e) {
    if (e.target && /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
    if (e.key === "ArrowRight" || e.key === "PageDown" || e.key === "ArrowDown" || e.key === " ") {
      e.preventDefault(); step(1);
    } else if (e.key === "ArrowLeft" || e.key === "PageUp" || e.key === "ArrowUp") {
      e.preventDefault(); step(-1);
    } else if (e.key === "Home") {
      e.preventDefault(); render(1);
    } else if (e.key === "End") {
      e.preventDefault(); render(numPages);
    } else if (e.key === "Escape" || e.key === "Backspace") {
      e.preventDefault(); window.location.href = "/books/" + cfg.id;
    }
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
      var pct = page > 0 && numPages > 0 ? Math.round((page / numPages) * 100) : 0;
      go.textContent = page > 0 ? "p. " + page + " / " + numPages + " · " + pct + "%" : "Go";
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
      function post(note) {
        fetch(cfg.endpoints.bookmarks, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ locator_type: "page", locator: String(pageNum), note: note })
        }).then(loadBookmarks);
      }
      if (!doc) { post(""); return; }
      doc.getPage(pageNum).then(function (page) { return page.getTextContent(); }).then(function (content) {
        var text = content.items.map(function (item) { return item.str; }).join(" ").replace(/\s+/g, " ").trim();
        post(text.slice(0, 140));
      }).catch(function () { post(""); });
    });
    if (open) open.addEventListener("click", function () {
      loadBookmarks();
      dialog.showModal();
    });
    if (close) close.addEventListener("click", function () { dialog.close(); });
  }
})();
