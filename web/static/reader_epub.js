/* EPUB reader built on the foliate-view engine (same engine BookLore uses).
   Glue only: server persistence and Bookbooru's existing toolbar IDs. */
const cfg = window.BOOKBOORU_READER;
if (!cfg || cfg.type !== "epub") throw new Error("not an EPUB reader");

const viewer = document.getElementById("viewer");
const pageLabel = document.getElementById("epub-page-label");
const pageInput = document.getElementById("page-input");
const pageForm = document.getElementById("page-form");
const findForm = document.getElementById("find-form");
const findInput = document.getElementById("find-input");
const spreadBtn = document.getElementById("spread-btn");
const scrollBtn = document.getElementById("scroll-btn");
const fontDec = document.getElementById("font-dec");
const fontInc = document.getElementById("font-inc");
const fontFamily = document.getElementById("font-family");
const pager = document.getElementById("epub-pager");
const progressLabel = document.getElementById("reader-progress");
const progressFill = document.getElementById("reader-progress-fill");
const prevBtn = document.getElementById("epub-prev");
const nextBtn = document.getElementById("epub-next");
const tocPanel = document.getElementById("toc-panel");
const tocList = document.getElementById("toc-list");
const tocBtn = document.getElementById("toc-btn");
const tocClose = document.getElementById("toc-close");
const bookmarkDialog = document.getElementById("bookmarks-dialog");
const bookmarkList = document.getElementById("bookmark-list");
const bookmarkAdd = document.getElementById("bookmark-add");
const bookmarksBtn = document.getElementById("bookmarks-btn");
const bookmarksClose = document.getElementById("bookmarks-close");
const annotationDialog = document.getElementById("annotations-dialog");
const annotationList = document.getElementById("annotation-list");
const annotationsBtn = document.getElementById("annotations-btn");
const annotationsClose = document.getElementById("annotations-close");
const annotationAdd = document.getElementById("annotate-add");

let view = null;
let currentCfi = "";
let currentIndex = 0;
let totalLocations = 0;
let currentLocation = 1;
let lastFraction = 0;
let twoPages = false;
let scrolled = false;
let fontPercent = 100;
let lastSave = 0;
let pendingSelection = null;
let annotations = cfg.annotations || [];
const annotationColors = new Map(annotations.map((a) => [a.locator, a.color || "#ffd54f"]));

await customElements.whenDefined("foliate-view");

function applyStyles() {
  if (!view || !view.renderer) return;
  const renderer = view.renderer;
  const family = fontFamily ? fontFamily.value : "Georgia, 'Times New Roman', serif";
  const css = `
    html, body {
      background: #0f1218 !important;
      color: #e6e9f0 !important;
      font-family: ${family} !important;
      font-size: ${fontPercent}% !important;
      line-height: 1.65 !important;
      padding: 0 4% !important;
    }
    p, div, li, span, blockquote, td, th { color: inherit !important; }
    h1, h2, h3, h4, h5, h6 { color: #f4f6fa !important; }
    a { color: #9db1ff !important; }
    img { max-width: 100% !important; height: auto !important; }
    ::selection { background: rgba(109, 140, 255, .38); }
  `;
  try { renderer.setStyles(css); } catch (e) {}
  renderer.setAttribute("max-column-count", twoPages ? "2" : "1");
  renderer.setAttribute("max-inline-size", "760px");
  renderer.setAttribute("max-block-size", "1600px");
  renderer.setAttribute("gap", "5%");
  renderer.setAttribute("flow", scrolled ? "scrolled" : "paginated");
}

function updateChrome(detail) {
  const loc = detail.location || {};
  totalLocations = loc.total || 0;
  currentLocation = Math.max(1, loc.next || (loc.current || 0) + 1);
  const pct = Math.max(0, Math.min(1, detail.fraction || 0));
  lastFraction = pct;
  if (pageLabel) {
    pageLabel.textContent = totalLocations
      ? `p. ${currentLocation} / ${totalLocations} · ${Math.round(pct * 100)}%`
      : `${Math.round(pct * 100)}%`;
  }
  if (pageInput && totalLocations) {
    pageInput.max = String(totalLocations);
    pageInput.value = String(currentLocation);
  }
  if (progressLabel) progressLabel.textContent = Math.round(pct * 100) + "%";
  if (progressFill) progressFill.style.width = pct * 100 + "%";
}

function saveProgress() {
  if (!currentCfi || Date.now() - lastSave < 1500) return;
  lastSave = Date.now();
  fetch(cfg.endpoints.progress, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ locator_type: "cfi", locator: currentCfi, percent: lastFraction })
  }).catch(() => {});
}

function drawHighlight(detail) {
  const { draw, annotation } = detail || {};
  if (!draw || !annotation) return;
  const color = annotationColors.get(annotation.value) || "#ffd54f";
  draw((rects) => {
    const ns = "http://www.w3.org/2000/svg";
    const g = document.createElementNS(ns, "g");
    g.setAttribute("fill", color);
    g.style.opacity = ".38";
    for (const r of Array.from(rects)) {
      const el = document.createElementNS(ns, "rect");
      el.setAttribute("x", String(r.left));
      el.setAttribute("y", String(r.top));
      el.setAttribute("width", String(r.width));
      el.setAttribute("height", String(r.height));
      g.append(el);
    }
    return g;
  }, { color });
}

function addSavedAnnotations() {
  if (!view) return;
  for (const a of annotations) {
    if (a.locator_type !== "cfi" || !a.locator) continue;
    annotationColors.set(a.locator, a.color || "#ffd54f");
    try { view.addAnnotation({ value: a.locator }); } catch (e) {}
  }
}

function bindSelection() {
  const contents = view.renderer && view.renderer.getContents();
  if (!contents) return;
  for (const { index, doc } of contents) {
    if (!doc || doc.__bbSelectionBound) continue;
    doc.__bbSelectionBound = true;
    doc.addEventListener("mouseup", () => {
      setTimeout(() => {
        const sel = doc.defaultView.getSelection();
        if (!sel || sel.isCollapsed || !sel.rangeCount) return;
        const range = sel.getRangeAt(0);
        const quote = sel.toString().trim();
        if (!quote) return;
        let cfi = "";
        try { cfi = view.getCFI(index, range); } catch (e) {}
        if (!cfi) return;
        pendingSelection = { cfi, quote };
        if (annotationAdd) annotationAdd.disabled = false;
      }, 30);
    });
  }
}

function renderToc() {
  if (!tocList || !view.book) return;
  tocList.innerHTML = "";
  const walk = (items, depth) => {
    for (const item of items || []) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "toc-entry" + (depth === 1 ? " toc-h2" : depth >= 2 ? " toc-h3" : "");
      b.textContent = item.label || item.href || "";
      b.addEventListener("click", () => {
        view.goTo(item.href);
        if (tocPanel) tocPanel.hidden = true;
      });
      tocList.append(b);
      if (item.subitems) walk(item.subitems, depth + 1);
    }
  };
  walk(view.book.toc || [], 0);
}

function renderAnnotations() {
  if (!annotationList) return;
  annotationList.innerHTML = "";
  if (!annotations.length) {
    const p = document.createElement("p");
    p.className = "reader-msg";
    p.textContent = "No highlights yet. Select text, then press Highlight.";
    annotationList.append(p);
    return;
  }
  for (const a of annotations) {
    const row = document.createElement("div");
    row.className = "bookmark-row";
    const go = document.createElement("button");
    go.type = "button";
    go.className = "bookmark-go";
    go.textContent = "Go";
    go.addEventListener("click", () => {
      view.goTo(a.locator);
      if (annotationDialog) annotationDialog.close();
    });
    const text = document.createElement("span");
    text.className = "bookmark-note";
    text.textContent = (a.quote || "(highlight)") + (a.note ? " — " + a.note : "");
    const del = document.createElement("button");
    del.type = "button";
    del.className = "bookmark-del";
    del.textContent = "×";
    del.addEventListener("click", () => {
      try { view.deleteAnnotation({ value: a.locator }); } catch (e) {}
      fetch(cfg.endpoints.annotations + "/" + a.id, { method: "DELETE" })
        .then(loadAnnotations);
    });
    row.append(go, text, del);
    annotationList.append(row);
  }
}

function loadAnnotations() {
  fetch(cfg.endpoints.annotations)
    .then((r) => r.json())
    .then((rows) => {
      annotations = rows || [];
      annotationColors.clear();
      annotations.forEach((a) => annotationColors.set(a.locator, a.color || "#ffd54f"));
      addSavedAnnotations();
      renderAnnotations();
    })
    .catch(() => {});
}

function bookmarkCfi(b) {
  return b.locator && b.locator.startsWith("epubcfi(") ? b.locator : "";
}

function renderBookmarks(rows) {
  if (!bookmarkList) return;
  bookmarkList.innerHTML = "";
  if (!rows.length) {
    const p = document.createElement("p");
    p.className = "reader-msg";
    p.textContent = "No bookmarks yet.";
    bookmarkList.append(p);
    return;
  }
  for (const b of rows) {
    const row = document.createElement("div");
    row.className = "bookmark-row";
    const go = document.createElement("button");
    go.type = "button";
    go.className = "bookmark-go";
    go.textContent = "Go";
    go.addEventListener("click", () => {
      const cfi = bookmarkCfi(b);
      if (cfi) view.goTo(cfi);
      if (bookmarkDialog) bookmarkDialog.close();
    });
    const note = document.createElement("span");
    note.className = "bookmark-note";
    note.textContent = b.note || b.created_at || "";
    const del = document.createElement("button");
    del.type = "button";
    del.className = "bookmark-del";
    del.textContent = "×";
    del.addEventListener("click", () => {
      fetch(cfg.endpoints.bookmarks + "/" + b.id, { method: "DELETE" }).then(loadBookmarks);
    });
    row.append(go, note, del);
    bookmarkList.append(row);
  }
}

function loadBookmarks() {
  fetch(cfg.endpoints.bookmarks).then((r) => r.json()).then(renderBookmarks).catch(() => {});
}

viewer.innerHTML = "";
view = document.createElement("foliate-view");
view.style.cssText = "display:block;width:100%;height:100%";
viewer.append(view);

view.addEventListener("load", (e) => {
  bindSelection();
  if (e.detail && typeof e.detail.index === "number") currentIndex = e.detail.index;
  addSavedAnnotations();
});
view.addEventListener("relocate", (e) => {
  const d = e.detail || {};
  currentCfi = d.cfi || currentCfi;
  currentIndex = d.section ? d.section.current : currentIndex;
  updateChrome(d);
  saveProgress();
});
view.addEventListener("draw-annotation", (e) => drawHighlight(e.detail));
view.addEventListener("error", (e) => {
  console.error("foliate error", e.detail);
  if (viewer) viewer.textContent = "This EPUB could not be opened.";
});

try {
  const response = await fetch(cfg.file);
  if (!response.ok) throw new Error("EPUB " + response.status);
  const blob = await response.blob();
  const file = new File([blob], "book.epub", { type: "application/epub+zip" });
  await view.open(file);
  try {
    await view.init({ lastLocation: cfg.locator || undefined });
  } catch (e) {
    // A stale CFI from an older reader must not leave a blank page.
    await view.init({});
  }
  if (!(cfg.locator || "").startsWith("epubcfi(") && cfg.percent > 0) {
    await view.goToFraction(cfg.percent);
  }
  applyStyles();
  renderToc();
  addSavedAnnotations();
  loadBookmarks();
  loadAnnotations();
} catch (err) {
  console.error("EPUB open failed", err);
  viewer.textContent = "This EPUB could not be opened.";
}

if (prevBtn) prevBtn.addEventListener("click", () => view.prev());
if (nextBtn) nextBtn.addEventListener("click", () => view.next());
if (pageForm) pageForm.addEventListener("submit", (e) => {
  e.preventDefault();
  const n = parseInt(pageInput.value, 10);
  if (totalLocations > 0 && !isNaN(n)) {
    view.goToFraction(Math.max(0, Math.min(1, (n - 1) / totalLocations)));
  }
});
if (fontInc) fontInc.addEventListener("click", () => {
  fontPercent = Math.min(180, fontPercent + 10);
  applyStyles();
});
if (fontDec) fontDec.addEventListener("click", () => {
  fontPercent = Math.max(70, fontPercent - 10);
  applyStyles();
});
if (fontFamily) fontFamily.addEventListener("change", applyStyles);
if (spreadBtn) spreadBtn.addEventListener("click", () => {
  twoPages = !twoPages;
  spreadBtn.textContent = twoPages ? "1 page" : "2 pages";
  applyStyles();
});
if (scrollBtn) scrollBtn.addEventListener("click", () => {
  scrolled = !scrolled;
  scrollBtn.textContent = scrolled ? "Paginate" : "Scroll";
  if (spreadBtn) spreadBtn.disabled = scrolled;
  if (pager) pager.style.display = scrolled ? "none" : "";
  applyStyles();
});
if (findForm) findForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  const q = (findInput.value || "").trim();
  if (!q) return;
  progressLabel.textContent = "Searching…";
  try {
    let found = null;
    for await (const r of view.search({ query: q })) {
      if (r && r.cfi) { found = r; break; }
    }
    if (found) {
      await view.goTo(found.cfi);
      progressLabel.textContent = "Found";
    } else {
      progressLabel.textContent = "Not found";
    }
  } catch (err) {
    progressLabel.textContent = "Not found";
  }
});
if (tocBtn) tocBtn.addEventListener("click", () => {
  renderToc();
  tocPanel.hidden = false;
});
if (tocClose) tocClose.addEventListener("click", () => { tocPanel.hidden = true; });
if (bookmarksBtn) bookmarksBtn.addEventListener("click", () => {
  loadBookmarks();
  bookmarkDialog.showModal();
});
if (bookmarksClose) bookmarksClose.addEventListener("click", () => bookmarkDialog.close());
if (bookmarkAdd) bookmarkAdd.addEventListener("click", () => {
  if (!currentCfi) return;
  fetch(cfg.endpoints.bookmarks, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ locator_type: "cfi", locator: currentCfi, note: "" })
  }).then(loadBookmarks);
});
if (annotationsBtn) annotationsBtn.addEventListener("click", () => {
  loadAnnotations();
  annotationDialog.showModal();
});
if (annotationsClose) annotationsClose.addEventListener("click", () => annotationDialog.close());
if (annotationAdd) annotationAdd.addEventListener("click", () => {
  if (!pendingSelection) return;
  const note = window.prompt("Note (optional)") || "";
  fetch(cfg.endpoints.annotations, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      locator_type: "cfi",
      locator: pendingSelection.cfi,
      quote: pendingSelection.quote.slice(0, 2000),
      note,
      color: "#ffd54f"
    })
  }).then((r) => r.json()).then(() => {
    pendingSelection = null;
    if (annotationAdd) annotationAdd.disabled = true;
    loadAnnotations();
  });
});

document.addEventListener("keydown", (e) => {
  const tag = e.target && e.target.tagName;
  if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
  if (e.key === "ArrowRight" || e.key === "PageDown" || e.key === "ArrowDown" || e.key === " ") {
    e.preventDefault(); view.next();
  } else if (e.key === "ArrowLeft" || e.key === "PageUp" || e.key === "ArrowUp") {
    e.preventDefault(); view.prev();
  } else if (e.key === "Escape" || e.key === "Backspace") {
    e.preventDefault();
    window.location.href = "/books/" + cfg.id;
  }
});
