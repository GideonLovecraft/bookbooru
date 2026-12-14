export const SETTINGS_KEY = "bb-tts-settings";

export const EN_VOICES = [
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

export const RU_VOICES = [
  ["sveta", "Sveta · RU female"], ["masha", "Masha · RU female"], ["dima", "Dima · RU male"],
];

export function loadSettings(language) {
  let settings = {};
  let saved = false;
  try {
    const raw = localStorage.getItem(SETTINGS_KEY);
    saved = !!raw;
    settings = JSON.parse(raw || "{}") || {};
  } catch (e) {}
  const lang = String(language || "").toLowerCase();
  settings.model = settings.model === "kokoro-ru" || settings.model === "kokoro"
    ? settings.model
    : (lang.startsWith("ru") ? "kokoro-ru" : "kokoro");
  settings.voice = settings.voice || (settings.model === "kokoro-ru" ? "sveta" : "af_heart");
  settings.speed = Number(settings.speed) || 1;
  settings.pitch = Number(settings.pitch) || 0;
  settings.volume = Number.isFinite(Number(settings.volume)) ? Number(settings.volume) : 1;
  return { settings, saved };
}

export function saveSettings(settings) {
  try { localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings)); } catch (e) {}
}

export function voicesFor(model) {
  return model === "kokoro-ru" ? RU_VOICES : EN_VOICES;
}

export function heapMB() {
  const m = performance.memory;
  return m && m.usedJSHeapSize ? Math.round(m.usedJSHeapSize / 1048576) + " MB JS heap" : "JS heap n/a";
}

export function loadedAgo(ms) {
  const sec = Math.max(0, Math.round((Date.now() - ms) / 1000));
  if (sec < 60) return sec + "s ago";
  if (sec < 3600) return Math.round(sec / 60) + "m ago";
  return Math.round(sec / 3600) + "h ago";
}

// Shared model controller. It owns no UI and no audio playback: readers keep
// their own sentence pipeline and feed text through synthesize().
export function createModels({ onStatus = () => {} } = {}) {
  let en = null;
  let enPromise = null;
  let ru = null;
  let ruPromise = null;
  let ruVoice = "";
  const info = { en: null, ru: null };

  async function ensureEN() {
    if (en) return en;
    if (enPromise) return enPromise;
    enPromise = (async () => {
      if (!navigator.gpu) throw new Error("WebGPU is not available in this browser");
      onStatus("Loading Kokoro 82M on GPU…");
      await import("/static/tts/kokoro.js");
      if (!window.KokoroTTS) throw new Error("Kokoro bundle did not load");
      let modelID = "onnx-community/Kokoro-82M-v1.0-ONNX";
      try {
        const r = await fetch("/models/kokoro-en/onnx/model.onnx", { method: "HEAD" });
        if (r.ok) modelID = location.origin + "/models/kokoro-en";
      } catch (e) {}
      const opts = {
        dtype: "fp32",
        device: "webgpu",
        progress_callback: (p) => {
          if (p && p.status === "progress" && Number.isFinite(p.progress)) {
            onStatus("Loading Kokoro GPU… " + Math.round(p.progress) + "%");
          }
        },
      };
      try {
        en = await window.KokoroTTS.from_pretrained(modelID, opts);
      } catch (e) {
        if (modelID === "onnx-community/Kokoro-82M-v1.0-ONNX") throw e;
        en = await window.KokoroTTS.from_pretrained("onnx-community/Kokoro-82M-v1.0-ONNX", opts);
      }
      info.en = { loadedAt: Date.now(), modelID };
      onStatus("Kokoro English ready on WebGPU.");
      return en;
    })();
    try { return await enPromise; } catch (e) { enPromise = null; throw e; }
  }

  async function ensureRU(voice) {
    if (ru && ruVoice === voice) return ru;
    if (ruPromise && ruVoice === voice) return ruPromise;
    if (ru) {
      try { await ru.session?.release?.(); } catch (e) {}
      ru = null;
      info.ru = null;
    }
    ruVoice = voice;
    ruPromise = (async () => {
      if (!navigator.gpu) throw new Error("WebGPU is not available in this browser");
      onStatus("Loading Kokoro-ru…");
      const { KokoroRu } = await import("/static/kokoro_ru.js");
      ru = new KokoroRu(voice);
      await ru.init((text) => onStatus(text));
      info.ru = { loadedAt: Date.now(), voice };
      onStatus("Kokoro-ru ready on WebGPU.");
      return ru;
    })();
    try { return await ruPromise; } catch (e) { ruPromise = null; throw e; }
  }

  async function synthesize({ model, voice, text, speed }) {
    if (model === "kokoro-ru") {
      const engine = await ensureRU(voice);
      return engine.speak(text, speed);
    }
    const engine = await ensureEN();
    const out = await engine.generate(text, { voice, speed });
    return { audio: out.audio, rate: out.sampling_rate || 24000 };
  }

  async function release() {
    if (ru) { try { await ru.session?.release?.(); } catch (e) {} }
    ru = null; ruPromise = null; ruVoice = ""; info.ru = null;
    en = null; enPromise = null; info.en = null;
  }

  function describe() {
    const rows = [];
    if (info.en) rows.push("Kokoro 82M EN · WebGPU · ~326 MB · loaded " + loadedAgo(info.en.loadedAt));
    if (info.ru) rows.push("Kokoro-ru · " + info.ru.voice + " · WebGPU · ~326 MB · loaded " + loadedAgo(info.ru.loadedAt));
    return (rows.length ? "TTS models:\n" + rows.join("\n") : "TTS model: not loaded") + "\n" + heapMB();
  }

  return { ensureEN, ensureRU, synthesize, release, describe, info };
}
