(function () {
  "use strict";

  var cfg = window.BOOKBOORU_READER;
  if (!cfg || cfg.type !== "epub") return;

  var viewer = document.getElementById("viewer");
  var progressLabel = document.getElementById("reader-progress");
  if (typeof ePub === "undefined") {
    if (viewer) viewer.textContent = "epub.js failed to load.";
    return;
  }

  var book = ePub(cfg.file);
  window.__book = book;
  book.opened.then(function () {
    console.log("book opened");
  }).catch(function (err) {
    console.error("book open failed", err);
    if (viewer) viewer.textContent = "This EPUB could not be opened.";
  });
  var rendition = book.renderTo(viewer, {
    width: "100%",
    height: "100%",
    flow: "paginated",
    spread: "none"
  });
  rendition.on("rendered", function (section) {
    console.log("rendered", section && section.idref);
  });
  rendition.on("displayError", function (err) {
    console.error("display error", err);
  });

  var currentCfi = cfg.locator || "";
  var initialCfi = currentCfi.indexOf("epubcfi(") === 0 ? currentCfi : "";
  if (!initialCfi) currentCfi = "";
  var locationsReady = false;
  var lastSave = 0;
  var scrolled = false;
  var twoPages = false;
  var fontPercent = 100;
  var totalPages = 0;
  var currentPage = 1;
  var findLockUntil = 0;
  var lastFindCfi = "";
  var lastBookmarkCfi = "";

  var pageLabel = document.getElementById("epub-page-label");
  var pageInput = document.getElementById("page-input");
  var pageForm = document.getElementById("page-form");
  var findForm = document.getElementById("find-form");
  var findInput = document.getElementById("find-input");
  var spreadBtn = document.getElementById("spread-btn");
  var scrollBtn = document.getElementById("scroll-btn");
  var fontDec = document.getElementById("font-dec");
  var fontInc = document.getElementById("font-inc");
  var fontFamily = document.getElementById("font-family");
  var pager = document.getElementById("epub-pager");

  function applyRendition(r) {
    r.themes.default({
      html: {
        background: "#0f1218 !important",
        color: "#e6e9f0 !important"
      },
      body: {
        background: "#0f1218 !important",
        color: "#e6e9f0 !important",
        "font-family": "Georgia, 'Times New Roman', serif",
        "line-height": "1.7",
        padding: "0 6%"
      },
      "p, div, li, span, blockquote, td, th": { color: "inherit !important" },
      "h1, h2, h3, h4, h5, h6": { color: "#f4f6fa !important" },
      a: { color: "#9db1ff !important" },
      img: { "max-width": "100%", height: "auto" },
      "::selection": { background: "rgba(109,140,255,.38)" }
    });
    try {
      r.themes.override("color", "#e6e9f0");
      r.themes.override("background", "#0f1218");
    } catch (e) {}
    r.themes.fontSize(fontPercent + "%");
    if (fontFamily) r.themes.font(fontFamily.value);
    r.hooks.content.register(function (contents) {
      contents.document.addEventListener("wheel", function (e) {
        if (scrolled) {
          var scroller = viewer.querySelector(".epub-container");
          if (scroller) {
            e.preventDefault();
            scroller.scrollTop += e.deltaY;
          }
          return;
        }
        e.preventDefault();
        if (e.deltaY > 0) r.next(); else r.prev();
      }, { passive: false });
      contents.document.addEventListener("keydown", function (e) {
        if (scrolled) {
          var scroller = viewer.querySelector(".epub-container");
          if (scroller) {
            if (e.key === "ArrowDown" || e.key === "PageDown" || e.key === " ") {
              e.preventDefault();
              scroller.scrollTop += window.innerHeight * 0.85;
            } else if (e.key === "ArrowUp" || e.key === "PageUp") {
              e.preventDefault();
              scroller.scrollTop -= window.innerHeight * 0.85;
            }
          }
          return;
        }
        if (e.key === "ArrowDown" || e.key === "PageDown" || e.key === " ") {
          e.preventDefault(); r.next();
        } else if (e.key === "ArrowUp" || e.key === "PageUp") {
          e.preventDefault(); r.prev();
        }
      });
    });
  }

  applyRendition(rendition);

  function updatePageInfo(cfi) {
    if (!locationsReady || !cfi) return;
    var pct = percentOf(cfi);
    var total = book.locations.length();
    var loc = 0;
    try { loc = book.locations.locationFromCfi(cfi) || 0; } catch (e) {}
    if (total > 0) {
      totalPages = total;
      currentPage = Math.min(Math.max(loc + 1, 1), total);
      if (pageLabel) {
        pageLabel.textContent = "p. " + currentPage + " / " + totalPages + " · " + Math.round(pct * 100) + "%";
      }
      if (pageInput) {
        pageInput.max = String(totalPages);
        pageInput.value = String(currentPage);
      }
    }
  }

  function goToPage(n) {
    if (isNaN(n) || totalPages < 1) return;
    n = Math.min(Math.max(n, 1), totalPages);
    if (locationsReady) {
      try {
        var cfi = book.locations.cfiFromLocation(n - 1);
        if (cfi) { rendition.display(cfi); return; }
      } catch (e) {}
    }
    var delta = n - currentPage;
    if (!delta) return;
    var remaining = Math.abs(delta);
    function step() {
      if (remaining <= 0) return;
      remaining--;
      var page = delta > 0 ? rendition.next() : rendition.prev();
      Promise.resolve(page).then(function () {
        setTimeout(step, 30);
      }).catch(function () { setTimeout(step, 30); });
    }
    step();
  }

  function findText(query) {
    query = (query || "").trim();
    if (!query) return;
    if (lastFindCfi) {
      try { rendition.annotations.remove(lastFindCfi, "highlight"); } catch (e) {}
      lastFindCfi = "";
    }
    if (progressLabel) progressLabel.textContent = "Searching…";
    var sections = [];
    book.spine.each(function (section) { sections.push(section); });
    var index = 0;
    function next() {
      if (index >= sections.length) {
        if (progressLabel) {
          findLockUntil = Date.now() + 2200;
          progressLabel.textContent = "Not found";
          setTimeout(function () { showPercent(percentOf(currentCfi)); }, 2200);
        }
        return;
      }
      var section = sections[index++];
      if (section.linear === false) { next(); return; }
      Promise.resolve(section.load(book.load.bind(book))).then(function () {
        var matches = [];
        try { matches = section.find(query); } catch (e) {}
        if (matches.length) {
          findLockUntil = Date.now() + 2200;
          if (progressLabel) progressLabel.textContent = "Found";
          lastFindCfi = matches[0].cfi;
          rendition.display(lastFindCfi).then(function () {
            try {
              rendition.annotations.highlight(lastFindCfi, {}, null, "find-highlight",
                { fill: "#ffd54f", "fill-opacity": "0.55" });
            } catch (e) {}
          });
          return;
        }
        try { section.unload(); } catch (e) {}
        next();
      }).catch(function () { next(); });
    }
    next();
  }

  if (pageForm) pageForm.addEventListener("submit", function (e) {
    e.preventDefault();
    goToPage(parseInt(pageInput.value, 10));
  });
  if (findForm) findForm.addEventListener("submit", function (e) {
    e.preventDefault();
    findText(findInput.value);
  });
  if (fontInc) fontInc.addEventListener("click", function () {
    fontPercent = Math.min(180, fontPercent + 10);
    rendition.themes.fontSize(fontPercent + "%");
  });
  if (fontDec) fontDec.addEventListener("click", function () {
    fontPercent = Math.max(70, fontPercent - 10);
    rendition.themes.fontSize(fontPercent + "%");
  });
  if (fontFamily) fontFamily.addEventListener("change", function () {
    rendition.themes.font(fontFamily.value);
  });
  if (spreadBtn) spreadBtn.addEventListener("click", function () {
    twoPages = !twoPages;
    rendition.spread(twoPages ? "always" : "none", 600);
    spreadBtn.textContent = twoPages ? "1 page" : "2 pages";
  });
  if (scrollBtn) scrollBtn.addEventListener("click", function () {
    scrolled = !scrolled;
    try { rendition.destroy(); } catch (e) {}
    if (viewer) viewer.innerHTML = "";
    rendition = book.renderTo(viewer, {
      width: "100%",
      height: "100%",
      manager: scrolled ? "continuous" : "default",
      flow: scrolled ? "scrolled" : "paginated",
      spread: "none"
    });
    applyRendition(rendition);
    rendition.on("relocated", onRelocated);
    bindAnnotationEvents(rendition);
    scrollBtn.textContent = scrolled ? "Paginate" : "Scroll";
    if (spreadBtn) spreadBtn.disabled = scrolled;
    if (pager) pager.style.display = scrolled ? "none" : "";
    rendition.display(currentCfi || undefined);
  });

  function percentOf(cfi) {
    if (!locationsReady || !cfi) return 0;
    try {
      var value = book.locations.percentageFromCfi(cfi);
      return isNaN(value) ? 0 : value;
    } catch (e) {
      return 0;
    }
  }

  function showPercent(value) {
    var fill = document.getElementById("reader-progress-fill");
    if (fill) fill.style.width = (Math.max(0, Math.min(1, value)) * 100) + "%";
    if (Date.now() < findLockUntil) return;
    if (progressLabel) progressLabel.textContent = Math.round(value * 100) + "%";
  }

  function saveProgress(cfi, keepalive) {
    if (!cfi) return;
    var body = JSON.stringify({
      locator_type: "cfi",
      locator: cfi,
      percent: percentOf(cfi)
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

  var prevBtn = document.getElementById("epub-prev");
  var nextBtn = document.getElementById("epub-next");
  if (prevBtn) prevBtn.addEventListener("click", function () { rendition.prev(); });
  if (nextBtn) nextBtn.addEventListener("click", function () { rendition.next(); });

  function onRelocated(location) {
    currentCfi = location.start.cfi;
    if (locationsReady) {
      updatePageInfo(currentCfi);
    } else if (location.start.displayed) {
      totalPages = location.start.displayed.total;
      currentPage = location.start.displayed.page;
      if (pageLabel) pageLabel.textContent = "p. " + currentPage + " / " + totalPages;
      if (pageInput) {
        pageInput.max = String(totalPages);
        pageInput.value = String(currentPage);
      }
    }
    var value = percentOf(currentCfi);
    showPercent(value);
    if (Date.now() - lastSave > 1500) {
      lastSave = Date.now();
      saveProgress(currentCfi, false);
    }
  }
  rendition.on("relocated", onRelocated);

  book.ready.then(function () {
    return book.locations.generate(1600);
  }).then(function () {
    locationsReady = true;
    if (currentCfi) {
      updatePageInfo(currentCfi);
      showPercent(percentOf(currentCfi));
    } else if (cfg.percent > 0) {
      try {
        var cfi = book.locations.cfiFromPercentage(Math.min(1, Math.max(0, cfg.percent)));
        if (cfi) rendition.display(cfi);
      } catch (e) {}
    }
  }).catch(function () {});

  if (initialCfi) {
    rendition.display(initialCfi).catch(function () { rendition.display(); });
  } else {
    rendition.display();
  }

  function flattenToc(items, depth, out) {
    (items || []).forEach(function (item) {
      out.push({ href: item.href, label: item.label || "", depth: depth });
      flattenToc(item.subitems, depth + 1, out);
    });
  }

  var tocPanel = document.getElementById("toc-panel");
  var tocList = document.getElementById("toc-list");
  book.loaded.navigation.then(function (nav) {
    var entries = [];
    flattenToc(nav.toc, 0, entries);
    entries.forEach(function (entry) {
      var button = document.createElement("button");
      button.type = "button";
      button.className = "toc-entry toc-h" + Math.min(entry.depth + 1, 3);
      button.textContent = entry.label;
      button.addEventListener("click", function () {
        rendition.display(entry.href);
        if (tocPanel) tocPanel.hidden = true;
      });
      tocList.appendChild(button);
    });
    var tocBtn = document.getElementById("toc-btn");
    var tocClose = document.getElementById("toc-close");
    if (tocBtn) tocBtn.addEventListener("click", function () { tocPanel.hidden = !tocPanel.hidden; });
    if (tocClose) tocClose.addEventListener("click", function () { tocPanel.hidden = true; });
  }).catch(function () {});

  var dialog = document.getElementById("bookmarks-dialog");
  var list = document.getElementById("bookmark-list");
  var add = document.getElementById("bookmark-add");
  var open = document.getElementById("bookmarks-btn");
  var close = document.getElementById("bookmarks-close");

  function bookmarkCfi(bookmark) {
    if (bookmark.locator && bookmark.locator.indexOf("epubcfi(") === 0) return bookmark.locator;
    var pct = parseFloat(bookmark.locator);
    if (!isNaN(pct) && locationsReady) {
      try {
        return book.locations.cfiFromPercentage(Math.min(1, Math.max(0, pct)));
      } catch (e) {}
    }
    return "";
  }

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
      var cfi = bookmarkCfi(bookmark);
      var pct = cfi ? percentOf(cfi) : parseFloat(bookmark.locator);
      var page = 0;
      if (cfi && locationsReady) {
        try { page = book.locations.locationFromCfi(cfi) + 1; } catch (e) {}
      }
      var label = page > 0 ? "p. " + page + " / " + book.locations.length() : "";
      if (!isNaN(pct) && pct >= 0) label += (label ? " · " : "") + Math.round(pct * 100) + "%";
      go.textContent = label || "Go";
      go.addEventListener("click", function () {
        if (cfi) {
          if (lastBookmarkCfi) {
            try { rendition.annotations.remove(lastBookmarkCfi, "highlight"); } catch (e) {}
          }
          lastBookmarkCfi = cfi;
          rendition.display(cfi).then(function () {
            try {
              rendition.annotations.highlight(cfi, {}, null, "bookmark-highlight",
                { fill: "#f6d365", "fill-opacity": "0.35" });
            } catch (e) {}
          });
        }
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
      if (!currentCfi) return;
      var excerpt = "";
      try {
        var contents = rendition.getContents();
        if (contents && contents.length) {
          excerpt = (contents[0].document.body.innerText || "").replace(/\s+/g, " ").trim().slice(0, 140);
        }
      } catch (e) {}
      fetch(cfg.endpoints.bookmarks, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ locator_type: "cfi", locator: currentCfi, note: excerpt })
      }).then(loadBookmarks);
    });
    if (open) open.addEventListener("click", function () {
      loadBookmarks();
      dialog.showModal();
    });
    if (close) close.addEventListener("click", function () { dialog.close(); });
  }

  var annotations = cfg.annotations || [];
  var annotationDialog = document.getElementById("annotations-dialog");
  var annotationList = document.getElementById("annotation-list");
  var annotationOpen = document.getElementById("annotations-btn");
  var annotationClose = document.getElementById("annotations-close");
  var annotationAdd = document.getElementById("annotate-add");
  var pendingSelection = null;

  function applyAnnotations(r) {
    if (!r || !r.annotations) return;
    r.__appliedAnnotations = r.__appliedAnnotations || {};
    annotations.forEach(function (ann) {
      if (ann.locator_type !== "cfi" || !ann.locator || ann.locator.indexOf("epubcfi(") !== 0) return;
      if (r.__appliedAnnotations[ann.id]) return;
      r.__appliedAnnotations[ann.id] = true;
      try {
        r.annotations.highlight(ann.locator, { note: ann.note || "" }, null,
          "book-annotation-" + ann.id,
          { fill: ann.color || "#ffd54f", "fill-opacity": "0.38" });
      } catch (e) {}
    });
  }

  function bindAnnotationEvents(r) {
    try {
      r.on("selected", function (cfiRange, contents) {
        var quote = "";
        try { quote = contents.window.getSelection().toString(); } catch (e) {}
        if (!cfiRange || !quote) return;
        pendingSelection = { cfi: cfiRange, quote: quote };
        if (annotationAdd) annotationAdd.disabled = false;
      });
      r.on("rendered", function () { applyAnnotations(r); });
    } catch (e) {}
  }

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
      var row = document.createElement("div");
      row.className = "bookmark-row";
      var go = document.createElement("button");
      go.type = "button";
      go.className = "bookmark-go";
      go.textContent = "Go";
      go.addEventListener("click", function () {
        if (ann.locator) rendition.display(ann.locator);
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
        try { rendition.annotations.remove(ann.locator, "highlight"); } catch (e) {}
        fetch(cfg.endpoints.annotations + "/" + ann.id, { method: "DELETE" })
          .then(loadAnnotations);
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
        if (rendition) {
          rendition.__appliedAnnotations = {};
          applyAnnotations(rendition);
        }
        renderAnnotations();
      })
      .catch(function () {});
  }

  function bindAnnotationUI() {
    if (!annotationOpen) return;
    renderAnnotations();
    loadAnnotations();
    if (annotationAdd) annotationAdd.addEventListener("click", function () {
      if (!pendingSelection) return;
      var note = window.prompt("Note (optional)") || "";
      fetch(cfg.endpoints.annotations, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          locator_type: "cfi",
          locator: pendingSelection.cfi,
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
    annotationOpen.addEventListener("click", function () {
      loadAnnotations();
      annotationDialog.showModal();
    });
    if (annotationClose) annotationClose.addEventListener("click", function () { annotationDialog.close(); });
  }

  bindAnnotationEvents(rendition);
  bindAnnotationUI();

  document.addEventListener("keydown", function (e) {
    if (e.target && /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
    if (e.key === "ArrowRight" || e.key === "PageDown" || e.key === "ArrowDown" || e.key === " ") {
      if (!scrolled) { e.preventDefault(); rendition.next(); }
    } else if (e.key === "ArrowLeft" || e.key === "PageUp" || e.key === "ArrowUp") {
      if (!scrolled) { e.preventDefault(); rendition.prev(); }
    } else if (e.key === "Escape" || e.key === "Backspace") {
      e.preventDefault();
      window.location.href = "/books/" + cfg.id;
    }
  });

  window.addEventListener("beforeunload", function () {
    saveProgress(currentCfi, true);
  });
})();
