import { loadSettings, saveSettings, voicesFor, createModels } from "/static/tts_shared.js";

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
  const loaded = loadSettings(cfg.language);
  let settings = loaded.settings;
  let savedSettings = loaded.saved;
  const models = createModels({ onStatus: (text) => setStatus(text) });

  const state = {
    run: 0, running: false, paused: false, wordsDone: 0,
    audio: null, source: null,
  };

  function setStatus(text) { statusEl.textContent = text; }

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

  function persist() {
    settings.model = modelSel.value;
    settings.voice = voiceSel.value;
    settings.speed = Number(speedInput.value);
    settings.volume = Number(volumeInput.value);
    saveSettings(settings);
  }

  function renderModelInfo() {
    const el = document.getElementById("pdf-tts-model-info");
    if (el) el.textContent = models.describe();
  }

  function fillVoices() {
    const list = voicesFor(modelSel.value);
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
    modelSel.value = settings.model === "kokoro-ru" ? "kokoro-ru" : "kokoro";
    speedInput.value = String(settings.speed || 1);
    speedValue.textContent = Number(speedInput.value).toFixed(2) + "×";
    volumeInput.value = String(settings.volume ?? 1);
    volumeValue.textContent = Math.round(Number(volumeInput.value) * 100) + "%";
    fillVoices();
    setStatus("Ready. OCR this page first if it has no text.");
  }

  async function synthesize(text) {
    return models.synthesize({
      model: modelSel.value,
      voice: settings.voice,
      text,
      speed: settings.speed,
    });
  }

  function playAudio(audio, rate, onStart = null) {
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
      if (onStart) onStart();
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
      let prepared = null;
      for (let si = 0; si < sentences.length; si++) {
        const sentence = sentences[si];
        if (run !== state.run) return;
        while (state.paused && run === state.run) await delay(120);
        if (run !== state.run) return;
        setStatus("Speaking page " + page + "…");
        updateMeter(0, sentence);
        const result = await (prepared || synthesize(sentence));
        prepared = null;
        if (!result || run !== state.run) return;
        let nextPromise = null;
        await playAudio(result.audio, result.rate, () => {
          if (si + 1 < sentences.length) nextPromise = synthesize(sentences[si + 1]);
        });
        if (nextPromise) prepared = await nextPromise;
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
    await models.release();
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
    persist();
  });
  voiceSel.addEventListener("change", () => {
    settings.voice = voiceSel.value;
    persist();
  });
  speedInput.addEventListener("input", () => {
    settings.speed = Number(speedInput.value);
    speedValue.textContent = settings.speed.toFixed(2) + "×";
    persist();
  });
  volumeInput.addEventListener("input", () => {
    settings.volume = Number(volumeInput.value);
    volumeValue.textContent = Math.round(settings.volume * 100) + "%";
    persist();
  });
  playBtn.addEventListener("click", play);
  stopBtn.addEventListener("click", stop);
  configure();
}
