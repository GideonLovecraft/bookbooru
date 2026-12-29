/* EPUB reader built on the foliate-view engine (same engine BookLore uses).
   Glue only: server persistence and Bookbooru's existing toolbar IDs. */
const cfg = window.BOOKBOORU_READER;
if (!cfg || !["epub", "html", "fb2", "mobi", "azw3"].includes(cfg.type)) throw new Error("not a supported book reader");

// HTML books are handed to the same Foliate view as an in-memory book. When
// the HTML has chapter containers, split it into lazy-loaded sections so the
// first screen does not have to paginate the entire file.
function makeHTMLBook(text, bookCfg) {
  const parser = new DOMParser();
  const doc = parser.parseFromString(text, "text/html");
  doc.querySelectorAll("script, iframe, object, embed, link").forEach(el => el.remove());
  doc.querySelectorAll("meta[http-equiv]").forEach(el => {
    if ((el.getAttribute("http-equiv") || "").toLowerCase() === "refresh") el.remove();
  });
  doc.querySelectorAll("*").forEach(el => {
    for (const attr of Array.from(el.attributes)) {
      const name = attr.name.toLowerCase();
      const javascript = (name === "href" || name === "src" || name === "xlink:href")
        && /^\s*javascript:/i.test(attr.value);
      if (name.startsWith("on") || javascript) el.removeAttribute(attr.name);
    }
  });
  let headingID = 0;
  doc.querySelectorAll("h1, h2, h3").forEach(heading => {
    if (!heading.id) heading.id = "bb-heading-" + headingID++;
  });
  const headHTML = doc.head ? doc.head.innerHTML : "";
  const sections = [];
  const toc = [];
  const sectionByID = new Map();
  const anchorSection = new Map();
  const meaningful = node => node.nodeType === 1 || (node.nodeType === 3 && node.textContent.trim());

  function appendSection(nodes, wrapper) {
    const index = sections.length;
    const id = "content-" + index + ".html";
    const holder = wrapper ? wrapper.cloneNode(false) : doc.createElement("div");
    for (const node of nodes) holder.appendChild(node.cloneNode(true));
    const content = holder.outerHTML;
    const html = "<!DOCTYPE html><html><head>" + headHTML + "</head><body>" + content + "</body></html>";
    let blobURL = "";
    const section = {
      id,
      linear: "yes",
      size: Math.max(1, holder.textContent.length),
      createDocument: async () => parser.parseFromString(html, "text/html"),
      load: async () => {
        if (!blobURL) blobURL = URL.createObjectURL(new Blob([html], { type: "text/html" }));
        return blobURL;
      },
      unload: () => {
        if (blobURL) URL.revokeObjectURL(blobURL);
        blobURL = "";
      }
    };
    sections.push(section);
    sectionByID.set(id, index);
    holder.querySelectorAll("[id]").forEach(el => {
      if (el.id) anchorSection.set(el.id, index);
    });
    holder.querySelectorAll("[name]").forEach(el => {
      const name = el.getAttribute("name");
      if (name) anchorSection.set(name, index);
    });
    holder.querySelectorAll("h1, h2, h3").forEach(heading => {
      const label = (heading.textContent || "").trim();
      if (label) toc.push({ label, href: id + "#" + encodeURIComponent(heading.id) });
    });
  }

  let chapters = doc.getElementById("chapters");
  if (!chapters) {
    // FFN's single-file HTML uses top-level <section> elements without a
    // #chapters wrapper. Treat those as chapters so an existing file opens
    // lazily instead of paginating the whole novel up front.
    const bodySections = Array.from(doc.body.children).filter(el =>
      el.tagName === "SECTION" &&
      el.querySelector(":scope > h1, :scope > h2, :scope > h3"));
    if (bodySections.length > 1) {
      chapters = doc.createElement("div");
      chapters.id = "chapters";
      bodySections[0].before(chapters);
      bodySections.forEach(section => chapters.appendChild(section));
    }
  }
  if (chapters && chapters.parentElement === doc.body) {
    const before = [], after = [];
    let seen = false;
    for (const node of doc.body.childNodes) {
      if (node === chapters) { seen = true; continue; }
      if (!seen) { if (meaningful(node)) before.push(node); }
      else if (meaningful(node)) after.push(node);
    }
    const chapterNodes = Array.from(chapters.childNodes).filter(meaningful);
    const startsChapter = node => node.nodeType === 1 && (
      node.matches(".meta.group") ||
      node.matches("h1, h2, h3") ||
      !!node.querySelector(":scope > h1, :scope > h2, :scope > h3")
    );
    const groups = [];
    let current = [];
    for (const node of chapterNodes) {
      if (startsChapter(node) && current.length) {
        groups.push(current);
        current = [];
      }
      current.push(node);
    }
    if (current.length) groups.push(current);
    if (before.length) appendSection(before);
    if (groups.length > 1) {
      sections.length = 0;
      toc.length = 0;
      sectionByID.clear();
      anchorSection.clear();
      if (before.length) appendSection(before);
      for (const group of groups) appendSection(group, chapters);
      if (after.length) appendSection(after);
    } else if (chapterNodes.length) {
      appendSection(chapterNodes, chapters);
      if (after.length) appendSection(after);
    }
  }
  if (sections.length === 0) {
    appendSection(Array.from(doc.body.childNodes).filter(meaningful));
  }

  return {
    sections,
    toc,
    metadata: { language: bookCfg.language || "en" },
    dir: doc.documentElement.getAttribute("dir") || "ltr",
    rendition: { layout: "reflowable" },
    splitTOCHref: href => href ? href.split("#") : [],
    getTOCFragment: (document, id) => {
      if (!id) return null;
      let raw = id;
      try { raw = decodeURIComponent(id); } catch (e) {}
      return document.getElementById(raw) || document.querySelector(`[name="${CSS.escape(raw)}"]`);
    },
    resolveHref: href => {
      const parts = String(href || "").split("#");
      let path = parts[0] || "";
      let fragment = parts[1] || "";
      try { path = decodeURIComponent(path); } catch (e) {}
      try { fragment = decodeURIComponent(fragment); } catch (e) {}
      let index = 0;
      if (path) {
        if (!sectionByID.has(path)) return null;
        index = sectionByID.get(path);
      } else if (fragment && anchorSection.has(fragment)) {
        index = anchorSection.get(fragment);
      }
      return {
        index,
        anchor: fragment
          ? document => document.getElementById(fragment)
            || document.querySelector(`[name="${CSS.escape(fragment)}"]`)
          : () => 0
      };
    },
    isExternal: uri => /^(https?:|mailto:|tel:)/i.test(String(uri || ""))
  };
}

const viewer = document.getElementById("viewer");
const columnGutter = document.getElementById("epub-column-gutter");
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
const displayBtn = document.getElementById("display-btn");
const displayDialog = document.getElementById("display-dialog");
const displayClose = document.getElementById("display-close");
const themeGrid = document.getElementById("theme-grid");
const selectionPopup = document.getElementById("selection-popup");
const selectionNote = document.getElementById("selection-note");
const annotationPopup = document.getElementById("annotation-popup");
const annotationPopupQuote = document.getElementById("annotation-popup-quote");
const annotationPopupNote = document.getElementById("annotation-popup-note");
const annotationPopupClose = document.getElementById("annotation-popup-close");
const contextMenu = document.getElementById("reader-context-menu");
const ctxBookmark = document.getElementById("ctx-bookmark");
const ctxCopy = document.getElementById("ctx-copy");
const ctxGoogle = document.getElementById("ctx-google");
const ctxOxford = document.getElementById("ctx-oxford");
const ctxGoogleDefine = document.getElementById("ctx-google-define");
const findToggle = document.getElementById("find-toggle");
const findBar = document.getElementById("find-bar");
const findClose = document.getElementById("find-close");
const findPrev = document.getElementById("find-prev");
const findNext = document.getElementById("find-next");
const findCount = document.getElementById("find-count");
const readerSlider = document.getElementById("reader-slider");
const chapterLabel = document.getElementById("reader-chapter");
const locationPopover = document.getElementById("location-popover");
const jumpForm = document.getElementById("jump-form");
const jumpPage = document.getElementById("jump-page");
const jumpInfo = document.getElementById("jump-info");
const fontSizeValue = document.getElementById("font-size-value");
const lineHeightInput = document.getElementById("line-height");
const lineHeightValue = document.getElementById("line-height-value");
const marginSize = document.getElementById("margin-size");
const maxWidth = document.getElementById("max-width");
const columnGap = document.getElementById("column-gap");
const columnGapValue = document.getElementById("column-gap-value");
const justifyCheck = document.getElementById("justify");
const hyphenateCheck = document.getElementById("hyphenate");
const dividerCheck = document.getElementById("show-divider");

let view = null;
let currentCfi = "";
let currentIndex = 0;
let totalLocations = 0;
let fallbackBaseLocations = 0;
let currentLocation = 1;
let columnGutterRange = null;
let lastFraction = 0;
let turningSection = false;

function atScrollBoundary(direction) {
  const renderer = view && view.renderer;
  if (!renderer || !renderer.scrolled) return false;
  const index = renderer.getContents?.()[0]?.index;
  const sections = view.book?.sections || [];
  if (index == null) return false;
  if (direction > 0 && !sections.slice(index + 1).some(section => section.linear !== "no")) return false;
  if (direction < 0 && !sections.slice(0, index).some(section => section.linear !== "no")) return false;
  return direction > 0
    ? renderer.viewSize - renderer.end <= 2
    : renderer.start <= 2;
}

function turnSectionAtScrollBoundary(e, direction) {
  if (turningSection || !atScrollBoundary(direction)) return;
  e.preventDefault();
  turningSection = true;
  const turn = direction > 0 ? view.next() : view.prev();
  if (turn && typeof turn.then === "function") {
    turn.then(focusReaderView, () => {}).finally(() => { turningSection = false; });
  } else {
    turningSection = false;
  }
}

function focusReaderView() {
  try {
    if (view && view.renderer && view.renderer.focusView) view.renderer.focusView();
  } catch (err) {}
}
let lastTocItem = null;
let lastLinkOrigin = null;
let tocEntries = [];
const bookWords = Number(cfg.words) || 0;
const bookCharacters = Number(cfg.characters) || 0;

// Standard book pages: a typical printed page holds about 1,800 characters.
// Font size changes how many such pages the viewport shows; foliate's CFI
// locations do not, so the visible page count is derived from text size.
function estimatedTotalPages() {
  const base = bookCharacters > 0
    ? Math.ceil(bookCharacters / 1800)
    : bookWords > 0 ? Math.ceil(bookWords / 300) : fallbackBaseLocations;
  if (base <= 0) return 0;
  const scale = Math.max(0.5, fontPercent / 100);
  return Math.max(1, Math.round(base * scale * scale));
}
let lastSave = 0;
let pendingSelection = null;
let annotations = cfg.annotations || [];
const annotationColors = new Map(annotations.map((a) => [a.locator, a.color || "#ffd54f"]));

const SETTINGS_KEY = "bb-reader-settings";
let settings = {
  theme: "night",
  fontPercent: 100,
  fontFamily: "",
  lineHeight: 1.65,
  margin: 4,
  maxWidth: 720,
  gap: 5,
  justify: false,
  hyphenate: false,
  divider: true,
  twoPages: false,
  scrolled: false
};
try { Object.assign(settings, JSON.parse(localStorage.getItem(SETTINGS_KEY) || "{}")); } catch (e) {}
const QUILL_STACK = "'Bookbooru Quill', 'Bookbooru Hand Cyrillic', 'Caveat', 'Marck Script', 'Segoe Script', cursive";
const GOTHIC_STACK = "'Bookbooru Greengoth', 'Greengoth', 'Bookbooru Gothic', 'Bookbooru Gothic Cyrillic', 'Ruslan Display', 'Old English Text MT', serif";
function normalizeFont(value) {
  if (!value) return "";
  if (value.includes("Bookbooru Quill")) return QUILL_STACK;
  if (value.includes("Bookbooru Gothic")) return GOTHIC_STACK;
  return value;
}
settings.fontFamily = normalizeFont(settings.fontFamily);
let twoPages = !!settings.twoPages;
let scrolled = !!settings.scrolled;
let fontPercent = Number(settings.fontPercent) || 100;

const THEMES = [
  { name: "night", label: "Night", bg: "#0f1218", fg: "#e6e9f0", link: "#9db1ff", divider: "#303746", dark: true },
  { name: "default", label: "Default", bg: "#ffffff", fg: "#000000", link: "#0066cc", divider: "#dedfe3" },
  { name: "gray", label: "Gray", bg: "#e0e0e0", fg: "#222222", link: "#4488cc", divider: "#c2c6cc" },
  { name: "sepia", label: "Sepia", bg: "#f1e8d0", fg: "#5b4636", link: "#008b8b", divider: "#d6c4a1" },
  { name: "meadow", label: "Meadow", bg: "#d7dbbd", fg: "#232c16", link: "#177b4d", divider: "#b7c09f" },
  { name: "ao3", label: "AO3", bg: "#ffffff", fg: "#111111", link: "#990000", divider: "#dcd2d2" },
  { name: "aurora", label: "Aurora", bg: "#2e3440", fg: "#d8dee9", link: "#88c0d0", divider: "#4a5568", dark: true },
  { name: "amoled", label: "AMOLED", bg: "#000000", fg: "#ffffff", link: "#77bbee", divider: "#2a2c31", dark: true },
  { name: "ficbook", label: "Ficbook", bg: "#f6ecda", fg: "#2b1d18", link: "#6f472c", divider: "#d6c3a6" },
  { name: "ficbook-dark", label: "Ficbook Dark", bg: "#1c1c1c", fg: "#f0f0f0", link: "#e0b893", divider: "#4b433a", dark: true },
];

const THEME_ALIASES = { dawn: "ao3", parchment: "ficbook", gothic: "ficbook-dark", azure: "default", rosewood: "default" };
settings.theme = THEME_ALIASES[settings.theme] || settings.theme;
if (!THEMES.some((t) => t.name === settings.theme)) settings.theme = "night";
let selectedTheme = settings.theme;
function theme() { return THEMES.find((t) => t.name === selectedTheme) || THEMES[0]; }

const THEME_PALETTES = {
  ao3: {
    "--bg": "#ffffff", "--bg-surface": "#f7f7f7", "--bg-input": "#ffffff", "--bg-hover": "#eeeeee",
    "--bg-elevated": "#ffffff", "--bg-control": "#efefef", "--bg-control-hover": "#e2e2e2",
    "--border": "#cccccc", "--border-strong": "#999999",
    "--fg": "#111111", "--fg-dim": "#444444", "--accent": "#990000", "--link": "#990000",
    "--on-accent": "#ffffff", "--media-bg": "#e8e8e8"
  },
  ficbook: {
    "--bg": "#f6ecda", "--bg-surface": "#faf5ea", "--bg-input": "#fffaf0", "--bg-hover": "#efe0c8",
    "--bg-elevated": "#fffcf6", "--bg-control": "#eddcc2", "--bg-control-hover": "#e1cba9",
    "--border": "#cfb594", "--border-strong": "#977452",
    "--fg": "#2b1d18", "--fg-dim": "#66503d", "--accent": "#6f472c", "--link": "#6f472c",
    "--on-accent": "#fff7e8", "--media-bg": "#ead9c0"
  },
  "ficbook-dark": {
    "--bg": "#1c1c1c", "--bg-surface": "#2d2d2f", "--bg-input": "#1f1f21", "--bg-hover": "#3a332c",
    "--bg-elevated": "#3e3e3f", "--bg-control": "#3e3e3f", "--bg-control-hover": "#4b453e",
    "--border": "#444446", "--border-strong": "#68625e",
    "--fg": "#f0f0f0", "--fg-dim": "#b5b5b8", "--accent": "#b68055", "--link": "#e0b893",
    "--on-accent": "#24150d", "--media-bg": "#171717"
  }
};

function applyReaderPalette(t) {
  const mix = (fgPct, bgPct) => `color-mix(in srgb, ${t.fg} ${fgPct}%, ${t.bg} ${bgPct}%)`;
  const vars = {
    "--bg": t.bg, "--fg": t.fg, "--fg-dim": mix(68, 32),
    "--bg-surface": mix(6, 94), "--bg-input": mix(3, 97), "--bg-hover": mix(11, 89),
    "--bg-elevated": mix(9, 91), "--bg-control": mix(9, 91), "--bg-control-hover": mix(15, 85),
    "--border": mix(22, 78), "--border-strong": mix(38, 62),
    "--accent": t.link, "--link": t.link, "--on-accent": t.bg, "--media-bg": t.bg
  };
  Object.assign(vars, THEME_PALETTES[t.name] || {});
  for (const [name, value] of Object.entries(vars)) document.documentElement.style.setProperty(name, value);
  document.documentElement.style.colorScheme = t.dark ? "dark" : "light";
}

function saveSettings() {
  settings.fontPercent = fontPercent;
  settings.twoPages = twoPages;
  settings.scrolled = scrolled;
  settings.theme = selectedTheme;
  if (fontFamily) settings.fontFamily = fontFamily.value;
  if (lineHeightInput) settings.lineHeight = Number(lineHeightInput.value) || 1.65;
  if (marginSize) settings.margin = Number(marginSize.value) || 0;
  if (maxWidth) settings.maxWidth = Number(maxWidth.value) || 720;
  if (columnGap) settings.gap = Number(columnGap.value) || 0;
  if (justifyCheck) settings.justify = justifyCheck.checked;
  if (hyphenateCheck) settings.hyphenate = hyphenateCheck.checked;
  if (dividerCheck) settings.divider = dividerCheck.checked;
  try { localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings)); } catch (e) {}
}

function syncSettingsUI() {
  if (fontSizeValue) fontSizeValue.textContent = settings.fontPercent + "%";
  if (lineHeightInput) lineHeightInput.value = String(settings.lineHeight);
  if (lineHeightValue) lineHeightValue.textContent = Number(settings.lineHeight).toFixed(2);
  if (marginSize) marginSize.value = String(settings.margin);
  if (maxWidth) maxWidth.value = String(settings.maxWidth);
  if (columnGap) columnGap.value = String(settings.gap);
  if (columnGapValue) columnGapValue.textContent = settings.gap + "%";
  if (justifyCheck) justifyCheck.checked = !!settings.justify;
  if (hyphenateCheck) hyphenateCheck.checked = !!settings.hyphenate;
  if (dividerCheck) dividerCheck.checked = settings.divider !== false;
  if (fontFamily) fontFamily.value = settings.fontFamily;
  if (spreadBtn) {
    spreadBtn.disabled = scrolled;
    spreadBtn.textContent = twoPages ? "1 page" : "2 pages";
  }
  if (scrollBtn) scrollBtn.textContent = scrolled ? "Paginate" : "Scroll";
}

await customElements.whenDefined("foliate-view");

function applyStyles() {
  if (!view || !view.renderer) return;
  const renderer = view.renderer;
  const t = theme();
  const family = normalizeFont(settings.fontFamily);
  const contentDoc = renderer.getContents?.()[0]?.doc;
  const bookStyle = contentDoc?.body ? contentDoc.defaultView.getComputedStyle(contentDoc.body) : null;
  document.documentElement.style.setProperty(
    "--reader-book-font",
    family || bookStyle?.fontFamily || "Georgia, 'Times New Roman', serif"
  );
  const css = `
    @font-face {
      font-family: 'Bookbooru Quill';
      src: url('${location.origin}/static/fonts/Tangerine-Regular.ttf') format('truetype');
      font-weight: 400;
      font-style: normal;
    }
    @font-face {
      font-family: 'Bookbooru Quill';
      src: url('${location.origin}/static/fonts/Tangerine-Bold.ttf') format('truetype');
      font-weight: 700;
      font-style: normal;
    }
    @font-face {
      font-family: 'Bookbooru Gothic';
      src: url('${location.origin}/static/fonts/UnifrakturCook-Bold.ttf') format('truetype');
      font-weight: 400 700;
      font-style: normal;
    }
    @font-face {
      font-family: 'Bookbooru Hand Cyrillic';
      src: url('${location.origin}/static/fonts/Caveat-Variable.ttf') format('truetype');
      font-weight: 400 700;
      font-style: normal;
    }
    @font-face {
      font-family: 'Bookbooru Gothic Cyrillic';
      src: url('${location.origin}/static/fonts/RuslanDisplay-Regular.ttf') format('truetype');
      font-weight: 400 700;
      font-style: normal;
    }
    @font-face {
      font-family: 'Bookbooru Greengoth';
      src: url('${location.origin}/static/fonts/Greengoth-Regular.ttf') format('truetype');
      font-weight: 400;
      font-style: normal;
    }
    html, body {
      background: ${t.bg} !important;
      color: ${t.fg} !important;
      ${family ? `font-family: ${family} !important;` : ""}
      font-size: ${settings.fontPercent}% !important;
      line-height: ${settings.lineHeight} !important;
      padding: 0 ${settings.margin}% !important;
      text-align: ${settings.justify ? "justify" : "left"} !important;
      hyphens: ${settings.hyphenate ? "auto" : "manual"} !important;
    }
    p, div, li, span, blockquote, td, th { color: inherit !important; }
    h1, h2, h3, h4, h5, h6 { color: ${t.fg} !important; }
    a { color: ${t.link} !important; }
    img { max-width: 100% !important; height: auto !important; }
    ::selection { background: rgba(109, 140, 255, .38); }
  `;
  try { renderer.setStyles(css); } catch (e) {}
  renderer.setAttribute("max-column-count", settings.twoPages ? "2" : "1");
  renderer.setAttribute("max-inline-size", String(settings.maxWidth) + "px");
  renderer.setAttribute("max-block-size", "1600px");
  renderer.setAttribute("gap", String(settings.gap) + "%");
  renderer.setAttribute("flow", settings.scrolled ? "scrolled" : "paginated");
  applyReaderPalette(t);
  const header = document.querySelector(".reader-header");
  const footer = document.querySelector(".reader-navbar");
  const main = document.querySelector(".reader-main-epub");
  for (const el of [header, footer, viewer, view, main, document.body]) {
    if (!el) continue;
    el.style.background = t.bg;
    el.style.setProperty("--reader-chrome-fg", t.fg);
    el.style.setProperty("--reader-chrome-border", t.fg + "33");
  }
  document.documentElement.style.background = t.bg;
  document.body.style.color = t.fg;
  if (columnGutter) columnGutter.style.background = t.divider;
  syncSettingsUI();
  syncColumnGutter();
  refreshPageCount();
}

function syncColumnGutter(range) {
  if (!columnGutter || !viewer) return;
  if (range) columnGutterRange = range;
  const show = settings.divider !== false && twoPages && !scrolled
    && viewer.clientWidth > Number(settings.maxWidth || 720);
  columnGutter.hidden = !show;
  if (!show || !columnGutterRange) return;
  const rangeRect = columnGutterRange.getBoundingClientRect();
  const frame = columnGutterRange.startContainer?.ownerDocument?.defaultView?.frameElement;
  if (!frame || !(rangeRect.height > 0)) return;
  const frameRect = frame.getBoundingClientRect();
  const mainRect = columnGutter.parentElement.getBoundingClientRect();
  columnGutter.style.top = Math.max(0, frameRect.top + rangeRect.top - mainRect.top) + "px";
  columnGutter.style.bottom = Math.max(0, mainRect.bottom - frameRect.top - rangeRect.bottom) + "px";
}

function refreshPageCount() {
  updateChrome({fraction: lastFraction});
}

function updateChrome(detail) {
  const loc = detail.location || {};
  const pct = Math.max(0, Math.min(1, detail.fraction || 0));
  lastFraction = pct;
  const estimated = estimatedTotalPages();
  if (estimated) {
    totalLocations = estimated;
  } else if (loc.total) {
    if (!fallbackBaseLocations) fallbackBaseLocations = loc.total;
    totalLocations = loc.total;
  } else {
    totalLocations = 0;
  }
  currentLocation = totalLocations
    ? Math.max(1, Math.min(totalLocations, Math.round(pct * totalLocations) + 1))
    : 1;
  if (detail.tocItem) lastTocItem = detail.tocItem;
  if (chapterLabel && detail.tocItem && detail.tocItem.label) {
    chapterLabel.textContent = detail.tocItem.label;
  }
  updateTocActive(lastTocItem);
  if (pageLabel) {
    pageLabel.textContent = totalLocations
      ? `p. ${currentLocation} / ${totalLocations}`
      : `${Math.round(pct * 100)}%`;
  }
  if (pageInput && totalLocations) {
    pageInput.max = String(totalLocations);
    pageInput.value = String(currentLocation);
  }
  if (jumpPage && totalLocations) {
    jumpPage.max = String(totalLocations);
    jumpPage.value = String(currentLocation);
  }
  if (jumpInfo && totalLocations) {
    jumpInfo.textContent = "of " + totalLocations;
  }
  if (progressLabel) progressLabel.textContent = Math.round(pct * 100) + "%";
  if (progressFill) progressFill.style.width = pct * 100 + "%";
  if (readerSlider) readerSlider.value = String(Math.round(pct * 100));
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
  const noteBacked = !!(annotationForLocator(annotation.value)?.note);
  draw((rects) => {
    const ns = "http://www.w3.org/2000/svg";
    const root = document.createElementNS(ns, "g");
    const highlight = document.createElementNS(ns, "g");
    highlight.setAttribute("fill", color);
    highlight.style.opacity = ".38";
    for (const r of Array.from(rects)) {
      const el = document.createElementNS(ns, "rect");
      el.setAttribute("x", String(r.left));
      el.setAttribute("y", String(r.top));
      el.setAttribute("width", String(r.width));
      el.setAttribute("height", String(r.height));
      highlight.append(el);
    }
    root.append(highlight);
    if (noteBacked) {
      const markers = document.createElementNS(ns, "g");
      markers.setAttribute("fill", color);
      markers.style.opacity = ".95";
      for (const r of Array.from(rects)) {
        const dot = document.createElementNS(ns, "circle");
        dot.setAttribute("cx", String(r.left + r.width + 4));
        dot.setAttribute("cy", String(r.top + r.height / 2));
        dot.setAttribute("r", "3");
        dot.setAttribute("stroke", "rgba(0,0,0,.55)");
        dot.setAttribute("stroke-width", ".8");
        markers.append(dot);
      }
      root.append(markers);
    }
    return root;
  }, { color });
}

let annotationPopupPinned = false;
let annotationPopupHideTimer = 0;
const annotationPopupHideDelay = 900;

function cancelAnnotationPopupHide() {
  if (!annotationPopupHideTimer) return;
  clearTimeout(annotationPopupHideTimer);
  annotationPopupHideTimer = 0;
}

function hideAnnotationPopup() {
  cancelAnnotationPopupHide();
  if (annotationPopup) {
    annotationPopup.hidden = true;
    annotationPopup.scrollTop = 0;
  }
  annotationPopupPinned = false;
}

function scheduleAnnotationPopupHide() {
  if (annotationPopupPinned) return;
  cancelAnnotationPopupHide();
  annotationPopupHideTimer = setTimeout(() => {
    annotationPopupHideTimer = 0;
    if (!annotationPopupPinned && annotationPopup) {
      annotationPopup.hidden = true;
      annotationPopup.scrollTop = 0;
    }
  }, annotationPopupHideDelay);
}

function annotationForLocator(locator) {
  for (const a of annotations) {
    if (a.locator === locator) return a;
  }
  return null;
}

function showAnnotationPopup(annotation, rect, doc, pinned) {
  if (!annotationPopup || !annotation || !annotation.note) return;
  cancelAnnotationPopupHide();
  const popupKey = String(annotation.id || annotation.locator || "");
  const wasHidden = annotationPopup.hidden;
  annotationPopupQuote.textContent = annotation.quote || "";
  annotationPopupQuote.hidden = !annotation.quote;
  annotationPopupNote.textContent = annotation.note;
  let x = rect ? rect.left + rect.width / 2 : window.innerWidth / 2;
  let y = rect ? rect.top : window.innerHeight / 2;
  if (doc) {
    try {
      const fr = doc.defaultView.frameElement.getBoundingClientRect();
      x += fr.left;
      y += fr.top;
    } catch (e) {}
  }
  annotationPopup.hidden = false;
  if (wasHidden || annotationPopup.dataset.annotationKey !== popupKey) {
    annotationPopup.scrollTop = 0;
  }
  annotationPopup.dataset.annotationKey = popupKey;
  const w = annotationPopup.offsetWidth;
  const h = annotationPopup.offsetHeight;
  let left = x - w / 2;
  left = Math.max(8, Math.min(window.innerWidth - w - 8, left));
  let top = y - h - 12;
  if (top < 8) top = y + 16;
  top = Math.max(8, Math.min(window.innerHeight - h - 8, top));
  annotationPopup.style.left = left + "px";
  annotationPopup.style.top = top + "px";
  annotationPopupPinned = !!pinned;
}

function addSavedAnnotations() {
  if (!view) return;
  for (const a of annotations) {
    if (a.locator_type !== "cfi" || !a.locator) continue;
    annotationColors.set(a.locator, a.color || "#ffd54f");
    try { view.addAnnotation({ value: a.locator }); } catch (e) {}
  }
}

function showSelectionPopup(rect, doc) {
  if (!selectionPopup) return;
  let x = window.innerWidth / 2;
  let y = window.innerHeight / 2;
  try {
    const frame = doc.defaultView.frameElement;
    const fr = frame.getBoundingClientRect();
    x = fr.left + rect.left + rect.width / 2;
    y = fr.top + rect.top - 6;
  } catch (e) {}
  x = Math.max(150, Math.min(window.innerWidth - 150, x));
  y = Math.max(70, y);
  selectionPopup.style.left = x + "px";
  selectionPopup.style.top = y + "px";
  selectionPopup.hidden = false;
}

function hideSelectionPopup() {
  if (selectionPopup) selectionPopup.hidden = true;
}

function saveSelection(color, note) {
  if (!pendingSelection) return;
  fetch(cfg.endpoints.annotations, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      locator_type: "cfi",
      locator: pendingSelection.cfi,
      quote: pendingSelection.quote.slice(0, 2000),
      note: note || "",
      color: color || "#ffd54f"
    })
  }).then((r) => r.json()).then(() => {
    pendingSelection = null;
    if (annotationAdd) annotationAdd.disabled = true;
    hideSelectionPopup();
    loadAnnotations();
  });
}

let contextTarget = null;

function hideContextMenu() {
  if (contextMenu) contextMenu.hidden = true;
}

function showContextMenu(x, y, target) {
  if (!contextMenu) return;
  contextTarget = target;
  const left = isFinite(x) ? Math.max(8, Math.min(window.innerWidth - 250, x)) : 40;
  const top = isFinite(y) ? Math.max(8, Math.min(window.innerHeight - 220, y)) : 80;
  contextMenu.style.left = left + "px";
  contextMenu.style.top = top + "px";
  contextMenu.hidden = false;
}

function addBookmarkAt(locator, locatorType, quote) {
  if (!locator) return;
  const pageLabel = totalLocations ? `p. ${currentLocation} / ${totalLocations}` : "";
  const note = [pageLabel, (quote || "").slice(0, 140)].filter(Boolean).join(" · ");
  fetch(cfg.endpoints.bookmarks, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ locator_type: locatorType || "cfi", locator: locator, note: note })
  }).then(loadBookmarks).then(() => {
    if (progressLabel) {
      progressLabel.textContent = "Bookmark added";
      setTimeout(() => { if (currentCfi) progressLabel.textContent = Math.round(lastFraction * 100) + "%"; }, 1400);
    }
  });
}

function bindSelection() {
  const contents = view.renderer && view.renderer.getContents();
  if (!contents) return;
  for (const { index, doc } of contents) {
    if (!doc || doc.__bbSelectionBound) continue;
    doc.__bbSelectionBound = true;
    doc.addEventListener("wheel", (e) => {
      if (e.ctrlKey || e.metaKey) {
        e.preventDefault();
        const zoom = window.parent && window.parent.BookbooruZoom;
        if (zoom) zoom(e.deltaY < 0 ? 1 : -1);
        return;
      }
      if (settings.scrolled) {
        if (e.deltaY > 0) turnSectionAtScrollBoundary(e, 1);
        else if (e.deltaY < 0) turnSectionAtScrollBoundary(e, -1);
        return;
      }
      e.preventDefault();
      if (e.deltaY > 0) view.next(); else view.prev();
    }, { passive: false });
    doc.addEventListener("click", (e) => {
      const a = e.target && e.target.closest && e.target.closest("a[href]");
      if (!a) return;
      const href = a.getAttribute("href") || "";
      if (!href || /^(https?:|mailto:|tel:|javascript:)/i.test(href)) return;
      const back = [a.getAttribute("role"), a.getAttribute("epub:type"), a.className].join(" ");
      if (/backlink|back-ref|footnote-back/i.test(back)) return;
      rememberLinkOrigin();
    }, true);
    doc.addEventListener("keydown", (e) => {
      if (e.target && /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
      if ((e.ctrlKey || e.metaKey) && (e.key === "f" || e.key === "F")) {
        e.preventDefault();
        document.dispatchEvent(new KeyboardEvent("keydown", { key: "f", ctrlKey: true, bubbles: true }));
        return;
      }
      if (["ArrowRight", "ArrowLeft", "PageDown", "PageUp", "ArrowDown", "ArrowUp", " ", "Escape", "Home", "End", "Backspace"].indexOf(e.key) >= 0) {
        e.preventDefault();
        document.dispatchEvent(new KeyboardEvent("keydown", { key: e.key, bubbles: true }));
      }
    });
    doc.addEventListener("contextmenu", (e) => {
      e.preventDefault();
      let quote = "";
      try { quote = doc.defaultView.getSelection().toString().trim(); } catch (err) {}
      let x = e.clientX, y = e.clientY;
      try {
        const fr = doc.defaultView.frameElement.getBoundingClientRect();
        x += fr.left;
        y += fr.top;
      } catch (err) {}
      showContextMenu(x, y, { locator: currentCfi, locatorType: "cfi", quote });
    });
    doc.addEventListener("mouseup", () => {
      setTimeout(() => {
        const win = doc.defaultView;
        if (!win) return;
        const sel = win.getSelection();
        if (!sel || sel.isCollapsed || !sel.rangeCount) return;
        const range = sel.getRangeAt(0);
        const quote = sel.toString().trim();
        if (!quote) return;
        let cfi = "";
        try { cfi = view.getCFI(index, range); } catch (e) {}
        if (!cfi) return;
        pendingSelection = { cfi, quote };
        if (annotationAdd) annotationAdd.disabled = false;
        showSelectionPopup(range.getBoundingClientRect(), doc);
      }, 30);
    });
    doc.addEventListener("mousedown", hideAnnotationPopup);
    let hoverTimer = 0;
    doc.addEventListener("mouseleave", () => {
      if (hoverTimer) { clearTimeout(hoverTimer); hoverTimer = 0; }
      scheduleAnnotationPopupHide();
    });
    doc.addEventListener("mousemove", (e) => {
      if (hoverTimer) return;
      hoverTimer = setTimeout(() => {
        hoverTimer = 0;
        if (annotationPopupPinned) return;
        let sel = null;
        try { sel = doc.defaultView.getSelection(); } catch (err) {}
        if (sel && !sel.isCollapsed) {
          scheduleAnnotationPopupHide();
          return;
        }
        const active = view.renderer && view.renderer.getContents();
        const entry = active && active.find((x) => x.doc === doc);
        if (!entry || !entry.overlayer) return;
        const hit = entry.overlayer.hitTest({ x: e.clientX, y: e.clientY });
        const a = hit && hit[0] ? annotationForLocator(hit[0]) : null;
        if (!a || !a.note) {
          scheduleAnnotationPopupHide();
          return;
        }
        let rect = null;
        try { rect = hit[1] ? hit[1].getBoundingClientRect() : null; } catch (err) {}
        showAnnotationPopup(a, rect, doc, false);
      }, 100);
    });
  }
}

function renderThemes() {
  if (!themeGrid) return;
  themeGrid.innerHTML = "";
  for (const t of THEMES) {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "theme-swatch" + (t.name === selectedTheme ? " selected" : "");
    b.innerHTML = `<span class="theme-preview" style="background:${t.bg};color:${t.fg}">Aa The quick brown fox</span><span>${t.label}</span>`;
    b.addEventListener("click", () => {
      selectedTheme = t.name;
      settings.theme = selectedTheme;
      saveSettings();
      applyStyles();
      renderThemes();
    });
    themeGrid.append(b);
  }
}

function tocHrefKey(href) {
  if (!href) return "";
  const raw = String(href).replace(/^\.?\//, "");
  const hash = raw.indexOf("#");
  let path = hash >= 0 ? raw.slice(0, hash) : raw;
  let frag = hash >= 0 ? raw.slice(hash) : "";
  try { path = decodeURIComponent(path); frag = decodeURIComponent(frag); } catch (e) {}
  return path + frag;
}

function scrollTocEntry(el) {
  if (!tocPanel || !el) return;
  const er = el.getBoundingClientRect();
  const pr = tocPanel.getBoundingClientRect();
  if (er.top < pr.top + 42 || er.bottom > pr.bottom - 8) {
    tocPanel.scrollTop += er.top - pr.top - 64;
  }
}

function updateTocActive(item) {
  if (!item || !tocEntries.length) return;
  const key = tocHrefKey(item.href);
  const path = key.split("#")[0];
  let active = tocEntries.find((e) => tocHrefKey(e.href) === key);
  if (!active && path) active = tocEntries.find((e) => tocHrefKey(e.href).split("#")[0] === path);
  if (!active && item.label) active = tocEntries.find((e) => e.label === item.label);
  for (const e of tocEntries) {
    e.el.classList.toggle("active", e === active);
    if (e === active) e.el.setAttribute("aria-current", "location");
    else e.el.removeAttribute("aria-current");
  }
  if (active) scrollTocEntry(active.el);
}

function rememberLinkOrigin() {
  lastLinkOrigin = { cfi: currentCfi, fraction: lastFraction };
}

function returnFromLink() {
  if (!lastLinkOrigin) return false;
  const origin = lastLinkOrigin;
  lastLinkOrigin = null;
  if (origin.cfi) view.goTo(origin.cfi).catch(() => {});
  else if (typeof origin.fraction === "number") view.goToFraction(origin.fraction);
  return true;
}

function renderToc() {
  if (!tocList || !view.book) return;
  tocList.innerHTML = "";
  tocEntries = [];
  const walk = (items, depth) => {
    for (const item of items || []) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "toc-entry" + (depth === 1 ? " toc-h2" : depth >= 2 ? " toc-h3" : "");
      b.textContent = item.label || item.href || "";
      b.dataset.href = item.href || "";
      b.addEventListener("click", () => {
        rememberLinkOrigin();
        lastTocItem = item;
        updateTocActive(item);
        setTocOpen(false);
        const go = view.goTo(item.href);
        if (go && typeof go.then === "function") go.then(focusReaderView).catch(() => {});
      });
      tocEntries.push({ href: item.href || "", label: item.label || "", el: b });
      tocList.append(b);
      if (item.subitems) walk(item.subitems, depth + 1);
    }
  };
  walk(view.book.toc || [], 0);
  updateTocActive(lastTocItem);
}

const annotationLocationCache = new Map();

function docTextFraction(doc, range) {
  try {
    const root = doc.body || doc.documentElement;
    const total = (root.textContent || "").length;
    if (!total) return 0;
    const before = doc.createRange();
    before.setStart(root, 0);
    before.setEnd(range.startContainer, range.startOffset);
    return Math.max(0, Math.min(1, before.toString().length / total));
  } catch (e) {
    return 0;
  }
}

function tocItemForSection(index) {
  const section = view.book.sections[index];
  const target = tocHrefKey(section && section.id ? String(section.id) : "").split("#")[0];
  if (!target) return null;
  let found = null;
  const walk = (items) => {
    for (const item of items || []) {
      if (found) return;
      const href = tocHrefKey(item && item.href).split("#")[0];
      if (href && (href === target || target.endsWith("/" + href) || href.endsWith("/" + target))) {
        found = item;
        return;
      }
      if (item && item.subitems) walk(item.subitems);
    }
  };
  walk(view.book.toc || []);
  return found;
}

async function annotationLocationLabel(locator) {
  if (!view || !locator) return "";
  if (annotationLocationCache.has(locator)) return annotationLocationCache.get(locator);
  let label = "";
  try {
    const resolved = view.resolveCFI(locator);
    const index = resolved && resolved.index;
    if (Number.isInteger(index) && view.book.sections[index]) {
      const section = view.book.sections[index];
      let tocItem = null;
      let fractionInSection = 0;
      if (typeof section.createDocument === "function") {
        const doc = await section.createDocument();
        const frag = resolved.anchor ? resolved.anchor(doc) : null;
        let range = null;
        if (frag && typeof frag.cloneRange === "function") range = frag;
        else if (frag && frag.nodeType === 1) {
          range = doc.createRange();
          range.selectNodeContents(frag);
        }
        if (range) {
          const progress = view.getProgressOf(index, range);
          if (progress && progress.tocItem) tocItem = progress.tocItem;
          fractionInSection = docTextFraction(doc, range);
        }
      }
      if (!tocItem) tocItem = tocItemForSection(index);
      const fractions = view.getSectionFractions ? view.getSectionFractions() : [];
      const start = Number(fractions[index]) || 0;
      const end = Number(fractions[index + 1]) || 1;
      const share = Math.max(0, Math.min(1, start + fractionInSection * Math.max(0, end - start)));
      const parts = [];
      if (tocItem && tocItem.label) parts.push(tocItem.label);
      if (totalLocations > 0) {
        const page = Math.max(1, Math.min(totalLocations, Math.round(share * totalLocations) + 1));
        parts.push(`p. ${page} / ${totalLocations}`);
      } else if (share > 0) {
        parts.push(`${Math.round(share * 100)}%`);
      }
      label = parts.join(" · ");
    }
  } catch (e) {}
  annotationLocationCache.set(locator, label);
  return label;
}

function annotationTextBlock(className, label, text) {
  const block = document.createElement("div");
  block.className = className;
  const labelEl = document.createElement("span");
  labelEl.className = "annotation-row-label";
  labelEl.textContent = label;
  const textEl = document.createElement("div");
  textEl.className = "annotation-row-text";
  textEl.textContent = text;
  block.append(labelEl, textEl);
  return block;
}

function renderAnnotations() {
  if (!annotationList) return;
  annotationLocationCache.clear();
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
    row.className = "bookmark-row annotation-row";
    const go = document.createElement("button");
    go.type = "button";
    go.className = "bookmark-go";
    go.textContent = "Go";
    go.addEventListener("click", () => {
      view.goTo(a.locator);
      if (annotationDialog) annotationDialog.close();
    });
    const body = document.createElement("div");
    body.className = "annotation-row-body";
    const location = document.createElement("div");
    location.className = "annotation-row-location";
    location.hidden = true;
    body.append(location);
    if (a.quote) {
      body.append(annotationTextBlock("annotation-row-quote", a.note ? "Highlighted text" : "Highlight", a.quote));
    }
    if (a.note) {
      body.append(annotationTextBlock("annotation-row-note", "Note", a.note));
    }
    if (!a.quote && !a.note) {
      const empty = document.createElement("p");
      empty.className = "reader-msg";
      empty.textContent = "(empty highlight)";
      body.append(empty);
    }
    annotationLocationLabel(a.locator).then((label) => {
      if (!label) return;
      location.textContent = label;
      location.hidden = false;
    });
    const del = document.createElement("button");
    del.type = "button";
    del.className = "bookmark-del";
    del.textContent = "×";
    del.addEventListener("click", () => {
      try { view.deleteAnnotation({ value: a.locator }); } catch (e) {}
      fetch(cfg.endpoints.annotations + "/" + a.id, { method: "DELETE" })
        .then(loadAnnotations);
    });
    row.append(go, body, del);
    annotationList.append(row);
  }
}

function loadAnnotations() {
  fetch(cfg.endpoints.annotations)
    .then((r) => r.json())
    .then((rows) => {
      annotations = rows || [];
      annotationLocationCache.clear();
      hideAnnotationPopup();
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
window.__bbReaderView = view;
view.style.cssText = "display:block;width:100%;height:100%";
viewer.append(view);

view.addEventListener("load", (e) => {
  hideAnnotationPopup();
  bindSelection();
  if (e.detail && typeof e.detail.index === "number") currentIndex = e.detail.index;
  addSavedAnnotations();
});
view.addEventListener("relocate", (e) => {
  hideAnnotationPopup();
  const d = e.detail || {};
  currentCfi = d.cfi || currentCfi;
  currentIndex = d.section ? d.section.current : currentIndex;
  updateChrome(d);
  syncColumnGutter(d.range);
  saveProgress();
});
view.addEventListener("draw-annotation", (e) => drawHighlight(e.detail));
view.addEventListener("show-annotation", (e) => {
  const d = e.detail || {};
  const a = annotationForLocator(d.value);
  if (!a || !a.note) {
    hideAnnotationPopup();
    return;
  }
  let rect = null;
  try { rect = d.range ? d.range.getBoundingClientRect() : null; } catch (err) {}
  let doc = null;
  try {
    const entry = view.renderer.getContents().find((x) => x.index === d.index);
    doc = entry && entry.doc;
  } catch (err) {}
  showAnnotationPopup(a, rect, doc, true);
});
view.addEventListener("error", (e) => {
  console.error("foliate error", e.detail);
  if (viewer) viewer.textContent = "This book could not be opened.";
});

try {
  const response = await fetch(cfg.file);
  if (!response.ok) throw new Error("book " + response.status);
  const blob = await response.blob();
  if (cfg.type === "html") {
    await view.open(makeHTMLBook(await blob.text(), cfg));
  } else {
    const typeByFormat = {
      fb2: ["book.fb2", "application/x-fictionbook+xml"],
      mobi: ["book.mobi", "application/x-mobipocket-ebook"],
      azw3: ["book.azw3", "application/vnd.amazon.ebook"],
      epub: ["book.epub", "application/epub+zip"]
    };
    const [name, type] = typeByFormat[cfg.type] || typeByFormat.epub;
    await view.open(new File([blob], name, { type }));
  }
  const cfi = (cfg.locator || "").startsWith("epubcfi(") ? cfg.locator : "";
  try {
    await view.init({ lastLocation: cfi || undefined });
  } catch (e) {
    // A stale CFI from an older reader must not leave a blank page.
    await view.init({});
  }
  if (!cfi && cfg.percent > 0) {
    await view.goToFraction(cfg.percent);
  }
  applyStyles();
  if (spreadBtn) spreadBtn.textContent = twoPages ? "1 page" : "2 pages";
  if (scrollBtn) scrollBtn.textContent = scrolled ? "Paginate" : "Scroll";
  syncSettingsUI();
  renderToc();
  addSavedAnnotations();
  loadBookmarks();
  loadAnnotations();
} catch (err) {
  console.error("book open failed", err);
  viewer.textContent = "This book could not be opened.";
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
function setFontPercent(next) {
  fontPercent = Math.min(180, Math.max(70, next));
  settings.fontPercent = fontPercent;
  saveSettings();
  applyStyles();
  syncSettingsUI();
}
window.BookbooruZoom = (dir) => setFontPercent(fontPercent + (dir > 0 ? 10 : -10));
window.addEventListener("resize", syncColumnGutter);
if (fontInc) fontInc.addEventListener("click", () => setFontPercent(fontPercent + 10));
if (fontDec) fontDec.addEventListener("click", () => setFontPercent(fontPercent - 10));
if (fontFamily) fontFamily.addEventListener("change", () => { saveSettings(); applyStyles(); });
if (lineHeightInput) lineHeightInput.addEventListener("input", () => { saveSettings(); applyStyles(); });
if (marginSize) marginSize.addEventListener("change", () => { saveSettings(); applyStyles(); });
if (maxWidth) maxWidth.addEventListener("change", () => { saveSettings(); applyStyles(); });
if (columnGap) columnGap.addEventListener("input", () => { saveSettings(); applyStyles(); });
if (justifyCheck) justifyCheck.addEventListener("change", () => { saveSettings(); applyStyles(); });
if (hyphenateCheck) hyphenateCheck.addEventListener("change", () => { saveSettings(); applyStyles(); });
if (dividerCheck) dividerCheck.addEventListener("change", () => { saveSettings(); syncColumnGutter(); });
if (spreadBtn) spreadBtn.addEventListener("click", () => {
  twoPages = !twoPages;
  settings.twoPages = twoPages;
  spreadBtn.textContent = twoPages ? "1 page" : "2 pages";
  saveSettings();
  applyStyles();
});
if (scrollBtn) scrollBtn.addEventListener("click", () => {
  scrolled = !scrolled;
  settings.scrolled = scrolled;
  scrollBtn.textContent = scrolled ? "Paginate" : "Scroll";
  if (spreadBtn) spreadBtn.disabled = scrolled;
  saveSettings();
  applyStyles();
});
let searchResults = [];
let searchIndex = -1;

function updateFindCount() {
  if (!findCount) return;
  findCount.textContent = searchResults.length ? `${searchIndex + 1}/${searchResults.length}` : "0/0";
}

async function showSearchResult(i) {
  if (!searchResults.length) return;
  searchIndex = (i + searchResults.length) % searchResults.length;
  await view.goTo(searchResults[searchIndex]);
  updateFindCount();
}

if (findForm) findForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  const q = (findInput.value || "").trim();
  if (!q) return;
  progressLabel.textContent = "Searching…";
  searchResults = [];
  searchIndex = -1;
  try {
    for await (const r of view.search({ query: q })) {
      if (r && r.subitems) {
        for (const item of r.subitems) {
          if (item && item.cfi) searchResults.push(item.cfi);
          if (searchResults.length >= 1000) break;
        }
      } else if (r && r.cfi) {
        searchResults.push(r.cfi);
      }
      if (searchResults.length >= 1000) break;
    }
    if (searchResults.length) {
      await showSearchResult(0);
      progressLabel.textContent = "Found";
    } else {
      updateFindCount();
      progressLabel.textContent = "Not found";
    }
  } catch (err) {
    updateFindCount();
    progressLabel.textContent = "Not found";
  }
});
if (findNext) findNext.addEventListener("click", () => showSearchResult(searchIndex + 1));
if (findPrev) findPrev.addEventListener("click", () => showSearchResult(searchIndex - 1));
function setTocOpen(open) {
  if (!tocPanel) return;
  tocPanel.hidden = !open;
  document.body.classList.toggle("toc-open", open);
  if (open) updateTocActive(lastTocItem);
}
if (tocBtn) tocBtn.addEventListener("click", () => {
  const open = !!tocPanel && tocPanel.hidden;
  if (open) renderToc();
  setTocOpen(open);
});
if (tocClose) tocClose.addEventListener("click", () => setTocOpen(false));
if (bookmarksBtn) bookmarksBtn.addEventListener("click", () => {
  loadBookmarks();
  bookmarkDialog.showModal();
});
if (bookmarksClose) bookmarksClose.addEventListener("click", () => bookmarkDialog.close());
if (bookmarkAdd) bookmarkAdd.addEventListener("click", () => addBookmarkAt(currentCfi, "cfi", ""));
if (ctxBookmark) ctxBookmark.addEventListener("click", () => {
  if (contextTarget) addBookmarkAt(contextTarget.locator, contextTarget.locatorType, contextTarget.quote);
  hideContextMenu();
});
if (ctxCopy) ctxCopy.addEventListener("click", () => {
  if (contextTarget && contextTarget.quote && navigator.clipboard) {
    navigator.clipboard.writeText(contextTarget.quote).catch(() => {});
  }
  hideContextMenu();
});
if (ctxGoogle) ctxGoogle.addEventListener("click", () => {
  const q = contextTarget && contextTarget.quote;
  if (q) window.open("https://www.google.com/search?q=" + encodeURIComponent(q), "_blank", "noopener");
  hideContextMenu();
});
if (ctxOxford) ctxOxford.addEventListener("click", () => {
  const q = contextTarget && contextTarget.quote;
  // Placeholder: dictionary endpoint is wired, exact Oxford integration comes later.
  if (q) window.open("https://www.oxfordlearnersdictionaries.com/search/english/?q=" + encodeURIComponent(q), "_blank", "noopener");
  hideContextMenu();
});
if (ctxGoogleDefine) ctxGoogleDefine.addEventListener("click", () => {
  const text = contextTarget && contextTarget.quote ? contextTarget.quote.trim() : "";
  if (text) {
    const query = "Give me definition: " + text;
    window.open("https://www.google.com/search?q=" + encodeURIComponent(query), "_blank", "noopener");
  }
  hideContextMenu();
});
document.addEventListener("mousedown", (e) => {
  if (contextMenu && !contextMenu.hidden && !contextMenu.contains(e.target)) hideContextMenu();
});
if (progressLabel) progressLabel.addEventListener("click", () => {
  if (!locationPopover) return;
  locationPopover.hidden = !locationPopover.hidden;
});
if (jumpForm) jumpForm.addEventListener("submit", (e) => {
  e.preventDefault();
  const n = parseInt(jumpPage.value, 10);
  if (totalLocations > 0 && !isNaN(n)) {
    view.goToFraction(Math.max(0, Math.min(1, (n - 1) / totalLocations)));
    if (locationPopover) locationPopover.hidden = true;
  }
});
document.addEventListener("mousedown", (e) => {
  if (locationPopover && !locationPopover.hidden &&
      !locationPopover.contains(e.target) && e.target !== progressLabel) {
    locationPopover.hidden = true;
  }
});
if (viewer) {
  viewer.addEventListener("wheel", (e) => {
    if (e.ctrlKey || e.metaKey) {
      e.preventDefault();
      if (window.BookbooruZoom) window.BookbooruZoom(e.deltaY < 0 ? 1 : -1);
      return;
    }
    if (settings.scrolled) {
      if (e.deltaY > 0) turnSectionAtScrollBoundary(e, 1);
      else if (e.deltaY < 0) turnSectionAtScrollBoundary(e, -1);
      return;
    }
    e.preventDefault();
    if (e.deltaY > 0) view.next(); else view.prev();
  }, { passive: false });
}
if (readerSlider) readerSlider.addEventListener("input", () => {
  view.goToFraction(Math.max(0, Math.min(100, Number(readerSlider.value))) / 100);
});
if (findToggle) findToggle.addEventListener("click", () => {
  findBar.hidden = !findBar.hidden;
  if (!findBar.hidden) findInput.focus();
});
if (findClose) findClose.addEventListener("click", () => { findBar.hidden = true; });
if (annotationsBtn) annotationsBtn.addEventListener("click", () => {
  loadAnnotations();
  annotationDialog.showModal();
});
if (annotationsClose) annotationsClose.addEventListener("click", () => annotationDialog.close());
if (annotationAdd) annotationAdd.addEventListener("click", () => saveSelection("#ffd54f", ""));
if (annotationPopupClose) annotationPopupClose.addEventListener("click", hideAnnotationPopup);
if (annotationPopup) {
  annotationPopup.addEventListener("mouseenter", cancelAnnotationPopupHide);
  annotationPopup.addEventListener("mouseleave", scheduleAnnotationPopupHide);
  annotationPopup.addEventListener("focusin", cancelAnnotationPopupHide);
  annotationPopup.addEventListener("focusout", (e) => {
    if (!annotationPopup.contains(e.relatedTarget)) scheduleAnnotationPopupHide();
  });
}
document.addEventListener("mousedown", (e) => {
  if (annotationPopup && !annotationPopup.hidden && !annotationPopup.contains(e.target)) hideAnnotationPopup();
}, true);
if (displayBtn) displayBtn.addEventListener("click", () => {
  renderThemes();
  displayDialog.showModal();
});
if (displayClose) displayClose.addEventListener("click", () => displayDialog.close());
if (selectionPopup) {
  selectionPopup.addEventListener("click", (e) => {
    const color = e.target.closest("[data-color]");
    if (color) {
      saveSelection(color.dataset.color, "");
      return;
    }
    if (e.target.closest("#selection-note")) {
      hideSelectionPopup();
      window.BookbooruAskNote((note) => saveSelection("#ffd54f", note));
    }
  });
  document.addEventListener("mousedown", (e) => {
    if (!selectionPopup.hidden && !selectionPopup.contains(e.target)) hideSelectionPopup();
  });
}
for (const el of document.querySelectorAll(".selection-color")) {
  el.style.background = el.dataset.color;
}

document.addEventListener("keydown", (e) => {
  const tag = e.target && e.target.tagName;
  if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
  if (e.key === "ArrowRight" || e.key === "PageDown" || e.key === "ArrowDown" || e.key === " ") {
    e.preventDefault(); view.next();
  } else if (e.key === "ArrowLeft" || e.key === "PageUp" || e.key === "ArrowUp") {
    e.preventDefault(); view.prev();
  } else if (e.key === "Backspace") {
    if (returnFromLink()) e.preventDefault();
  } else if (e.key === "Escape") {
    e.preventDefault();
    const openDialog = document.querySelector("dialog[open]");
    if (openDialog) { openDialog.close(); return; }
    if (contextMenu && !contextMenu.hidden) { hideContextMenu(); return; }
    if (selectionPopup && !selectionPopup.hidden) { hideSelectionPopup(); return; }
    if (annotationPopup && !annotationPopup.hidden) { hideAnnotationPopup(); return; }
    if (findBar && !findBar.hidden) { findBar.hidden = true; return; }
    if (tocPanel && !tocPanel.hidden) { setTocOpen(false); return; }
    window.location.href = "/books/" + cfg.id;
  }
});
