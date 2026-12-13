const panel = document.getElementById("ocr-panel");
const openBtn = document.getElementById("ocr-btn");
if (panel && openBtn) init();

function init() {
  const closeBtn = document.getElementById("ocr-close");
  const langSel = document.getElementById("ocr-lang");
  const statusEl = document.getElementById("ocr-status");
  const pageBtn = document.getElementById("ocr-page");
  const allBtn = document.getElementById("ocr-all");
  const cancelBtn = document.getElementById("ocr-cancel");
  const layerBtn = document.getElementById("ocr-mode-layer");
  const textBtn = document.getElementById("ocr-mode-text");
  const hideBtn = document.getElementById("ocr-mode-hide");
  const cfg = window.BOOKBOORU_READER || {};
  const saved = new Map();
  let service = null;
  let serviceLang = "";
  let busy = false;
  let cancelRequested = false;
  let mode = "text";

  function setStatus(text) { statusEl.textContent = text; }

  function readableText(text) {
    return String(text || "")
      .split(/\n+/)
      .map((line) => line.trim().replace(/-\s*$/, "-"))
      .filter(Boolean)
      .join(" ")
      .replace(/\s+/g, " ")
      .replace(/\s+([,.;:!?…»”])/g, "$1")
      .trim();
  }
  function currentPage() { return (window.__bbPdf && window.__bbPdf.page) || 1; }
  function visiblePages() { return (window.__bbPdf && window.__bbPdf.visiblePages) || [currentPage()]; }
  function defaultLang() {
    const lang = String(cfg.language || "").toLowerCase();
    return lang.startsWith("ru") ? "rus" : "eng";
  }
  function wraps() { return [...document.querySelectorAll(".pdf-page-wrap")]; }

  function fillLayer(wrap, page, entry) {
    const layer = wrap.querySelector(".pdf-ocr-layer");
    if (!layer) return;
    layer.innerHTML = "";
    const hasText = !!(entry && entry.text);
    const textMode = mode === "text" && hasText;
    const layerMode = mode === "layer" && hasText;
    wrap.classList.toggle("ocr-text-mode", textMode);
    wrap.classList.toggle("ocr-replaces-text", hasText);
    layer.classList.toggle("ocr-layer-mode", layerMode);
    if (!hasText || mode === "hide") {
      layer.hidden = true;
      return;
    }
    if (layerMode) {
      const lines = Array.isArray(entry.boxes) ? entry.boxes : [];
      if (lines.length) {
        for (const line of lines) {
          const b = line.box || {};
          const el = document.createElement("span");
          el.className = "ocr-line";
          el.textContent = line.text || "";
          el.style.left = (b.x || 0) + "%";
          el.style.top = (b.y || 0) + "%";
          el.style.width = (b.width || 0) + "%";
          el.style.height = (b.height || 0) + "%";
          el.style.fontSize = Math.max(5, ((b.height || 0) / 100) * (layer.clientHeight || 800) * 0.78) + "px";
          layer.append(el);
          const targetW = ((b.width || 0) / 100) * (layer.clientWidth || 600);
          const naturalW = el.scrollWidth || 0;
          if (targetW > 1 && naturalW > targetW * 1.02) {
            el.style.transform = "scaleX(" + (targetW / naturalW) + ")";
          }
        }
        layer.hidden = false;
        return;
      }
      layer.hidden = true;
      return;
    }
    layer.textContent = readableText(entry.text);
    layer.hidden = false;
  }

  function refreshCurrent() {
    const pages = visiblePages();
    const list = wraps();
    // Clear stale replacement state before applying the new page's text.
    for (const wrap of list) {
      wrap.classList.remove("ocr-text-mode");
      wrap.classList.remove("ocr-replaces-text");
    }
    list.forEach((wrap, idx) => {
      const page = pages[idx];
      fillLayer(wrap, page, page ? saved.get(page) : null);
    });
  }

  function syncLangFromPage() {
    const entry = saved.get(currentPage());
    if (entry && entry.lang && ["eng", "rus", "eng+rus"].includes(entry.lang)) langSel.value = entry.lang;
  }

  async function loadSaved() {
    try {
      const rows = await fetch(cfg.endpoints.ocr).then((r) => r.json());
      saved.clear();
      for (const row of rows || []) {
        let boxes = [];
        try { boxes = typeof row.boxes === "string" ? JSON.parse(row.boxes) : row.boxes || []; } catch (e) {}
        saved.set(Number(row.page), { text: row.text || "", boxes, lang: row.lang || "" });
      }
      refreshCurrent();
      syncLangFromPage();
      setStatus(saved.size ? "OCR cached for " + saved.size + " page" + (saved.size === 1 ? "" : "s") + "." : "Ready.");
    } catch (e) {
      setStatus("Could not load cached OCR.");
    }
  }

  async function modelFor(lang) {
    await import("/static/ocr/ppu.js");
    const P = window.PPU;
    if (!P) throw new Error("PaddleOCR bundle did not load");
    const cyrillic = lang === "rus" || lang === "eng+rus";
    return {
      PaddleOcrService: P.PaddleOcrService,
      model: cyrillic ? P.V5_CYRILLIC_MOBILE_MODEL : P.V5_EN_MOBILE_MODEL,
      isWebGpuAvailable: P.isWebGpuAvailable,
    };
  }

  async function ensureService(lang) {
    if (service && serviceLang === lang) return service;
    if (service) { try { await service.destroy(); } catch (e) {} service = null; }
    setStatus("Loading PaddleOCR model (" + lang + ")…");
    const { PaddleOcrService, model, isWebGpuAvailable } = await modelFor(lang);
    const gpu = typeof isWebGpuAvailable === "function" ? await isWebGpuAvailable() : false;
    const s = new PaddleOcrService({
      model,
      session: { executionProviders: gpu ? ["webgpu", "wasm"] : ["wasm"] },
      recognition: { mainThreadYieldMs: 10 },
    });
    await s.initialize();
    service = s;
    serviceLang = lang;
    setStatus("PaddleOCR ready · " + (gpu ? "GPU via WebGPU" : "CPU via WASM") + ".");
    return service;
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
    const s = await ensureService(langSel.value);
    const result = await s.recognize(canvas);
    const lines = (result.lines || []).flat();
    const boxes = lines.map((line) => ({
      text: line.text || "",
      box: {
        x: ((line.box?.x || 0) / canvas.width) * 100,
        y: ((line.box?.y || 0) / canvas.height) * 100,
        width: ((line.box?.width || 0) / canvas.width) * 100,
        height: ((line.box?.height || 0) / canvas.height) * 100,
      },
    }));
    return { text: result.text || "", boxes };
  }

  async function persist(pageNumber, entry) {
    const res = await fetch(cfg.endpoints.ocr, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ page: pageNumber, lang: langSel.value, text: entry.text, boxes: entry.boxes }),
    });
    if (!res.ok) throw new Error("save failed: " + res.status);
    saved.set(pageNumber, { ...entry, lang: langSel.value });
  }

  async function ocrCurrent() {
    if (busy) return;
    busy = true;
    pageBtn.disabled = allBtn.disabled = true;
    try {
      const page = currentPage();
      const entry = await recognizePage(page);
      await persist(page, entry);
      refreshCurrent();
      setStatus("Page " + page + " done · text layer applied · " + (entry.text ? entry.text.length.toLocaleString() + " characters" : "no text found"));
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
    cancelRequested = false;
    cancelBtn.hidden = false;
    cancelBtn.disabled = false;
    pageBtn.disabled = allBtn.disabled = true;
    let stoppedAt = 0;
    try {
      for (let page = 1; page <= total; page++) {
        if (cancelRequested) { stoppedAt = page; break; }
        setStatus("OCR page " + page + " / " + total + "…");
        const entry = await recognizePage(page);
        await persist(page, entry);
        if (visiblePages().includes(page)) refreshCurrent();
      }
      setStatus(stoppedAt ? "OCR stopped at page " + stoppedAt + "." : "OCR done for " + total + " pages.");
    } catch (e) {
      console.error(e);
      setStatus("OCR stopped: " + e.message);
    } finally {
      busy = false;
      cancelBtn.hidden = true;
      cancelBtn.disabled = false;
      pageBtn.disabled = allBtn.disabled = false;
    }
  }

  openBtn.addEventListener("click", () => {
    panel.hidden = false;
    document.body.classList.add("ocr-open");
    const ttsPanel = document.getElementById("pdf-tts-panel");
    if (ttsPanel) { ttsPanel.hidden = true; document.body.classList.remove("tts-open"); }
    langSel.value = defaultLang();
    loadSaved();
  });
  closeBtn.addEventListener("click", () => {
    panel.hidden = true;
    document.body.classList.remove("ocr-open");
    if (service) { try { service.destroy(); } catch (e) {} service = null; serviceLang = ""; }
  });
  layerBtn.addEventListener("click", () => { mode = "layer"; refreshCurrent(); });
  textBtn.addEventListener("click", () => { mode = "text"; refreshCurrent(); });
  hideBtn.addEventListener("click", () => { mode = "hide"; refreshCurrent(); });
  pageBtn.addEventListener("click", ocrCurrent);
  allBtn.addEventListener("click", ocrAll);
  cancelBtn.addEventListener("click", () => {
    if (!busy) return;
    cancelRequested = true;
    cancelBtn.disabled = true;
    setStatus("Stopping after the current page…");
  });
  document.addEventListener("bb-pdf-page", () => { refreshCurrent(); syncLangFromPage(); });
  window.addEventListener("bb-pdf-page", () => { refreshCurrent(); syncLangFromPage(); });
}
