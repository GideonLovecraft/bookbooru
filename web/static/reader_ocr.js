const panel = document.getElementById("ocr-panel");
const openBtn = document.getElementById("ocr-btn");
if (panel && openBtn) init();

function init() {
  const closeBtn = document.getElementById("ocr-close");
  const langSel = document.getElementById("ocr-lang");
  const statusEl = document.getElementById("ocr-status");
  const pageBtn = document.getElementById("ocr-page");
  const allBtn = document.getElementById("ocr-all");
  const layerBtn = document.getElementById("ocr-mode-layer");
  const textBtn = document.getElementById("ocr-mode-text");
  const hideBtn = document.getElementById("ocr-mode-hide");
  const cfg = window.BOOKBOORU_READER || {};
  const saved = new Map();
  let worker = null;
  let workerLang = "";
  let busy = false;
  let mode = "text";

  const workerOptions = {
    workerPath: "/static/ocr/worker.min.js",
    corePath: "/static/ocr/tesseract-core-simd-lstm.wasm.js",
    langPath: "/static/ocr/lang",
    gzip: false,
    logger: (m) => {
      if (m && m.status) {
        const pct = Number.isFinite(m.progress) ? " " + Math.round(m.progress * 100) + "%" : "";
        setStatus(m.status.charAt(0).toUpperCase() + m.status.slice(1) + pct);
      }
    },
  };

  function setStatus(text) { statusEl.textContent = text; }
  function currentPage() { return (window.__bbPdf && window.__bbPdf.page) || 1; }
  function defaultLang() {
    const lang = String(cfg.language || "").toLowerCase();
    return lang.startsWith("ru") ? "rus" : "eng";
  }

  function wraps() {
    return [...document.querySelectorAll(".pdf-page-wrap")];
  }

  function visiblePages() {
    return (window.__bbPdf && window.__bbPdf.visiblePages) || [currentPage()];
  }

  function layerFor(page) {
    const pages = visiblePages();
    const idx = pages.indexOf(page);
    if (idx < 0) return null;
    const list = wraps();
    return list[idx] ? list[idx].querySelector(".pdf-ocr-layer") : null;
  }

  function applyMode() {
    for (const wrap of wraps()) {
      const layer = wrap.querySelector(".pdf-ocr-layer");
      if (!layer) continue;
      const hasText = !!layer.textContent.trim();
      const textMode = mode === "text" && hasText;
      wrap.classList.toggle("ocr-text-mode", textMode);
      layer.classList.toggle("ocr-layer-mode", mode === "layer" && hasText);
      layer.hidden = mode === "hide" || !hasText;
    }
  }

  function showText(page, text, forceMode) {
    const layer = layerFor(page);
    if (!layer) return;
    layer.textContent = text || "";
    if (forceMode) mode = forceMode;
    applyMode();
  }

  function refreshCurrent() {
    const pages = visiblePages();
    const list = wraps();
    list.forEach((wrap, idx) => {
      const layer = wrap.querySelector(".pdf-ocr-layer");
      if (!layer) return;
      layer.textContent = (pages[idx] && saved.get(pages[idx])) || "";
    });
    applyMode();
  }

  async function loadSaved() {
    try {
      const rows = await fetch(cfg.endpoints.ocr).then((r) => r.json());
      saved.clear();
      for (const row of rows || []) saved.set(Number(row.page), row.text || "");
      refreshCurrent();
      setStatus(saved.size ? "OCR cached for " + saved.size + " page" + (saved.size === 1 ? "" : "s") + "." : "Ready.");
    } catch (e) {
      setStatus("Could not load cached OCR.");
    }
  }

  async function ensureWorker(lang) {
    if (worker && workerLang === lang) return worker;
    if (worker) { try { await worker.terminate(); } catch (e) {} worker = null; }
    setStatus("Starting OCR (" + lang + ")…");
    const module = await import("/static/ocr/tesseract.esm.min.js");
    const createWorker = module.createWorker || module.default?.createWorker;
    if (!createWorker) throw new Error("Tesseract.js did not load");
    worker = await createWorker(lang, 1, workerOptions);
    workerLang = lang;
    return worker;
  }

  async function recognizePage(pageNumber) {
    const pdf = window.__bbPdf;
    if (!pdf || !pdf.doc) throw new Error("PDF is not ready");
    const page = await pdf.doc.getPage(pageNumber);
    const base = page.getViewport({ scale: 1 });
    const scale = Math.min(3, 2400 / Math.max(1, base.width));
    const viewport = page.getViewport({ scale });
    const canvas = document.createElement("canvas");
    canvas.width = Math.ceil(viewport.width);
    canvas.height = Math.ceil(viewport.height);
    await page.render({ canvasContext: canvas.getContext("2d"), viewport }).promise;
    const w = await ensureWorker(langSel.value);
    const result = await w.recognize(canvas);
    return String(result?.data?.text || "").trim();
  }

  async function persist(pageNumber, text) {
    const res = await fetch(cfg.endpoints.ocr, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ page: pageNumber, lang: langSel.value, text }),
    });
    if (!res.ok) throw new Error("save failed: " + res.status);
    saved.set(pageNumber, text);
  }

  async function ocrCurrent() {
    if (busy) return;
    busy = true;
    pageBtn.disabled = allBtn.disabled = true;
    try {
      const page = currentPage();
      const text = await recognizePage(page);
      await persist(page, text);
      showText(page, text);
      setStatus("Page " + page + " done · " + (text ? text.length.toLocaleString() + " characters" : "no text found"));
    } catch (e) {
      console.error(e);
      setStatus("OCR failed: " + e.message);
    } finally {
      busy = false;
      pageBtn.disabled = allBtn.disabled = false;
    }
  }

  async function ocrAll() {
    if (busy) return;
    const pdf = window.__bbPdf;
    if (!pdf) return;
    const total = pdf.pages || 0;
    if (!total) return;
    if (!confirm("OCR all " + total + " pages? This can take a while.")) return;
    busy = true;
    pageBtn.disabled = allBtn.disabled = true;
    try {
      for (let page = 1; page <= total; page++) {
        setStatus("OCR page " + page + " / " + total + "…");
        const text = await recognizePage(page);
        await persist(page, text);
        if (visiblePages().includes(page)) showText(page, text);
      }
      setStatus("OCR done for " + total + " pages.");
    } catch (e) {
      console.error(e);
      setStatus("OCR stopped: " + e.message);
    } finally {
      busy = false;
      pageBtn.disabled = allBtn.disabled = false;
    }
  }

  openBtn.addEventListener("click", () => {
    panel.hidden = false;
    document.body.classList.add("ocr-open");
    langSel.value = defaultLang();
    loadSaved();
  });
  closeBtn.addEventListener("click", () => {
    panel.hidden = true;
    document.body.classList.remove("ocr-open");
    if (worker) { try { worker.terminate(); } catch (e) {} worker = null; workerLang = ""; }
  });
  layerBtn.addEventListener("click", () => { mode = "layer"; applyMode(); });
  textBtn.addEventListener("click", () => { mode = "text"; applyMode(); });
  hideBtn.addEventListener("click", () => { mode = "hide"; applyMode(); });
  pageBtn.addEventListener("click", ocrCurrent);
  allBtn.addEventListener("click", ocrAll);
  document.addEventListener("bb-pdf-page", refreshCurrent);
}
