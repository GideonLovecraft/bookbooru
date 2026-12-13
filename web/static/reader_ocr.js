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
  let serviceInfo = null;

  function setStatus(text) { statusEl.textContent = text; }

  function heapMB() {
    const m = performance.memory;
    return m && m.usedJSHeapSize ? Math.round(m.usedJSHeapSize / 1048576) + " MB JS heap" : "JS heap n/a";
  }

  function loadedAgo(ms) {
    const sec = Math.max(0, Math.round((Date.now() - ms) / 1000));
    if (sec < 60) return sec + "s ago";
    if (sec < 3600) return Math.round(sec / 60) + "m ago";
    return Math.round(sec / 3600) + "h ago";
  }

  function renderModelInfo() {
    const el = document.getElementById("ocr-model-info");
    if (!el) return;
    if (!serviceInfo) {
      el.textContent = "OCR model: not loaded\nWeights: —\n" + heapMB();
      return;
    }
    el.textContent = [
      "OCR models: PaddleOCR PP-OCRv5 " + serviceInfo.lang,
      "text: detection + recognition · " + serviceInfo.provider,
      "layout: PP-DocLayout · WASM",
      "weights estimate: ~" + serviceInfo.weightsMB + " MB",
      "GPU: " + (serviceInfo.gpu || "n/a"),
      "loaded: " + loadedAgo(serviceInfo.loadedAt),
      heapMB(),
    ].join("\n");
  }

  async function gpuName() {
    try {
      if (!navigator.gpu) return "";
      const adapter = await navigator.gpu.requestAdapter();
      const info = adapter && adapter.info ? adapter.info : null;
      if (!info) return "WebGPU";
      return info.description || info.device || info.architecture || "WebGPU";
    } catch (e) {
      return "WebGPU";
    }
  }

  function paragraphsFromEntry(entry) {
    const lines = (entry.boxes || []).filter((l) => (l.text || "").trim());
    if (!lines.length) {
      const flat = (entry.text || "").replace(/\s+/g, " ").trim();
      return flat ? [flat] : [];
    }
    const sorted = lines.slice().sort((a, b) => (a.box.y - b.box.y) || (a.box.x - b.box.x));
    const hs = sorted.map((l) => l.box.height || 1).sort((a, b) => a - b);
    const medianH = hs[Math.floor(hs.length / 2)] || 1;
    const paras = [];
    let cur = [];
    for (const line of sorted) {
      if (cur.length) {
        const prev = cur[cur.length - 1];
        const gap = line.box.y - (prev.box.y + prev.box.height);
        const indent = line.box.x - prev.box.x;
        if (gap > Math.max(0.9, medianH * 1.15) || indent > medianH * 1.4) {
          paras.push(cur);
          cur = [];
        }
      }
      cur.push(line);
    }
    if (cur.length) paras.push(cur);
    return paras.map((linesInPara) => linesInPara.map((l) => l.text.trim()).join(" ")
      .replace(/\s+/g, " ")
      .replace(/\s+([,.;:!?…»”])/g, "$1")
      .replace(/-\s+/, "-"));
  }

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
    const blocks = Array.isArray(entry.blocks) ? entry.blocks : [];
    if (blocks.length) {
      for (const block of blocks) {
        const text = readableText(block.text || "");
        if (!text) continue;
        const p = document.createElement(block.type === "heading" ? "h3" : "p");
        p.textContent = text;
        layer.append(p);
      }
    } else {
      for (const para of paragraphsFromEntry(entry)) {
        const p = document.createElement("p");
        p.textContent = para;
        layer.append(p);
      }
    }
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
        let blocks = [];
        try { blocks = typeof row.blocks === "string" ? JSON.parse(row.blocks) : row.blocks || []; } catch (e) {}
        saved.set(Number(row.page), { text: row.text || "", boxes, blocks, lang: row.lang || "" });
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
    const folder = cyrillic ? "ocr-ru" : "ocr-en";
    const base = "/models/" + folder + "/";
    const files = {
      detection: base + "detection/PP-OCRv5_mobile_det_infer.onnx",
      recognition: cyrillic
        ? base + "recognition/cyrillic_PP-OCRv5_mobile_rec_infer.onnx"
        : base + "recognition/en_PP-OCRv5_mobile_rec_infer.onnx",
      charactersDictionary: cyrillic
        ? base + "recognition/cyrillic_dict.txt"
        : base + "recognition/en_dict.txt",
    };
    let model = cyrillic ? P.V5_CYRILLIC_MOBILE_MODEL : P.V5_EN_MOBILE_MODEL;
    try {
      const checks = await Promise.all(Object.values(files).map((u) => fetch(u, { method: "HEAD" })));
      if (checks.every((r) => r.ok)) model = files;
    } catch (e) {}
    const layoutBase = "/models/ocr-layout/layout/";
    let localLayout = null;
    try {
      const layout = layoutBase + "PP-DocLayoutV3.onnx";
      const orientation = layoutBase + "PP-LCNet_x1_0_doc_ori.onnx";
      const textline = layoutBase + "PP-LCNet_x0_25_textline_ori.onnx";
      const checks = await Promise.all([layout, orientation, textline].map((u) => fetch(u, { method: "HEAD" })));
      if (checks.every((r) => r.ok)) localLayout = { layout, orientation, textlineOrientation: textline };
    } catch (e) {}
    return {
      PaddleOcrService: P.PaddleOcrService,
      model,
      localLayout,
      isWebGpuAvailable: P.isWebGpuAvailable,
    };
  }

  async function ensureService(lang) {
    if (service && serviceLang === lang) return service;
    if (service) { try { await service.destroy(); } catch (e) {} service = null; }
    serviceInfo = null;
    setStatus("Loading PaddleOCR document model (" + lang + ")…");
    const { PaddleOcrService, model, localLayout, isWebGpuAvailable } = await modelFor(lang);
    const gpu = typeof isWebGpuAvailable === "function" ? await isWebGpuAvailable() : false;
    const modelOpts = localLayout ? { ...model, ...localLayout } : model;
    const s = new PaddleOcrService({
      model: modelOpts,
      document: {
        enabled: true,
        tables: false,
        formulas: false,
        orientation: true,
        deskew: true,
        textlineOrientation: false,
      },
      session: { executionProviders: gpu ? ["webgpu", "wasm"] : ["wasm"] },
      sessions: {
        layout: { executionProviders: ["wasm"] },
        orientation: { executionProviders: ["wasm"] },
        textlineOrientation: { executionProviders: ["wasm"] },
      },
      recognition: { mainThreadYieldMs: 10 },
    });
    await s.initialize();
    service = s;
    serviceLang = lang;
    serviceInfo = {
      lang: lang,
      provider: gpu ? "WebGPU" : "WASM",
      gpu: gpu ? await gpuName() : "",
      weightsMB: lang === "eng" ? 149 : 149,
      loadedAt: Date.now(),
    };
    if (gpu) {
      const name = await gpuName();
      setStatus("PaddleOCR ready · text GPU" + (name ? " (" + name + ")" : "") + " · layout CPU.");
    } else {
      setStatus("PaddleOCR ready · CPU.");
    }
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
    const result = await s.recognizeDocument(canvas);
    const blocks = (result.blocks || []).map((block) => ({
      type: block.type,
      level: block.level || 0,
      text: block.text || block.latex || "",
      box: block.box ? {
        x: (block.box.x / canvas.width) * 100,
        y: (block.box.y / canvas.height) * 100,
        width: (block.box.width / canvas.width) * 100,
        height: (block.box.height / canvas.height) * 100,
      } : null,
    })).filter((b) => b.text.trim() || b.type === "table");
    const boxes = [];
    for (const block of result.blocks || []) {
      for (const line of block.lines || []) {
        for (const item of line) {
          if (!item.box) continue;
          boxes.push({
            text: item.text || "",
            box: {
              x: (item.box.x / canvas.width) * 100,
              y: (item.box.y / canvas.height) * 100,
              width: (item.box.width / canvas.width) * 100,
              height: (item.box.height / canvas.height) * 100,
            },
          });
        }
      }
    }
    return { text: result.text || "", boxes, blocks };
  }

  async function persist(pageNumber, entry) {
    const res = await fetch(cfg.endpoints.ocr, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ page: pageNumber, lang: langSel.value, text: entry.text, boxes: entry.boxes, blocks: entry.blocks || [] }),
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

  window.__bbOCR = {
    async ensurePage(page, lang) {
      if (saved.has(page) && saved.get(page).text) return saved.get(page);
      if (lang && ["eng", "rus", "eng+rus"].includes(lang)) langSel.value = lang;
      const entry = await recognizePage(page);
      await persist(page, entry);
      saved.set(page, { ...entry, lang: langSel.value });
      refreshCurrent();
      return entry;
    },
  };

  setInterval(renderModelInfo, 1000);
  openBtn.addEventListener("click", () => {
    panel.hidden = false;
    document.body.classList.add("ocr-open");
    const ttsPanel = document.getElementById("pdf-tts-panel");
    if (ttsPanel) { ttsPanel.hidden = true; document.body.classList.remove("tts-open"); }
    langSel.value = defaultLang();
    renderModelInfo();
    loadSaved();
  });
  closeBtn.addEventListener("click", () => {
    // Keep the OCR service and its compiled models alive for this reader session.
    panel.hidden = true;
    document.body.classList.remove("ocr-open");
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
