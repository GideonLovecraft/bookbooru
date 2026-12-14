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
  var findToggle = document.getElementById("find-toggle");
  var findBar = document.getElementById("find-bar");
  var findClose = document.getElementById("find-close");
  var findPrev = document.getElementById("find-prev");
  var findNext = document.getElementById("find-next");
  var findCount = document.getElementById("find-count");
  var readerSlider = document.getElementById("reader-slider");
  var locationPopover = document.getElementById("location-popover");
  var jumpForm = document.getElementById("jump-form");
  var jumpPage = document.getElementById("jump-page");
  var jumpInfo = document.getElementById("jump-info");
  var displayBtn = document.getElementById("display-btn");
  var displayDialog = document.getElementById("display-dialog");
  var displayClose = document.getElementById("display-close");
  var spreadBtn = document.getElementById("spread-btn");
  var contextMenu = document.getElementById("reader-context-menu");
  var ctxBookmark = document.getElementById("ctx-bookmark");
  var ctxCopy = document.getElementById("ctx-copy");
  var ctxGoogle = document.getElementById("ctx-google");
  var ctxOxford = document.getElementById("ctx-oxford");
  var contextTarget = null;
  var doc = null;
  var pageNum = 1;
  var numPages = 0;
  var visiblePages = [];
  var renderToken = 0;
  var twoPages = false;
  var findLockUntil = 0;
  var zoom = 1;
  window.BookbooruZoom = function (dir) {
    zoom = Math.min(2.5, Math.max(0.5, zoom + (dir > 0 ? 0.15 : -0.15)));
    render(pageNum);
  };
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
    if (jumpPage && numPages) { jumpPage.max = String(numPages); jumpPage.value = String(pageNum); }
    if (jumpInfo && numPages) jumpInfo.textContent = "of " + numPages;
    if (progressLabel && Date.now() >= findLockUntil) {
      progressLabel.textContent = pct + "%";
    }
    var fill = document.getElementById("reader-progress-fill");
    if (fill) fill.style.width = pct + "%";
    if (readerSlider) readerSlider.value = String(pct);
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

  var annotations = cfg.annotations || [];
  var annotationDialog = document.getElementById("annotations-dialog");
  var annotationList = document.getElementById("annotation-list");
  var annotationOpen = document.getElementById("annotations-btn");
  var annotationClose = document.getElementById("annotations-close");
  var annotationAdd = document.getElementById("annotate-add");
  var pendingSelection = null;

  function applyPdfAnnotations(wrap, pn) {
    if (!wrap) return;
    wrap.querySelectorAll(".pdf-annotation").forEach(function (el) { el.remove(); });
    annotations.forEach(function (ann) {
      if (ann.locator_type !== "rects") return;
      var data;
      try { data = JSON.parse(ann.locator); } catch (e) { return; }
      if (!data || data.page !== pn || !data.rects) return;
      data.rects.forEach(function (r) {
        var mark = document.createElement("div");
        mark.className = "pdf-annotation";
        mark.style.left = (r.x * 100) + "%";
        mark.style.top = (r.y * 100) + "%";
        mark.style.width = (r.w * 100) + "%";
        mark.style.height = (r.h * 100) + "%";
        mark.style.background = ann.color || "#ffd54f";
        mark.title = ann.note || ann.quote || "";
        wrap.appendChild(mark);
      });
    });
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
    var wrap = target.closest(".pdf-page-wrap");
    if (wrap) wrap.dataset.page = String(page.pageNumber);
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
      if (token !== renderToken) return;
      applyPdfAnnotations(canvas.closest(".pdf-page-wrap"), pages[0]);
      if (pages[1]) applyPdfAnnotations(canvas2.closest(".pdf-page-wrap"), pages[1]);
      saveProgress(false);
      visiblePages = pages.slice();
      window.dispatchEvent(new CustomEvent("bb-pdf-page", { detail: { page: pages[0], pages: pages } }));
    }).catch(function () {});
  }

  pdfjsLib.getDocument(cfg.file).promise.then(function (loaded) {
    doc = loaded;
    numPages = doc.numPages;
    window.__bbPdf = {
      get doc() { return doc; },
      get page() { return pageNum; },
      get pages() { return numPages; },
      get visiblePages() { return visiblePages; },
      render: render,
    };
    if (pageInput) { pageInput.max = String(numPages); pageInput.value = String(initialPage()); }
    requestAnimationFrame(function () { render(initialPage()); });
  }).catch(function () {
    if (stageEl) stageEl.textContent = "This PDF could not be opened.";
  });

  var prev = document.getElementById("pdf-prev");
  var next = document.getElementById("pdf-next");
  if (prev) prev.addEventListener("click", function () { step(-1); });
  if (next) next.addEventListener("click", function () { step(1); });

  if (progressLabel) progressLabel.addEventListener("click", function () {
    if (locationPopover) locationPopover.hidden = !locationPopover.hidden;
  });
  if (jumpForm) jumpForm.addEventListener("submit", function (e) {
    e.preventDefault();
    var n = parseInt(jumpPage.value, 10);
    if (n > 0) { render(n); if (locationPopover) locationPopover.hidden = true; }
  });
  document.addEventListener("mousedown", function (e) {
    if (locationPopover && !locationPopover.hidden &&
        !locationPopover.contains(e.target) && e.target !== progressLabel) {
      locationPopover.hidden = true;
    }
  });
  if (readerSlider) readerSlider.addEventListener("input", function () {
    if (!numPages) return;
    render(Math.max(1, Math.round(numPages * Number(readerSlider.value) / 100)));
  });
  if (displayBtn) displayBtn.addEventListener("click", function () { displayDialog.showModal(); });
  if (displayClose) displayClose.addEventListener("click", function () { displayDialog.close(); });
  if (findToggle) findToggle.addEventListener("click", function () {
    findBar.hidden = !findBar.hidden;
    if (!findBar.hidden) findInput.focus();
  });
  if (findClose) findClose.addEventListener("click", function () { findBar.hidden = true; });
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

  var pdfSearchPages = [];
  var pdfSearchIndex = -1;
  var pdfSearchQuery = "";

  function updateFindCount() {
    if (!findCount) return;
    findCount.textContent = pdfSearchPages.length ? (pdfSearchIndex + 1) + "/" + pdfSearchPages.length : "0/0";
  }

  function showSearchPage(i) {
    if (!pdfSearchPages.length) return;
    pdfSearchIndex = (i + pdfSearchPages.length) % pdfSearchPages.length;
    findLockUntil = Date.now() + 2200;
    if (progressLabel) progressLabel.textContent = "Found";
    render(pdfSearchPages[pdfSearchIndex], pdfSearchQuery);
    updateFindCount();
  }

  function findText(query) {
    query = (query || "").trim().toLowerCase();
    if (!query || !doc) return;
    pdfSearchQuery = query;
    pdfSearchPages = [];
    pdfSearchIndex = -1;
    if (progressLabel) progressLabel.textContent = "Searching…";
    function scan(p) {
      if (p > numPages) {
        if (pdfSearchPages.length) showSearchPage(0);
        else {
          updateFindCount();
          findLockUntil = Date.now() + 2200;
          if (progressLabel) progressLabel.textContent = "Not found";
          setTimeout(updateChrome, 2200);
        }
        return;
      }
      doc.getPage(p).then(function (page) { return page.getTextContent(); }).then(function (content) {
        var text = content.items.map(function (item) { return item.str; }).join(" ").toLowerCase();
        if (text.indexOf(query) >= 0) pdfSearchPages.push(p);
        scan(p + 1);
      }).catch(function () { scan(p + 1); });
    }
    scan(1);
  }

  if (findForm) findForm.addEventListener("submit", function (e) {
    e.preventDefault();
    findText(findInput.value);
  });
  if (findNext) findNext.addEventListener("click", function () { showSearchPage(pdfSearchIndex + 1); });
  if (findPrev) findPrev.addEventListener("click", function () { showSearchPage(pdfSearchIndex - 1); });

  if (stageEl) stageEl.addEventListener("wheel", function (e) {
    if (e.ctrlKey || e.metaKey) {
      e.preventDefault();
      window.BookbooruZoom(e.deltaY < 0 ? 1 : -1);
      return;
    }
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
    } else if (e.key === "Escape") {
      e.preventDefault();
      var openDialog = document.querySelector("dialog[open]");
      if (openDialog) { openDialog.close(); return; }
      if (contextMenu && !contextMenu.hidden) { contextMenu.hidden = true; return; }
      if (findBar && !findBar.hidden) { findBar.hidden = true; return; }
      window.location.href = "/books/" + cfg.id;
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

  function capturePdfSelection() {
    var sel = window.getSelection();
    if (!sel || !sel.rangeCount || sel.isCollapsed) return;
    var range = sel.getRangeAt(0);
    var node = range.commonAncestorContainer;
    var el = node.nodeType === 3 ? node.parentElement : node;
    var wrap = el && el.closest ? el.closest(".pdf-page-wrap") : null;
    if (!wrap) return;
    var pn = parseInt(wrap.dataset.page || "", 10);
    if (!pn) return;
    var wr = wrap.getBoundingClientRect();
    if (!wr.width || !wr.height) return;
    var rects = [];
    Array.prototype.forEach.call(range.getClientRects(), function (r) {
      if (r.width < 1 || r.height < 1) return;
      rects.push({
        x: Math.max(0, (r.left - wr.left) / wr.width),
        y: Math.max(0, (r.top - wr.top) / wr.height),
        w: Math.min(1, r.width / wr.width),
        h: Math.min(1, r.height / wr.height)
      });
    });
    if (!rects.length) return;
    pendingSelection = {
      locator: JSON.stringify({ page: pn, rects: rects }),
      quote: sel.toString()
    };
    if (annotationAdd) annotationAdd.disabled = false;
  }

  document.addEventListener("mouseup", function () {
    setTimeout(capturePdfSelection, 30);
  });

  function renderAnnotations() {
    if (!annotationList) return;
    annotationList.innerHTML = "";
    if (!annotations.length) {
      var empty = document.createElement("p");
      empty.className = "reader-msg";
      empty.textContent = "No highlights yet. Select text, then press Highlight.";
      annotationList.appendChild(empty);
      return;
    }
    annotations.forEach(function (ann) {
      var data = null;
      try { data = JSON.parse(ann.locator); } catch (e) {}
      var row = document.createElement("div");
      row.className = "bookmark-row";
      var go = document.createElement("button");
      go.type = "button";
      go.className = "bookmark-go";
      go.textContent = data && data.page ? "p. " + data.page : "Go";
      go.addEventListener("click", function () {
        if (data && data.page) render(data.page);
        if (annotationDialog) annotationDialog.close();
      });
      var text = document.createElement("span");
      text.className = "bookmark-note";
      text.textContent = (ann.quote || "(highlight)") + (ann.note ? " — " + ann.note : "");
      var del = document.createElement("button");
      del.type = "button";
      del.className = "bookmark-del";
      del.textContent = "×";
      del.addEventListener("click", function () {
        fetch(cfg.endpoints.annotations + "/" + ann.id, { method: "DELETE" }).then(loadAnnotations);
      });
      row.appendChild(go);
      row.appendChild(text);
      row.appendChild(del);
      annotationList.appendChild(row);
    });
  }

  function loadAnnotations() {
    fetch(cfg.endpoints.annotations)
      .then(function (r) { return r.json(); })
      .then(function (rows) {
        annotations = rows || [];
        applyPdfAnnotations(canvas.closest(".pdf-page-wrap"), pageNum);
        if (twoPages) applyPdfAnnotations(canvas2.closest(".pdf-page-wrap"), pageNum + 1);
        renderAnnotations();
      })
      .catch(function () {});
  }

  if (annotationOpen) {
    renderAnnotations();
    loadAnnotations();
    if (annotationAdd) annotationAdd.addEventListener("click", function () {
      if (!pendingSelection) return;
      window.BookbooruAskNote(function (note) {
        fetch(cfg.endpoints.annotations, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            locator_type: "rects",
            locator: pendingSelection.locator,
            quote: pendingSelection.quote.slice(0, 2000),
            note: note,
            color: "#ffd54f"
          })
        }).then(function (r) { return r.json(); }).then(function () {
          pendingSelection = null;
          annotationAdd.disabled = true;
          loadAnnotations();
        });
      });
    });
    annotationOpen.addEventListener("click", function () {
      loadAnnotations();
      annotationDialog.showModal();
    });
    if (annotationClose) annotationClose.addEventListener("click", function () { annotationDialog.close(); });
  }

  function addBookmarkAt(pn, note) {
    fetch(cfg.endpoints.bookmarks, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ locator_type: "page", locator: String(pn), note: note || "" })
    }).then(loadBookmarks).then(function () {
      if (progressLabel) {
        progressLabel.textContent = "Bookmark added";
        setTimeout(updateChrome, 1400);
      }
    });
  }

  if (stageEl) {
    stageEl.addEventListener("contextmenu", function (e) {
      e.preventDefault();
      var sel = window.getSelection();
      var quote = sel ? sel.toString().trim() : "";
      contextTarget = { page: pageNum, quote: quote };
      if (contextMenu) {
        contextMenu.style.left = Math.max(8, Math.min(window.innerWidth - 250, e.clientX)) + "px";
        contextMenu.style.top = Math.max(8, Math.min(window.innerHeight - 220, e.clientY)) + "px";
        contextMenu.hidden = false;
      }
    });
  }
  if (ctxBookmark) ctxBookmark.addEventListener("click", function () {
    if (contextTarget) addBookmarkAt(contextTarget.page, contextTarget.quote);
    if (contextMenu) contextMenu.hidden = true;
  });
  if (ctxCopy) ctxCopy.addEventListener("click", function () {
    if (contextTarget && contextTarget.quote && navigator.clipboard) {
      navigator.clipboard.writeText(contextTarget.quote).catch(function () {});
    }
    if (contextMenu) contextMenu.hidden = true;
  });
  if (ctxGoogle) ctxGoogle.addEventListener("click", function () {
    if (contextTarget && contextTarget.quote) {
      window.open("https://www.google.com/search?q=" + encodeURIComponent(contextTarget.quote), "_blank", "noopener");
    }
    if (contextMenu) contextMenu.hidden = true;
  });
  if (ctxOxford) ctxOxford.addEventListener("click", function () {
    // Placeholder: dictionary endpoint is wired, exact Oxford integration comes later.
    if (contextTarget && contextTarget.quote) {
      window.open("https://www.oxfordlearnersdictionaries.com/search/english/?q=" + encodeURIComponent(contextTarget.quote), "_blank", "noopener");
    }
    if (contextMenu) contextMenu.hidden = true;
  });
  document.addEventListener("mousedown", function (e) {
    if (contextMenu && !contextMenu.hidden && !contextMenu.contains(e.target)) contextMenu.hidden = true;
  });

  if (list) {
    loadBookmarks();
    if (add) add.addEventListener("click", function () {
      if (!doc) { addBookmarkAt(pageNum, ""); return; }
      doc.getPage(pageNum).then(function (page) { return page.getTextContent(); }).then(function (content) {
        var text = content.items.map(function (item) { return item.str; }).join(" ").replace(/\s+/g, " ").trim();
        addBookmarkAt(pageNum, text.slice(0, 140));
      }).catch(function () { addBookmarkAt(pageNum, ""); });
    });
    if (open) open.addEventListener("click", function () {
      loadBookmarks();
      dialog.showModal();
    });
    if (close) close.addEventListener("click", function () { dialog.close(); });
  }
})();
