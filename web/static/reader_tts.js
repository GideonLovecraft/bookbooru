const view = window.__bbReaderView;
const panel = document.getElementById("tts-panel");
const openBtn = document.getElementById("tts-btn");
if (panel && view) init();

function init() {
  const closeBtn = document.getElementById("tts-close");
  const playBtn = document.getElementById("tts-play");
  const stopBtn = document.getElementById("tts-stop");
  const modelSel = document.getElementById("tts-model");
  const voiceSel = document.getElementById("tts-voice");
  const deviceSel = document.getElementById("tts-device");
  const speedInput = document.getElementById("tts-speed");
  const speedValue = document.getElementById("tts-speed-value");
  const pitchInput = document.getElementById("tts-pitch");
  const pitchValue = document.getElementById("tts-pitch-value");
  const volumeInput = document.getElementById("tts-volume");
  const volumeValue = document.getElementById("tts-volume-value");
  const statusEl = document.getElementById("tts-status");
  const sentenceEl = document.getElementById("tts-sentence");
  const wordsEl = document.getElementById("tts-words");
  const currentWordEl = document.getElementById("tts-current-word");

  const SETTINGS_KEY = "bb-tts-settings";
  let settings = { model: "kokoro", voice: "af_heart", speed: 1, pitch: 0, volume: 1, device: "auto" };
  try { settings = { ...settings, ...(JSON.parse(localStorage.getItem(SETTINGS_KEY) || "{}")) }; } catch (e) {}
  const state = {
    runId: 0,
    running: false,
    paused: false,
    source: null,
    utter: null,
    audio: null,
    timer: null,
    lastCfi: "",
    wordsDone: 0,
    currentWords: [],
    currentIndex: 0,
    enginePromise: null,
    voca: null,
    phonemizer: null,
    sampleRate: 24000,
    maxTokens: 500,
    startSection: -1,
  };

  const blocks = "p, li, h1, h2, h3, h4, h5, h6, blockquote, figcaption, td, dd, dt";
  const wordRe = /[\p{L}\p{N}][\p{L}\p{N}'’-]*/gu;

  function saveSettings() {
    settings.speed = Number(speedInput.value) || 1;
    settings.pitch = Number(pitchInput.value) || 0;
    settings.volume = Number(volumeInput.value);
    if (!Number.isFinite(settings.volume)) settings.volume = 1;
    settings.model = modelSel.value;
    settings.voice = voiceSel.value;
    settings.device = deviceSel.value;
    try { localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings)); } catch (e) {}
  }

  function setStatus(text) { statusEl.textContent = text; }
  function setSentence(text) { sentenceEl.textContent = text || ""; }
  function wordsOf(text) { return text.match(wordRe) || []; }
  function fmt(n) { return n.toLocaleString("en-US"); }
  function updateMeter(extra = 0, currentWord = "") {
    wordsEl.textContent = fmt(state.wordsDone + extra) + " words";
    currentWordEl.textContent = currentWord;
  }

  function fillVoices() {
    const model = modelSel.value;
    voiceSel.innerHTML = "";
    if (model === "tinyvoca") {
      for (const [id, label] of [["F2", "F2 · female"], ["M2", "M2 · male"]]) {
        const o = document.createElement("option");
        o.value = id; o.textContent = label;
        voiceSel.append(o);
      }
      if (!["F2", "M2"].includes(settings.voice)) settings.voice = "F2";
      voiceSel.value = settings.voice;
    } else if (model === "kokoro") {
      for (const [id, label] of [
        ["af_heart", "Heart · US female"],
        ["af_bella", "Bella · US female"],
        ["af_nicole", "Nicole · US female"],
        ["am_michael", "Michael · US male"],
        ["bf_emma", "Emma · UK female"],
        ["bm_george", "George · UK male"],
      ]) {
        const o = document.createElement("option");
        o.value = id; o.textContent = label;
        voiceSel.append(o);
      }
      if (!voiceSel.querySelector(`option[value="${settings.voice}"]`)) settings.voice = "af_heart";
      voiceSel.value = settings.voice;
    } else {
      const voices = window.speechSynthesis ? speechSynthesis.getVoices() : [];
      if (!voices.length) {
        const o = document.createElement("option");
        o.value = ""; o.textContent = "System default";
        voiceSel.append(o);
      }
      for (const v of voices) {
        const o = document.createElement("option");
        o.value = v.name;
        o.textContent = v.name + " · " + v.lang;
        voiceSel.append(o);
      }
      if (settings.voice && voices.some((v) => v.name === settings.voice)) voiceSel.value = settings.voice;
    }
    saveSettings();
  }

  function configure() {
    modelSel.value = settings.model === "system" ? "system" : settings.model === "kokoro" ? "kokoro" : "tinyvoca";
    speedInput.value = String(settings.speed || 1);
    speedValue.textContent = Number(speedInput.value).toFixed(2) + "×";
    pitchInput.value = String(Number(settings.pitch) || 0);
    pitchValue.textContent = (Number(pitchInput.value) >= 0 ? "+" : "") + Number(pitchInput.value).toFixed(1) + " st";
    volumeInput.value = String(settings.volume ?? 1);
    volumeValue.textContent = Math.round(Number(volumeInput.value) * 100) + "%";
    deviceSel.value = settings.device || "auto";
    fillVoices();
    if (modelSel.value === "tinyvoca") setStatus("TinyVoca is local; English only.");
    else if (modelSel.value === "kokoro") setStatus("Kokoro 82M; downloads once, then cached.");
    else setStatus("Uses the voices installed in this browser.");
    pitchInput.disabled = modelSel.value === "kokoro";
    deviceSel.disabled = modelSel.value !== "kokoro";
  }

  function currentEntry() {
    const contents = view.renderer?.getContents?.() || [];
    return contents.find((c) => c.doc) || contents[0];
  }

  function textNodesFor(el) {
    const out = [];
    let text = "";
    const walker = el.ownerDocument.createTreeWalker(el, NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        if (!node.nodeValue) return NodeFilter.FILTER_REJECT;
        const p = node.parentElement;
        if (p && p.closest("script,style,noscript,svg,math,rt,rp")) return NodeFilter.FILTER_REJECT;
        return node.nodeValue.trim() ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_REJECT;
      },
    });
    for (let n = walker.nextNode(); n; n = walker.nextNode()) {
      const start = text.length;
      text += n.nodeValue;
      out.push({ node: n, start, end: text.length });
    }
    return { text, nodes: out };
  }

  function rangeAt(doc, nodes, start, end) {
    let a = null, b = null;
    for (const n of nodes) {
      if (!a && start >= n.start && start < n.end) a = [n.node, start - n.start];
      if (end > n.start && end <= n.end) { b = [n.node, end - n.start]; break; }
    }
    if (!a || !b) return null;
    const r = doc.createRange();
    r.setStart(a[0], Math.max(0, Math.min(a[0].nodeValue.length, a[1])));
    r.setEnd(b[0], Math.max(0, Math.min(b[0].nodeValue.length, b[1])));
    return r;
  }

  function sentencesOfEntry(entry) {
    const doc = entry.doc;
    const seen = new Set();
    const result = [];
    const candidates = [...doc.body.querySelectorAll(blocks)].filter((el) => {
      if (el.closest("nav,header,footer,script,style,noscript")) return false;
      if (el.hidden || el.getAttribute("aria-hidden") === "true") return false;
      if (el.querySelector(blocks)) return false;
      return true;
    });
    for (const el of candidates) {
      if (seen.has(el)) continue;
      seen.add(el);
      const { text, nodes } = textNodesFor(el);
      if (!text.trim()) continue;
      const lang = doc.documentElement.lang || "en";
      const segmenter = new Intl.Segmenter(lang, { granularity: "sentence" });
      for (const part of segmenter.segment(text)) {
        let start = part.index, end = part.index + part.segment.length;
        while (start < end && /\s/u.test(text[start])) start++;
        while (end > start && /\s/u.test(text[end - 1])) end--;
        if (end <= start) continue;
        const sentence = text.slice(start, end);
        if (!/[\p{L}\p{N}]/u.test(sentence)) continue;
        const range = rangeAt(doc, nodes, start, end);
        if (!range) continue;
        let cfi = "";
        try { cfi = view.getCFI(entry.index, range); } catch (e) {}
        if (!cfi) continue;
        const anchor = range.startContainer.parentElement;
        const heading = !!el.closest("h1,h2,h3,h4,h5,h6") || !!(anchor && anchor.closest("h1,h2,h3,h4,h5,h6,a"));
        result.push({ text: sentence, cfi, range, words: wordsOf(sentence), block: el.tagName.toLowerCase(), heading });
      }
    }
    return result;
  }

  function firstVisible(sentences) {
    const current = view.lastLocation?.range;
    const currentDoc = current?.startContainer?.ownerDocument;
    let heading = -1;
    for (let i = 0; i < sentences.length; i++) {
      const s = sentences[i];
      if (current && currentDoc && s.range.startContainer.ownerDocument === currentDoc) {
        try {
          if (current.compareBoundaryPoints(0, s.range) > 0) continue;
        } catch (e) {}
      }
      const rect = s.range.getBoundingClientRect();
      if (!rect.width || !rect.height || rect.bottom <= 4 || rect.top >= window.innerHeight - 4) continue;
      if (s.heading) {
        if (heading < 0) heading = i;
        continue;
      }
      return i;
    }
    return heading >= 0 ? heading : 0;
  }

  async function ensureEngine() {
    if (state.enginePromise) return state.enginePromise;
    state.enginePromise = (async () => {
      setStatus("Loading TinyVoca (8 MB, local)…");
      const [{ readGGUF, TinyVoca }, { fromGGUF }, text] = await Promise.all([
        import("/static/tts/tiny-voca.js"),
        import("/static/tts/dizione/engine.js"),
        import("/static/tts/text.js"),
      ]);
      const res = await fetch("/static/tts/tiny-voca-js.gguf", { cache: "force-cache" });
      if (!res.ok) throw new Error("model download failed: " + res.status);
      const file = readGGUF(await res.arrayBuffer());
      const voca = new TinyVoca(file);
      state.voca = voca;
      state.phonemizer = await fromGGUF(file);
      state.sampleRate = voca.config.sample_rate || 24000;
      state.maxTokens = voca.config.max_tokens - 12;
      state.text = text;
      setStatus("TinyVoca ready.");
    })();
    try { await state.enginePromise; } catch (e) { state.enginePromise = null; throw e; }
    return state.enginePromise;
  }

  function concatenate(chunks) {
    const total = chunks.reduce((n, a) => n + a.length, 0);
    const out = new Float32Array(total);
    let at = 0;
    for (const a of chunks) { out.set(a, at); at += a.length; }
    return out;
  }

  async function kokoroTarget() {
    const choice = settings.device || "auto";
    if (choice === "wasm") return { device: "wasm", dtype: "q8" };
    if (choice === "webgpu") return { device: "webgpu", dtype: "fp32" };
    if (navigator.gpu) {
      try {
        const adapter = await navigator.gpu.requestAdapter();
        if (adapter) return { device: "webgpu", dtype: "fp32" };
      } catch (e) {}
    }
    return { device: "wasm", dtype: "q8" };
  }

  async function loadKokoro(target) {
    return window.KokoroTTS.from_pretrained(
      "onnx-community/Kokoro-82M-v1.0-ONNX",
      {
        dtype: target.dtype,
        device: target.device,
        progress_callback: (p) => {
          if (p && p.status === "progress" && Number.isFinite(p.progress)) {
            setStatus("Loading Kokoro (" + target.device.toUpperCase() + ")… " + Math.round(p.progress) + "%");
          }
        },
      });
  }

  async function ensureKokoro() {
    if (state.kokoroPromise) return state.kokoroPromise;
    state.kokoroPromise = (async () => {
      setStatus("Loading Kokoro 82M…");
      await import("/static/tts/kokoro.js");
      if (!window.KokoroTTS) throw new Error("Kokoro bundle did not load");
      const target = await kokoroTarget();
      try {
        state.kokoro = await loadKokoro(target);
        state.kokoroDevice = target.device;
      } catch (e) {
        if (target.device !== "webgpu") throw e;
        setStatus("WebGPU failed; falling back to CPU…");
        state.kokoro = await loadKokoro({ device: "wasm", dtype: "q8" });
        state.kokoroDevice = "wasm";
      }
      setStatus("Kokoro ready on " + (state.kokoroDevice === "webgpu" ? "GPU (WebGPU)" : "CPU (WASM)") + ".");
    })();
    try { await state.kokoroPromise; } catch (e) { state.kokoroPromise = null; throw e; }
    return state.kokoroPromise;
  }

  async function synthesize(text) {
    const parts = state.text.utterancesOf(text, state.phonemizer, state.maxTokens);
    if (!parts.length) return null;
    const chunks = parts.map(({ ids, stress }) =>
      state.voca.synthesize(ids, stress, {
        voice: settings.voice,
        speed: settings.speed,
        pitchShift: (Number(settings.pitch) || 0) * Math.LN2 / 12,
      }).audio);
    return { audio: state.text.limited(concatenate(chunks)), rate: state.sampleRate };
  }

  async function synthesizeKokoro(text) {
    const audio = await state.kokoro.generate(text, { voice: settings.voice, speed: settings.speed });
    return { audio: audio.audio, rate: audio.sampling_rate || 24000 };
  }

  function audioContext() {
    if (!state.audio) {
      const Ctx = window.AudioContext || window.webkitAudioContext;
      state.audio = new Ctx();
    }
    return state.audio;
  }

  async function highlight(cfi) {
    if (state.lastCfi && state.lastCfi !== cfi) {
      try { await view.deleteAnnotation({ value: state.lastCfi }); } catch (e) {}
    }
    state.lastCfi = cfi;
    try { await view.addAnnotation({ value: cfi, color: "#4f8cff" }); } catch (e) {}
  }

  function clearHighlight() {
    if (state.lastCfi) {
      try { view.deleteAnnotation({ value: state.lastCfi }); } catch (e) {}
    }
    state.lastCfi = "";
  }

  async function playAudio(audio, words, run, rate = state.sampleRate) {
    const ctx = audioContext();
    if (ctx.state === "suspended") await ctx.resume();
    const buffer = ctx.createBuffer(1, audio.length, rate);
    buffer.copyToChannel(audio, 0);
    const src = ctx.createBufferSource();
    src.buffer = buffer;
    const gain = ctx.createGain();
    gain.gain.value = settings.volume;
    src.connect(gain);
    gain.connect(ctx.destination);
    state.gain = gain;
    state.source = src;
    const startedAt = ctx.currentTime;
    const duration = audio.length / rate;
    const tick = () => {
      if (run !== state.runId) return;
      if (state.paused) return;
      const frac = Math.max(0, Math.min(0.999, (ctx.currentTime - startedAt) / duration));
      const at = Math.floor(frac * words.length);
      updateMeter(at, words[Math.min(at, words.length - 1)] || "");
    };
    state.timer = setInterval(tick, 100);
    src.start();
    await new Promise((resolve) => { src.onended = resolve; });
    clearInterval(state.timer);
    state.timer = null;
    state.source = null;
    if (run === state.runId) {
      state.wordsDone += words.length;
      updateMeter(0, "");
    }
  }

  async function speakSystem(text, words, run) {
    const u = new SpeechSynthesisUtterance(text);
    u.rate = settings.speed;
    u.pitch = Math.pow(2, (Number(settings.pitch) || 0) / 12);
    u.volume = settings.volume;
    const voices = speechSynthesis.getVoices();
    const v = voices.find((x) => x.name === settings.voice);
    if (v) u.voice = v;
    u.onboundary = (e) => {
      if (run !== state.runId) return;
      const before = text.slice(0, e.charIndex || 0);
      const at = wordsOf(before).length;
      updateMeter(at, words[Math.min(at, words.length - 1)] || "");
    };
    state.utter = u;
    await new Promise((resolve) => {
      u.onend = resolve;
      u.onerror = resolve;
      speechSynthesis.speak(u);
    });
    if (run === state.runId) {
      state.wordsDone += words.length;
      updateMeter(0, "");
    }
  }

  async function speakSentence(sentence, run) {
    if (run !== state.runId) return false;
    setSentence(sentence.text);
    updateMeter(0, "");
    try { await view.goTo(sentence.cfi); } catch (e) {}
    if (run !== state.runId) return false;
    await highlight(sentence.cfi);
    setStatus("Speaking…");
    if (modelSel.value === "system") {
      await speakSystem(sentence.text, sentence.words, run);
    } else {
      const result = modelSel.value === "kokoro"
        ? await synthesizeKokoro(sentence.text)
        : await synthesize(sentence.text);
      if (!result || !result.audio || run !== state.runId) return false;
      await playAudio(result.audio, sentence.words, run, result.rate);
    }
    return run === state.runId;
  }

  async function runLoop(run) {
    let entry = currentEntry();
    let first = true;
    while (run === state.runId && entry) {
      const sentences = sentencesOfEntry(entry);
      if (!sentences.length) break;
      let start = first && entry.index === state.startSection ? firstVisible(sentences) : 0;
      first = false;
      for (let i = start; i < sentences.length; i++) {
        if (run !== state.runId) return;
        while (state.paused && run === state.runId) await new Promise((r) => setTimeout(r, 120));
        if (run !== state.runId) return;
        const ok = await speakSentence(sentences[i], run);
        if (!ok) return;
      }
      const nextIndex = entry.index + 1;
      if (!view.book || nextIndex >= view.book.sections.length) break;
      await view.goTo(nextIndex);
      await new Promise((r) => setTimeout(r, 350));
      entry = currentEntry();
      if (!entry || entry.index !== nextIndex) break;
    }
    if (run === state.runId) stop("Finished.");
  }

  async function play() {
    if (state.running) {
      if (state.paused) {
        state.paused = false;
        playBtn.textContent = "Pause";
        if (modelSel.value === "system") speechSynthesis.resume();
        else if (state.audio) state.audio.resume();
      }
      return;
    }
    state.runId++;
    const run = state.runId;
    state.running = true;
    state.paused = false;
    state.wordsDone = 0;
    state.currentWords = [];
    updateMeter(0, "");
    const entry = currentEntry();
    state.startSection = entry ? entry.index : -1;
    playBtn.textContent = "Pause";
    if (modelSel.value === "tinyvoca" || modelSel.value === "kokoro") {
      try {
        if (modelSel.value === "tinyvoca") await ensureEngine();
        else await ensureKokoro();
      } catch (e) {
        setStatus("Could not load model: " + e.message);
        state.running = false;
        playBtn.textContent = "Play";
        return;
      }
    } else if (window.speechSynthesis) {
      speechSynthesis.cancel();
    }
    if (run !== state.runId) return;
    try {
      await runLoop(run);
    } catch (e) {
      console.error("TTS failed", e);
      setStatus("Read aloud failed: " + e.message);
      stop("Stopped.");
    }
  }

  function pause() {
    state.paused = true;
    playBtn.textContent = "Resume";
    setStatus("Paused.");
    if (modelSel.value === "system") speechSynthesis.pause();
    else if (state.audio) state.audio.suspend();
  }

  function stop(message = "Stopped.") {
    state.runId++;
    state.running = false;
    state.paused = false;
    if (state.source) { try { state.source.stop(); } catch (e) {} state.source = null; }
    if (state.utter || window.speechSynthesis) { try { speechSynthesis.cancel(); } catch (e) {} state.utter = null; }
    if (state.timer) { clearInterval(state.timer); state.timer = null; }
    clearHighlight();
    setSentence("");
    setStatus(message);
    playBtn.textContent = "Play";
  }

  playBtn.addEventListener("click", () => {
    if (state.running && !state.paused) pause();
    else play();
  });
  stopBtn.addEventListener("click", () => stop());
  openBtn.addEventListener("click", () => {
    panel.hidden = false;
    document.body.classList.add("tts-open");
    configure();
  });
  closeBtn.addEventListener("click", () => { stop("Closed."); panel.hidden = true; document.body.classList.remove("tts-open"); });
  modelSel.addEventListener("change", () => { settings.model = modelSel.value; configure(); });
  voiceSel.addEventListener("change", saveSettings);
  deviceSel.addEventListener("change", () => {
    settings.device = deviceSel.value;
    state.kokoroPromise = null;
    state.kokoro = null;
    saveSettings();
  });
  speedInput.addEventListener("input", () => {
    speedValue.textContent = Number(speedInput.value).toFixed(2) + "×";
    saveSettings();
  });
  pitchInput.addEventListener("input", () => {
    pitchValue.textContent = (Number(pitchInput.value) >= 0 ? "+" : "") + Number(pitchInput.value).toFixed(1) + " st";
    saveSettings();
  });
  volumeInput.addEventListener("input", () => {
    volumeValue.textContent = Math.round(Number(volumeInput.value) * 100) + "%";
    if (state.gain) state.gain.gain.value = Number(volumeInput.value);
    saveSettings();
  });
  if (window.speechSynthesis) speechSynthesis.addEventListener("voiceschanged", () => {
    if (modelSel.value === "system") fillVoices();
  });
  configure();
}
