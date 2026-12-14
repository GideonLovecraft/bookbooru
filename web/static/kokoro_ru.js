// Russian Kokoro frontend: eSpeak-ng IPA + Kokoro-ru ONNX.
// Model: https://huggingface.co/zaakirio/kokoro-ru (OpenRAIL weights).
const ESpeakNg = (await import("/static/tts/espeak/espeak-ng.js")).default;
await import("/static/tts/ort.js");

const BASE = "/models/kokoro-ru";
const NORMALIZE = { 'ɭ': 'l', 'ɵ': 'o', 'ʑ': 'ʒ', 'u"': 'u' };
const VOWELS = new Set("aɑoeiuyʌəɪɐɛɨ".split(""));
const REDUCIBLE = new Set("aɑoʌə".split(""));

function reduceToken(tok) {
  const chars = [...tok];
  const vowels = [];
  chars.forEach((c, i) => { if (VOWELS.has(c)) vowels.push(i); });
  if (!vowels.length) return tok;
  const primary = tok.indexOf("ˈ");
  const stressed = new Set();
  chars.forEach((c, i) => {
    if (c !== "ˈ" && c !== "ˌ") return;
    if (c === "ˌ" && primary !== -1 && i > primary) return;
    const next = vowels.find((v) => v > i);
    if (next !== undefined) stressed.add(next);
  });
  const ordinals = vowels.map((i) => vowels.indexOf(i));
  vowels.forEach((i, ordinal) => {
    if (stressed.has(i) || !REDUCIBLE.has(chars[i])) return;
    if (i > 0 && (chars[i - 1] === "ʲ" || chars[i - 1] === "j")) {
      chars[i] = "ɪ";
      return;
    }
    const nextStress = ordinals.find((s) => s > ordinal);
    chars[i] = nextStress === ordinal + 1 || i === 0 ? "ɐ" : "ə";
  });
  return chars.filter((c, i) => !(c === "ˌ" && primary !== -1 && i > primary)).join("");
}

function reduceVowels(ipa) {
  return ipa.split(" ").map(reduceToken).join(" ");
}

function normalizeIpa(raw) {
  let ipa = raw.replace(/\s+/g, " ").trim();
  for (const [a, b] of Object.entries(NORMALIZE)) ipa = ipa.split(a).join(b);
  ipa = ipa.replace(/ɕ(?!ː)/g, "ɕː");
  return reduceVowels(ipa);
}

export class KokoroRu {
  constructor(voice = "sveta", options = {}) {
    this.voice = voice;
    this.modelFile = options.model || "";
    this.session = null;
    this.vocab = null;
    this.styles = null;
    this.ready = false;
    this.espeak = null;
    this.ipaCache = new Map();
  }

  async init(progress = () => {}) {
    progress("Loading Russian Kokoro…");
    const [config, bin] = await Promise.all([
      fetch(`${BASE}/config.json`).then((r) => r.json()),
      fetch(`${BASE}/voices/${this.voice}.bin`).then((r) => r.arrayBuffer()),
    ]);
    this.vocab = config.vocab;
    this.styles = new Float32Array(bin);
    const file = this.modelFile || (this.voice === "dima" ? "model_dima.onnx" : "model.onnx");
    const model = `${BASE}/onnx/${file}`;
    const graph = await fetch(model).then((r) => r.arrayBuffer());
    const ort = window.ORT;
    if (!ort) throw new Error("ONNX Runtime did not load");
    ort.env.wasm.wasmPaths = "/static/tts/ort/";
    this.session = await ort.InferenceSession.create(graph, {
      executionProviders: [this.device || "webgpu"],
    });
    this.ready = true;
    progress("Warming up Russian Kokoro…");
    try { await this.speak("Проверка.", 1); } catch (e) {}
    progress("Russian Kokoro ready.");
  }

  async phonemize(text) {
    const instance = await ESpeakNg({
      arguments: ["--phonout", "ipa.txt", "--ipa=3", "-q", "-v", "ru", JSON.stringify(text)],
    });
    const raw = instance.FS.readFile("ipa.txt", { encoding: "utf8" });
    return normalizeIpa(raw);
  }

  // eSpeak-ng WASM overflows its stack on a whole chapter, so keep batches
  // small. One instance per chunk still removes the per-sentence startup.
  async phonemizeBatch(texts) {
    const CHUNK = 8;
    try {
      for (let i = 0; i < texts.length; i += CHUNK) {
        const chunk = texts.slice(i, i + CHUNK);
        const joined = chunk.join(" ");
        const instance = await ESpeakNg({
          arguments: ["--phonout", "ipa.txt", "--ipa=3", "-q", "-v", "ru", JSON.stringify(joined)],
        });
        const lines = instance.FS.readFile("ipa.txt", { encoding: "utf8" })
          .split(/\n+/).map((s) => s.trim()).filter(Boolean);
        if (lines.length !== chunk.length) return false;
        chunk.forEach((text, j) => this.ipaCache.set(text, normalizeIpa(lines[j])));
      }
      return true;
    } catch (e) {
      return false;
    }
  }

  async speak(text, speed = 1) {
    if (!this.ready) throw new Error("Kokoro-ru is not loaded");
    const ipa = this.ipaCache.get(text) || await this.phonemize(text);
    this.ipaCache.set(text, ipa);
    const chars = [...ipa];
    const ids = chars.map((c) => this.vocab[c]).filter((n) => Number.isInteger(n));
    if (!ids.length) return null;
    const styleIndex = Math.min(509, Math.max(0, chars.length - 1));
    const style = this.styles.slice(styleIndex * 256, styleIndex * 256 + 256);
    const ort = window.ORT;
    const inputs = {
      input_ids: new ort.Tensor("int64", BigInt64Array.from([0n, ...ids.map(BigInt), 0n]), [1, ids.length + 2]),
      style: new ort.Tensor("float32", style, [1, 256]),
      speed: new ort.Tensor("float32", Float32Array.from([speed]), [1]),
    };
    const out = await this.session.run(inputs);
    const tensor = out.waveform || out[Object.keys(out)[0]];
    return { audio: tensor.data, rate: 24000 };
  }
}
