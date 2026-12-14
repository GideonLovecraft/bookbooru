window.BookReaderScroll = function () {
  "use strict";

  var cfg = window.BOOKBOORU_READER;
  var content = document.getElementById("book-content");
  if (!cfg || !content || !content.childElementCount) return;

  var progressLabel = document.getElementById("reader-progress");
  var readerSlider = document.getElementById("reader-slider");
  var findToggle = document.getElementById("find-toggle");
  var findBar = document.getElementById("find-bar");
  var findClose = document.getElementById("find-close");
  var displayBtn = document.getElementById("display-btn");
  var displayDialog = document.getElementById("display-dialog");
  var displayClose = document.getElementById("display-close");
  var fontFamily = document.getElementById("font-family");
  var fontDec = document.getElementById("font-dec");
  var fontInc = document.getElementById("font-inc");
  var fontPercent = 100;
  var contextMenu = document.getElementById("reader-context-menu");
  var ctxBookmark = document.getElementById("ctx-bookmark");
  var ctxCopy = document.getElementById("ctx-copy");
  var ctxGoogle = document.getElementById("ctx-google");
  var ctxOxford = document.getElementById("ctx-oxford");
  var locationPopover = document.getElementById("location-popover");
  var jumpForm = document.getElementById("jump-form");
  var jumpPage = document.getElementById("jump-page");
  var jumpInfo = document.getElementById("jump-info");
  var contextQuote = "";
  var tocPanel = document.getElementById("toc-panel");
  var tocList = document.getElementById("toc-list");
  var tocEntries = [];
  var backStack = [];
  var bookmarksDialog = document.getElementById("bookmarks-dialog");
  var bookmarkList = document.getElementById("bookmark-list");
  var lastSave = 0;

  function percent() {
    var max = document.documentElement.scrollHeight - window.innerHeight;
    if (max <= 0) return 0;
    return Math.min(1, Math.max(0, window.scrollY / max));
  }

  if (progressLabel) progressLabel.addEventListener("click", function () {
    if (locationPopover) locationPopover.hidden = !locationPopover.hidden;
  });
  if (jumpForm) jumpForm.addEventListener("submit", function (e) {
    e.preventDefault();
    var pct = Math.max(0, Math.min(100, Number(jumpPage.value) || 0));
    var max = document.documentElement.scrollHeight - window.innerHeight;
    window.scrollTo(0, max * pct / 100);
    if (locationPopover) locationPopover.hidden = true;
  });
  document.addEventListener("mousedown", function (e) {
    if (locationPopover && !locationPopover.hidden &&
        !locationPopover.contains(e.target) && e.target !== progressLabel) {
      locationPopover.hidden = true;
    }
  });
  if (displayBtn) displayBtn.addEventListener("click", function () { displayDialog.showModal(); });
  if (displayClose) displayClose.addEventListener("click", function () { displayDialog.close(); });
  window.BookbooruZoom = function (dir) {
    setFontPercent(fontPercent + (dir > 0 ? 10 : -10));
  };
  function setFontPercent(next) {
    fontPercent = Math.min(180, Math.max(70, next));
    content.style.fontSize = Math.round(18 * fontPercent / 100) + "px";
  }
  if (fontInc) fontInc.addEventListener("click", function () { setFontPercent(fontPercent + 10); });
  if (fontDec) fontDec.addEventListener("click", function () { setFontPercent(fontPercent - 10); });
  if (fontFamily) fontFamily.addEventListener("change", function () {
    content.style.fontFamily = fontFamily.value;
  });
  if (findToggle) findToggle.addEventListener("click", function () {
    findBar.hidden = !findBar.hidden;
    if (!findBar.hidden) {
      var input = document.getElementById("find-input");
      if (input) input.focus();
    }
  });
  if (findClose) findClose.addEventListener("click", function () { findBar.hidden = true; });
  if (readerSlider) readerSlider.addEventListener("input", function () {
    var max = document.documentElement.scrollHeight - window.innerHeight;
    window.scrollTo(0, max * Math.max(0, Math.min(100, Number(readerSlider.value))) / 100);
  });

  function saveProgress(keepalive) {
    var value = percent();
    var body = JSON.stringify({ locator_type: "scroll", locator: String(value), percent: value });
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

  function updateProgress() {
    var value = percent();
    if (progressLabel) progressLabel.textContent = Math.round(value * 100) + "%";
    var fill = document.getElementById("reader-progress-fill");
    if (fill) fill.style.width = (Math.max(0, Math.min(1, value)) * 100) + "%";
    if (readerSlider) readerSlider.value = String(Math.round(value * 100));
    if (jumpPage) { jumpPage.max = "100"; jumpPage.value = String(Math.round(value * 100)); }
    if (jumpInfo) jumpInfo.textContent = "% of book";
    updateTocActive();
    if (Date.now() - lastSave > 1500) {
      lastSave = Date.now();
      saveProgress(false);
    }
  }

  function restoreProgress() {
    if (!cfg.percent || cfg.percent <= 0) return;
    var max = document.documentElement.scrollHeight - window.innerHeight;
    if (max > 0) window.scrollTo(0, max * Math.min(cfg.percent, 1));
  }

  window.addEventListener("scroll", updateProgress, { passive: true });
  window.addEventListener("beforeunload", function () { saveProgress(true); });
  window.addEventListener("load", function () {
    updateProgress();
    setTimeout(restoreProgress, 150);
  });

  function scrollToPercent(value) {
    var max = document.documentElement.scrollHeight - window.innerHeight;
    if (max > 0) window.scrollTo({ top: max * Math.min(1, Math.max(0, value)), behavior: "smooth" });
  }

  function scrollTocEntry(el) {
    if (!tocPanel || !el || tocPanel.hidden) return;
    var er = el.getBoundingClientRect();
    var pr = tocPanel.getBoundingClientRect();
    if (er.top < pr.top + 42 || er.bottom > pr.bottom - 8) {
      tocPanel.scrollTop += er.top - pr.top - 64;
    }
  }

  function updateTocActive(forceIndex) {
    if (!tocEntries.length) return;
    var current = typeof forceIndex === "number" ? forceIndex : 0;
    if (typeof forceIndex !== "number") {
      var atBottom = window.scrollY > 0 &&
        window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4;
      if (atBottom) {
        current = tocEntries.length - 1;
      } else {
        var line = 110;
        for (var i = 0; i < tocEntries.length; i++) {
          if (tocEntries[i].heading.getBoundingClientRect().top <= line) current = i;
          else break;
        }
      }
    }
    tocEntries.forEach(function (entry, i) {
      var active = i === current;
      entry.el.classList.toggle("active", active);
      if (active) entry.el.setAttribute("aria-current", "location");
      else entry.el.removeAttribute("aria-current");
    });
    scrollTocEntry(tocEntries[current].el);
  }

  function setTocOpen(open) {
    if (!tocPanel) return;
    tocPanel.hidden = !open;
    document.body.classList.toggle("toc-open", open);
    if (open) updateTocActive();
  }

  // Contents from the rendered headings.
  if (tocList) {
    var headings = content.querySelectorAll("h1, h2, h3");
    headings.forEach(function (h, i) {
      if (!h.id) h.id = "toc-" + i;
      var a = document.createElement("button");
      a.type = "button";
      a.className = "toc-entry toc-" + h.tagName.toLowerCase();
      a.textContent = h.textContent;
      a.addEventListener("click", function () {
        backStack.push({ y: window.scrollY });
        h.scrollIntoView({ behavior: "smooth", block: "start" });
        updateTocActive(i);
      });
      tocEntries.push({ heading: h, el: a });
      tocList.appendChild(a);
    });
    var tocBtn = document.getElementById("toc-btn");
    var tocClose = document.getElementById("toc-close");
    if (tocBtn) tocBtn.addEventListener("click", function () { setTocOpen(tocPanel.hidden); });
    if (tocClose) tocClose.addEventListener("click", function () { setTocOpen(false); });
    updateTocActive(0);
  }

  function renderBookmarks(list) {
    if (!bookmarkList) return;
    bookmarkList.innerHTML = "";
    if (!list.length) {
      var empty = document.createElement("p");
      empty.className = "reader-msg";
      empty.textContent = "No bookmarks yet.";
      bookmarkList.appendChild(empty);
      return;
    }
    list.forEach(function (b) {
      var row = document.createElement("div");
      row.className = "bookmark-row";
      var go = document.createElement("button");
      go.type = "button";
      go.className = "bookmark-go";
      var pct = parseFloat(b.locator);
      go.textContent = isNaN(pct) ? "Bookmark" : Math.round(pct * 100) + "%";
      go.addEventListener("click", function () {
        scrollToPercent(pct);
        if (bookmarksDialog) bookmarksDialog.close();
      });
      var text = document.createElement("span");
      text.className = "bookmark-note";
      text.textContent = b.note || b.created_at || "";
      var del = document.createElement("button");
      del.type = "button";
      del.className = "bookmark-del";
      del.textContent = "×";
      del.addEventListener("click", function () {
        fetch(cfg.endpoints.bookmarks + "/" + b.id, { method: "DELETE" }).then(loadBookmarks);
      });
      row.appendChild(go);
      row.appendChild(text);
      row.appendChild(del);
      bookmarkList.appendChild(row);
    });
  }

  function loadBookmarks() {
    fetch(cfg.endpoints.bookmarks).then(function (r) { return r.json(); }).then(renderBookmarks).catch(function () {});
  }

  if (bookmarkList) {
    loadBookmarks();
    var add = document.getElementById("bookmark-add");
    var open = document.getElementById("bookmarks-btn");
    var close = document.getElementById("bookmarks-close");
    if (add) add.addEventListener("click", function () {
      var value = percent();
      fetch(cfg.endpoints.bookmarks, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ locator_type: "scroll", locator: String(value), note: "" })
      }).then(loadBookmarks);
    });
    if (open) open.addEventListener("click", function () {
      loadBookmarks();
      bookmarksDialog.showModal();
    });
    if (close) close.addEventListener("click", function () { bookmarksDialog.close(); });
  }

  var findForm = document.getElementById("find-form");
  var findInput = document.getElementById("find-input");
  var lastQuery = "";
  function doFind(backwards) {
    var query = (findInput.value || "").trim();
    if (!query) return;
    lastQuery = query;
    if (!window.find(query, false, backwards, true, false, false, false) && progressLabel) {
      progressLabel.textContent = "Not found";
      setTimeout(function () { progressLabel.textContent = Math.round(percent() * 100) + "%"; }, 1400);
    }
  }
  if (findForm) findForm.addEventListener("submit", function (e) {
    e.preventDefault();
    doFind(false);
  });
  var findPrevBtn = document.getElementById("find-prev");
  var findNextBtn = document.getElementById("find-next");
  if (findNextBtn) findNextBtn.addEventListener("click", function () { doFind(false); });
  if (findPrevBtn) findPrevBtn.addEventListener("click", function () { doFind(true); });

  function hideReaderContext() {
    if (contextMenu) contextMenu.hidden = true;
  }
  function addScrollBookmark(quote) {
    fetch(cfg.endpoints.bookmarks, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ locator_type: "scroll", locator: String(percent()), note: (quote || "").slice(0, 140) })
    }).then(loadBookmarks).then(function () {
      if (progressLabel) {
        progressLabel.textContent = "Bookmark added";
        setTimeout(updateProgress, 1400);
      }
    });
  }
  content.addEventListener("click", function (e) {
    var a = e.target && e.target.closest ? e.target.closest("a[href]") : null;
    if (!a) return;
    var href = a.getAttribute("href") || "";
    if (!href || /^(https?:|mailto:|tel:|javascript:)/i.test(href)) return;
    var back = [a.getAttribute("role"), a.getAttribute("epub:type"), a.className].join(" ");
    if (/backlink|back-ref|footnote-back/i.test(back)) return;
    backStack.push({ y: window.scrollY });
  }, true);
  content.addEventListener("contextmenu", function (e) {
    e.preventDefault();
    contextQuote = window.getSelection() ? window.getSelection().toString().trim() : "";
    if (contextMenu) {
      contextMenu.style.left = Math.max(8, Math.min(window.innerWidth - 250, e.clientX)) + "px";
      contextMenu.style.top = Math.max(8, Math.min(window.innerHeight - 220, e.clientY)) + "px";
      contextMenu.hidden = false;
    }
  });
  if (ctxBookmark) ctxBookmark.addEventListener("click", function () {
    addScrollBookmark(contextQuote);
    hideReaderContext();
  });
  if (ctxCopy) ctxCopy.addEventListener("click", function () {
    if (contextQuote && navigator.clipboard) navigator.clipboard.writeText(contextQuote).catch(function () {});
    hideReaderContext();
  });
  if (ctxGoogle) ctxGoogle.addEventListener("click", function () {
    if (contextQuote) window.open("https://www.google.com/search?q=" + encodeURIComponent(contextQuote), "_blank", "noopener");
    hideReaderContext();
  });
  if (ctxOxford) ctxOxford.addEventListener("click", function () {
    // Placeholder: dictionary endpoint is wired, exact Oxford integration comes later.
    if (contextQuote) window.open("https://www.oxfordlearnersdictionaries.com/search/english/?q=" + encodeURIComponent(contextQuote), "_blank", "noopener");
    hideReaderContext();
  });
  document.addEventListener("mousedown", function (e) {
    if (contextMenu && !contextMenu.hidden && !contextMenu.contains(e.target)) hideReaderContext();
  });

  document.addEventListener("keydown", function (e) {
    if (e.target && /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
    if (e.key === "ArrowRight" || e.key === "PageDown" || e.key === "ArrowDown") {
      window.scrollBy({ top: window.innerHeight * 0.9, behavior: "smooth" });
    } else if (e.key === "ArrowLeft" || e.key === "PageUp" || e.key === "ArrowUp") {
      window.scrollBy({ top: -window.innerHeight * 0.9, behavior: "smooth" });
    } else if (e.key === "Backspace") {
      if (backStack.length) {
        e.preventDefault();
        var prev = backStack.pop();
        window.scrollTo({ top: prev.y, behavior: "smooth" });
      }
    } else if (e.key === "Escape") {
      e.preventDefault();
      var openDialog = document.querySelector("dialog[open]");
      if (openDialog) { openDialog.close(); return; }
      if (contextMenu && !contextMenu.hidden) { contextMenu.hidden = true; return; }
      if (findBar && !findBar.hidden) { findBar.hidden = true; return; }
      if (tocPanel && !tocPanel.hidden) { setTocOpen(false); return; }
      window.location.href = "/books/" + cfg.id;
    }
  });
};

if (window.BOOKBOORU_READER && window.BOOKBOORU_READER.type !== "fb2") {
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", window.BookReaderScroll, { once: true });
  } else {
    window.BookReaderScroll();
  }
}
