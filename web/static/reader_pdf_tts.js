const openBtn = document.getElementById("pdf-tts-btn");
const panel = document.getElementById("pdf-tts-panel");
if (openBtn && panel) init();

function init() {
  const closeBtn = document.getElementById("pdf-tts-close");
  const modelSel = document.getElementById("pdf-tts-model");
  const voiceSel = document.getElementById("pdf-tts-voice");
  const speedInput = document.getElementById("pdf-tts-speed");
  const speedValue = document.getElementById("pdf-tts-speed-value");
  const volumeInput = document.getElementById("pdf-tts-volume");
  const volumeValue = document.getElementById("pdf-tts-volume-value");
  const playBtn = document.getElementById("pdf-tts-play");
  const stopBtn = document.getElementById("pdf-tts-stop");
  const statusEl = document.getElementById("pdf-tts-status");
  const sentenceEl = document.getElementById("pdf-tts-sentence");
  const wordsEl = document.getElementById("pdf-tts-words");
  const cfg = window.BOOKBOORU_READER || {};
  const SETTINGS_KEY = "bb-tts-settings";

  const enVoices = [
    ["af_heart", "Heart · US female"], ["af_bella", "Bella · US female"], ["af_nicole", "Nicole · US female"],
    ["af_alloy", "Alloy · US female"], ["af_aoede", "Aoede · US female"], ["af_jessica", "Jessica · US female"],
    ["af_kore", "Kore · US female"], ["af_nova", "Nova · US female"], ["af_river", "River · US female"],
    ["af_sarah", "Sarah · US female"], ["af_sky", "Sky · US female"],
    ["am_adam", "Adam · US male"], ["am_echo", "Echo · US male"], ["am_eric", "Eric · US male"],
    ["am_fenrir", "Fenrir · US male"], ["am_liam", "Liam · US male"], ["am_michael", "Michael · US male"],
    ["am_onyx", "Onyx · US male"], ["am_puck", "Puck · US male"], ["am_santa", "Santa · US male"],
    ["bf_alice", "Alice · UK female"], ["bf_emma", "Emma · UK female"], ["bf_isabella", "Isabella · UK female"],
    ["bf_lily", "Lily · UK female"], ["bm_daniel", "Daniel · UK male"], ["bm_fable", "Fable · UK male"],
    ["bm_george", "George · UK male"], ["bm_lewis", "Lewis · UK male"],
  ];
  const ruVoices = [["sveta", "Sveta · RU female"], ["masha", "Masha · RU female"], ["dima", "Dima · RU male"]];

  let settings = {};
  let savedSettings = false;
  try {
    const raw = localStorage.getItem(SETTINGS_KEY);
    savedSettings = !!raw;
    settings = JSON.parse(raw || "{}") || {};
  } catch (e) {}
  const lang = String(cfg.language || "").toLowerCase();
  settings.model = settings.model === "kokoro-ru" ? "kokoro-ru" : settings.model === "kokoro" ? "kokoro" : (lang.startsWith("ru") ? "kokoro-ru" : "kokoro");
  settings.voice = settings.voice || (settings.model === "kokoro-ru" ? "sveta" : "af_heart");
  settings.speed = Number(settings.speed) || 1;
  settings.volume = Number.isFinite(Number(settings.volume)) ? Number(settings.volume) : 1;

  const state = {
    run: 0, running: false, paused: false, wordsDone: 0,
    en: null, enPromise: null, ru: null, ruVoice: "", ruPromise: null,
    audio: null, source: null, enInfo: null, ruInfo: null,
  };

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
    const el = document.getElementById("pdf-tts-model-info");
    if (!el) return;
    const rows = [];
    if (state.enInfo) rows.push("Kokoro 82M EN · " + state.enInfo.voice + " · WebGPU · ~326 MB · loaded " + loadedAgo(state.enInfo.loadedAt));
    if (state.ruInfo) rows.push("Kokoro-ru · " + state.ruInfo.voice + " · WebGPU · ~326 MB · loaded " + loadedAgo(state.ruInfo.loadedAt));
    el.textContent = (rows.length ? "TTS models:\n" + rows.join("\n") : "TTS model: not loaded") + "\n" + heapMB();
  }
  function saveSettings() {
    settings.model = modelSel.value;
    settings.voice = voiceSel.value;
    settings.speed = Number(speedInput.value);
    settings.volume = Number(volumeInput.value);
    try { localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings)); } catch (e) {}
  }
  function fillVoices() {
    const list = modelSel.value === "kokoro-ru" ? ruVoices : enVoices;
    voiceSel.innerHTML = "";
    for (const [id, label] of list) {
      const o = document.createElement("option");
      o.value = id; o.textContent = label;
      voiceSel.append(o);
    }
    if (!voiceSel.querySelector(`option[value="${settings.voice}"]`)) settings.voice = list[0][0];
    voiceSel.value = settings.voice;
  }
  function configure() {
    modelSel.value = settings.model;
    speedInput.value = String(settings.speed);
    speedValue.textContent = Number(speedInput.value).toFixed(2) + "×";
    volumeInput.value = String(settings.volume);
    volumeValue.textContent = Math.round(Number(settings.volume) * 100) + "%";
    fillVoices();
    setStatus("Ready. OCR this page first if it has no text.");
  }
  function words(text) { return (text.match(/[A-Za-zА-Яа-яЁё0-9’'\-]+/g) || []).length; }
  function updateMeter(extra, sentence) {
    wordsEl.textContent = (state.wordsDone + extra).toLocaleString("en-US") + " words";
    sentenceEl.textContent = sentence || "";
  }
  function currentPage() { return (window.__bbPdf && window.__bbPdf.page) || 1; }
  function sentencesOf(text) {
    const clean = String(text || "").replace(/\s+/g, " ").trim();
    if (!clean) return [];
    return clean.match(/[^.!?…]+[.!?…]+[»”')\]]?/g)?.map((s) => s.trim()).filter(Boolean) || [clean];
  }
  function delay(ms) { return new Promise((r) => setTimeout(r, ms)); }
  function audioContext() {
    if (!state.audio) state.audio = new (window.AudioContext || window.webkitAudioContext)();
    return state.audio;
  }

  async function platform() {
    if (!navigator.gpu) throw new Error("WebGPU is not available in this browser");
  }

  async function ensureEN() {
    if (state.en) return state.en;
    if (state.enPromise) return state.enPromise;
    state.enPromise = (async () => {
      await platform();
      setStatus("Loading Kokoro English…");
      await import("/static/tts/kokoro.js");
      let modelID = "onnx-community/Kokoro-82M-v1.0-ONNX";
      try {
        const r = await fetch("/models/kokoro-en/onnx/model.onnx", { method: "HEAD" });
        if (r.ok) modelID = location.origin + "/models/kokoro-en";
      } catch (e) {}
      const loadOpts = {
        dtype: "fp32",
        device: "webgpu",
        progress_callback: (p) => {
          if (p && p.status === "progress" && Number.isFinite(p.progress)) {
            setStatus("Loading Kokoro English… " + Math.round(p.progress) + "%");
          }
        },
      };
      try {
        state.en = await window.KokoroTTS.from_pretrained(modelID, loadOpts);
      } catch (e) {
        if (modelID !== "onnx-community/Kokoro-82M-v1.0-ONNX") {
          state.en = await window.KokoroTTS.from_pretrained("onnx-community/Kokoro-82M-v1.0-ONNX", loadOpts);
        } else {
          throw e;
        }
      }
      state.enInfo = { voice: settings.voice, loadedAt: Date.now() };
      setStatus("Kokoro English ready on WebGPU.");
      return state.en;
    })();
    try { return await state.enPromise; } catch (e) { state.enPromise = null; throw e; }
  }

  async function ensureRU() {
    if (state.ru && state.ruVoice === settings.voice) return state.ru;
    if (state.ruPromise && state.ruVoice === settings.voice) return state.ruPromise;
    state.ruVoice = settings.voice;
    state.ruPromise = (async () => {
      await platform();
      setStatus("Loading Kokoro-ru…");
      const { KokoroRu } = await import("/static/kokoro_ru.js");
      state.ru = new KokoroRu(settings.voice);
      await state.ru.init((text) => setStatus(text));
      state.ruInfo = { voice: settings.voice, loadedAt: Date.now() };
      setStatus("Kokoro-ru ready on WebGPU.");
      return state.ru;
    })();
    try { return await state.ruPromise; } catch (e) { state.ruPromise = null; throw e; }
  }

  async function synthesize(text) {
    if (modelSel.value === "kokoro-ru") {
      const engine = await ensureRU();
      return engine.speak(text, settings.speed);
    }
    const engine = await ensureEN();
    const out = await engine.generate(text, { voice: settings.voice, speed: settings.speed });
    return { audio: out.audio, rate: out.sampling_rate || 24000 };
  }

  function playAudio(audio, rate) {
    return new Promise((resolve) => {
      const ctx = audioContext();
      const buffer = ctx.createBuffer(1, audio.length, rate);
      buffer.copyToChannel(audio, 0);
      const src = ctx.createBufferSource();
      src.buffer = buffer;
      const gain = ctx.createGain();
      gain.gain.value = settings.volume;
      src.connect(gain);
      gain.connect(ctx.destination);
      state.source = src;
      src.onended = () => { if (state.source === src) state.source = null; resolve(); };
      src.start();
    });
  }

  const nativeTextCache = new Map();

  async function nativeText(pageNo) {
    if (nativeTextCache.has(pageNo)) return nativeTextCache.get(pageNo);
    const pdf = window.__bbPdf;
    if (!pdf || !pdf.doc) return "";
    try {
      const page = await pdf.doc.getPage(pageNo);
      const content = await page.getTextContent();
      const text = (content.items || []).map((item) => item.str || "").join(" ")
        .replace(/\s+/g, " ").trim();
      nativeTextCache.set(pageNo, text);
      return text;
    } catch (e) {
      nativeTextCache.set(pageNo, "");
      return "";
    }
  }

  async function loadOCR() {
    const res = await fetch(cfg.endpoints.ocr);
    if (!res.ok) throw new Error("cannot read OCR");
    const rows = await res.json();
    const map = new Map();
    for (const row of rows || []) map.set(Number(row.page), { text: row.text || "", lang: row.lang || "" });
    return map;
  }

  async function detectModelFromOCR() {
    if (savedSettings) return;
    try {
      const native = await nativeText(currentPage());
      const cyr = (native.match(/[А-Яа-яЁё]/g) || []).length;
      const lat = (native.match(/[A-Za-z]/g) || []).length;
      if (cyr > 20 && cyr > lat) {
        settings.model = "kokoro-ru";
        settings.voice = "sveta";
        modelSel.value = "kokoro-ru";
        fillVoices();
        return;
      }
      const ocr = await loadOCR();
      const entry = ocr.get(currentPage());
      if (entry && String(entry.lang).toLowerCase().startsWith("rus")) {
        settings.model = "kokoro-ru";
        settings.voice = "sveta";
        modelSel.value = "kokoro-ru";
        fillVoices();
      }
    } catch (e) {}
  }

  async function runSpeech(run) {
    let ocr = await loadOCR();
    let page = currentPage();
    while (run === state.run) {
      let entry = ocr.get(page);
      let text = await nativeText(page);
      if (!text) text = entry && entry.text;
      if (!text && window.__bbOCR) {
        try {
          setStatus("No OCR text on page " + page + " — running OCR…");
          const lang = modelSel.value === "kokoro-ru" ? "rus" : "eng";
          await window.__bbOCR.ensurePage(page, lang);
          ocr = await loadOCR();
          entry = ocr.get(page);
          text = (entry && entry.text) || await nativeText(page);
        } catch (e) {
          setStatus("OCR for page " + page + " failed: " + e.message);
          break;
        }
      }
      if (!text) {
        setStatus("Stopped: page " + page + " has no readable text.");
        break;
      }
      const sentences = sentencesOf(text);
      for (const sentence of sentences) {
        if (run !== state.run) return;
        while (state.paused && run === state.run) await delay(120);
        if (run !== state.run) return;
        setStatus("Speaking page " + page + "…");
        updateMeter(0, sentence);
        const result = await synthesize(sentence);
        if (!result || run !== state.run) return;
        await playAudio(result.audio, result.rate);
        state.wordsDone += words(sentence);
        updateMeter(0, sentence);
      }
      const total = (window.__bbPdf && window.__bbPdf.pages) || 0;
      if (page >= total || run !== state.run) break;
      const next = page + 1;
      const nextText = (await nativeText(next)) || (ocr.get(next) && ocr.get(next).text);
      if (!nextText) {
        setStatus("Finished page " + page + ". Next page has no text layer or OCR.");
        break;
      }
      window.__bbPdf.render(next);
      page = next;
      await delay(700);
    }
    if (run === state.run) {
      state.running = false;
      playBtn.textContent = "Play";
      if (statusEl.textContent.startsWith("Speaking")) setStatus("Finished.");
    }
  }

  async function play() {
    if (state.running) {
      if (state.paused) {
        state.paused = false;
        playBtn.textContent = "Pause";
        if (state.audio) state.audio.resume();
      } else {
        state.paused = true;
        playBtn.textContent = "Resume";
        if (state.audio) state.audio.suspend();
      }
      return;
    }
    state.run++;
    const run = state.run;
    state.running = true;
    state.paused = false;
    state.wordsDone = 0;
    playBtn.textContent = "Pause";
    try {
      runSpeech(run).catch((e) => {
        if (run === state.run) {
          state.running = false;
          playBtn.textContent = "Play";
          setStatus("Read aloud failed: " + e.message);
        }
      });
    } catch (e) {
      state.running = false;
      playBtn.textContent = "Play";
      setStatus("Read aloud failed: " + e.message);
    }
  }

  async function releaseTTS() {
    stop();
    if (state.ru) {
      try { await state.ru.session?.release?.(); } catch (e) {}
      state.ru = null;
      state.ruPromise = null;
      state.ruVoice = "";
      state.ruInfo = null;
    }
    state.en = null;
    state.enPromise = null;
    state.enInfo = null;
  }

  function stop() {
    state.run++;
    state.running = false;
    state.paused = false;
    playBtn.textContent = "Play";
    if (state.source) { try { state.source.stop(); } catch (e) {} state.source = null; }
    if (state.audio) state.audio.resume();
    updateMeter(0, "");
    setStatus("Stopped.");
  }

  setInterval(renderModelInfo, 1000);
  openBtn.addEventListener("click", () => {
    panel.hidden = false;
    document.body.classList.add("tts-open");
    const ocrPanel = document.getElementById("ocr-panel");
    if (ocrPanel) { ocrPanel.hidden = true; document.body.classList.remove("ocr-open"); }
    configure();
    renderModelInfo();
    detectModelFromOCR();
  });
  closeBtn.addEventListener("click", () => {
    stop();
    panel.hidden = true;
    document.body.classList.remove("tts-open");
  });
  modelSel.addEventListener("change", () => {
    releaseTTS();
    settings.model = modelSel.value;
    settings.voice = modelSel.value === "kokoro-ru" ? "sveta" : "af_heart";
    fillVoices();
    saveSettings();
  });
  voiceSel.addEventListener("change", () => {
    settings.voice = voiceSel.value;
    saveSettings();
  });
  speedInput.addEventListener("input", () => {
    settings.speed = Number(speedInput.value);
    speedValue.textContent = settings.speed.toFixed(2) + "×";
    saveSettings();
  });
  volumeInput.addEventListener("input", () => {
    settings.volume = Number(volumeInput.value);
    volumeValue.textContent = Math.round(settings.volume * 100) + "%";
    saveSettings();
  });
  playBtn.addEventListener("click", play);
  stopBtn.addEventListener("click", stop);
  configure();
}
