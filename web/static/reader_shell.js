(function () {
  "use strict";
  // Reader controls stay visible; no auto-hide.
  var header = document.querySelector(".reader-header");
  var footer = document.querySelector(".reader-navbar");
  if (header) header.classList.add("visible");
  if (footer) footer.classList.add("visible");

  function toggleFullscreen() {
    if (document.fullscreenElement) {
      document.exitFullscreen().catch(function () {});
    } else {
      document.documentElement.requestFullscreen().catch(function () {});
    }
  }
  var fullscreenBtn = document.getElementById("fullscreen-btn");
  if (fullscreenBtn) fullscreenBtn.addEventListener("click", toggleFullscreen);
  document.addEventListener("keydown", function (e) {
    var tag = e.target && e.target.tagName;
    if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
    if ((e.ctrlKey || e.metaKey) && (e.key === "f" || e.key === "F")) {
      e.preventDefault();
      var bar = document.getElementById("find-bar");
      var input = document.getElementById("find-input");
      if (bar) bar.hidden = false;
      if (input) { input.focus(); input.select(); }
      return;
    }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "f" || e.key === "F") {
      e.preventDefault();
      toggleFullscreen();
      return;
    }
    if (e.key === "p" || e.key === "P") {
      var popover = document.getElementById("location-popover");
      var progress = document.getElementById("reader-progress");
      if (popover && progress) {
        e.preventDefault();
        if (popover.hidden) progress.click();
        var jump = document.getElementById("jump-page");
        if (jump) { jump.focus(); jump.select(); }
      }
    }
  });

  var noteDialog = document.getElementById("note-dialog");
  var noteText = document.getElementById("note-text");
  var noteSave = document.getElementById("note-save");
  var noteCancel = document.getElementById("note-cancel");
  var noteClose = document.getElementById("note-close");
  var noteCallback = null;

  window.BookbooruAskNote = function (cb) {
    if (!noteDialog) { cb(""); return; }
    noteCallback = cb;
    noteText.value = "";
    noteDialog.showModal();
    setTimeout(function () { noteText.focus(); }, 50);
  };
  function closeNote(save) {
    var cb = noteCallback;
    noteCallback = null;
    if (noteDialog) noteDialog.close();
    if (save && cb) cb(noteText.value.trim());
  }
  if (noteSave) noteSave.addEventListener("click", function () { closeNote(true); });
  if (noteCancel) noteCancel.addEventListener("click", function () { closeNote(false); });
  if (noteClose) noteClose.addEventListener("click", function () { closeNote(false); });
  if (noteText) noteText.addEventListener("keydown", function (e) {
    if ((e.ctrlKey || e.metaKey) && e.key === "Enter") { e.preventDefault(); closeNote(true); }
  });

  // Ctrl+wheel zooms the text (EPUB/FB2/HTML) or page (PDF) instead of the browser page.
  document.addEventListener("wheel", function (e) {
    if (!(e.ctrlKey || e.metaKey) || e.defaultPrevented) return;
    e.preventDefault();
    if (typeof window.BookbooruZoom === "function") {
      window.BookbooruZoom(e.deltaY < 0 ? 1 : -1);
    }
  }, { passive: false });
})();
