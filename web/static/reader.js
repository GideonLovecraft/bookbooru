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
  var tocPanel = document.getElementById("toc-panel");
  var tocList = document.getElementById("toc-list");
  var bookmarksDialog = document.getElementById("bookmarks-dialog");
  var bookmarkList = document.getElementById("bookmark-list");
  var lastSave = 0;

  function percent() {
    var max = document.documentElement.scrollHeight - window.innerHeight;
    if (max <= 0) return 0;
    return Math.min(1, Math.max(0, window.scrollY / max));
  }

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
        h.scrollIntoView({ behavior: "smooth", block: "start" });
        if (tocPanel) tocPanel.hidden = true;
      });
      tocList.appendChild(a);
    });
    var tocBtn = document.getElementById("toc-btn");
    var tocClose = document.getElementById("toc-close");
    if (tocBtn) tocBtn.addEventListener("click", function () { tocPanel.hidden = !tocPanel.hidden; });
    if (tocClose) tocClose.addEventListener("click", function () { tocPanel.hidden = true; });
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

  var fontPercent = 100;
  var fontInc = document.getElementById("font-inc");
  var fontDec = document.getElementById("font-dec");
  var fontFamily = document.getElementById("font-family");
  if (fontFamily) fontFamily.addEventListener("change", function () {
    content.style.fontFamily = fontFamily.value;
  });
  if (fontInc) fontInc.addEventListener("click", function () {
    fontPercent = Math.min(180, fontPercent + 10);
    content.style.fontSize = Math.round(18 * fontPercent / 100) + "px";
  });
  if (fontDec) fontDec.addEventListener("click", function () {
    fontPercent = Math.max(70, fontPercent - 10);
    content.style.fontSize = Math.round(18 * fontPercent / 100) + "px";
  });

  var findForm = document.getElementById("find-form");
  var findInput = document.getElementById("find-input");
  if (findForm) findForm.addEventListener("submit", function (e) {
    e.preventDefault();
    var query = (findInput.value || "").trim();
    if (!query) return;
    if (!window.find(query, false, false, true, false, false, false) && progressLabel) {
      progressLabel.textContent = "Not found";
      setTimeout(function () { progressLabel.textContent = Math.round(percent() * 100) + "%"; }, 1400);
    }
  });

  document.addEventListener("keydown", function (e) {
    if (e.target && /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
    if (e.key === "ArrowRight" || e.key === "PageDown" || e.key === "ArrowDown") {
      window.scrollBy({ top: window.innerHeight * 0.9, behavior: "smooth" });
    } else if (e.key === "ArrowLeft" || e.key === "PageUp" || e.key === "ArrowUp") {
      window.scrollBy({ top: -window.innerHeight * 0.9, behavior: "smooth" });
    } else if (e.key === "Escape" || e.key === "Backspace") {
      e.preventDefault();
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
