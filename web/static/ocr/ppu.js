var __defProp = Object.defineProperty;
var __require = /* @__PURE__ */ ((x) => typeof require !== "undefined" ? require : typeof Proxy !== "undefined" ? new Proxy(x, {
  get: (a, b) => (typeof require !== "undefined" ? require : a)[b]
}) : x)(function(x) {
  if (typeof require !== "undefined") return require.apply(this, arguments);
  throw Error('Dynamic require of "' + x + '" is not supported');
});
var __export = (target, all) => {
  for (var name in all)
    __defProp(target, name, { get: all[name], enumerable: true });
};

// node_modules/ppu-paddle-ocr/model-catalogue.js
var MODEL_BASE_URL = "https://huggingface.co/snowfluke/ppu-paddle-ocr-models/resolve/main";
var DICT_BASE_URL = "https://huggingface.co/snowfluke/ppu-paddle-ocr-models/resolve/main";
var UNWARPING_MODEL_URL = `${MODEL_BASE_URL}/correction/UVDoc_grid.onnx`;
var ARBDR_MODEL = { lnet: `${MODEL_BASE_URL}/correction/ArbDR_lnet.onnx`, cnet: `${MODEL_BASE_URL}/correction/ArbDR_cnet.onnx`, fnet: `${MODEL_BASE_URL}/correction/ArbDR_fnet.onnx` };
var LAYOUT_MODEL_URL = `${MODEL_BASE_URL}/layout/PP-DocLayoutV3.onnx`;
var LAYOUT_V4_MODEL_URL = `${MODEL_BASE_URL}/layout/PP-DocLayoutV4.onnx`;
var PAGE_ORIENTATION_MODEL_URL = `${MODEL_BASE_URL}/correction/PP-LCNet_x1_0_doc_ori.onnx`;
var TEXTLINE_ORIENTATION_MODEL_URL = `${MODEL_BASE_URL}/correction/PP-LCNet_x0_25_textline_ori.onnx`;
var TABLE_MODEL_URL = `${MODEL_BASE_URL}/table/SLANet_plus_official.onnx`;
var ACCURATE_TABLE_MODEL = { structure: `${MODEL_BASE_URL}/table/SLANeXt_wired.onnx`, cells: `${MODEL_BASE_URL}/table/RT-DETR-L_wireless_table_cell_det_official.onnx` };
var HEBREW_MODEL = { encoder: `${MODEL_BASE_URL}/recognition/hebrew/light-svtrv2small_nrtr_encoder.onnx`, step: `${MODEL_BASE_URL}/recognition/hebrew/light-svtrv2small_nrtr_decstep.onnx`, characters: `${DICT_BASE_URL}/recognition/hebrew/charset_v2f.txt` };
var FORMULA_MODEL = { encoder: `${MODEL_BASE_URL}/formula/pix2text-mfr-int8_encoder.onnx`, decoder: `${MODEL_BASE_URL}/formula/pix2text-mfr-int8_decoder.onnx`, decoderWithPast: `${MODEL_BASE_URL}/formula/pix2text-mfr-int8_decoder_with_past.onnx`, tokenizer: `${MODEL_BASE_URL}/formula/pix2text-mfr_tokenizer.json` };
var DOCUMENT_MODEL_URLS = [LAYOUT_MODEL_URL, PAGE_ORIENTATION_MODEL_URL, TEXTLINE_ORIENTATION_MODEL_URL, TABLE_MODEL_URL, FORMULA_MODEL.encoder, FORMULA_MODEL.decoder, FORMULA_MODEL.decoderWithPast, FORMULA_MODEL.tokenizer];
var MODEL_MIRROR_BASE_URL = "https://github.com/PT-Perkasa-Pilar-Utama/ppu-paddle-ocr-models/raw/main";
function mirrorUrl(url) {
  let enabled = globalThis.process?.env?.PPU_PADDLE_OCR_MODEL_MIRROR;
  if (!enabled || enabled === "0" || enabled === "false") return null;
  if (!url.startsWith(MODEL_BASE_URL)) return null;
  return MODEL_MIRROR_BASE_URL + url.slice(MODEL_BASE_URL.length);
}
var V6_SMALL_MODEL = { detection: `${MODEL_BASE_URL}/detection/ort/PP-OCRv6_small_det.ort`, recognition: `${MODEL_BASE_URL}/recognition/ort/PP-OCRv6_small_rec.ort`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv6_dict.txt` };
var V6_MEDIUM_MODEL = { detection: `${MODEL_BASE_URL}/detection/ort/PP-OCRv6_medium_det.ort`, recognition: `${MODEL_BASE_URL}/recognition/ort/PP-OCRv6_medium_rec.ort`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv6_dict.txt` };
var V6_TINY_MODEL = { detection: `${MODEL_BASE_URL}/detection/ort/PP-OCRv6_tiny_det.ort`, recognition: `${MODEL_BASE_URL}/recognition/ort/PP-OCRv6_tiny_rec.ort`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv6_tiny_dict.txt` };
var V5_EN_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.ort`, recognition: `${MODEL_BASE_URL}/recognition/multi/en/v5/en_PP-OCRv5_mobile_rec_infer.ort`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/en/v5/ppocrv5_en_dict.txt` };
var V5_EN_MOBILE_INT8_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.ort`, recognition: `${MODEL_BASE_URL}/recognition/multi/en/v5/en_PP-OCRv5_mobile_rec_infer_int8.ort`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/en/v5/ppocrv5_en_dict.txt` };
var V5_EN_SERVER_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_server_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/PP-OCRv5_server_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv5_dict.txt` };
var V5_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv5_dict.txt` };
var V5_SERVER_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_server_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/PP-OCRv5_server_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv5_dict.txt` };
var V4_EN_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv4_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/en/v4/en_PP-OCRv4_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/en/v4/en_dict.txt` };
var V4_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv4_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/PP-OCRv4_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv4_dict.txt` };
var V4_SERVER_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv4_server_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/PP-OCRv4_server_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv4_dict.txt` };
var V4_SERVER_DOC_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv4_server_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/PP-OCRv4_server_rec_doc_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv4_doc_dict.txt` };
var V3_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/PP-OCRv3_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/ppocrv3_dict.txt` };
var V3_JAPANESE_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/japan/v3/japan_PP-OCRv3_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/japan/v3/japan_dict.txt` };
var V5_ARABIC_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/arabic/v5/arabic_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/arabic/v5/ppocrv5_arabic_dict.txt` };
var V5_CYRILLIC_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/cyrillic/v5/cyrillic_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/cyrillic/v5/ppocrv5_cyrillic_dict.txt` };
var V5_DEVANAGARI_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/devanagari/v5/devanagari_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/devanagari/v5/ppocrv5_devanagari_dict.txt` };
var V5_GREEK_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/el/v5/el_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/el/v5/ppocrv5_el_dict.txt` };
var V5_ESLAV_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/eslav/v5/eslav_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/eslav/v5/ppocrv5_eslav_dict.txt` };
var V5_KOREAN_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/korean/v5/korean_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/korean/v5/ppocrv5_korean_dict.txt` };
var V5_LATIN_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/latin/v5/latin_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/latin/v5/ppocrv5_latin_dict.txt` };
var V5_TAMIL_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/ta/v5/ta_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/ta/v5/ppocrv5_ta_dict.txt` };
var V5_TELUGU_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/te/v5/te_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/te/v5/ppocrv5_te_dict.txt` };
var V5_THAI_MOBILE_MODEL = { detection: `${MODEL_BASE_URL}/detection/PP-OCRv5_mobile_det_infer.onnx`, recognition: `${MODEL_BASE_URL}/recognition/multi/th/v5/th_PP-OCRv5_mobile_rec_infer.onnx`, charactersDictionary: `${DICT_BASE_URL}/recognition/multi/th/v5/ppocrv5_th_dict.txt` };
var DEFAULT_MODEL = V6_TINY_MODEL;
var DEFAULT_MODEL_URLS = DEFAULT_MODEL;
var MODEL_PRESETS = { "v6-small": V6_SMALL_MODEL, "v6-medium": V6_MEDIUM_MODEL, "v6-tiny": V6_TINY_MODEL, "v5-en-mobile": V5_EN_MOBILE_MODEL, "v5-en-mobile-int8": V5_EN_MOBILE_INT8_MODEL, "v5-en-server": V5_EN_SERVER_MODEL, "v5-mobile": V5_MOBILE_MODEL, "v5-server": V5_SERVER_MODEL, "v5-arabic-mobile": V5_ARABIC_MOBILE_MODEL, "v5-cyrillic-mobile": V5_CYRILLIC_MOBILE_MODEL, "v5-devanagari-mobile": V5_DEVANAGARI_MOBILE_MODEL, "v5-greek-mobile": V5_GREEK_MOBILE_MODEL, "v5-eslav-mobile": V5_ESLAV_MOBILE_MODEL, "v5-korean-mobile": V5_KOREAN_MOBILE_MODEL, "v5-latin-mobile": V5_LATIN_MOBILE_MODEL, "v5-tamil-mobile": V5_TAMIL_MOBILE_MODEL, "v5-telugu-mobile": V5_TELUGU_MOBILE_MODEL, "v5-thai-mobile": V5_THAI_MOBILE_MODEL, "v4-en-mobile": V4_EN_MOBILE_MODEL, "v4-mobile": V4_MOBILE_MODEL, "v4-server": V4_SERVER_MODEL, "v4-server-doc": V4_SERVER_DOC_MODEL, "v3-mobile": V3_MOBILE_MODEL, "v3-japanese-mobile": V3_JAPANESE_MOBILE_MODEL };

// node_modules/onnxruntime-web/dist/ort.bundle.min.mjs
var ort_bundle_min_exports = {};
__export(ort_bundle_min_exports, {
  InferenceSession: () => Yf,
  LoraAdapter: () => Xf,
  TRACE: () => Or,
  TRACE_EVENT_BEGIN: () => $t,
  TRACE_EVENT_END: () => xt,
  TRACE_FUNC_BEGIN: () => Re,
  TRACE_FUNC_END: () => Me,
  Tensor: () => je,
  default: () => hI,
  env: () => ve,
  registerBackend: () => Dt
});
var eo = Object.defineProperty;
var Kf = Object.getOwnPropertyDescriptor;
var jf = Object.getOwnPropertyNames;
var Zf = Object.prototype.hasOwnProperty;
var to = ((t) => typeof __require < "u" ? __require : typeof Proxy < "u" ? new Proxy(t, { get: (e, r) => (typeof __require < "u" ? __require : e)[r] }) : t)(function(t) {
  if (typeof __require < "u") return __require.apply(this, arguments);
  throw Error('Dynamic require of "' + t + '" is not supported');
});
var V = (t, e, r) => () => {
  if (r) throw r[0];
  try {
    return t && (e = t(t = 0)), e;
  } catch (n) {
    throw r = [n], n;
  }
};
var Ht = (t, e) => {
  for (var r in e) eo(t, r, { get: e[r], enumerable: true });
};
var Qf = (t, e, r, n) => {
  if (e && typeof e == "object" || typeof e == "function") for (let o of jf(e)) !Zf.call(t, o) && o !== r && eo(t, o, { get: () => e[o], enumerable: !(n = Kf(e, o)) || n.enumerable });
  return t;
};
var ar = (t) => Qf(eo({}, "__esModule", { value: true }), t);
var sr;
var vt;
var Ha;
var Dt;
var Fa;
var qa;
var Ka;
var Pr = V(() => {
  "use strict";
  sr = /* @__PURE__ */ new Map(), vt = [], Ha = /* @__PURE__ */ new WeakMap(), Dt = (t, e, r) => {
    if (e && typeof e.init == "function" && typeof e.createInferenceSessionHandler == "function") {
      let n = sr.get(t);
      if (n === void 0) sr.set(t, { backend: e, priority: r });
      else {
        if (n.priority > r) return;
        if (n.priority === r && n.backend !== e) throw new Error(`cannot register backend "${t}" using priority ${r}`);
      }
      if (r >= 0) {
        let o = vt.indexOf(t);
        o !== -1 && vt.splice(o, 1);
        for (let i = 0; i < vt.length; i++) if (sr.get(vt[i]).priority <= r) {
          vt.splice(i, 0, t);
          return;
        }
        vt.push(t);
      }
      return;
    }
    throw new TypeError("not a valid backend");
  }, Fa = async (t) => {
    let e = sr.get(t);
    if (!e) return "backend not found.";
    if (e.initialized) return e.backend;
    if (e.aborted) return e.error;
    {
      let r = !!e.initPromise;
      try {
        if (!r) {
          let n = e.backend, o = Ha.get(n);
          e.initPromise = o ? o.then(async () => n.init(t), async () => n.init(t)) : n.init(t), Ha.set(n, e.initPromise);
        }
        return await e.initPromise, e.initialized = true, e.backend;
      } catch (n) {
        return r || (e.error = `${n}`, e.aborted = true), e.error;
      } finally {
        delete e.initPromise;
      }
    }
  }, qa = async (t) => {
    let e = t.executionProviders || [], r = e.map((d) => typeof d == "string" ? d : d.name), n = r.length === 0 ? vt : r, o, i = [], u = /* @__PURE__ */ new Set();
    for (let d of n) {
      let c = await Fa(d);
      typeof c == "string" ? i.push({ name: d, err: c }) : (o || (o = c), o === c && u.add(d));
    }
    if (!o) throw new Error(`no available backend found. ERR: ${i.map((d) => `[${d.name}] ${d.err}`).join(", ")}`);
    for (let { name: d, err: c } of i) r.includes(d) && console.warn(`removing requested execution provider "${d}" from session options because it is not available: ${c}`);
    let s = e.filter((d) => u.has(typeof d == "string" ? d : d.name));
    return [o, new Proxy(t, { get: (d, c) => c === "executionProviders" ? s : Reflect.get(d, c) })];
  }, Ka = async () => {
    let t = [];
    for (let r of vt) {
      if (typeof sr.get(r).backend.createLoraAdapterHandler != "function") continue;
      let n = await Fa(r);
      if (typeof n != "string") return n;
      t.push({ name: r, err: n });
    }
    let e = t.length === 0 ? "" : ` ERR: ${t.map((r) => `[${r.name}] ${r.err}`).join(", ")}`;
    throw new Error(`no available backend supports LoRA adapters.${e}`);
  };
});
var ja = V(() => {
  "use strict";
  Pr();
});
var Za;
var Qa = V(() => {
  "use strict";
  Za = "1.31.1";
});
var Ya;
var Be;
var ro = V(() => {
  "use strict";
  Qa();
  Ya = "warning", Be = { wasm: {}, webgl: {}, webgpu: {}, versions: { common: Za }, set logLevel(t) {
    if (t !== void 0) {
      if (typeof t != "string" || ["verbose", "info", "warning", "error", "fatal"].indexOf(t) === -1) throw new Error(`Unsupported logging level: ${t}`);
      Ya = t;
    }
  }, get logLevel() {
    return Ya;
  } };
  Object.defineProperty(Be, "logLevel", { enumerable: true });
});
var ve;
var Xa = V(() => {
  "use strict";
  ro();
  ve = Be;
});
var Or;
var Ja;
var Re;
var Me;
var $t;
var xt;
var Dr = V(() => {
  "use strict";
  ro();
  Or = (t, e) => {
    (typeof Be.trace > "u" ? !Be.wasm.trace : !Be.trace) || console.timeStamp(`${t}::ORT::${e}`);
  }, Ja = (t, e) => {
    let r = new Error().stack?.split(/\r\n|\r|\n/g) || [], n = false;
    for (let o = 0; o < r.length; o++) {
      if (n && !r[o].includes("TRACE_FUNC")) {
        let i = `FUNC_${t}::${r[o].trim().split(" ")[1]}`;
        e && (i += `::${e}`), Or("CPU", i);
        return;
      }
      r[o].includes("TRACE_FUNC") && (n = true);
    }
  }, Re = (t) => {
    (typeof Be.trace > "u" ? !Be.wasm.trace : !Be.trace) || Ja("BEGIN", t);
  }, Me = (t) => {
    (typeof Be.trace > "u" ? !Be.wasm.trace : !Be.trace) || Ja("END", t);
  }, $t = (t) => {
    (typeof Be.trace > "u" ? !Be.wasm.trace : !Be.trace) || console.time(`ORT::${t}`);
  }, xt = (t) => {
    (typeof Be.trace > "u" ? !Be.wasm.trace : !Be.trace) || console.timeEnd(`ORT::${t}`);
  };
});
var Ft;
var no = V(() => {
  "use strict";
  Pr();
  Dr();
  Ft = class t {
    constructor(e, r) {
      this.backend = e, this.handler = r;
    }
    static async create(e) {
      if (Re(), typeof e != "string" && !(e instanceof Uint8Array)) throw new TypeError("Unexpected argument[0]: must be 'path' or 'buffer'.");
      let r = await Ka(), n = await r.createLoraAdapterHandler(e);
      return Me(), new t(r, n);
    }
    async release() {
      return this.handler.dispose();
    }
  };
});
var es;
var ts;
var rs = V(() => {
  "use strict";
  es = (t, e) => {
    let r = typeof document < "u" ? document.createElement("canvas") : new OffscreenCanvas(1, 1);
    r.width = t.dims[3], r.height = t.dims[2];
    let n = r.getContext("2d");
    if (n != null) {
      let o, i;
      e?.tensorLayout !== void 0 && e.tensorLayout === "NHWC" ? (o = t.dims[2], i = t.dims[3]) : (o = t.dims[3], i = t.dims[2]);
      let u = e?.format !== void 0 ? e.format : "RGB", s = e?.norm, d, c;
      s === void 0 || s.mean === void 0 ? d = [255, 255, 255, 255] : typeof s.mean == "number" ? d = [s.mean, s.mean, s.mean, s.mean] : (d = [s.mean[0], s.mean[1], s.mean[2], 0], s.mean[3] !== void 0 && (d[3] = s.mean[3])), s === void 0 || s.bias === void 0 ? c = [0, 0, 0, 0] : typeof s.bias == "number" ? c = [s.bias, s.bias, s.bias, s.bias] : (c = [s.bias[0], s.bias[1], s.bias[2], 0], s.bias[3] !== void 0 && (c[3] = s.bias[3]));
      let p = i * o, f = 0, g = p, b = p * 2, y = -1;
      u === "RGBA" ? (f = 0, g = p, b = p * 2, y = p * 3) : u === "RGB" ? (f = 0, g = p, b = p * 2) : u === "RBG" && (f = 0, b = p, g = p * 2);
      for (let $ = 0; $ < i; $++) for (let T = 0; T < o; T++) {
        let _ = (t.data[f++] - c[0]) * d[0], w = (t.data[g++] - c[1]) * d[1], S = (t.data[b++] - c[2]) * d[2], I = y === -1 ? 255 : (t.data[y++] - c[3]) * d[3];
        n.fillStyle = "rgba(" + _ + "," + w + "," + S + "," + I + ")", n.fillRect(T, $, 1, 1);
      }
      if ("toDataURL" in r) return r.toDataURL();
      throw new Error("toDataURL is not supported");
    } else throw new Error("Can not access image data");
  }, ts = (t, e) => {
    let r = typeof document < "u" ? document.createElement("canvas").getContext("2d") : new OffscreenCanvas(1, 1).getContext("2d"), n;
    if (r != null) {
      let o, i, u;
      e?.tensorLayout !== void 0 && e.tensorLayout === "NHWC" ? (o = t.dims[2], i = t.dims[1], u = t.dims[3]) : (o = t.dims[3], i = t.dims[2], u = t.dims[1]);
      let s = e !== void 0 && e.format !== void 0 ? e.format : "RGB", d = e?.norm, c, p;
      d === void 0 || d.mean === void 0 ? c = [255, 255, 255, 255] : typeof d.mean == "number" ? c = [d.mean, d.mean, d.mean, d.mean] : (c = [d.mean[0], d.mean[1], d.mean[2], 255], d.mean[3] !== void 0 && (c[3] = d.mean[3])), d === void 0 || d.bias === void 0 ? p = [0, 0, 0, 0] : typeof d.bias == "number" ? p = [d.bias, d.bias, d.bias, d.bias] : (p = [d.bias[0], d.bias[1], d.bias[2], 0], d.bias[3] !== void 0 && (p[3] = d.bias[3]));
      let f = i * o;
      if (e !== void 0 && (e.format !== void 0 && u === 4 && e.format !== "RGBA" || u === 3 && e.format !== "RGB" && e.format !== "BGR")) throw new Error("Tensor format doesn't match input tensor dims");
      let g = 4, b = 0, y = 1, $ = 2, T = 3, _ = 0, w = f, S = f * 2, I = -1;
      s === "RGBA" ? (_ = 0, w = f, S = f * 2, I = f * 3) : s === "RGB" ? (_ = 0, w = f, S = f * 2) : s === "RBG" && (_ = 0, S = f, w = f * 2), n = r.createImageData(o, i);
      for (let C = 0; C < i * o; b += g, y += g, $ += g, T += g, C++) n.data[b] = (t.data[_++] - p[0]) * c[0], n.data[y] = (t.data[w++] - p[1]) * c[1], n.data[$] = (t.data[S++] - p[2]) * c[2], n.data[T] = I === -1 ? 255 : (t.data[I++] - p[3]) * c[3];
    } else throw new Error("Can not access image data");
    return n;
  };
});
var oo;
var ns;
var os;
var is;
var as;
var ss;
var us = V(() => {
  "use strict";
  Br();
  oo = (t, e) => {
    if (t === void 0) throw new Error("Image buffer must be defined");
    if (e.height === void 0 || e.width === void 0) throw new Error("Image height and width must be defined");
    if (e.tensorLayout === "NHWC") throw new Error("NHWC Tensor layout is not supported yet");
    let { height: r, width: n } = e, o = e.norm ?? { mean: 255, bias: 0 }, i, u;
    typeof o.mean == "number" ? i = [o.mean, o.mean, o.mean, o.mean] : i = [o.mean[0], o.mean[1], o.mean[2], o.mean[3] ?? 255], typeof o.bias == "number" ? u = [o.bias, o.bias, o.bias, o.bias] : u = [o.bias[0], o.bias[1], o.bias[2], o.bias[3] ?? 0];
    let s = e.format !== void 0 ? e.format : "RGBA", d = e.tensorFormat !== void 0 && e.tensorFormat !== void 0 ? e.tensorFormat : "RGB", c = r * n, p = d === "RGBA" ? new Float32Array(c * 4) : new Float32Array(c * 3), f = 4, g = 0, b = 1, y = 2, $ = 3, T = 0, _ = c, w = c * 2, S = -1;
    s === "RGB" && (f = 3, g = 0, b = 1, y = 2, $ = -1), d === "RGBA" ? S = c * 3 : d === "RBG" ? (T = 0, w = c, _ = c * 2) : d === "BGR" && (w = 0, _ = c, T = c * 2);
    for (let C = 0; C < c; C++, g += f, y += f, b += f, $ += f) p[T++] = (t[g] + u[0]) / i[0], p[_++] = (t[b] + u[1]) / i[1], p[w++] = (t[y] + u[2]) / i[2], S !== -1 && $ !== -1 && (p[S++] = (t[$] + u[3]) / i[3]);
    return d === "RGBA" ? new Ue("float32", p, [1, 4, r, n]) : new Ue("float32", p, [1, 3, r, n]);
  }, ns = async (t, e) => {
    let r = typeof HTMLImageElement < "u" && t instanceof HTMLImageElement, n = typeof ImageData < "u" && t instanceof ImageData, o = typeof ImageBitmap < "u" && t instanceof ImageBitmap, i = typeof t == "string", u, s = e ?? {}, d = () => {
      if (typeof document < "u") return document.createElement("canvas");
      if (typeof OffscreenCanvas < "u") return new OffscreenCanvas(1, 1);
      throw new Error("Canvas is not supported");
    }, c = (p) => typeof HTMLCanvasElement < "u" && p instanceof HTMLCanvasElement || p instanceof OffscreenCanvas ? p.getContext("2d") : null;
    if (r) {
      let p = d();
      p.width = t.width, p.height = t.height;
      let f = c(p);
      if (f != null) {
        let g = t.height, b = t.width;
        if (e !== void 0 && e.resizedHeight !== void 0 && e.resizedWidth !== void 0 && (g = e.resizedHeight, b = e.resizedWidth), e !== void 0) {
          if (s = e, e.tensorFormat !== void 0) throw new Error("Image input config format must be RGBA for HTMLImageElement");
          s.tensorFormat = "RGBA", s.height = g, s.width = b;
        } else s.tensorFormat = "RGBA", s.height = g, s.width = b;
        f.drawImage(t, 0, 0), u = f.getImageData(0, 0, b, g).data;
      } else throw new Error("Can not access image data");
    } else if (n) {
      let p, f;
      if (e !== void 0 && e.resizedWidth !== void 0 && e.resizedHeight !== void 0 ? (p = e.resizedHeight, f = e.resizedWidth) : (p = t.height, f = t.width), e !== void 0 && (s = e), s.format = "RGBA", s.height = p, s.width = f, e !== void 0) {
        let g = d();
        g.width = f, g.height = p;
        let b = c(g);
        if (b != null) b.putImageData(t, 0, 0), u = b.getImageData(0, 0, f, p).data;
        else throw new Error("Can not access image data");
      } else u = t.data;
    } else if (o) {
      if (e === void 0) throw new Error("Please provide image config with format for Imagebitmap");
      let p = d();
      p.width = t.width, p.height = t.height;
      let f = c(p);
      if (f != null) {
        let g = t.height, b = t.width;
        return f.drawImage(t, 0, 0, b, g), u = f.getImageData(0, 0, b, g).data, s.height = g, s.width = b, oo(u, s);
      } else throw new Error("Can not access image data");
    } else {
      if (i) return new Promise((p, f) => {
        let g = d(), b = c(g);
        if (!t || !b) return f();
        let y = new Image();
        y.crossOrigin = "Anonymous", y.src = t, y.onload = () => {
          g.width = y.width, g.height = y.height, b.drawImage(y, 0, 0, g.width, g.height);
          let $ = b.getImageData(0, 0, g.width, g.height);
          s.height = g.height, s.width = g.width, p(oo($.data, s));
        };
      });
      throw new Error("Input data provided is not supported - aborted tensor creation");
    }
    if (u !== void 0) return oo(u, s);
    throw new Error("Input data provided is not supported - aborted tensor creation");
  }, os = (t, e) => {
    let { width: r, height: n, download: o, dispose: i } = e, u = [1, n, r, 4];
    return new Ue({ location: "texture", type: "float32", texture: t, dims: u, download: o, dispose: i });
  }, is = (t, e) => {
    let { dataType: r, dims: n, download: o, dispose: i } = e;
    return new Ue({ location: "gpu-buffer", type: r ?? "float32", gpuBuffer: t, dims: n, download: o, dispose: i });
  }, as = (t, e) => {
    let { dataType: r, dims: n, download: o, dispose: i } = e;
    return new Ue({ location: "ml-tensor", type: r ?? "float32", mlTensor: t, dims: n, download: o, dispose: i });
  }, ss = (t, e, r) => new Ue({ location: "cpu-pinned", type: t, data: e, dims: r ?? [e.length] });
});
var Bt;
var ur;
var ds;
var ls;
var cs = V(() => {
  "use strict";
  Bt = /* @__PURE__ */ new Map([["float32", Float32Array], ["uint8", Uint8Array], ["int8", Int8Array], ["uint16", Uint16Array], ["int16", Int16Array], ["int32", Int32Array], ["bool", Uint8Array], ["float64", Float64Array], ["uint32", Uint32Array], ["int4", Uint8Array], ["uint4", Uint8Array]]), ur = /* @__PURE__ */ new Map([[Float32Array, "float32"], [Uint8Array, "uint8"], [Int8Array, "int8"], [Uint16Array, "uint16"], [Int16Array, "int16"], [Int32Array, "int32"], [Float64Array, "float64"], [Uint32Array, "uint32"]]), ds = false, ls = () => {
    if (!ds) {
      ds = true;
      let t = typeof BigInt64Array < "u" && BigInt64Array.from, e = typeof BigUint64Array < "u" && BigUint64Array.from, r = globalThis.Float16Array, n = typeof r < "u" && r.from;
      t && (Bt.set("int64", BigInt64Array), ur.set(BigInt64Array, "int64")), e && (Bt.set("uint64", BigUint64Array), ur.set(BigUint64Array, "uint64")), n ? (Bt.set("float16", r), ur.set(r, "float16")) : Bt.set("float16", Uint16Array);
    }
  };
});
var ps;
var ms;
var fs = V(() => {
  "use strict";
  Br();
  ps = (t) => {
    let e = 1;
    for (let r = 0; r < t.length; r++) {
      let n = t[r];
      if (typeof n != "number" || !Number.isSafeInteger(n)) throw new TypeError(`dims[${r}] must be an integer, got: ${n}`);
      if (n < 0) throw new RangeError(`dims[${r}] must be a non-negative integer, got: ${n}`);
      e *= n;
    }
    return e;
  }, ms = (t, e) => {
    switch (t.location) {
      case "cpu":
        return new Ue(t.type, t.data, e);
      case "cpu-pinned":
        return new Ue({ location: "cpu-pinned", data: t.data, type: t.type, dims: e });
      case "texture":
        return new Ue({ location: "texture", texture: t.texture, type: t.type, dims: e });
      case "gpu-buffer":
        return new Ue({ location: "gpu-buffer", gpuBuffer: t.gpuBuffer, type: t.type, dims: e });
      case "ml-tensor":
        return new Ue({ location: "ml-tensor", mlTensor: t.mlTensor, type: t.type, dims: e });
      default:
        throw new Error(`tensorReshape: tensor location ${t.location} is not supported`);
    }
  };
});
var Ue;
var Br = V(() => {
  "use strict";
  rs();
  us();
  cs();
  fs();
  Ue = class {
    constructor(e, r, n) {
      ls();
      let o, i;
      if (typeof e == "object" && "location" in e) switch (this.dataLocation = e.location, o = e.type, i = e.dims, e.location) {
        case "cpu-pinned": {
          let s = Bt.get(o);
          if (!s) throw new TypeError(`unsupported type "${o}" to create tensor from pinned buffer`);
          if (!(e.data instanceof s)) throw new TypeError(`buffer should be of type ${s.name}`);
          this.cpuData = e.data;
          break;
        }
        case "texture": {
          if (o !== "float32") throw new TypeError(`unsupported type "${o}" to create tensor from texture`);
          this.gpuTextureData = e.texture, this.downloader = e.download, this.disposer = e.dispose;
          break;
        }
        case "gpu-buffer": {
          if (o !== "float32" && o !== "float16" && o !== "int32" && o !== "int64" && o !== "uint32" && o !== "uint8" && o !== "bool" && o !== "uint4" && o !== "int4") throw new TypeError(`unsupported type "${o}" to create tensor from gpu buffer`);
          this.gpuBufferData = e.gpuBuffer, this.downloader = e.download, this.disposer = e.dispose;
          break;
        }
        case "ml-tensor": {
          if (o !== "float32" && o !== "float16" && o !== "int32" && o !== "int64" && o !== "uint32" && o !== "uint64" && o !== "int8" && o !== "uint8" && o !== "bool" && o !== "uint4" && o !== "int4") throw new TypeError(`unsupported type "${o}" to create tensor from MLTensor`);
          this.mlTensorData = e.mlTensor, this.downloader = e.download, this.disposer = e.dispose;
          break;
        }
        default:
          throw new Error(`Tensor constructor: unsupported location '${this.dataLocation}'`);
      }
      else {
        let s, d;
        if (typeof e == "string") if (o = e, d = n, e === "string") {
          if (!Array.isArray(r)) throw new TypeError("A string tensor's data must be a string array.");
          s = r;
        } else {
          let c = Bt.get(e);
          if (c === void 0) throw new TypeError(`Unsupported tensor type: ${e}.`);
          if (Array.isArray(r)) {
            if (e === "float16" && c === Uint16Array || e === "uint4" || e === "int4") throw new TypeError(`Creating a ${e} tensor from number array is not supported. Please use ${c.name} as data.`);
            e === "uint64" || e === "int64" ? s = c.from(r, BigInt) : s = c.from(r);
          } else if (r instanceof c) s = r;
          else if (r instanceof Uint8ClampedArray) if (e === "uint8") s = Uint8Array.from(r);
          else throw new TypeError("A Uint8ClampedArray tensor's data must be type of uint8");
          else if (e === "float16" && r instanceof Uint16Array && c !== Uint16Array) s = new globalThis.Float16Array(r.buffer, r.byteOffset, r.length);
          else throw new TypeError(`A ${o} tensor's data must be type of ${c}`);
        }
        else if (d = r, Array.isArray(e)) {
          if (e.length === 0) throw new TypeError("Tensor type cannot be inferred from an empty array.");
          let c = typeof e[0];
          if (c === "string") o = "string", s = e;
          else if (c === "boolean") o = "bool", s = Uint8Array.from(e);
          else throw new TypeError(`Invalid element type of data array: ${c}.`);
        } else if (e instanceof Uint8ClampedArray) o = "uint8", s = Uint8Array.from(e);
        else {
          let c = ur.get(e.constructor);
          if (c === void 0) throw new TypeError(`Unsupported type for tensor data: ${e.constructor}.`);
          o = c, s = e;
        }
        if (d === void 0) d = [s.length];
        else if (!Array.isArray(d)) throw new TypeError("A tensor's dims must be a number array");
        i = d, this.cpuData = s, this.dataLocation = "cpu";
      }
      let u = ps(i);
      if (this.cpuData && u !== this.cpuData.length && !((o === "uint4" || o === "int4") && Math.ceil(u / 2) === this.cpuData.length)) throw new Error(`Tensor's size(${u}) does not match data length(${this.cpuData.length}).`);
      this.type = o, this.dims = i, this.size = u;
    }
    static async fromImage(e, r) {
      return ns(e, r);
    }
    static fromTexture(e, r) {
      return os(e, r);
    }
    static fromGpuBuffer(e, r) {
      return is(e, r);
    }
    static fromMLTensor(e, r) {
      return as(e, r);
    }
    static fromPinnedBuffer(e, r, n) {
      return ss(e, r, n);
    }
    toDataURL(e) {
      return es(this, e);
    }
    toImageData(e) {
      return ts(this, e);
    }
    get data() {
      if (this.ensureValid(), !this.cpuData) throw new Error("The data is not on CPU. Use `getData()` to download GPU data to CPU, or use `texture` or `gpuBuffer` property to access the GPU data directly.");
      return this.cpuData;
    }
    get location() {
      return this.dataLocation;
    }
    get texture() {
      if (this.ensureValid(), !this.gpuTextureData) throw new Error("The data is not stored as a WebGL texture.");
      return this.gpuTextureData;
    }
    get gpuBuffer() {
      if (this.ensureValid(), !this.gpuBufferData) throw new Error("The data is not stored as a WebGPU buffer.");
      return this.gpuBufferData;
    }
    get mlTensor() {
      if (this.ensureValid(), !this.mlTensorData) throw new Error("The data is not stored as a WebNN MLTensor.");
      return this.mlTensorData;
    }
    async getData(e) {
      switch (this.ensureValid(), this.dataLocation) {
        case "cpu":
        case "cpu-pinned":
          return this.data;
        case "texture":
        case "gpu-buffer":
        case "ml-tensor": {
          if (!this.downloader) throw new Error("The current tensor is not created with a specified data downloader.");
          if (this.isDownloading) throw new Error("The current tensor is being downloaded.");
          try {
            this.isDownloading = true;
            let r = await this.downloader();
            return this.downloader = void 0, this.dataLocation = "cpu", this.cpuData = r, e && this.disposer && (this.disposer(), this.disposer = void 0), r;
          } finally {
            this.isDownloading = false;
          }
        }
        default:
          throw new Error(`cannot get data from location: ${this.dataLocation}`);
      }
    }
    dispose() {
      if (this.isDownloading) throw new Error("The current tensor is being downloaded.");
      this.disposer && (this.disposer(), this.disposer = void 0), this.cpuData = void 0, this.gpuTextureData = void 0, this.gpuBufferData = void 0, this.mlTensorData = void 0, this.downloader = void 0, this.isDownloading = void 0, this.dataLocation = "none";
    }
    ensureValid() {
      if (this.dataLocation === "none") throw new Error("The tensor is disposed.");
    }
    reshape(e) {
      if (this.ensureValid(), this.downloader || this.disposer) throw new Error("Cannot reshape a tensor that owns GPU resource.");
      return ms(this, e);
    }
  };
});
var je;
var io = V(() => {
  "use strict";
  Br();
  je = Ue;
});
var zr;
var hs = V(() => {
  "use strict";
  Pr();
  no();
  io();
  Dr();
  zr = class t {
    constructor(e, r) {
      this.handler = e, this.backend = r;
    }
    async run(e, r, n) {
      Re(), $t("InferenceSession.run");
      let o = {}, i = {};
      if (typeof e != "object" || e === null || e instanceof je || Array.isArray(e)) throw new TypeError("'feeds' must be an object that use input names as keys and OnnxValue as corresponding values.");
      let u = true;
      if (typeof r == "object") {
        if (r === null) throw new TypeError("Unexpected argument[1]: cannot be null.");
        if (r instanceof je) throw new TypeError("'fetches' cannot be a Tensor");
        if (Array.isArray(r)) {
          if (r.length === 0) throw new TypeError("'fetches' cannot be an empty array.");
          u = false;
          for (let p of r) {
            if (typeof p != "string") throw new TypeError("'fetches' must be a string array or an object.");
            if (this.outputNames.indexOf(p) === -1) throw new RangeError(`'fetches' contains invalid output name: ${p}.`);
            o[p] = null;
          }
          if (typeof n == "object" && n !== null) i = n;
          else if (typeof n < "u") throw new TypeError("'options' must be an object.");
        } else {
          let p = false, f = Object.getOwnPropertyNames(r);
          for (let g of this.outputNames) if (f.indexOf(g) !== -1) {
            let b = r[g];
            (b === null || b instanceof je) && (p = true, u = false, o[g] = b);
          }
          if (p) {
            if (typeof n == "object" && n !== null) i = n;
            else if (typeof n < "u") throw new TypeError("'options' must be an object.");
          } else i = r;
        }
      } else if (typeof r < "u") throw new TypeError("Unexpected argument[1]: must be 'fetches' or 'options'.");
      for (let p of this.inputNames) if (typeof e[p] > "u") throw new Error(`input '${p}' is missing in 'feeds'.`);
      if (u) for (let p of this.outputNames) o[p] = null;
      let s;
      if (i.activeLoraAdapters !== void 0) {
        if (!Array.isArray(i.activeLoraAdapters)) throw new TypeError("'activeLoraAdapters' must be an array.");
        s = i.activeLoraAdapters.map((p) => {
          if (!(p instanceof Ft)) throw new TypeError("'activeLoraAdapters' must be an array of LoraAdapter objects.");
          if (p.backend !== this.backend) throw new Error("LoRA adapter was created by a different backend than the session.");
          return p.handler;
        });
      }
      let d = await this.handler.run(e, o, i, s), c = {};
      for (let p in d) if (Object.hasOwnProperty.call(d, p)) {
        let f = d[p];
        f instanceof je ? c[p] = f : c[p] = new je(f.type, f.data, f.dims);
      }
      return xt("InferenceSession.run"), Me(), c;
    }
    async release() {
      return this.handler.dispose();
    }
    static async create(e, r, n, o) {
      Re(), $t("InferenceSession.create");
      let i, u = {};
      if (typeof e == "string") {
        if (i = e, typeof r == "object" && r !== null) u = r;
        else if (typeof r < "u") throw new TypeError("'options' must be an object.");
      } else if (e instanceof Uint8Array) {
        if (i = e, typeof r == "object" && r !== null) u = r;
        else if (typeof r < "u") throw new TypeError("'options' must be an object.");
      } else if (e instanceof ArrayBuffer || typeof SharedArrayBuffer < "u" && e instanceof SharedArrayBuffer) {
        let p = e, f = 0, g = e.byteLength;
        if (typeof r == "object" && r !== null) u = r;
        else if (typeof r == "number") {
          if (f = r, !Number.isSafeInteger(f)) throw new RangeError("'byteOffset' must be an integer.");
          if (f < 0 || f >= p.byteLength) throw new RangeError(`'byteOffset' is out of range [0, ${p.byteLength}).`);
          if (g = e.byteLength - f, typeof n == "number") {
            if (g = n, !Number.isSafeInteger(g)) throw new RangeError("'byteLength' must be an integer.");
            if (g <= 0 || f + g > p.byteLength) throw new RangeError(`'byteLength' is out of range (0, ${p.byteLength - f}].`);
            if (typeof o == "object" && o !== null) u = o;
            else if (typeof o < "u") throw new TypeError("'options' must be an object.");
          } else if (typeof n < "u") throw new TypeError("'byteLength' must be a number.");
        } else if (typeof r < "u") throw new TypeError("'options' must be an object.");
        i = new Uint8Array(p, f, g);
      } else throw new TypeError("Unexpected argument[0]: must be 'path' or 'buffer'.");
      let [s, d] = await qa(u), c = await s.createInferenceSessionHandler(i, d);
      return xt("InferenceSession.create"), Me(), new t(c, s);
    }
    startProfiling() {
      this.handler.startProfiling();
    }
    endProfiling() {
      this.handler.endProfiling();
    }
    get inputNames() {
      return this.handler.inputNames;
    }
    get outputNames() {
      return this.handler.outputNames;
    }
    get inputMetadata() {
      return this.handler.inputMetadata;
    }
    get outputMetadata() {
      return this.handler.outputMetadata;
    }
  };
});
var Yf;
var gs = V(() => {
  "use strict";
  hs();
  Yf = zr;
});
var Xf;
var ys = V(() => {
  "use strict";
  no();
  Xf = Ft;
});
var bs = V(() => {
  "use strict";
});
var _s = V(() => {
  "use strict";
});
var ws = V(() => {
  "use strict";
});
var vs = V(() => {
  "use strict";
});
var ao = {};
Ht(ao, { InferenceSession: () => Yf, LoraAdapter: () => Xf, TRACE: () => Or, TRACE_EVENT_BEGIN: () => $t, TRACE_EVENT_END: () => xt, TRACE_FUNC_BEGIN: () => Re, TRACE_FUNC_END: () => Me, Tensor: () => je, env: () => ve, registerBackend: () => Dt });
var Ve = V(() => {
  "use strict";
  ja();
  Xa();
  gs();
  ys();
  io();
  bs();
  _s();
  Dr();
  ws();
  vs();
});
var Mr = V(() => {
  "use strict";
});
var Ts = {};
Ht(Ts, { default: () => Jf });
var xs;
var Ss;
var Jf;
var Is = V(() => {
  "use strict";
  so();
  St();
  Rr();
  xs = "ort-wasm-proxy-worker", Ss = globalThis.self?.name === xs;
  Ss && (self.onmessage = (t) => {
    let { type: e, in: r } = t.data;
    try {
      switch (e) {
        case "init-wasm":
          Ur(r.wasm).then(() => {
            Nr(r).then(() => {
              postMessage({ type: e });
            }, (n) => {
              postMessage({ type: e, err: n });
            });
          }, (n) => {
            postMessage({ type: e, err: n });
          });
          break;
        case "init-ep": {
          let { epName: n, env: o } = r;
          Vr(o, n).then(() => {
            postMessage({ type: e });
          }, (i) => {
            postMessage({ type: e, err: i });
          });
          break;
        }
        case "copy-from": {
          let { buffer: n } = r, o = dr(n);
          postMessage({ type: e, out: o });
          break;
        }
        case "create": {
          let { model: n, options: o } = r;
          Lr(n, o).then((i) => {
            postMessage({ type: e, out: i });
          }, (i) => {
            postMessage({ type: e, err: i });
          });
          break;
        }
        case "release":
          Wr(r), postMessage({ type: e });
          break;
        case "run": {
          let { sessionId: n, inputIndices: o, inputs: i, outputIndices: u, options: s } = r;
          Gr(n, o, i, u, new Array(u.length).fill(null), s).then((d) => {
            d.some((c) => c[3] !== "cpu") ? postMessage({ type: e, err: "Proxy does not support non-cpu tensor location." }) : postMessage({ type: e, out: d }, Fr([...i, ...d]));
          }, (d) => {
            postMessage({ type: e, err: d });
          });
          break;
        }
        case "end-profiling":
          Hr(r), postMessage({ type: e });
          break;
        default:
      }
    } catch (n) {
      postMessage({ type: e, err: n });
    }
  });
  Jf = Ss ? null : (t) => new Worker(t ?? We, { type: "module", name: xs });
});
var Cs = {};
Ht(Cs, { default: () => eh });
async function As(t = {}) {
  var e = t, r = !!globalThis.window, n = !!globalThis.WorkerGlobalScope, o = n && self.name?.startsWith("em-pthread");
  e.mountExternalData = (a, l) => {
    a.startsWith("./") && (a = a.substring(2)), (e.jd || (e.jd = /* @__PURE__ */ new Map())).set(a, l);
  }, e.unmountExternalData = () => {
    delete e.jd, delete e.ke, delete e.je, delete e.le;
  }, globalThis.SharedArrayBuffer ?? new WebAssembly.Memory({ initial: 0, maximum: 0, shared: true }).buffer.constructor;
  let i = (a) => async (...l) => {
    try {
      if (e.hd) throw Error("Session already started");
      let h = e.hd = { Vd: l[0], errors: [] }, m = await a(...l);
      if (e.hd !== h) throw Error("Session mismatch");
      e.pd?.flush();
      let v = h.errors;
      if (0 < v.length) {
        let A = await Promise.all(v);
        if (A = A.filter((P) => P), 0 < A.length) throw Error(A.join(`
`));
      }
      return m;
    } finally {
      e.hd = null;
    }
  };
  e.jsepInit = (a, l) => {
    if (a === "webgpu") {
      [e.pd, e.Ld, e.Pd, e.rd, e.Od, e.ic, e.Qd, e.Sd, e.Md, e.Nd, e.Rd] = l;
      let h = e.pd;
      e.jsepRegisterBuffer = (m, v, A, P) => h.registerBuffer(m, v, A, P), e.jsepGetBuffer = (m) => h.getBuffer(m), e.jsepCreateDownloader = (m, v, A) => h.createDownloader(m, v, A), e.jsepOnCreateSession = (m) => {
        h.onCreateSession(m);
      }, e.jsepOnReleaseSession = (m) => {
        h.onReleaseSession(m);
      }, e.jsepOnRunStart = (m) => h.onRunStart(m), e.Td = (m, v) => {
        h.upload(m, v);
      };
    } else if (a === "webnn") {
      let h = l[0];
      [e.ce, e.Cd, e.webnnEnsureTensor, e.Dd, e.webnnDownloadTensor, e.be, e.webnnEnableTraceEvent] = l.slice(1), e.webnnReleaseTensorId = e.Cd, e.webnnUploadTensor = e.Dd, e.webnnRegisterMLContext = e.be, e.webnnOnRunStart = (m) => h.onRunStart(m), e.webnnOnRunEnd = h.onRunEnd.bind(h), e.webnnOnReleaseSession = (m) => {
        h.onReleaseSession(m);
      }, e.webnnCreateMLTensorDownloader = (m, v) => h.createMLTensorDownloader(m, v), e.webnnRegisterMLTensor = (m, v, A, P) => h.registerMLTensor(m, v, A, P), e.webnnCreateMLContext = (m) => h.createMLContext(m), e.webnnRegisterGraphInput = h.registerGraphInput.bind(h), e.webnnIsGraphInput = h.isGraphInput.bind(h), e.webnnRegisterGraphOutput = h.registerGraphOutput.bind(h), e.webnnIsGraphOutput = h.isGraphOutput.bind(h), e.webnnCreateTemporaryTensor = h.createTemporaryTensor.bind(h), e.webnnIsGraphInputOutputTypeSupported = h.isGraphInputOutputTypeSupported.bind(h);
    }
  };
  let u = () => {
    let a = (l) => (...h) => {
      let m = et;
      return h = l(...h), et != m ? new Promise((v, A) => {
        Ln = { resolve: v, reject: A };
      }) : h;
    };
    ((l) => {
      for (let h of l) e[h] = a(e[h]);
    })("_OrtAppendExecutionProvider _OrtAppendExecutionProviderV2 _OrtCreateSession _OrtRun _OrtRunWithBinding _OrtBindInput".split(" ")), i !== void 0 && (e._OrtRun = i(e._OrtRun), e._OrtRunWithBinding = i(e._OrtRunWithBinding)), u = void 0;
  };
  e.asyncInit = () => {
    u?.();
  };
  var s, d, c = (a, l) => {
    throw l;
  }, p = import.meta.url, f = "";
  if (r || n) {
    try {
      f = new URL(".", p).href;
    } catch {
    }
    n && (d = (a) => {
      var l = new XMLHttpRequest();
      return l.open("GET", a, false), l.responseType = "arraybuffer", l.send(null), new Uint8Array(l.response);
    }), s = async (a) => {
      if (B(a)) return new Promise((h, m) => {
        var v = new XMLHttpRequest();
        v.open("GET", a, true), v.responseType = "arraybuffer", v.onload = () => {
          v.status == 200 || v.status == 0 && v.response ? h(v.response) : m(v.status);
        }, v.onerror = m, v.send(null);
      });
      var l = await fetch(a, { credentials: "same-origin" });
      if (l.ok) return l.arrayBuffer();
      throw Error(l.status + " : " + l.url);
    };
  }
  var g, b, y, $, T, _, w = console.log.bind(console), S = console.error.bind(console), I = w, C = S, E = false, B = (a) => a.startsWith("file://");
  function x() {
    yt.buffer != N.buffer && fe();
  }
  if (o) {
    let a = function(l) {
      try {
        var h = l.data, m = h.bd;
        if (m === "load") {
          let v = [];
          self.onmessage = (A) => v.push(A), _ = () => {
            postMessage({ bd: "loaded" });
            for (let A of v) a(A);
            self.onmessage = a;
          };
          for (let A of h.Hd) e[A] && !e[A].proxy || (e[A] = (...P) => {
            postMessage({ bd: "callHandler", Fd: A, args: P });
          }, A == "print" && (I = e[A]), A == "printErr" && (C = e[A]));
          yt = h.Zd, fe(), b = h.$d, he(), kr();
        } else if (m === "run") {
          (function(v) {
            var A = (x(), j)[v + 52 >>> 2 >>> 0];
            v = (x(), j)[v + 56 >>> 2 >>> 0], Xi(A, A - v), se(A);
          })(h.ad), qn(h.ad, 0, 0, 1, 0, 0), Xo(), Un(h.ad), U || (qi(), U = true);
          try {
            Bp(h.Xd, h.nd);
          } catch (v) {
            if (v != "unwind") throw v;
          }
        } else h.target !== "setimmediate" && (m === "checkMailbox" ? U && xr() : m && (C(`worker: received unknown command ${m}`), C(h)));
      } catch (v) {
        throw Ki(), v;
      }
    };
    var Bb = a, U = false;
    self.onunhandledrejection = (l) => {
      throw l.reason || l;
    }, self.onmessage = a;
  }
  var N, F, Z, ee, D, j, Y, L, J, le, ne, be = false;
  function fe() {
    var a = yt.buffer;
    e.HEAP8 = N = new Int8Array(a), Z = new Int16Array(a), e.HEAPU8 = F = new Uint8Array(a), ee = new Uint16Array(a), e.HEAP32 = D = new Int32Array(a), e.HEAPU32 = j = new Uint32Array(a), Y = new Float32Array(a), L = new Float64Array(a), J = new BigInt64Array(a), le = new BigUint64Array(a);
  }
  function ue() {
    be = true, o ? _() : ct.vb();
  }
  function M(a) {
    throw C(a = "Aborted(" + a + ")"), E = true, a = new WebAssembly.RuntimeError(a + ". Build with -sASSERTIONS for more info."), T?.(a), a;
  }
  function G() {
    return { a: { na: af, jb: of, g: zp, G: Mp, f: Rp, o: Up, h: Np, $: Vp, b: Lp, S: Wp, Ja: oi, n: Gp, aa: ui, _a: di, Fa: li, Ha: ci, $a: pi, Ya: mi, Ra: fi, Xa: hi, la: gi, Ga: yi, Da: bi, Za: _i, Ea: wi, eb: Hp, ga: qp, ya: Kp, wa: Zp, fa: Yp, N: Xp, I: Jp, xa: em, _: sm, za: um, Ua: dm, Ba: cm, Ka: pm, ua: mm, ha: fm, Ta: Un, bb: hm, Q: _m, r: Sm, c: Mn, kb: Tm, y: Im, M: Am, D: Cm, m: Em, s: Ci, lb: km, J: Pm, R: Om, j: Dm, u: Bm, q: zm, k: Mm, Oa: Rm, Pa: Um, Qa: Nm, Ma: Oi, Na: Di, va: Bi, gb: Lm, db: Hm, v: Fm, ba: qm, ia: Km, cb: Wm, V: jm, ab: Zm, Ca: Qm, F: Vm, U: Ym, ma: Cr, Aa: Jm, ib: Xm, hb: ef, Va: Ui, Wa: Ni, Ia: br, T: Vi, La: Li, ka: Wi, Sa: Gi, ja: Hi, nb: Hf, oa: Nf, ob: Gf, pa: Uf, H: Af, e: lf, t: uf, w: sf, B: vf, pb: zf, Z: Bf, x: ff, qa: Mf, X: Vf, ca: Df, qb: Of, ea: pf, O: $f, sb: Ef, ra: Pf, tb: Cf, L: Tf, Y: Rf, d: df, A: mf, l: cf, mb: Ff, p: gf, z: yf, C: hf, E: bf, K: xf, sa: If, P: Lf, da: Sf, W: Wf, ub: wf, ta: _f, rb: kf, i: rf, a: yt, fb: ht } };
  }
  async function he() {
    function a(m, v) {
      var A = ct = m.exports;
      m = {};
      for (let [P, z] of Object.entries(A)) typeof z == "function" ? (A = gm(z), m[P] = A) : m[P] = z;
      return ct = m, ct = (function() {
        var P = ct, z = (q) => (ie) => q(ie) >>> 0, H = (q) => () => q() >>> 0;
        return (P = Object.assign({}, P)).wb = z(P.wb), P.ec = H(P.ec), P.gc = z(P.gc), P.uc = z(P.uc), P.vc = H(P.vc), P.zc = z(P.zc), P;
      })(), Qo.push(ct.hc), Fi = (m = ct).wb, qi = m.xb, e._OrtInit = m.yb, e._OrtGetLastError = m.zb, e._OrtCreateSessionOptions = m.Ab, e._OrtAppendExecutionProvider = m.Bb, e._OrtGetEpDevices = m.Cb, e._OrtEpDevice_EpName = m.Db, e._OrtAppendExecutionProviderV2 = m.Eb, e._OrtAddFreeDimensionOverride = m.Fb, e._OrtAddSessionConfigEntry = m.Gb, e._OrtReleaseSessionOptions = m.Hb, e._OrtCreateSession = m.Ib, e._OrtReleaseSession = m.Jb, e._OrtGetInputOutputCount = m.Kb, e._OrtGetInputOutputMetadata = m.Lb, e._OrtFree = m.Mb, e._OrtCreateTensor = m.Nb, e._OrtGetTensorData = m.Ob, e._OrtReleaseTensor = m.Pb, e._OrtCreateLoraAdapter = m.Qb, e._OrtReleaseLoraAdapter = m.Rb, e._OrtCreateRunOptions = m.Sb, e._OrtAddRunConfigEntry = m.Tb, e._OrtRunOptionsAddActiveLoraAdapter = m.Ub, e._OrtReleaseRunOptions = m.Vb, e._OrtCreateBinding = m.Wb, e._OrtBindInput = m.Xb, e._OrtBindOutput = m.Yb, e._OrtClearBoundOutputs = m.Zb, e._OrtReleaseBinding = m._b, e._OrtRunWithBinding = m.$b, e._OrtRun = m.ac, e._OrtEndProfiling = m.bc, e._JsepOutput = m.cc, e._JsepGetNodeName = m.dc, Er = m.ec, tt = e._free = m.fc, or = e._malloc = m.gc, qn = m.jc, Ki = m.kc, ji = m.lc, Zi = m.mc, Kn = m.nc, Qi = m.oc, Yi = m.pc, ce = m.qc, ir = m.rc, Xi = m.sc, se = m.tc, jn = m.uc, de = m.vc, Ji = m.wc, Zn = m.xc, ea = m.yc, ta = m.zc, ra = m.Ac, Qn = m.Bc, na = m.Cc, oa = m.Dc, ia = m.Ec, aa = m.Fc, sa = m.Gc, ua = m.Hc, da = m.Ic, la = m.Jc, ca = m.Kc, pa = m.Lc, ma = m.Mc, fa = m.Nc, ha = m.Oc, ga = m.Pc, ya = m.Qc, ba = m.Rc, _a = m.Sc, wa = m.Tc, va = m.Uc, $a = m.Vc, xa = m.Wc, Sa = m.Xc, Ta = m.Yc, Ia = m._c, Aa = m.$c, Ca = m.kd, Ea = m.ld, ka = m.qd, Pa = m.vd, Oa = m.wd, Da = m.xd, Ba = m.yd, za = m.zd, Ma = m.Ad, Ra = m.Bd, Ua = m.Gd, Na = m.Jd, Va = m.fe, La = m.ge, Wa = m.he, Ga = m.ie, b = v, ct;
    }
    var l, h = G();
    return e.instantiateWasm ? new Promise((m) => {
      e.instantiateWasm(h, (v, A) => {
        m(a(v, A));
      });
    }) : o ? a(new WebAssembly.Instance(b, G()), b) : (ne ??= e.locateFile ? e.locateFile ? e.locateFile("ort-wasm-simd-threaded.jsep.wasm", f) : f + "ort-wasm-simd-threaded.jsep.wasm" : new URL("ort-wasm-simd-threaded.jsep.wasm", import.meta.url).href, l = await (async function(m) {
      var v = ne;
      if (!g && !B(v)) try {
        var A = fetch(v, { credentials: "same-origin" });
        return await WebAssembly.instantiateStreaming(A, m);
      } catch (P) {
        C(`wasm streaming compile failed: ${P}`), C("falling back to ArrayBuffer instantiation");
      }
      return (async function(P, z) {
        try {
          var H = await (async function(q) {
            if (!g) try {
              var ie = await s(q);
              return new Uint8Array(ie);
            } catch {
            }
            if (q == ne && g) q = new Uint8Array(g);
            else {
              if (!d) throw "both async and sync fetching of the wasm failed";
              q = d(q);
            }
            return q;
          })(P);
          return await WebAssembly.instantiate(H, z);
        } catch (q) {
          C(`failed to asynchronously prepare wasm: ${q}`), M(q);
        }
      })(v, m);
    })(h), a(l.instance, l.module));
  }
  class Ne {
    name = "ExitStatus";
    constructor(l) {
      this.message = `Program terminated with exit(${l})`, this.status = l;
    }
  }
  var Ae = (a) => {
    a.terminate(), a.onmessage = () => {
    };
  }, ke = [], Ce = 0, qe = null, Pe = (a) => {
    gt.length == 0 && (ei(), Jo(gt[0]));
    var l = gt.pop();
    if (!l) return 6;
    rr.push(l), kt[a.ad] = l, l.ad = a.ad;
    var h = { bd: "run", Xd: a.Wd, nd: a.nd, ad: a.ad };
    return l.postMessage(h, a.ud), 0;
  }, xe = 0, ge = (a, l, ...h) => {
    var m, v = 16 * h.length, A = de(), P = jn(v), z = P >>> 3;
    for (m of h) typeof m == "bigint" ? ((x(), J)[z++ >>> 0] = 1n, (x(), J)[z++ >>> 0] = m) : ((x(), J)[z++ >>> 0] = 0n, (x(), L)[z++ >>> 0] = m);
    return a = ji(a, 0, v, P, l), se(A), a;
  };
  function ht(a) {
    if (o) return ge(0, 1, a);
    if (y = a, !(0 < xe)) {
      for (var l of rr) Ae(l);
      for (l of gt) Ae(l);
      gt = [], rr = [], kt = {}, E = true;
    }
    c(0, new Ne(a));
  }
  function tr(a) {
    if (o) return ge(1, 0, a);
    br(a);
  }
  var br = (a) => {
    if (y = a, o) throw tr(a), "unwind";
    ht(a);
  }, gt = [], rr = [], Qo = [], kt = {}, Yo = (a) => {
    var l = a.ad;
    delete kt[l], gt.push(a), rr.splice(rr.indexOf(a), 1), a.ad = 0, Zi(l);
  };
  function Xo() {
    Qo.forEach((a) => a());
  }
  var Jo = (a) => new Promise((l) => {
    a.onmessage = (v) => {
      var A = v.data;
      if (v = A.bd, A.md && A.md != Er()) {
        var P = kt[A.md];
        P ? P.postMessage(A, A.ud) : C(`Internal error! Worker sent a message "${v}" to target pthread ${A.md}, but that thread no longer exists!`);
      } else v === "checkMailbox" ? xr() : v === "spawnThread" ? Pe(A) : v === "cleanupThread" ? $r(() => {
        Yo(kt[A.Yd]);
      }) : v === "loaded" ? (a.loaded = true, l(a)) : A.target === "setimmediate" ? a.postMessage(A) : v === "uncaughtException" ? a.onerror(A.error) : v === "callHandler" ? e[A.Fd](...A.args) : v && C(`worker sent an unknown command ${v}`);
    }, a.onerror = (v) => {
      throw C(`worker sent an error! ${v.filename}:${v.lineno}: ${v.message}`), v;
    };
    var h, m = [];
    for (h of []) e.propertyIsEnumerable(h) && m.push(h);
    a.postMessage({ bd: "load", Hd: m, Zd: yt, $d: b });
  });
  function ei() {
    var a = new Worker((() => {
      let l = URL;
      return import.meta.url > "file:" && import.meta.url < "file;" ? new l("ort.bundle.min.mjs", import.meta.url) : new URL(import.meta.url);
    })(), { type: "module", workerData: "em-pthread", name: "em-pthread" });
    gt.push(a);
  }
  var yt, Bp = (a, l) => {
    xe = 0, a = Qn(a, l), 0 < xe ? y = a : Kn(a);
  }, _r = [], wr = 0;
  function zp(a) {
    var l = new On(a >>>= 0);
    return (x(), N)[l.cd + 12 >>> 0] == 0 && (ti(l, true), wr--), ri(l, false), _r.push(l), ta(a);
  }
  var Wt = 0, Mp = () => {
    ce(0, 0);
    var a = _r.pop();
    Ji(a.od), Wt = 0;
  };
  function ti(a, l) {
    l = l ? 1 : 0, (x(), N)[a.cd + 12 >>> 0] = l;
  }
  function ri(a, l) {
    l = l ? 1 : 0, (x(), N)[a.cd + 13 >>> 0] = l;
  }
  class On {
    constructor(l) {
      this.od = l, this.cd = l - 24;
    }
  }
  var Dn = (a) => {
    var l = Wt;
    if (!l) return ir(0), 0;
    var h = new On(l);
    (x(), j)[h.cd + 16 >>> 2 >>> 0] = l;
    var m = (x(), j)[h.cd + 4 >>> 2 >>> 0];
    if (!m) return ir(0), l;
    for (var v of a) {
      if (v === 0 || v === m) break;
      if (ea(v, m, h.cd + 16)) return ir(v), l;
    }
    return ir(m), l;
  };
  function Rp() {
    return Dn([]);
  }
  function Up(a) {
    return Dn([a >>> 0]);
  }
  function Np(a, l, h, m) {
    return Dn([a >>> 0, l >>> 0, h >>> 0, m >>> 0]);
  }
  var Vp = () => {
    var a = _r.pop();
    a || M("no exception to throw");
    var l = a.od;
    throw (x(), N)[a.cd + 13 >>> 0] == 0 && (_r.push(a), ri(a, true), ti(a, false), wr++), Zn(l), Wt = l;
  };
  function Lp(a, l, h) {
    var m = new On(a >>>= 0);
    throw l >>>= 0, h >>>= 0, (x(), j)[m.cd + 16 >>> 2 >>> 0] = 0, (x(), j)[m.cd + 4 >>> 2 >>> 0] = l, (x(), j)[m.cd + 8 >>> 2 >>> 0] = h, Zn(a), wr++, Wt = a;
  }
  var Wp = () => wr;
  function ni(a, l, h, m) {
    return o ? ge(2, 1, a, l, h, m) : oi(a, l, h, m);
  }
  function oi(a, l, h, m) {
    if (a >>>= 0, l >>>= 0, h >>>= 0, m >>>= 0, !globalThis.SharedArrayBuffer) return 6;
    var v = [];
    return o && v.length === 0 ? ni(a, l, h, m) : (a = { Wd: h, ad: a, nd: m, ud: v }, o ? (a.bd = "spawnThread", postMessage(a, v), 0) : Pe(a));
  }
  function Gp(a) {
    throw Wt ||= a >>> 0, Wt;
  }
  var ii = globalThis.TextDecoder && new TextDecoder(), ai = (a, l, h, m) => {
    if (h = l + h, m) return h;
    for (; a[l] && !(l >= h); ) ++l;
    return l;
  }, si = (a, l = 0, h, m) => {
    if (16 < (h = ai(a, l >>>= 0, h, m)) - l && a.buffer && ii) return ii.decode(a.buffer instanceof ArrayBuffer ? a.subarray(l, h) : a.slice(l, h));
    for (m = ""; l < h; ) {
      var v = a[l++];
      if (128 & v) {
        var A = 63 & a[l++];
        if ((224 & v) == 192) m += String.fromCharCode((31 & v) << 6 | A);
        else {
          var P = 63 & a[l++];
          65536 > (v = (240 & v) == 224 ? (15 & v) << 12 | A << 6 | P : (7 & v) << 18 | A << 12 | P << 6 | 63 & a[l++]) ? m += String.fromCharCode(v) : (v -= 65536, m += String.fromCharCode(55296 | v >> 10, 56320 | 1023 & v));
        }
      } else m += String.fromCharCode(v);
    }
    return m;
  }, Oe = (a, l, h) => (a >>>= 0) ? si((x(), F), a, l, h) : "";
  function ui(a, l, h) {
    return o ? ge(3, 1, a, l, h) : 0;
  }
  function di(a, l) {
    if (o) return ge(4, 1, a, l);
  }
  function li(a, l) {
    if (o) return ge(5, 1, a, l);
  }
  function ci(a, l, h) {
    if (o) return ge(6, 1, a, l, h);
  }
  function pi(a, l, h) {
    return o ? ge(7, 1, a, l, h) : 0;
  }
  function mi(a, l) {
    if (o) return ge(8, 1, a, l);
  }
  function fi(a, l, h) {
    if (o) return ge(9, 1, a, l, h);
  }
  function hi(a, l, h, m) {
    if (o) return ge(10, 1, a, l, h, m);
  }
  function gi(a, l, h, m) {
    if (o) return ge(11, 1, a, l, h, m);
  }
  function yi(a, l, h, m) {
    if (o) return ge(12, 1, a, l, h, m);
  }
  function bi(a) {
    if (o) return ge(13, 1, a);
  }
  function _i(a, l) {
    if (o) return ge(14, 1, a, l);
  }
  function wi(a, l, h) {
    if (o) return ge(15, 1, a, l, h);
  }
  var Hp = () => M(""), Je = (a) => {
    a >>>= 0;
    for (var l = ""; ; ) {
      var h = (x(), F)[a++ >>> 0];
      if (!h) return l;
      l += String.fromCharCode(h);
    }
  }, Bn = {}, zn = {}, Fp = {}, Gt = class extends Error {
    constructor(a) {
      super(a), this.name = "BindingError";
    }
  };
  function lt(a, l, h = {}) {
    return (function(m, v, A = {}) {
      var P = v.name;
      if (!m) throw new Gt(`type "${P}" must have a positive integer typeid pointer`);
      if (zn.hasOwnProperty(m)) {
        if (A.Id) return;
        throw new Gt(`Cannot register type '${P}' twice`);
      }
      zn[m] = v, delete Fp[m], Bn.hasOwnProperty(m) && (v = Bn[m], delete Bn[m], v.forEach((z) => z()));
    })(a, l, h);
  }
  var vi = (a, l, h) => {
    switch (l) {
      case 1:
        return h ? (m) => (x(), N)[m >>> 0] : (m) => (x(), F)[m >>> 0];
      case 2:
        return h ? (m) => (x(), Z)[m >>> 1 >>> 0] : (m) => (x(), ee)[m >>> 1 >>> 0];
      case 4:
        return h ? (m) => (x(), D)[m >>> 2 >>> 0] : (m) => (x(), j)[m >>> 2 >>> 0];
      case 8:
        return h ? (m) => (x(), J)[m >>> 3 >>> 0] : (m) => (x(), le)[m >>> 3 >>> 0];
      default:
        throw new TypeError(`invalid integer width (${l}): ${a}`);
    }
  };
  function qp(a, l, h, m, v) {
    a >>>= 0, h >>>= 0, l = Je(l >>> 0);
    let A = (P) => P;
    if (m = m === 0n) {
      let P = 8 * h;
      A = (z) => BigInt.asUintN(P, z), v = A(v);
    }
    lt(a, { name: l, Zc: A, ed: (P, z) => (typeof z == "number" && (z = BigInt(z)), z), dd: vi(l, h, !m), gd: null });
  }
  function Kp(a, l, h, m) {
    lt(a >>>= 0, { name: l = Je(l >>> 0), Zc: function(v) {
      return !!v;
    }, ed: function(v, A) {
      return A ? h : m;
    }, dd: function(v) {
      return this.Zc((x(), F)[v >>> 0]);
    }, gd: null });
  }
  var $i = [], Pt = [0, 1, , 1, null, 1, true, 1, false, 1];
  function Mn(a) {
    9 < (a >>>= 0) && --Pt[a + 1] === 0 && (Pt[a] = void 0, $i.push(a));
  }
  var He = (a) => {
    if (!a) throw new Gt(`Cannot use deleted val. handle = ${a}`);
    return Pt[a];
  }, Ke = (a) => {
    switch (a) {
      case void 0:
        return 2;
      case null:
        return 4;
      case true:
        return 6;
      case false:
        return 8;
      default:
        let l = $i.pop() || Pt.length;
        return Pt[l] = a, Pt[l + 1] = 1, l;
    }
  };
  function Rn(a) {
    return this.Zc((x(), j)[a >>> 2 >>> 0]);
  }
  var jp = { name: "emscripten::val", Zc: (a) => {
    var l = He(a);
    return Mn(a), l;
  }, ed: (a, l) => Ke(l), dd: Rn, gd: null };
  function Zp(a) {
    return lt(a >>> 0, jp);
  }
  var Qp = (a, l) => {
    switch (l) {
      case 4:
        return function(h) {
          return this.Zc((x(), Y)[h >>> 2 >>> 0]);
        };
      case 8:
        return function(h) {
          return this.Zc((x(), L)[h >>> 3 >>> 0]);
        };
      default:
        throw new TypeError(`invalid float width (${l}): ${a}`);
    }
  };
  function Yp(a, l, h) {
    h >>>= 0, lt(a >>>= 0, { name: l = Je(l >>> 0), Zc: (m) => m, ed: (m, v) => v, dd: Qp(l, h), gd: null });
  }
  function Xp(a, l, h, m, v) {
    a >>>= 0, h >>>= 0, l = Je(l >>> 0);
    let A = (z) => z;
    if (m === 0) {
      var P = 32 - 8 * h;
      A = (z) => z << P >>> P, v = A(v);
    }
    lt(a, { name: l, Zc: A, ed: (z, H) => H, dd: vi(l, h, m !== 0), gd: null });
  }
  function Jp(a, l, h) {
    function m(A) {
      var P = (x(), j)[A >>> 2 >>> 0];
      return A = (x(), j)[A + 4 >>> 2 >>> 0], new v((x(), N).buffer, A, P);
    }
    var v = [Int8Array, Uint8Array, Int16Array, Uint16Array, Int32Array, Uint32Array, Float32Array, Float64Array, BigInt64Array, BigUint64Array][l];
    lt(a >>>= 0, { name: h = Je(h >>> 0), Zc: m, dd: m }, { Id: true });
  }
  var bt = (a, l, h) => {
    var m = (x(), F);
    if (l >>>= 0, 0 < h) {
      var v = l;
      h = l + h - 1;
      for (var A = 0; A < a.length; ++A) {
        var P = a.codePointAt(A);
        if (127 >= P) {
          if (l >= h) break;
          m[l++ >>> 0] = P;
        } else if (2047 >= P) {
          if (l + 1 >= h) break;
          m[l++ >>> 0] = 192 | P >> 6, m[l++ >>> 0] = 128 | 63 & P;
        } else if (65535 >= P) {
          if (l + 2 >= h) break;
          m[l++ >>> 0] = 224 | P >> 12, m[l++ >>> 0] = 128 | P >> 6 & 63, m[l++ >>> 0] = 128 | 63 & P;
        } else {
          if (l + 3 >= h) break;
          m[l++ >>> 0] = 240 | P >> 18, m[l++ >>> 0] = 128 | P >> 12 & 63, m[l++ >>> 0] = 128 | P >> 6 & 63, m[l++ >>> 0] = 128 | 63 & P, A++;
        }
      }
      m[l >>> 0] = 0, a = l - v;
    } else a = 0;
    return a;
  }, vr = (a) => {
    for (var l = 0, h = 0; h < a.length; ++h) {
      var m = a.charCodeAt(h);
      127 >= m ? l++ : 2047 >= m ? l += 2 : 55296 <= m && 57343 >= m ? (l += 4, ++h) : l += 3;
    }
    return l;
  };
  function em(a, l) {
    lt(a >>>= 0, { name: l = Je(l >>> 0), Zc(h) {
      var m = (x(), j)[h >>> 2 >>> 0];
      return m = Oe(h + 4, m, true), tt(h), m;
    }, ed(h, m) {
      m instanceof ArrayBuffer && (m = new Uint8Array(m));
      var v = typeof m == "string";
      if (!(v || ArrayBuffer.isView(m) && m.BYTES_PER_ELEMENT == 1)) throw new Gt("Cannot pass non-string to std::string");
      var A = v ? vr(m) : m.length, P = or(4 + A + 1), z = P + 4;
      return (x(), j)[P >>> 2 >>> 0] = A, v ? bt(m, z, A + 1) : (x(), F).set(m, z >>> 0), h !== null && h.push(tt, P), P;
    }, dd: Rn, gd(h) {
      tt(h);
    } });
  }
  var xi = globalThis.TextDecoder ? new TextDecoder("utf-16le") : void 0, tm = (a, l, h) => {
    if (a >>>= 1, 16 < (l = ai((x(), ee), a, l / 2, h)) - a && xi) return xi.decode((x(), ee).slice(a, l));
    for (h = ""; a < l; ++a) {
      var m = (x(), ee)[a >>> 0];
      h += String.fromCharCode(m);
    }
    return h;
  }, rm = (a, l, h) => {
    if (h ??= 2147483647, 2 > h) return 0;
    var m = l;
    h = (h -= 2) < 2 * a.length ? h / 2 : a.length;
    for (var v = 0; v < h; ++v) {
      var A = a.charCodeAt(v);
      (x(), Z)[l >>> 1 >>> 0] = A, l += 2;
    }
    return (x(), Z)[l >>> 1 >>> 0] = 0, l - m;
  }, nm = (a) => 2 * a.length, om = (a, l, h) => {
    var m = "";
    a >>>= 2;
    for (var v = 0; !(v >= l / 4); v++) {
      var A = (x(), j)[a + v >>> 0];
      if (!A && !h) break;
      m += String.fromCodePoint(A);
    }
    return m;
  }, im = (a, l, h) => {
    if (l >>>= 0, h ??= 2147483647, 4 > h) return 0;
    var m = l;
    h = m + h - 4;
    for (var v = 0; v < a.length; ++v) {
      var A = a.codePointAt(v);
      if (65535 < A && v++, (x(), D)[l >>> 2 >>> 0] = A, (l += 4) + 4 > h) break;
    }
    return (x(), D)[l >>> 2 >>> 0] = 0, l - m;
  }, am = (a) => {
    for (var l = 0, h = 0; h < a.length; ++h) 65535 < a.codePointAt(h) && h++, l += 4;
    return l;
  };
  function sm(a, l, h) {
    if (a >>>= 0, l >>>= 0, h = Je(h >>>= 0), l === 2) var m = tm, v = rm, A = nm;
    else m = om, v = im, A = am;
    lt(a, { name: h, Zc: (P) => {
      var z = (x(), j)[P >>> 2 >>> 0];
      return z = m(P + 4, z * l, true), tt(P), z;
    }, ed: (P, z) => {
      if (typeof z != "string") throw new Gt(`Cannot pass non-string to C++ string type ${h}`);
      var H = A(z), q = or(4 + H + l);
      return (x(), j)[q >>> 2 >>> 0] = H / l, v(z, q + 4, H + l), P !== null && P.push(tt, q), q;
    }, dd: Rn, gd(P) {
      tt(P);
    } });
  }
  function um(a, l) {
    lt(a >>>= 0, { Kd: true, name: l = Je(l >>> 0), Zc: () => {
    }, ed: () => {
    } });
  }
  function dm(a) {
    qn(a >>> 0, !n, 1, !r, 131072, false), Xo();
  }
  var $r = (a) => {
    if (!E) try {
      if (a(), !(0 < xe)) try {
        o ? Er() && Kn(y) : br(y);
      } catch (l) {
        l instanceof Ne || l == "unwind" || c(0, l);
      }
    } catch (l) {
      l instanceof Ne || l == "unwind" || c(0, l);
    }
  }, lm = !Atomics.waitAsync || globalThis.navigator?.userAgent && 91 > Number((navigator.userAgent.match(/Chrom(e|ium)\/([0-9]+)\./) || [])[2]);
  function Un(a) {
    a >>>= 0, lm || (Atomics.waitAsync((x(), D), a >>> 2, a).value.then(xr), a += 128, Atomics.store((x(), D), a >>> 2, 1));
  }
  var xr = () => $r(() => {
    var a = Er();
    a && (Un(a), Yi());
  });
  function cm(a, l) {
    (a >>>= 0) == l >>> 0 ? setTimeout(xr) : o ? postMessage({ md: a, bd: "checkMailbox" }) : (a = kt[a]) && a.postMessage({ bd: "checkMailbox" });
  }
  var Nn = [];
  function pm(a, l, h, m, v) {
    for (l >>>= 0, v >>>= 0, Nn.length = 0, h = v >>> 3, m = v + m >>> 3; h < m; ) {
      var A;
      A = (x(), J)[h++ >>> 0] ? (x(), J)[h++ >>> 0] : (x(), L)[h++ >>> 0], Nn.push(A);
    }
    return (l ? Yn[l] : nf[a])(...Nn);
  }
  var mm = () => {
    xe = 0;
  };
  function fm(a) {
    a >>>= 0, o ? postMessage({ bd: "cleanupThread", Yd: a }) : Yo(kt[a]);
  }
  function hm(a) {
  }
  var Sr = (a) => {
    try {
      a();
    } catch (l) {
      M(l);
    }
  };
  function gm(a) {
    var l = (...h) => {
      Tr.push(a);
      try {
        return a(...h);
      } finally {
        E || (Tr.pop(), et && _t === 1 && Tr.length === 0 && (_t = 0, xe += 1, Sr(La), typeof Fibers < "u" && Fibers.ne()));
      }
    };
    return Ii.set(a, l), l;
  }
  var _t = 0, et = null, Si = 0, Tr = [], Vn = /* @__PURE__ */ new Map(), Ti = /* @__PURE__ */ new Map(), Ii = /* @__PURE__ */ new Map(), ym = 0, Ln = null, bm = [], Ai = (a) => (function(l) {
    if (!E) {
      if (_t === 0) {
        var h = false, m = false;
        l((v = 0) => {
          if (!E && (Si = v, h = true, m)) {
            _t = 2, Sr(() => Wa(et)), typeof MainLoop < "u" && MainLoop.Ed && MainLoop.resume(), v = false;
            try {
              var A = (function() {
                var H = (x(), D)[et + 8 >>> 2 >>> 0];
                return H = Ti.get(H), H = Ii.get(H), --xe, H();
              })();
            } catch (H) {
              A = H, v = true;
            }
            var P = false;
            if (!et) {
              var z = Ln;
              z && (Ln = null, (v ? z.reject : z.resolve)(A), P = true);
            }
            if (v && !P) throw A;
          }
        }), m = true, h || (_t = 1, et = (function() {
          var v = or(65548), A = v + 12;
          if ((x(), j)[v >>> 2 >>> 0] = A, (x(), j)[v + 4 >>> 2 >>> 0] = A + 65536, A = Tr[0], !Vn.has(A)) {
            var P = ym++;
            Vn.set(A, P), Ti.set(P, A);
          }
          return A = Vn.get(A), (x(), D)[v + 8 >>> 2 >>> 0] = A, v;
        })(), typeof MainLoop < "u" && MainLoop.Ed && MainLoop.pause(), Sr(() => Va(et)));
      } else _t === 2 ? (_t = 0, Sr(Ga), tt(et), et = null, bm.forEach($r)) : M(`invalid state: ${_t}`);
      return Si;
    }
  })((l) => {
    a().then(l);
  });
  function _m(a) {
    return a >>>= 0, Ai(async () => {
      var l = await He(a);
      return Ke(l);
    });
  }
  var Wn = [], wm = (a) => {
    var l = Wn.length;
    return Wn.push(a), l;
  }, vm = (a, l) => {
    for (var h = Array(a), m = 0; m < a; ++m) {
      var v = m, A = (x(), j)[l + 4 * m >>> 2 >>> 0], P = zn[A];
      if (P === void 0) throw a = `parameter ${m}`, A = Fi(A), l = Je(A), tt(A), new Gt(`${a} has unknown type ${l}`);
      h[v] = P;
    }
    return h;
  }, $m = (a, l, h) => {
    var m = [];
    return a = a(m, h), m.length && ((x(), j)[l >>> 2 >>> 0] = Ke(m)), a;
  }, xm = {}, Ir = (a) => {
    var l = xm[a];
    return l === void 0 ? Je(a) : l;
  };
  function Sm(a, l, h) {
    var [m, ...v] = vm(a, l >>> 0);
    l = m.ed.bind(m);
    var A = v.map((H) => H.dd.bind(H));
    a--;
    var P = { toValue: He };
    switch (a = A.map((H, q) => {
      var ie = `argFromPtr${q}`;
      return P[ie] = H, `${ie}(args${q ? "+" + 8 * q : ""})`;
    }), h) {
      case 0:
        var z = "toValue(handle)";
        break;
      case 2:
        z = "new (toValue(handle))";
        break;
      case 3:
        z = "";
        break;
      case 1:
        P.getStringOrSymbol = Ir, z = "toValue(handle)[getStringOrSymbol(methodName)]";
    }
    return z += `(${a})`, m.Kd || (P.toReturnWire = l, P.emval_returnValue = $m, z = `return emval_returnValue(toReturnWire, destructorsRef, ${z})`), z = `return function (handle, methodName, destructorsRef, args) {
  ${z}
  }`, h = new Function(Object.keys(P), z)(...Object.values(P)), z = `methodCaller<(${v.map((H) => H.name)}) => ${m.name}>`, wm(Object.defineProperty(h, "name", { value: z }));
  }
  function Tm(a, l) {
    return l >>>= 0, (a = He(a >>> 0)) == He(l);
  }
  function Im(a) {
    return (a >>>= 0) ? (a = Ir(a), Ke(globalThis[a])) : Ke(globalThis);
  }
  function Am(a) {
    return a = Ir(a >>> 0), Ke(e[a]);
  }
  function Cm(a, l) {
    return l >>>= 0, a = He(a >>> 0), l = He(l), Ke(a[l]);
  }
  function Em(a) {
    9 < (a >>>= 0) && (Pt[a + 1] += 1);
  }
  function Ci(a, l, h, m, v) {
    return Wn[a >>> 0](l >>> 0, h >>> 0, m >>> 0, v >>> 0);
  }
  function km(a, l, h, m, v) {
    return Ci(a >>> 0, l >>> 0, h >>> 0, m >>> 0, v >>> 0);
  }
  function Pm() {
    return Ke([]);
  }
  function Om(a) {
    a = He(a >>> 0);
    for (var l = Array(a.length), h = 0; h < a.length; h++) l[h] = a[h];
    return Ke(l);
  }
  function Dm(a) {
    return Ke(Ir(a >>> 0));
  }
  function Bm() {
    return Ke({});
  }
  function zm(a) {
    for (var l = He(a >>>= 0); l.length; ) {
      var h = l.pop();
      l.pop()(h);
    }
    Mn(a);
  }
  function Mm(a, l, h) {
    l >>>= 0, h >>>= 0, a = He(a >>> 0), l = He(l), h = He(h), a[l] = h;
  }
  function Rm(a, l) {
    a = -9007199254740992 > a || 9007199254740992 < a ? NaN : Number(a), l >>>= 0, a = new Date(1e3 * a), (x(), D)[l >>> 2 >>> 0] = a.getUTCSeconds(), (x(), D)[l + 4 >>> 2 >>> 0] = a.getUTCMinutes(), (x(), D)[l + 8 >>> 2 >>> 0] = a.getUTCHours(), (x(), D)[l + 12 >>> 2 >>> 0] = a.getUTCDate(), (x(), D)[l + 16 >>> 2 >>> 0] = a.getUTCMonth(), (x(), D)[l + 20 >>> 2 >>> 0] = a.getUTCFullYear() - 1900, (x(), D)[l + 24 >>> 2 >>> 0] = a.getUTCDay(), a = (a.getTime() - Date.UTC(a.getUTCFullYear(), 0, 1, 0, 0, 0, 0)) / 864e5 | 0, (x(), D)[l + 28 >>> 2 >>> 0] = a;
  }
  var Ei = (a) => a % 4 == 0 && (a % 100 != 0 || a % 400 == 0), ki = [0, 31, 60, 91, 121, 152, 182, 213, 244, 274, 305, 335], Pi = [0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334];
  function Um(a, l) {
    a = -9007199254740992 > a || 9007199254740992 < a ? NaN : Number(a), l >>>= 0, a = new Date(1e3 * a), (x(), D)[l >>> 2 >>> 0] = a.getSeconds(), (x(), D)[l + 4 >>> 2 >>> 0] = a.getMinutes(), (x(), D)[l + 8 >>> 2 >>> 0] = a.getHours(), (x(), D)[l + 12 >>> 2 >>> 0] = a.getDate(), (x(), D)[l + 16 >>> 2 >>> 0] = a.getMonth(), (x(), D)[l + 20 >>> 2 >>> 0] = a.getFullYear() - 1900, (x(), D)[l + 24 >>> 2 >>> 0] = a.getDay();
    var h = (Ei(a.getFullYear()) ? ki : Pi)[a.getMonth()] + a.getDate() - 1 | 0;
    (x(), D)[l + 28 >>> 2 >>> 0] = h, (x(), D)[l + 36 >>> 2 >>> 0] = -60 * a.getTimezoneOffset(), h = new Date(a.getFullYear(), 6, 1).getTimezoneOffset();
    var m = new Date(a.getFullYear(), 0, 1).getTimezoneOffset();
    a = 0 | (h != m && a.getTimezoneOffset() == Math.min(m, h)), (x(), D)[l + 32 >>> 2 >>> 0] = a;
  }
  function Nm(a) {
    a >>>= 0;
    var l = new Date((x(), D)[a + 20 >>> 2 >>> 0] + 1900, (x(), D)[a + 16 >>> 2 >>> 0], (x(), D)[a + 12 >>> 2 >>> 0], (x(), D)[a + 8 >>> 2 >>> 0], (x(), D)[a + 4 >>> 2 >>> 0], (x(), D)[a >>> 2 >>> 0], 0), h = (x(), D)[a + 32 >>> 2 >>> 0], m = l.getTimezoneOffset(), v = new Date(l.getFullYear(), 6, 1).getTimezoneOffset(), A = new Date(l.getFullYear(), 0, 1).getTimezoneOffset(), P = Math.min(A, v);
    return 0 > h ? (x(), D)[a + 32 >>> 2 >>> 0] = +(v != A && P == m) : 0 < h != (P == m) && (v = Math.max(A, v), l.setTime(l.getTime() + 6e4 * ((0 < h ? P : v) - m))), (x(), D)[a + 24 >>> 2 >>> 0] = l.getDay(), h = (Ei(l.getFullYear()) ? ki : Pi)[l.getMonth()] + l.getDate() - 1 | 0, (x(), D)[a + 28 >>> 2 >>> 0] = h, (x(), D)[a >>> 2 >>> 0] = l.getSeconds(), (x(), D)[a + 4 >>> 2 >>> 0] = l.getMinutes(), (x(), D)[a + 8 >>> 2 >>> 0] = l.getHours(), (x(), D)[a + 12 >>> 2 >>> 0] = l.getDate(), (x(), D)[a + 16 >>> 2 >>> 0] = l.getMonth(), (x(), D)[a + 20 >>> 2 >>> 0] = l.getYear(), a = l.getTime(), BigInt(isNaN(a) ? -1 : a / 1e3);
  }
  function Oi(a, l, h, m, v, A, P) {
    return o ? ge(16, 1, a, l, h, m, v, A, P) : -52;
  }
  function Di(a, l, h, m, v, A) {
    if (o) return ge(17, 1, a, l, h, m, v, A);
  }
  var nr = {}, Vm = () => performance.timeOrigin + performance.now();
  function Bi(a, l) {
    if (o) return ge(18, 1, a, l);
    if (nr[a] && (clearTimeout(nr[a].id), delete nr[a]), !l) return 0;
    var h = setTimeout(() => {
      delete nr[a], $r(() => Qi(a, performance.timeOrigin + performance.now()));
    }, l);
    return nr[a] = { id: h, me: l }, 0;
  }
  function Lm(a, l, h, m) {
    a >>>= 0, l >>>= 0, h >>>= 0, m >>>= 0;
    var v = (/* @__PURE__ */ new Date()).getFullYear(), A = new Date(v, 0, 1).getTimezoneOffset();
    v = new Date(v, 6, 1).getTimezoneOffset();
    var P = Math.max(A, v);
    (x(), j)[a >>> 2 >>> 0] = 60 * P, (x(), D)[l >>> 2 >>> 0] = +(A != v), a = (l = (z) => {
      var H = Math.abs(z);
      return `UTC${0 <= z ? "-" : "+"}${String(Math.floor(H / 60)).padStart(2, "0")}${String(H % 60).padStart(2, "0")}`;
    })(A), l = l(v), v < A ? (bt(a, h, 17), bt(l, m, 17)) : (bt(a, m, 17), bt(l, h, 17));
  }
  var Wm = () => Date.now(), Gm = 1;
  function Hm(a, l, h) {
    if (h >>>= 0, !(0 <= a && 3 >= a)) return 28;
    if (a === 0) a = Date.now();
    else {
      if (!Gm) return 52;
      a = performance.timeOrigin + performance.now();
    }
    return a = Math.round(1e6 * a), (x(), J)[h >>> 3 >>> 0] = BigInt(a), 0;
  }
  var Gn = [], zi = (a, l) => {
    Gn.length = 0;
    for (var h; h = (x(), F)[a++ >>> 0]; ) {
      var m = h != 105;
      l += (m &= h != 112) && l % 8 ? 4 : 0, Gn.push(h == 112 ? (x(), j)[l >>> 2 >>> 0] : h == 106 ? (x(), J)[l >>> 3 >>> 0] : h == 105 ? (x(), D)[l >>> 2 >>> 0] : (x(), L)[l >>> 3 >>> 0]), l += m ? 8 : 4;
    }
    return Gn;
  };
  function Fm(a, l, h) {
    return a >>>= 0, l = zi(l >>> 0, h >>> 0), Yn[a](...l);
  }
  function qm(a, l, h) {
    return a >>>= 0, l = zi(l >>> 0, h >>> 0), Yn[a](...l);
  }
  var Km = () => {
  };
  function jm(a, l) {
    return C(Oe(a >>> 0, l >>> 0));
  }
  var Zm = () => {
    throw xe += 1, "unwind";
  };
  function Qm() {
    return 4294901760;
  }
  var Ym = () => navigator.hardwareConcurrency, Ot = {}, Ar = (a) => {
    var l;
    return (l = /\bwasm-function\[\d+\]:(0x[0-9a-f]+)/.exec(a)) ? +l[1] : (l = /:(\d+):\d+(?:\)|$)/.exec(a)) ? 2147483648 | +l[1] : 0;
  }, Mi = (a) => {
    for (var l of a) (a = Ar(l)) && (Ot[a] = l);
  };
  function Xm() {
    var a = Error().stack.toString().split(`
`);
    return a[0] == "Error" && a.shift(), Mi(a), Ot.sd = Ar(a[3]), Ot.Ud = a, Ot.sd;
  }
  function Cr(a) {
    if (!(a = Ot[a >>> 0])) return 0;
    var l;
    if (l = /^\s+at .*\.wasm\.(.*) \(.*\)$/.exec(a)) a = l[1];
    else if (l = /^\s+at (.*) \(.*\)$/.exec(a)) a = l[1];
    else {
      if (!(l = /^(.+?)@/.exec(a))) return 0;
      a = l[1];
    }
    tt(Cr.td ?? 0), l = vr(a) + 1;
    var h = or(l);
    return h && bt(a, h, l), Cr.td = h, Cr.td;
  }
  function Jm(a) {
    a >>>= 0;
    var l = (x(), F).length;
    if (a <= l || 4294901760 < a) return false;
    for (var h = 1; 4 >= h; h *= 2) {
      var m = l * (1 + 0.2 / h);
      m = Math.min(m, a + 100663296);
      e: {
        m = (Math.min(4294901760, 65536 * Math.ceil(Math.max(a, m) / 65536)) - yt.buffer.byteLength + 65535) / 65536 | 0;
        try {
          yt.grow(m), fe();
          var v = 1;
          break e;
        } catch {
        }
        v = void 0;
      }
      if (v) return true;
    }
    return false;
  }
  function ef(a, l, h) {
    if (a >>>= 0, l >>>= 0, Ot.sd == a) var m = Ot.Ud;
    else (m = Error().stack.toString().split(`
`))[0] == "Error" && m.shift(), Mi(m);
    for (var v = 3; m[v] && Ar(m[v]) != a; ) ++v;
    for (a = 0; a < h && m[a + v]; ++a) (x(), D)[l + 4 * a >>> 2 >>> 0] = Ar(m[a + v]);
    return a;
  }
  var Hn, Fn = {}, Ri = () => {
    if (!Hn) {
      var a, l = { USER: "web_user", LOGNAME: "web_user", PATH: "/", PWD: "/", HOME: "/home/web_user", LANG: (globalThis.navigator?.language ?? "C").replace("-", "_") + ".UTF-8", _: "./this.program" };
      for (a in Fn) Fn[a] === void 0 ? delete l[a] : l[a] = Fn[a];
      var h = [];
      for (a in l) h.push(`${a}=${l[a]}`);
      Hn = h;
    }
    return Hn;
  };
  function Ui(a, l) {
    if (o) return ge(19, 1, a, l);
    a >>>= 0, l >>>= 0;
    var h, m = 0, v = 0;
    for (h of Ri()) {
      var A = l + m;
      (x(), j)[a + v >>> 2 >>> 0] = A, m += bt(h, A, 1 / 0) + 1, v += 4;
    }
    return 0;
  }
  function Ni(a, l) {
    if (o) return ge(20, 1, a, l);
    a >>>= 0, l >>>= 0;
    var h = Ri();
    for (var m of ((x(), j)[a >>> 2 >>> 0] = h.length, a = 0, h)) a += vr(m) + 1;
    return (x(), j)[l >>> 2 >>> 0] = a, 0;
  }
  function Vi(a) {
    return o ? ge(21, 1, a) : 52;
  }
  function Li(a, l, h, m, v) {
    return o ? ge(22, 1, a, l, h, m, v) : 52;
  }
  function Wi(a, l, h, m) {
    return o ? ge(23, 1, a, l, h, m) : 52;
  }
  function Gi(a, l, h, m) {
    return o ? ge(24, 1, a, l, h, m) : 70;
  }
  var tf = [null, [], []];
  function Hi(a, l, h, m) {
    if (o) return ge(25, 1, a, l, h, m);
    l >>>= 0, h >>>= 0, m >>>= 0;
    for (var v = 0, A = 0; A < h; A++) {
      var P = (x(), j)[l >>> 2 >>> 0], z = (x(), j)[l + 4 >>> 2 >>> 0];
      l += 8;
      for (var H = 0; H < z; H++) {
        var q = a, ie = (x(), F)[P + H >>> 0], ye = tf[q];
        ie === 0 || ie === 10 ? ((q === 1 ? I : C)(si(ye)), ye.length = 0) : ye.push(ie);
      }
      v += z;
    }
    return (x(), j)[m >>> 2 >>> 0] = v, 0;
  }
  function rf(a) {
    return a >>> 0;
  }
  o || (function() {
    for (var a = e.numThreads - 1; a--; ) ei();
    ke.push(async () => {
      var l = (async function() {
        if (!o) return Promise.all(gt.map(Jo));
      })();
      Ce++, await l, --Ce == 0 && qe && (l = qe, qe = null, l());
    });
  })(), o || (yt = new WebAssembly.Memory({ initial: 256, maximum: 65536, shared: true }), fe()), e.wasmBinary && (g = e.wasmBinary), e.stackSave = () => de(), e.stackRestore = (a) => se(a), e.stackAlloc = (a) => jn(a), e.setValue = function(a, l, h = "i8") {
    switch (h.endsWith("*") && (h = "*"), h) {
      case "i1":
      case "i8":
        (x(), N)[a >>> 0] = l;
        break;
      case "i16":
        (x(), Z)[a >>> 1 >>> 0] = l;
        break;
      case "i32":
        (x(), D)[a >>> 2 >>> 0] = l;
        break;
      case "i64":
        (x(), J)[a >>> 3 >>> 0] = BigInt(l);
        break;
      case "float":
        (x(), Y)[a >>> 2 >>> 0] = l;
        break;
      case "double":
        (x(), L)[a >>> 3 >>> 0] = l;
        break;
      case "*":
        (x(), j)[a >>> 2 >>> 0] = l;
        break;
      default:
        M(`invalid type for setValue: ${h}`);
    }
  }, e.getValue = function(a, l = "i8") {
    switch (l.endsWith("*") && (l = "*"), l) {
      case "i1":
      case "i8":
        return (x(), N)[a >>> 0];
      case "i16":
        return (x(), Z)[a >>> 1 >>> 0];
      case "i32":
        return (x(), D)[a >>> 2 >>> 0];
      case "i64":
        return (x(), J)[a >>> 3 >>> 0];
      case "float":
        return (x(), Y)[a >>> 2 >>> 0];
      case "double":
        return (x(), L)[a >>> 3 >>> 0];
      case "*":
        return (x(), j)[a >>> 2 >>> 0];
      default:
        M(`invalid type for getValue: ${l}`);
    }
  }, e.UTF8ToString = Oe, e.stringToUTF8 = bt, e.lengthBytesUTF8 = vr;
  var Fi, qi, Er, tt, or, qn, Ki, ji, Zi, Kn, Qi, Yi, ce, ir, Xi, se, jn, de, Ji, Zn, ea, ta, ra, Qn, na, oa, ia, aa, sa, ua, da, la, ca, pa, ma, fa, ha, ga, ya, ba, _a, wa, va, $a, xa, Sa, Ta, Ia, Aa, Ca, Ea, ka, Pa, Oa, Da, Ba, za, Ma, Ra, Ua, Na, Va, La, Wa, Ga, ct, nf = [ht, tr, ni, ui, di, li, ci, pi, mi, fi, hi, gi, yi, bi, _i, wi, Oi, Di, Bi, Ui, Ni, Vi, Li, Wi, Gi, Hi], Yn = { 1124124: (a, l, h, m, v) => {
    if (e === void 0 || !e.jd) return 1;
    if ((a = Oe(Number(a >>> 0))).startsWith("./") && (a = a.substring(2)), !(a = e.jd.get(a))) return 2;
    if (l = Number(l >>> 0), h = Number(h >>> 0), m = Number(m >>> 0), l + h > a.byteLength) return 3;
    try {
      let A = a.subarray(l, l + h);
      switch (v) {
        case 0:
          (x(), F).set(A, m >>> 0);
          break;
        case 1:
          e.ae ? e.ae(m, A) : e.Td(m, A);
          break;
        default:
          return 4;
      }
      return 0;
    } catch {
      return 4;
    }
  }, 1124948: () => typeof navigator < "u" && navigator.de ? 1 : 0, 1125020: (a, l, h) => {
    e.Dd(a, (x(), F).subarray(l >>> 0, l + h >>> 0));
  }, 1125084: () => e.ce(), 1125126: (a) => {
    e.Cd(a);
  }, 1125163: () => {
    e.Md();
  }, 1125194: () => {
    e.Nd();
  }, 1125223: () => {
    e.Rd();
  }, 1125248: (a) => e.Ld(a), 1125281: (a) => e.Pd(a), 1125313: (a, l, h) => {
    e.rd(Number(a), Number(l), Number(h), true);
  }, 1125376: (a, l, h) => {
    e.rd(Number(a), Number(l), Number(h));
  }, 1125433: () => typeof wasmOffsetConverter < "u", 1125490: (a) => {
    e.ic("Abs", a, void 0);
  }, 1125541: (a) => {
    e.ic("Neg", a, void 0);
  }, 1125592: (a) => {
    e.ic("Floor", a, void 0);
  }, 1125645: (a) => {
    e.ic("Ceil", a, void 0);
  }, 1125697: (a) => {
    e.ic("Reciprocal", a, void 0);
  }, 1125755: (a) => {
    e.ic("Sqrt", a, void 0);
  }, 1125807: (a) => {
    e.ic("Exp", a, void 0);
  }, 1125858: (a) => {
    e.ic("Erf", a, void 0);
  }, 1125909: (a) => {
    e.ic("Sigmoid", a, void 0);
  }, 1125964: (a, l, h) => {
    e.ic("HardSigmoid", a, { alpha: l, beta: h });
  }, 1126043: (a) => {
    e.ic("HardSwish", a, void 0);
  }, 1126100: (a) => {
    e.ic("Log", a, void 0);
  }, 1126151: (a) => {
    e.ic("Sin", a, void 0);
  }, 1126202: (a) => {
    e.ic("Cos", a, void 0);
  }, 1126253: (a) => {
    e.ic("Tan", a, void 0);
  }, 1126304: (a) => {
    e.ic("Asin", a, void 0);
  }, 1126356: (a) => {
    e.ic("Acos", a, void 0);
  }, 1126408: (a) => {
    e.ic("Atan", a, void 0);
  }, 1126460: (a) => {
    e.ic("Sinh", a, void 0);
  }, 1126512: (a) => {
    e.ic("Cosh", a, void 0);
  }, 1126564: (a) => {
    e.ic("Asinh", a, void 0);
  }, 1126617: (a) => {
    e.ic("Acosh", a, void 0);
  }, 1126670: (a) => {
    e.ic("Atanh", a, void 0);
  }, 1126723: (a) => {
    e.ic("Tanh", a, void 0);
  }, 1126775: (a) => {
    e.ic("Not", a, void 0);
  }, 1126826: (a, l, h) => {
    e.ic("Clip", a, { min: l, max: h });
  }, 1126895: (a) => {
    e.ic("Clip", a, void 0);
  }, 1126947: (a, l) => {
    e.ic("Elu", a, { alpha: l });
  }, 1127005: (a) => {
    e.ic("Gelu", a, void 0);
  }, 1127057: (a) => {
    e.ic("Relu", a, void 0);
  }, 1127109: (a, l) => {
    e.ic("LeakyRelu", a, { alpha: l });
  }, 1127173: (a, l) => {
    e.ic("ThresholdedRelu", a, { alpha: l });
  }, 1127243: (a, l) => {
    e.ic("Cast", a, { to: l });
  }, 1127301: (a) => {
    e.ic("Add", a, void 0);
  }, 1127352: (a) => {
    e.ic("Sub", a, void 0);
  }, 1127403: (a) => {
    e.ic("Mul", a, void 0);
  }, 1127454: (a) => {
    e.ic("Div", a, void 0);
  }, 1127505: (a) => {
    e.ic("Pow", a, void 0);
  }, 1127556: (a) => {
    e.ic("Equal", a, void 0);
  }, 1127609: (a) => {
    e.ic("Greater", a, void 0);
  }, 1127664: (a) => {
    e.ic("GreaterOrEqual", a, void 0);
  }, 1127726: (a) => {
    e.ic("Less", a, void 0);
  }, 1127778: (a) => {
    e.ic("LessOrEqual", a, void 0);
  }, 1127837: (a, l, h, m, v) => {
    e.ic("ReduceMean", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1128012: (a, l, h, m, v) => {
    e.ic("ReduceMax", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1128186: (a, l, h, m, v) => {
    e.ic("ReduceMin", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1128360: (a, l, h, m, v) => {
    e.ic("ReduceProd", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1128535: (a, l, h, m, v) => {
    e.ic("ReduceSum", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1128709: (a, l, h, m, v) => {
    e.ic("ReduceL1", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1128882: (a, l, h, m, v) => {
    e.ic("ReduceL2", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1129055: (a, l, h, m, v) => {
    e.ic("ReduceLogSum", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1129232: (a, l, h, m, v) => {
    e.ic("ReduceSumSquare", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1129412: (a, l, h, m, v) => {
    e.ic("ReduceLogSumExp", a, { keepDims: !!l, noopWithEmptyAxes: !!h, axes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1129592: (a) => {
    e.ic("Where", a, void 0);
  }, 1129645: (a, l, h) => {
    e.ic("Transpose", a, { perm: l ? Array.from((x(), D).subarray(Number(l) >>> 0, Number(h) >>> 0)) : [] });
  }, 1129769: (a, l, h, m) => {
    e.ic("DepthToSpace", a, { blocksize: l, mode: Oe(h), format: m ? "NHWC" : "NCHW" });
  }, 1129902: (a, l, h, m) => {
    e.ic("DepthToSpace", a, { blocksize: l, mode: Oe(h), format: m ? "NHWC" : "NCHW" });
  }, 1130035: (a, l, h, m) => {
    e.ic("DFT", a, { axis: l, inverse: h, onesided: m });
  }, 1130127: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te, wt) => {
    e.ic("ConvTranspose", a, { format: H ? "NHWC" : "NCHW", autoPad: l, dilations: [h], group: m, kernelShape: [v], pads: [A, P], strides: [z], wIsConst: () => !!(x(), N)[q >>> 0], outputPadding: ie ? Array.from((x(), D).subarray(Number(ie) >>> 0, Number(ye) >>> 0)) : [], outputShape: Se ? Array.from((x(), D).subarray(Number(Se) >>> 0, Number(Te) >>> 0)) : [], activation: Oe(wt) });
  }, 1130560: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te) => {
    e.ic("ConvTranspose", a, { format: z ? "NHWC" : "NCHW", autoPad: l, dilations: Array.from((x(), D).subarray(Number(h) >>> 0, (Number(h) >>> 0) + 2 >>> 0)), group: m, kernelShape: Array.from((x(), D).subarray(Number(v) >>> 0, (Number(v) >>> 0) + 2 >>> 0)), pads: Array.from((x(), D).subarray(Number(A) >>> 0, (Number(A) >>> 0) + 4 >>> 0)), strides: Array.from((x(), D).subarray(Number(P) >>> 0, (Number(P) >>> 0) + 2 >>> 0)), wIsConst: () => !!(x(), N)[H >>> 0], outputPadding: q ? Array.from((x(), D).subarray(Number(q) >>> 0, Number(ie) >>> 0)) : [], outputShape: ye ? Array.from((x(), D).subarray(Number(ye) >>> 0, Number(Se) >>> 0)) : [], activation: Oe(Te) });
  }, 1131221: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te, wt) => {
    e.ic("ConvTranspose", a, { format: H ? "NHWC" : "NCHW", autoPad: l, dilations: [h], group: m, kernelShape: [v], pads: [A, P], strides: [z], wIsConst: () => !!(x(), N)[q >>> 0], outputPadding: ie ? Array.from((x(), D).subarray(Number(ie) >>> 0, Number(ye) >>> 0)) : [], outputShape: Se ? Array.from((x(), D).subarray(Number(Se) >>> 0, Number(Te) >>> 0)) : [], activation: Oe(wt) });
  }, 1131654: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te) => {
    e.ic("ConvTranspose", a, { format: z ? "NHWC" : "NCHW", autoPad: l, dilations: Array.from((x(), D).subarray(Number(h) >>> 0, (Number(h) >>> 0) + 2 >>> 0)), group: m, kernelShape: Array.from((x(), D).subarray(Number(v) >>> 0, (Number(v) >>> 0) + 2 >>> 0)), pads: Array.from((x(), D).subarray(Number(A) >>> 0, (Number(A) >>> 0) + 4 >>> 0)), strides: Array.from((x(), D).subarray(Number(P) >>> 0, (Number(P) >>> 0) + 2 >>> 0)), wIsConst: () => !!(x(), N)[H >>> 0], outputPadding: q ? Array.from((x(), D).subarray(Number(q) >>> 0, Number(ie) >>> 0)) : [], outputShape: ye ? Array.from((x(), D).subarray(Number(ye) >>> 0, Number(Se) >>> 0)) : [], activation: Oe(Te) });
  }, 1132315: (a, l) => {
    e.ic("GlobalAveragePool", a, { format: l ? "NHWC" : "NCHW" });
  }, 1132406: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te) => {
    e.ic("AveragePool", a, { format: Te ? "NHWC" : "NCHW", auto_pad: l, ceil_mode: h, count_include_pad: m, storage_order: v, dilations: A ? Array.from((x(), D).subarray(Number(A) >>> 0, Number(P) >>> 0)) : [], kernel_shape: z ? Array.from((x(), D).subarray(Number(z) >>> 0, Number(H) >>> 0)) : [], pads: q ? Array.from((x(), D).subarray(Number(q) >>> 0, Number(ie) >>> 0)) : [], strides: ye ? Array.from((x(), D).subarray(Number(ye) >>> 0, Number(Se) >>> 0)) : [] });
  }, 1132885: (a, l) => {
    e.ic("GlobalAveragePool", a, { format: l ? "NHWC" : "NCHW" });
  }, 1132976: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te) => {
    e.ic("AveragePool", a, { format: Te ? "NHWC" : "NCHW", auto_pad: l, ceil_mode: h, count_include_pad: m, storage_order: v, dilations: A ? Array.from((x(), D).subarray(Number(A) >>> 0, Number(P) >>> 0)) : [], kernel_shape: z ? Array.from((x(), D).subarray(Number(z) >>> 0, Number(H) >>> 0)) : [], pads: q ? Array.from((x(), D).subarray(Number(q) >>> 0, Number(ie) >>> 0)) : [], strides: ye ? Array.from((x(), D).subarray(Number(ye) >>> 0, Number(Se) >>> 0)) : [] });
  }, 1133455: (a, l) => {
    e.ic("GlobalMaxPool", a, { format: l ? "NHWC" : "NCHW" });
  }, 1133542: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te) => {
    e.ic("MaxPool", a, { format: Te ? "NHWC" : "NCHW", auto_pad: l, ceil_mode: h, count_include_pad: m, storage_order: v, dilations: A ? Array.from((x(), D).subarray(Number(A) >>> 0, Number(P) >>> 0)) : [], kernel_shape: z ? Array.from((x(), D).subarray(Number(z) >>> 0, Number(H) >>> 0)) : [], pads: q ? Array.from((x(), D).subarray(Number(q) >>> 0, Number(ie) >>> 0)) : [], strides: ye ? Array.from((x(), D).subarray(Number(ye) >>> 0, Number(Se) >>> 0)) : [] });
  }, 1134017: (a, l) => {
    e.ic("GlobalMaxPool", a, { format: l ? "NHWC" : "NCHW" });
  }, 1134104: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te) => {
    e.ic("MaxPool", a, { format: Te ? "NHWC" : "NCHW", auto_pad: l, ceil_mode: h, count_include_pad: m, storage_order: v, dilations: A ? Array.from((x(), D).subarray(Number(A) >>> 0, Number(P) >>> 0)) : [], kernel_shape: z ? Array.from((x(), D).subarray(Number(z) >>> 0, Number(H) >>> 0)) : [], pads: q ? Array.from((x(), D).subarray(Number(q) >>> 0, Number(ie) >>> 0)) : [], strides: ye ? Array.from((x(), D).subarray(Number(ye) >>> 0, Number(Se) >>> 0)) : [] });
  }, 1134579: (a, l, h, m, v) => {
    e.ic("Gemm", a, { alpha: l, beta: h, transA: m, transB: v });
  }, 1134683: (a) => {
    e.ic("MatMul", a, void 0);
  }, 1134737: (a, l, h, m) => {
    e.ic("ArgMax", a, { keepDims: !!l, selectLastIndex: !!h, axis: m });
  }, 1134845: (a, l, h, m) => {
    e.ic("ArgMin", a, { keepDims: !!l, selectLastIndex: !!h, axis: m });
  }, 1134953: (a, l) => {
    e.ic("Softmax", a, { axis: l });
  }, 1135016: (a, l) => {
    e.ic("Concat", a, { axis: l });
  }, 1135076: (a, l, h, m, v) => {
    e.ic("Split", a, { axis: l, numOutputs: h, splitSizes: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1135232: (a) => {
    e.ic("Expand", a, void 0);
  }, 1135286: (a, l) => {
    e.ic("Gather", a, { axis: Number(l) });
  }, 1135357: (a, l) => {
    e.ic("GatherElements", a, { axis: Number(l) });
  }, 1135436: (a, l) => {
    e.ic("GatherND", a, { batch_dims: Number(l) });
  }, 1135515: (a, l, h, m, v, A, P, z, H, q, ie) => {
    e.ic("Resize", a, { antialias: l, axes: h ? Array.from((x(), D).subarray(Number(h) >>> 0, Number(m) >>> 0)) : [], coordinateTransformMode: Oe(v), cubicCoeffA: A, excludeOutside: P, extrapolationValue: z, keepAspectRatioPolicy: Oe(H), mode: Oe(q), nearestMode: Oe(ie) });
  }, 1135877: (a, l, h, m, v, A, P) => {
    e.ic("Slice", a, { starts: l ? Array.from((x(), D).subarray(Number(l) >>> 0, Number(h) >>> 0)) : [], ends: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [], axes: A ? Array.from((x(), D).subarray(Number(A) >>> 0, Number(P) >>> 0)) : [] });
  }, 1136141: (a) => {
    e.ic("Tile", a, void 0);
  }, 1136193: (a, l, h) => {
    e.ic("InstanceNormalization", a, { epsilon: l, format: h ? "NHWC" : "NCHW" });
  }, 1136307: (a, l, h) => {
    e.ic("InstanceNormalization", a, { epsilon: l, format: h ? "NHWC" : "NCHW" });
  }, 1136421: (a) => {
    e.ic("Range", a, void 0);
  }, 1136474: (a, l) => {
    e.ic("Einsum", a, { equation: Oe(l) });
  }, 1136555: (a, l, h, m, v) => {
    e.ic("Pad", a, { mode: l, value: h, pads: m ? Array.from((x(), D).subarray(Number(m) >>> 0, Number(v) >>> 0)) : [] });
  }, 1136698: (a, l, h, m, v, A) => {
    e.ic("BatchNormalization", a, { epsilon: l, momentum: h, spatial: !!v, trainingMode: !!m, format: A ? "NHWC" : "NCHW" });
  }, 1136867: (a, l, h, m, v, A) => {
    e.ic("BatchNormalization", a, { epsilon: l, momentum: h, spatial: !!v, trainingMode: !!m, format: A ? "NHWC" : "NCHW" });
  }, 1137036: (a, l, h) => {
    e.ic("CumSum", a, { exclusive: Number(l), reverse: Number(h) });
  }, 1137133: (a, l, h) => {
    e.ic("DequantizeLinear", a, { axis: l, blockSize: h });
  }, 1137223: (a, l, h, m, v) => {
    e.ic("GridSample", a, { align_corners: l, mode: Oe(h), padding_mode: Oe(m), format: v ? "NHWC" : "NCHW" });
  }, 1137393: (a, l, h, m, v) => {
    e.ic("GridSample", a, { align_corners: l, mode: Oe(h), padding_mode: Oe(m), format: v ? "NHWC" : "NCHW" });
  }, 1137563: (a, l) => {
    e.ic("ScatterND", a, { reduction: Oe(l) });
  }, 1137648: (a, l, h, m, v, A, P, z, H) => {
    e.ic("Attention", a, { numHeads: l, isUnidirectional: h, maskFilterValue: m, scale: v, doRotary: A, qkvHiddenSizes: P ? Array.from((x(), D).subarray(Number(z) >>> 0, Number(z) + P >>> 0)) : [], pastPresentShareBuffer: !!H });
  }, 1137920: (a) => {
    e.ic("BiasAdd", a, void 0);
  }, 1137975: (a) => {
    e.ic("BiasSplitGelu", a, void 0);
  }, 1138036: (a) => {
    e.ic("FastGelu", a, void 0);
  }, 1138092: (a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te, wt, Xn) => {
    e.ic("Conv", a, { format: ye ? "NHWC" : "NCHW", auto_pad: l, dilations: h ? Array.from((x(), D).subarray(Number(h) >>> 0, Number(m) >>> 0)) : [], group: v, kernel_shape: A ? Array.from((x(), D).subarray(Number(A) >>> 0, Number(P) >>> 0)) : [], pads: z ? Array.from((x(), D).subarray(Number(z) >>> 0, Number(H) >>> 0)) : [], strides: q ? Array.from((x(), D).subarray(Number(q) >>> 0, Number(ie) >>> 0)) : [], w_is_const: () => !!(x(), N)[Number(Se) >>> 0], activation: Oe(Te), activation_params: wt ? Array.from((x(), Y).subarray(Number(wt) >>> 0, Number(Xn) >>> 0)) : [] });
  }, 1138676: (a) => {
    e.ic("Gelu", a, void 0);
  }, 1138728: (a, l, h, m, v, A, P, z, H) => {
    e.ic("GroupQueryAttention", a, { numHeads: l, kvNumHeads: h, scale: m, softcap: v, doRotary: A, rotaryInterleaved: P, smoothSoftmax: z, localWindowSize: H });
  }, 1138945: (a, l, h, m) => {
    e.ic("LayerNormalization", a, { axis: l, epsilon: h, simplified: !!m });
  }, 1139056: (a, l, h, m) => {
    e.ic("LayerNormalization", a, { axis: l, epsilon: h, simplified: !!m });
  }, 1139167: (a, l, h, m, v, A) => {
    e.ic("MatMulNBits", a, { k: l, n: h, accuracyLevel: m, bits: v, blockSize: A });
  }, 1139294: (a, l, h, m, v, A) => {
    e.ic("MultiHeadAttention", a, { numHeads: l, isUnidirectional: h, maskFilterValue: m, scale: v, doRotary: A });
  }, 1139453: (a, l) => {
    e.ic("QuickGelu", a, { alpha: l });
  }, 1139517: (a, l, h, m, v) => {
    e.ic("RotaryEmbedding", a, { interleaved: !!l, numHeads: h, rotaryEmbeddingDim: m, scale: v });
  }, 1139656: (a, l, h) => {
    e.ic("SkipLayerNormalization", a, { epsilon: l, simplified: !!h });
  }, 1139758: (a, l, h) => {
    e.ic("SkipLayerNormalization", a, { epsilon: l, simplified: !!h });
  }, 1139860: (a, l, h, m) => {
    e.ic("GatherBlockQuantized", a, { gatherAxis: l, quantizeAxis: h, blockSize: m });
  }, 1139981: (a) => {
    e.Qd(a);
  }, 1140015: (a, l) => e.Sd(Number(a), Number(l), e.hd.Vd, e.hd.errors) };
  function of(a, l, h) {
    return Ai(async () => {
      await e.Od(Number(a), Number(l), Number(h));
    });
  }
  function af() {
    return typeof wasmOffsetConverter < "u";
  }
  function sf(a, l, h, m) {
    var v = de();
    try {
      return ca(a, l, h, m);
    } catch (A) {
      if (se(v), A !== A + 0) throw A;
      ce(1, 0);
    }
  }
  function uf(a, l, h) {
    var m = de();
    try {
      return da(a, l, h);
    } catch (v) {
      if (se(m), v !== v + 0) throw v;
      ce(1, 0);
    }
  }
  function df(a) {
    var l = de();
    try {
      sa(a);
    } catch (h) {
      if (se(l), h !== h + 0) throw h;
      ce(1, 0);
    }
  }
  function lf(a, l) {
    var h = de();
    try {
      return Qn(a, l);
    } catch (m) {
      if (se(h), m !== m + 0) throw m;
      ce(1, 0);
    }
  }
  function cf(a, l, h) {
    var m = de();
    try {
      ra(a, l, h);
    } catch (v) {
      if (se(m), v !== v + 0) throw v;
      ce(1, 0);
    }
  }
  function pf(a, l, h, m) {
    var v = de();
    try {
      return ga(a, l, h, m);
    } catch (A) {
      if (se(v), A !== A + 0) throw A;
      ce(1, 0);
    }
  }
  function mf(a, l) {
    var h = de();
    try {
      pa(a, l);
    } catch (m) {
      if (se(h), m !== m + 0) throw m;
      ce(1, 0);
    }
  }
  function ff(a, l, h, m, v, A, P) {
    var z = de();
    try {
      return la(a, l, h, m, v, A, P);
    } catch (H) {
      if (se(z), H !== H + 0) throw H;
      ce(1, 0);
    }
  }
  function hf(a, l, h, m, v, A) {
    var P = de();
    try {
      na(a, l, h, m, v, A);
    } catch (z) {
      if (se(P), z !== z + 0) throw z;
      ce(1, 0);
    }
  }
  function gf(a, l, h, m) {
    var v = de();
    try {
      ia(a, l, h, m);
    } catch (A) {
      if (se(v), A !== A + 0) throw A;
      ce(1, 0);
    }
  }
  function yf(a, l, h, m, v) {
    var A = de();
    try {
      ua(a, l, h, m, v);
    } catch (P) {
      if (se(A), P !== P + 0) throw P;
      ce(1, 0);
    }
  }
  function bf(a, l, h, m, v, A, P) {
    var z = de();
    try {
      fa(a, l, h, m, v, A, P);
    } catch (H) {
      if (se(z), H !== H + 0) throw H;
      ce(1, 0);
    }
  }
  function _f(a, l, h, m, v, A, P) {
    var z = de();
    try {
      ha(a, l, h, m, v, A, P);
    } catch (H) {
      if (se(z), H !== H + 0) throw H;
      ce(1, 0);
    }
  }
  function wf(a, l, h, m, v, A, P, z) {
    var H = de();
    try {
      wa(a, l, h, m, v, A, P, z);
    } catch (q) {
      if (se(H), q !== q + 0) throw q;
      ce(1, 0);
    }
  }
  function vf(a, l, h, m, v) {
    var A = de();
    try {
      return ma(a, l, h, m, v);
    } catch (P) {
      if (se(A), P !== P + 0) throw P;
      ce(1, 0);
    }
  }
  function $f(a, l, h) {
    var m = de();
    try {
      return aa(a, l, h);
    } catch (v) {
      if (se(m), v !== v + 0) throw v;
      ce(1, 0);
    }
  }
  function xf(a, l, h, m, v, A, P, z) {
    var H = de();
    try {
      va(a, l, h, m, v, A, P, z);
    } catch (q) {
      if (se(H), q !== q + 0) throw q;
      ce(1, 0);
    }
  }
  function Sf(a, l, h, m, v, A, P, z, H, q, ie, ye) {
    var Se = de();
    try {
      ya(a, l, h, m, v, A, P, z, H, q, ie, ye);
    } catch (Te) {
      if (se(Se), Te !== Te + 0) throw Te;
      ce(1, 0);
    }
  }
  function Tf(a, l, h) {
    var m = de();
    try {
      return $a(a, l, h);
    } catch (v) {
      if (se(m), v !== v + 0) throw v;
      return ce(1, 0), 0n;
    }
  }
  function If(a, l, h, m, v, A, P, z, H) {
    var q = de();
    try {
      oa(a, l, h, m, v, A, P, z, H);
    } catch (ie) {
      if (se(q), ie !== ie + 0) throw ie;
      ce(1, 0);
    }
  }
  function Af(a) {
    var l = de();
    try {
      return xa(a);
    } catch (h) {
      if (se(l), h !== h + 0) throw h;
      ce(1, 0);
    }
  }
  function Cf(a, l) {
    var h = de();
    try {
      return Ua(a, l);
    } catch (m) {
      if (se(h), m !== m + 0) throw m;
      return ce(1, 0), 0n;
    }
  }
  function Ef(a, l, h, m) {
    var v = de();
    try {
      return Sa(a, l, h, m);
    } catch (A) {
      if (se(v), A !== A + 0) throw A;
      ce(1, 0);
    }
  }
  function kf(a, l, h, m, v, A, P) {
    var z = de();
    try {
      Na(a, l, h, m, v, A, P);
    } catch (H) {
      if (se(z), H !== H + 0) throw H;
      ce(1, 0);
    }
  }
  function Pf(a) {
    var l = de();
    try {
      return Ta(a);
    } catch (h) {
      if (se(l), h !== h + 0) throw h;
      return ce(1, 0), 0n;
    }
  }
  function Of(a, l, h, m, v) {
    var A = de();
    try {
      return Pa(a, l, h, m, v);
    } catch (P) {
      if (se(A), P !== P + 0) throw P;
      ce(1, 0);
    }
  }
  function Df(a, l, h, m, v, A) {
    var P = de();
    try {
      return Oa(a, l, h, m, v, A);
    } catch (z) {
      if (se(P), z !== z + 0) throw z;
      ce(1, 0);
    }
  }
  function Bf(a, l, h, m, v, A) {
    var P = de();
    try {
      return ba(a, l, h, m, v, A);
    } catch (z) {
      if (se(P), z !== z + 0) throw z;
      ce(1, 0);
    }
  }
  function zf(a, l, h, m, v, A) {
    var P = de();
    try {
      return Da(a, l, h, m, v, A);
    } catch (z) {
      if (se(P), z !== z + 0) throw z;
      ce(1, 0);
    }
  }
  function Mf(a, l, h, m, v, A, P, z) {
    var H = de();
    try {
      return _a(a, l, h, m, v, A, P, z);
    } catch (q) {
      if (se(H), q !== q + 0) throw q;
      ce(1, 0);
    }
  }
  function Rf(a, l, h, m, v) {
    var A = de();
    try {
      return Ba(a, l, h, m, v);
    } catch (P) {
      if (se(A), P !== P + 0) throw P;
      return ce(1, 0), 0n;
    }
  }
  function Uf(a, l, h, m) {
    var v = de();
    try {
      return za(a, l, h, m);
    } catch (A) {
      if (se(v), A !== A + 0) throw A;
      ce(1, 0);
    }
  }
  function Nf(a, l, h, m) {
    var v = de();
    try {
      return Ma(a, l, h, m);
    } catch (A) {
      if (se(v), A !== A + 0) throw A;
      ce(1, 0);
    }
  }
  function Vf(a, l, h, m, v, A, P, z, H, q, ie, ye) {
    var Se = de();
    try {
      return Ra(a, l, h, m, v, A, P, z, H, q, ie, ye);
    } catch (Te) {
      if (se(Se), Te !== Te + 0) throw Te;
      ce(1, 0);
    }
  }
  function Lf(a, l, h, m, v, A, P, z, H, q, ie) {
    var ye = de();
    try {
      Ea(a, l, h, m, v, A, P, z, H, q, ie);
    } catch (Se) {
      if (se(ye), Se !== Se + 0) throw Se;
      ce(1, 0);
    }
  }
  function Wf(a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te, wt, Xn) {
    var qf = de();
    try {
      ka(a, l, h, m, v, A, P, z, H, q, ie, ye, Se, Te, wt, Xn);
    } catch (Jn) {
      if (se(qf), Jn !== Jn + 0) throw Jn;
      ce(1, 0);
    }
  }
  function Gf(a, l, h) {
    var m = de();
    try {
      return Ia(a, l, h);
    } catch (v) {
      if (se(m), v !== v + 0) throw v;
      ce(1, 0);
    }
  }
  function Hf(a, l, h) {
    var m = de();
    try {
      return Aa(a, l, h);
    } catch (v) {
      if (se(m), v !== v + 0) throw v;
      ce(1, 0);
    }
  }
  function Ff(a, l, h, m) {
    var v = de();
    try {
      Ca(a, l, h, m);
    } catch (A) {
      if (se(v), A !== A + 0) throw A;
      ce(1, 0);
    }
  }
  function kr() {
    if (0 < Ce) qe = kr;
    else if (o) $?.(e), ue();
    else {
      for (var a = ke; 0 < a.length; ) a.shift()(e);
      0 < Ce ? qe = kr : (e.calledRun = true, E || (ue(), $?.(e)));
    }
  }
  return o || (ct = await he(), kr()), e.PTR_SIZE = 4, be ? e : new Promise((a, l) => {
    $ = a, T = l;
  });
}
var eh;
var th;
var Es = V(() => {
  "use strict";
  eh = As, th = globalThis.self?.name?.startsWith("em-pthread");
  th && As();
});
var Os;
var lo;
var rh;
var We;
var Ds;
var uo;
var nh;
var oh;
var Bs;
var ih;
var ks;
var zs;
var Ps;
var Ms;
var Rr = V(() => {
  "use strict";
  Mr();
  Os = typeof location > "u" ? void 0 : location.origin, lo = import.meta.url > "file:" && import.meta.url < "file;", rh = () => {
    if (true) {
      if (lo) {
        let t = URL;
        return new URL(new t("ort.bundle.min.mjs", import.meta.url).href, Os).href;
      }
      return import.meta.url;
    }
  }, We = rh(), Ds = () => {
    if (We && !We.startsWith("blob:")) return We.substring(0, We.lastIndexOf("/") + 1);
  }, uo = (t, e) => {
    try {
      let r = e ?? We;
      return (r ? new URL(t, r) : new URL(t)).origin === Os;
    } catch {
      return false;
    }
  }, nh = (t, e) => {
    let r = e ?? We;
    try {
      return (r ? new URL(t, r) : new URL(t)).href;
    } catch {
      return;
    }
  }, oh = (t, e) => `${e ?? "./"}${t}`, Bs = async (t) => {
    let r = await (await fetch(t, { credentials: "same-origin" })).blob();
    return URL.createObjectURL(r);
  }, ih = async (t) => (await import(
    /*webpackIgnore:true*/
    /*@vite-ignore*/
    t
  )).default, ks = (Is(), ar(Ts)).default, zs = async () => {
    if (!We) throw new Error("Failed to load proxy worker: cannot determine the script source URL.");
    if (uo(We)) return [void 0, ks()];
    let t = await Bs(We);
    return [t, ks(t)];
  }, Ps = (Es(), ar(Cs)).default, Ms = async (t, e, r, n) => {
    let o = Ps && !(t || e);
    if (o) if (We) o = uo(We) || n && !r;
    else if (n && !r) o = true;
    else throw new Error("cannot determine the script source URL.");
    if (o) return [void 0, Ps];
    {
      let i = "ort-wasm-simd-threaded.jsep.mjs", u = t ?? nh(i, e), s = r && u && !uo(u, e), d = s ? await Bs(u) : u ?? oh(i, e);
      return [s ? d : void 0, await ih(d)];
    }
  };
});
var co;
var po;
var qr;
var Rs;
var ah;
var sh;
var uh;
var Ur;
var pe;
var St = V(() => {
  "use strict";
  Rr();
  po = false, qr = false, Rs = false, ah = () => {
    if (typeof SharedArrayBuffer > "u") return false;
    try {
      return typeof MessageChannel < "u" && new MessageChannel().port1.postMessage(new SharedArrayBuffer(1)), WebAssembly.validate(new Uint8Array([0, 97, 115, 109, 1, 0, 0, 0, 1, 4, 1, 96, 0, 0, 3, 2, 1, 0, 5, 4, 1, 3, 1, 1, 10, 11, 1, 9, 0, 65, 0, 254, 16, 2, 0, 26, 11]));
    } catch {
      return false;
    }
  }, sh = () => {
    try {
      return WebAssembly.validate(new Uint8Array([0, 97, 115, 109, 1, 0, 0, 0, 1, 4, 1, 96, 0, 0, 3, 2, 1, 0, 10, 30, 1, 28, 0, 65, 0, 253, 15, 253, 12, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 253, 186, 1, 26, 11]));
    } catch {
      return false;
    }
  }, uh = () => {
    try {
      return WebAssembly.validate(new Uint8Array([0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 123, 3, 2, 1, 0, 10, 19, 1, 17, 0, 65, 1, 253, 15, 65, 2, 253, 15, 65, 3, 253, 15, 253, 147, 2, 11]));
    } catch {
      return false;
    }
  }, Ur = async (t) => {
    if (po) return Promise.resolve();
    if (qr) throw new Error("multiple calls to 'initializeWebAssembly()' detected.");
    if (Rs) throw new Error("previous call to 'initializeWebAssembly()' failed.");
    qr = true;
    let e = t.initTimeout, r = t.numThreads;
    if (t.simd !== false) {
      if (t.simd === "relaxed") {
        if (!uh()) throw new Error("Relaxed WebAssembly SIMD is not supported in the current environment.");
      } else if (!sh()) throw new Error("WebAssembly SIMD is not supported in the current environment.");
    }
    let n = ah();
    r > 1 && !n && (typeof self < "u" && !self.crossOriginIsolated && console.warn("env.wasm.numThreads is set to " + r + ", but this will not work unless you enable crossOriginIsolated mode. See https://web.dev/cross-origin-isolation-guide/ for more info."), console.warn("WebAssembly multi-threading is not supported in the current environment. Falling back to single-threading."), t.numThreads = r = 1);
    let o = t.wasmPaths, i = typeof o == "string" ? o : void 0, u = o?.mjs, s = u?.href ?? u, d = o?.wasm, c = d?.href ?? d, p = t.wasmBinary, [f, g] = await Ms(s, i, r > 1, !!p || !!c), b = false, y = [];
    if (e > 0 && y.push(new Promise(($) => {
      setTimeout(() => {
        b = true, $();
      }, e);
    })), y.push(new Promise(($, T) => {
      let _ = { numThreads: r };
      if (p) _.wasmBinary = p, _.locateFile = (w) => w;
      else if (c || i) _.locateFile = (w) => c ?? i + w;
      else if (s && s.indexOf("blob:") !== 0) _.locateFile = (w) => new URL(w, s).href;
      else if (f) {
        let w = Ds();
        w && (_.locateFile = (S) => w + S);
      }
      g(_).then((w) => {
        qr = false, po = true, co = w, $(), f && URL.revokeObjectURL(f);
      }, (w) => {
        qr = false, Rs = true, T(w);
      });
    })), await Promise.race(y), b) throw new Error(`WebAssembly backend initializing failed due to timeout: ${e}ms`);
  }, pe = () => {
    if (po && co) return co;
    throw new Error("WebAssembly is not initialized yet.");
  };
});
var Ge;
var lr;
var me;
var Kr = V(() => {
  "use strict";
  St();
  Ge = (t, e) => {
    let r = pe(), n = r.lengthBytesUTF8(t) + 1, o = r._malloc(n);
    return r.stringToUTF8(t, o, n), e.push(o), o;
  }, lr = (t, e, r, n) => {
    if (typeof t == "object" && t !== null) {
      if (r.has(t)) throw new Error("Circular reference in options");
      r.add(t);
    }
    Object.entries(t).forEach(([o, i]) => {
      let u = e ? e + o : o;
      if (typeof i == "object") lr(i, u + ".", r, n);
      else if (typeof i == "string" || typeof i == "number") n(u, i.toString());
      else if (typeof i == "boolean") n(u, i ? "1" : "0");
      else throw new Error(`Can't handle extra config type: ${typeof i}`);
    });
  }, me = (t) => {
    let e = pe(), r = e.stackSave();
    try {
      let n = e.PTR_SIZE, o = e.stackAlloc(2 * n);
      e._OrtGetLastError(o, o + n);
      let i = Number(e.getValue(o, n === 4 ? "i32" : "i64")), u = e.getValue(o + n, "*"), s = u ? e.UTF8ToString(u) : "";
      throw new Error(`${t} ERROR_CODE: ${i}, ERROR_MESSAGE: ${s}`);
    } finally {
      e.stackRestore(r);
    }
  };
});
var Us;
var Ns = V(() => {
  "use strict";
  St();
  Kr();
  Us = (t, e) => {
    let r = pe(), n = 0, o = [], i = t || {};
    try {
      if (t?.logSeverityLevel === void 0) i.logSeverityLevel = 2;
      else if (typeof t.logSeverityLevel != "number" || !Number.isInteger(t.logSeverityLevel) || t.logSeverityLevel < 0 || t.logSeverityLevel > 4) throw new Error(`log severity level is not valid: ${t.logSeverityLevel}`);
      if (t?.logVerbosityLevel === void 0) i.logVerbosityLevel = 0;
      else if (typeof t.logVerbosityLevel != "number" || !Number.isInteger(t.logVerbosityLevel)) throw new Error(`log verbosity level is not valid: ${t.logVerbosityLevel}`);
      t?.terminate === void 0 && (i.terminate = false);
      let u = 0;
      t?.tag !== void 0 && (u = Ge(t.tag, o)), n = r._OrtCreateRunOptions(i.logSeverityLevel, i.logVerbosityLevel, !!i.terminate, u), n === 0 && me("Can't create run options."), t?.extra !== void 0 && lr(t.extra, "", /* @__PURE__ */ new WeakSet(), (s, d) => {
        let c = Ge(s, o), p = Ge(d, o);
        r._OrtAddRunConfigEntry(n, c, p) !== 0 && me(`Can't set a run config entry: ${s} - ${d}.`);
      });
      for (let s of e) r._OrtRunOptionsAddActiveLoraAdapter(n, s) !== 0 && me("Can't add an active LoRA adapter.");
      return [n, o];
    } catch (u) {
      throw n !== 0 && r._OrtReleaseRunOptions(n), o.forEach((s) => r._free(s)), u;
    }
  };
});
var dh;
var lh;
var ch;
var qt;
var ph;
var Vs;
var Ls = V(() => {
  "use strict";
  St();
  Kr();
  dh = (t) => {
    switch (t) {
      case "disabled":
        return 0;
      case "basic":
        return 1;
      case "extended":
        return 2;
      case "layout":
        return 3;
      case "all":
        return 99;
      default:
        throw new Error(`unsupported graph optimization level: ${t}`);
    }
  }, lh = (t) => {
    switch (t) {
      case "sequential":
        return 0;
      case "parallel":
        return 1;
      default:
        throw new Error(`unsupported execution mode: ${t}`);
    }
  }, ch = (t) => {
    t.extra || (t.extra = {}), t.extra.session || (t.extra.session = {});
    let e = t.extra.session;
    e.use_ort_model_bytes_directly || (e.use_ort_model_bytes_directly = "1"), t.executionProviders && t.executionProviders.some((r) => (typeof r == "string" ? r : r.name) === "webgpu") && (t.enableMemPattern = false);
  }, qt = (t, e, r, n) => {
    let o = Ge(e, n), i = Ge(r, n);
    pe()._OrtAddSessionConfigEntry(t, o, i) !== 0 && me(`Can't set a session config entry: ${e} - ${r}.`);
  }, ph = async (t, e, r) => {
    let n = e.executionProviders;
    for (let o of n) {
      let i = typeof o == "string" ? o : o.name, u = [], s;
      switch (i) {
        case "webnn":
          if (i = "WEBNN", qt(t, "session.disable_quant_qdq", "1", r), qt(t, "session.disable_qdq_constant_folding", "1", r), typeof o != "string") {
            let b = o?.deviceType;
            b && qt(t, "deviceType", b, r);
          }
          break;
        case "webgpu":
          if (i = "JS", typeof o != "string") {
            let g = o;
            if (g?.preferredLayout) {
              if (g.preferredLayout !== "NCHW" && g.preferredLayout !== "NHWC") throw new Error(`preferredLayout must be either 'NCHW' or 'NHWC': ${g.preferredLayout}`);
              qt(t, "preferredLayout", g.preferredLayout, r);
            }
          }
          break;
        case "wasm":
        case "cpu":
          continue;
        default:
          throw new Error(`not supported execution provider: ${i}`);
      }
      let d = u.length, c = 0, p = 0;
      if (d > 0) {
        c = pe()._malloc(d * pe().PTR_SIZE), r.push(c), p = pe()._malloc(d * pe().PTR_SIZE), r.push(p);
        for (let g = 0; g < d; g++) pe().setValue(c + g * pe().PTR_SIZE, u[g][0], "*"), pe().setValue(p + g * pe().PTR_SIZE, u[g][1], "*");
      }
      let f;
      if (s !== void 0) {
        let g = pe()._malloc(pe().PTR_SIZE);
        r.push(g), pe().setValue(g, s[0], "*"), f = await pe()._OrtAppendExecutionProviderV2(t, g, 1, c, p, d);
      } else {
        let g = Ge(i, r);
        f = await pe()._OrtAppendExecutionProvider(t, g, c, p, d);
      }
      f !== 0 && me(`Can't append execution provider: ${i}.`);
    }
  }, Vs = async (t) => {
    let e = pe(), r = 0, n = [], o = t || {};
    ch(o);
    try {
      let i = dh(o.graphOptimizationLevel ?? "all"), u = lh(o.executionMode ?? "sequential"), s = typeof o.logId == "string" ? Ge(o.logId, n) : 0, d = o.logSeverityLevel ?? 2;
      if (!Number.isInteger(d) || d < 0 || d > 4) throw new Error(`log severity level is not valid: ${d}`);
      let c = o.logVerbosityLevel ?? 0;
      if (!Number.isInteger(c) || c < 0 || c > 4) throw new Error(`log verbosity level is not valid: ${c}`);
      let p = typeof o.optimizedModelFilePath == "string" ? Ge(o.optimizedModelFilePath, n) : 0;
      if (r = e._OrtCreateSessionOptions(i, !!o.enableCpuMemArena, !!o.enableMemPattern, u, !!o.enableProfiling, 0, s, d, c, p), r === 0 && me("Can't create session options."), o.executionProviders && await ph(r, o, n), o.enableGraphCapture !== void 0) {
        if (typeof o.enableGraphCapture != "boolean") throw new Error(`enableGraphCapture must be a boolean value: ${o.enableGraphCapture}`);
        qt(r, "enableGraphCapture", o.enableGraphCapture.toString(), n);
      }
      if (o.freeDimensionOverrides) for (let [f, g] of Object.entries(o.freeDimensionOverrides)) {
        if (typeof f != "string") throw new Error(`free dimension override name must be a string: ${f}`);
        if (typeof g != "number" || !Number.isInteger(g) || g < 0) throw new Error(`free dimension override value must be a non-negative integer: ${g}`);
        let b = Ge(f, n);
        e._OrtAddFreeDimensionOverride(r, b, g) !== 0 && me(`Can't set a free dimension override: ${f} - ${g}.`);
      }
      return o.extra !== void 0 && lr(o.extra, "", /* @__PURE__ */ new WeakSet(), (f, g) => {
        qt(r, f, g, n);
      }), [r, n];
    } catch (i) {
      throw r !== 0 && e._OrtReleaseSessionOptions(r) !== 0 && me("Can't release session options."), n.forEach((u) => e._free(u)), i;
    }
  };
});
var Tt;
var rt;
var It;
var Kt;
var cr;
var jr;
var Zr;
var mo;
var X = V(() => {
  "use strict";
  Tt = (t) => {
    switch (t) {
      case "int8":
        return 3;
      case "uint8":
        return 2;
      case "bool":
        return 9;
      case "int16":
        return 5;
      case "uint16":
        return 4;
      case "int32":
        return 6;
      case "uint32":
        return 12;
      case "float16":
        return 10;
      case "float32":
        return 1;
      case "float64":
        return 11;
      case "string":
        return 8;
      case "int64":
        return 7;
      case "uint64":
        return 13;
      case "int4":
        return 22;
      case "uint4":
        return 21;
      default:
        throw new Error(`unsupported data type: ${t}`);
    }
  }, rt = (t) => {
    switch (t) {
      case 3:
        return "int8";
      case 2:
        return "uint8";
      case 9:
        return "bool";
      case 5:
        return "int16";
      case 4:
        return "uint16";
      case 6:
        return "int32";
      case 12:
        return "uint32";
      case 10:
        return "float16";
      case 1:
        return "float32";
      case 11:
        return "float64";
      case 8:
        return "string";
      case 7:
        return "int64";
      case 13:
        return "uint64";
      case 22:
        return "int4";
      case 21:
        return "uint4";
      default:
        throw new Error(`unsupported data type: ${t}`);
    }
  }, It = (t, e) => {
    let r = [-1, 4, 1, 1, 2, 2, 4, 8, -1, 1, 2, 8, 4, 8, -1, -1, -1, -1, -1, -1, -1, 0.5, 0.5][t], n = typeof e == "number" ? e : e.reduce((o, i) => o * i, 1);
    return r > 0 ? Math.ceil(n * r) : void 0;
  }, Kt = (t) => {
    switch (t) {
      case "float16":
        return typeof Float16Array < "u" ? Float16Array : Uint16Array;
      case "float32":
        return Float32Array;
      case "uint8":
        return Uint8Array;
      case "int8":
        return Int8Array;
      case "uint16":
        return Uint16Array;
      case "int16":
        return Int16Array;
      case "int32":
        return Int32Array;
      case "bool":
        return Uint8Array;
      case "float64":
        return Float64Array;
      case "uint32":
        return Uint32Array;
      case "int64":
        return BigInt64Array;
      case "uint64":
        return BigUint64Array;
      default:
        throw new Error(`unsupported type: ${t}`);
    }
  }, cr = (t) => {
    switch (t) {
      case "verbose":
        return 0;
      case "info":
        return 1;
      case "warning":
        return 2;
      case "error":
        return 3;
      case "fatal":
        return 4;
      default:
        throw new Error(`unsupported logging level: ${t}`);
    }
  }, jr = (t) => t === "float32" || t === "float16" || t === "int32" || t === "int64" || t === "uint32" || t === "uint8" || t === "bool" || t === "uint4" || t === "int4", Zr = (t) => t === "float32" || t === "float16" || t === "int32" || t === "int64" || t === "uint32" || t === "uint64" || t === "int8" || t === "uint8" || t === "bool" || t === "uint4" || t === "int4", mo = (t) => {
    switch (t) {
      case "none":
        return 0;
      case "cpu":
        return 1;
      case "cpu-pinned":
        return 2;
      case "texture":
        return 3;
      case "gpu-buffer":
        return 4;
      case "ml-tensor":
        return 5;
      default:
        throw new Error(`unsupported data location: ${t}`);
    }
  };
});
var Mt;
var Qr = V(() => {
  "use strict";
  Mr();
  Mt = async (t) => {
    if (typeof t == "string") if (false) try {
      let { readFile: e } = to("node:fs/promises");
      return new Uint8Array(await e(t));
    } catch (e) {
      if (e.code === "ERR_FS_FILE_TOO_LARGE") {
        let { createReadStream: r } = to("node:fs"), n = r(t), o = [];
        for await (let i of n) o.push(i);
        return new Uint8Array(Buffer.concat(o));
      }
      throw e;
    }
    else {
      let e = await fetch(t);
      if (!e.ok) throw new Error(`failed to load external data file: ${t}`);
      let r = e.headers.get("Content-Length"), n = r ? parseInt(r, 10) : 0;
      if (n < 1073741824) return new Uint8Array(await e.arrayBuffer());
      {
        if (!e.body) throw new Error(`failed to load external data file: ${t}, no response body.`);
        let o = e.body.getReader(), i;
        try {
          i = new ArrayBuffer(n);
        } catch (s) {
          if (s instanceof RangeError) {
            let d = Math.ceil(n / 65536);
            i = new WebAssembly.Memory({ initial: d, maximum: d }).buffer;
          } else throw s;
        }
        let u = 0;
        for (; ; ) {
          let { done: s, value: d } = await o.read();
          if (s) break;
          let c = d.byteLength;
          new Uint8Array(i, u, c).set(d), u += c;
        }
        return new Uint8Array(i, 0, n);
      }
    }
    else return t instanceof Blob ? new Uint8Array(await t.arrayBuffer()) : t instanceof Uint8Array ? t : new Uint8Array(t);
  };
});
var mh;
var fh;
var Ws;
var Gs;
var Yr;
var hh;
var ae;
var nt = V(() => {
  "use strict";
  X();
  mh = ["V", "I", "W", "E", "F"], fh = (t, e) => {
    console.log(`[${mh[t]},${(/* @__PURE__ */ new Date()).toISOString()}]${e}`);
  }, Yr = (t, e) => {
    Ws = t, Gs = e;
  }, hh = (t, e) => {
    let r = cr(t), n = cr(Ws);
    r >= n && fh(r, typeof e == "function" ? e() : e);
  }, ae = (...t) => {
    Gs && hh(...t);
  };
});
var fo;
var ot;
var k;
var Rt;
var Xr;
var Hs;
var Fs;
var te = V(() => {
  "use strict";
  fo = class {
    static calcMatMulShape(e, r) {
      return e[1] !== r[0] ? void 0 : [e[0], r[1]];
    }
  }, ot = class {
    static calcShape(e, r, n = false) {
      let o = e.length, i = r.length;
      if (o === 0) return r;
      if (i === 0) return e;
      let u = Math.max(e.length, r.length), s = new Array(u);
      if (n) {
        if (o < 2 || i < 2) return;
        let d = fo.calcMatMulShape([e[o - 2], e[o - 1]], [r[i - 2], r[i - 1]]);
        if (d === void 0) return;
        [s[u - 2], s[u - 1]] = d;
      }
      for (let d = n ? 3 : 1; d <= u; d++) {
        let c = o - d < 0 ? 1 : e[o - d], p = i - d < 0 ? 1 : r[i - d];
        if (c !== p && c > 1 && p > 1) return;
        let f = Math.max(c, p);
        if (c && p) s[u - d] = Math.max(c, p);
        else {
          if (f > 1) return;
          s[u - d] = 0;
        }
      }
      return s;
    }
    static isValidBroadcast(e, r) {
      let n = e.length, o = r.length;
      if (n > o) return false;
      for (let i = 1; i <= n; i++) if (e[n - i] !== 1 && e[n - i] !== r[o - i]) return false;
      return true;
    }
  }, k = class t {
    static size(e) {
      return t.getSizeFromDimensionRange(e, 0, e.length);
    }
    static convertShape(e, r = 4) {
      let n = e.length;
      if (n === 0) return [];
      let o = new Array(n), i = n - 1;
      for (; i >= 0; ) {
        if (e[i] % r === 0) {
          o[i] = e[i] / r;
          break;
        }
        if (r % e[i] !== 0) throw new Error("cannot convert shape");
        o[i] = 1, r /= e[i], i--;
      }
      for (i--; i >= 0; i--) o[i] = e[i];
      return o;
    }
    static sizeFromDimension(e, r) {
      if (r < 0 || r > e.length) throw new Error(`invalid dimension of ${r} for sizeFromDimension as Tensor has ${e.length} dimensions.`);
      return t.getSizeFromDimensionRange(e, r, e.length);
    }
    static sizeToDimension(e, r) {
      if (r < 0 || r > e.length) throw new Error(`invalid dimension of ${r} for sizeToDimension as Tensor has ${e.length} dimensions.`);
      return t.getSizeFromDimensionRange(e, 0, r);
    }
    static getSizeFromDimensionRange(e, r, n) {
      let o = 1;
      for (let i = r; i < n; i++) {
        if (e[i] < 0) throw new Error("cannot get valid size from specified dimension range. Most likely the range contains negative values in them.");
        o *= Number(e[i]);
      }
      return o;
    }
    static computeStrides(e) {
      let r = e.length;
      if (r === 0) return [];
      if (r === 1) return [1];
      let n = new Array(r);
      n[r - 1] = 1, n[r - 2] = e[r - 1];
      for (let o = r - 3; o >= 0; --o) n[o] = n[o + 1] * e[o + 1];
      return n;
    }
    static normalizeAxis(e, r) {
      if (e < -r && e >= r) throw new Error("unsupported axis for this operation.");
      return e < 0 ? e + r : e;
    }
    static normalizeAxes(e, r) {
      return e.map((n) => this.normalizeAxis(n, r ?? e.length));
    }
    static sortBasedOnPerm(e, r) {
      return r ? r.map((n) => e[n]) : e.slice().reverse();
    }
    static padShape(e, r) {
      let n = e.length;
      return e.map((o, i) => o + r[i] + r[i + n]);
    }
    static areEqual(e, r) {
      return e.length !== r.length ? false : e.every((n, o) => n === r[o]);
    }
  }, Rt = class t {
    static adjustPoolAttributes(e, r, n, o, i, u) {
      if (!e && n.length !== r.length - 2) throw new Error("length of specified kernel shapes should be 2 less than length of input dimensions");
      if (e) for (let s = 0; s < r.length - 2; s++) s >= n.length ? n.push(r[s + 2]) : n[s] = r[s + 2];
      for (let s = 0; s < n.length; s++) if (s < o.length) {
        if (o[s] < 0) throw new Error("strides should be greater than or equal to 1");
      } else o.push(1);
      for (let s = 0; s < n.length; s++) if (s < i.length) {
        if (i[s] < 0) throw new Error("dilations should be greater than or equal to 1");
      } else i.push(1);
      for (let s = 0; s < n.length * 2; s++) if (s < u.length) {
        if (u[s] < 0) throw new Error("pad should be greater than or equal to 1");
      } else u.push(0);
      for (let s = 0; s < n.length; s++) {
        if (n[s] <= 0) throw new Error("kernel shapes need to be greater than 0");
        if (u[s] >= n[s] || u[s + n.length] >= n[s]) throw new Error("pads should be smaller than kernel");
      }
    }
    static adjustPadsBasedOnAutoPad(e, r, n, o, i, u, s) {
      if (s) {
        if (i.length !== 2 * (e.length - 2)) throw new Error("length of pads should be twice the length of data dimensions");
        if (r.length !== e.length - 2) throw new Error("length of strides should be the length of data dimensions");
        if (o.length !== e.length - 2) throw new Error("length of kernel shapes should be the length of data dimensions");
        for (let d = 0; d < e.length - 2; d++) t.adjustPadAndReturnShape(e[d + (u ? 1 : 2)], r[d], n[d], o[d], i, d, d + e.length - 2, s);
      }
    }
    static computePoolOutputShape(e, r, n, o, i, u, s, d = 0) {
      if (r.length <= 0) throw new Error("input shape must be of size greater than 0");
      let c = [r[0], r[1]];
      return t.computeShapeHelper(e, r, c, n, o, i, u, s, d), c;
    }
    static computeConvOutputShape(e, r, n, o, i, u, s) {
      if (e.length <= 0 || r.length <= 0) throw new Error("invalid input tensor dims or invalid filter tensor dims");
      let d = [e[0], r[0]];
      return t.computeShapeHelper(false, e, d, n, o, i, u, s), d;
    }
    static computeShapeHelper(e, r, n, o, i, u, s, d, c = 0) {
      if (e) for (let p = 0; p < r.length - 2; p++) n.push(1);
      else for (let p = 0; p < r.length - 2; p++) n.push(t.adjustPadAndReturnShape(r[p + 2], o[p], i[p], u[p], s, p, p + r.length - 2, d, c));
    }
    static computeOutputSize(e, r, n, o, i) {
      let u = Math.floor(e / r) + 1;
      return i === 1 && (u = Math.ceil(e / r) + 1, (u - 1) * r >= n + o && (u -= 1)), u;
    }
    static adjustPadAndReturnShape(e, r, n, o, i, u, s, d, c = 0) {
      let p = n * (o - 1) + 1;
      if (d && d !== "NOTSET") switch (d) {
        case "VALID":
          return i[u] = 0, i[s] = 0, t.computeOutputSize(e - p, r, e, 0, c);
        case "SAME_LOWER":
        case "SAME_UPPER":
          if (n !== 1) throw new Error("Dilation not supported for SAME_UPPER or SAME_LOWER");
          {
            let g = (Math.floor((e + r - 1) / r) - 1) * r + o - e;
            return i[u] = Math.floor(d === "SAME_LOWER" ? (g + 1) / 2 : g / 2), i[s] = g - i[u], t.computeOutputSize(e + i[u] + i[s] - p, r, e, i[u], c);
          }
        default:
          throw new Error("Unsupported AutoPad type");
      }
      else return t.computeOutputSize(e + i[u] + i[s] - p, r, e, i[u], c);
    }
  }, Xr = class {
    static getShapeOfGemmResult(e, r, n, o, i) {
      if (e.length !== 2 || n.length !== 2) throw new Error("shape need to be of size 2");
      let u, s, d;
      r ? (u = e[1], s = e[0]) : (u = e[0], s = e[1]);
      let c = -1;
      if (o ? (d = n[0], c = 1) : (d = n[1], c = 0), n[c] !== s) throw new Error("dimension mismatch");
      if (u <= 0 || d <= 0 || s <= 0) throw new Error("invalid shape specified");
      if (i && !ot.isValidBroadcast(i, [u, d])) throw new Error("gemm: invalid bias shape for broadcast");
      return [u, d, s];
    }
  }, Hs = -34028234663852886e22, Fs = 34028234663852886e22;
});
var Jr;
var ho = V(() => {
  "use strict";
  X();
  Jr = (t, e) => new (Kt(e))(t);
});
var Ks;
var gh;
var js;
var yh;
var qs;
var bh;
var Zs;
var en;
var tn;
var go;
var Qs;
var Ys = V(() => {
  "use strict";
  X();
  nt();
  Ks = /* @__PURE__ */ new Map([["float32", 32], ["float16", 16], ["int32", 32], ["uint32", 32], ["int64", 64], ["uint64", 64], ["int8", 8], ["uint8", 8], ["int4", 4], ["uint4", 4]]), gh = (t, e) => {
    if (e === "int32") return t;
    let r = Ks.get(e);
    if (!r) throw new Error(`WebNN backend does not support data type: ${e}`);
    let n = r / 8;
    if (t.byteLength % n !== 0) throw new Error(`Invalid Uint8Array length - must be a multiple of ${n}.`);
    let o = t.byteLength / n, i = new (Kt(e))(t.buffer, t.byteOffset, o);
    switch (e) {
      case "int64":
      case "uint64": {
        let u = new Int32Array(o);
        for (let s = 0; s < o; s++) {
          let d = i[s];
          if (d > 2147483647n || d < -2147483648n) throw new Error("Can not convert int64 data to int32 - value out of range.");
          u[s] = Number(d);
        }
        return new Uint8Array(u.buffer);
      }
      case "int8":
      case "uint8":
      case "uint32": {
        if (e === "uint32" && i.some((s) => s > 2147483647)) throw new Error("Can not convert uint32 data to int32 - value out of range.");
        let u = Int32Array.from(i, Number);
        return new Uint8Array(u.buffer);
      }
      default:
        throw new Error(`Unsupported data conversion from ${e} to 'int32'`);
    }
  }, js = (t, e) => {
    if (e === "int32") return t;
    if (t.byteLength % 4 !== 0) throw new Error("Invalid Uint8Array length - must be a multiple of 4 (int32).");
    let r = t.byteLength / 4, n = new Int32Array(t.buffer, t.byteOffset, r);
    switch (e) {
      case "int64": {
        let o = BigInt64Array.from(n, BigInt);
        return new Uint8Array(o.buffer);
      }
      case "uint64": {
        if (n.some((i) => i < 0)) throw new Error("Can not convert int32 data to uin64 - negative value found.");
        let o = BigUint64Array.from(n, BigInt);
        return new Uint8Array(o.buffer);
      }
      case "int8": {
        if (n.some((i) => i < -128 || i > 127)) throw new Error("Can not convert int32 data to int8 - value out of range.");
        let o = Int8Array.from(n, Number);
        return new Uint8Array(o.buffer);
      }
      case "uint8": {
        if (n.some((o) => o < 0 || o > 255)) throw new Error("Can not convert int32 data to uint8 - value out of range.");
        return Uint8Array.from(n, Number);
      }
      case "uint32": {
        if (n.some((i) => i < 0)) throw new Error("Can not convert int32 data to uint32 - negative value found.");
        let o = Uint32Array.from(n, Number);
        return new Uint8Array(o.buffer);
      }
      default:
        throw new Error(`Unsupported data conversion from 'int32' to ${e}`);
    }
  }, yh = 1, qs = () => yh++, bh = /* @__PURE__ */ new Map([["int8", "int32"], ["uint8", "int32"], ["uint32", "int32"], ["int64", "int32"]]), Zs = (t, e) => {
    let r = Ks.get(t);
    if (!r) throw new Error(`WebNN backend does not support data type: ${t}`);
    return e.length > 0 ? Math.ceil(e.reduce((n, o) => n * o) * r / 8) : 0;
  }, en = class {
    constructor(e) {
      this.isDataConverted = false;
      let { sessionId: r, context: n, tensor: o, dataType: i, shape: u, fallbackDataType: s } = e;
      this.sessionId = r, this.mlContext = n, this.mlTensor = o, this.dataType = i, this.tensorShape = u, this.fallbackDataType = s;
    }
    get tensor() {
      return this.mlTensor;
    }
    get type() {
      return this.dataType;
    }
    get fallbackType() {
      return this.fallbackDataType;
    }
    get shape() {
      return this.tensorShape;
    }
    get byteLength() {
      return Zs(this.dataType, this.tensorShape);
    }
    destroy() {
      ae("verbose", () => "[WebNN] TensorWrapper.destroy"), this.mlTensor.destroy();
    }
    write(e) {
      this.mlContext.writeTensor(this.mlTensor, e);
    }
    async read(e) {
      if (this.fallbackDataType) {
        let r = await this.mlContext.readTensor(this.mlTensor), n = js(new Uint8Array(r), this.dataType);
        if (e) {
          (e instanceof ArrayBuffer ? new Uint8Array(e) : new Uint8Array(e.buffer, e.byteOffset, e.byteLength)).set(n);
          return;
        } else return new Uint8Array(n).buffer;
      } else return e ? this.mlContext.readTensor(this.mlTensor, e) : this.mlContext.readTensor(this.mlTensor);
    }
    canReuseTensor(e, r, n) {
      return this.mlContext === e && this.dataType === r && this.tensorShape.length === n.length && this.tensorShape.every((o, i) => o === n[i]);
    }
    setIsDataConverted(e) {
      this.isDataConverted = e;
    }
  }, tn = class {
    constructor(e, r) {
      this.tensorManager = e;
      this.wrapper = r;
    }
    get tensorWrapper() {
      return this.wrapper;
    }
    releaseTensor() {
      this.tensorWrapper && (this.tensorManager.releaseTensor(this.tensorWrapper), this.wrapper = void 0);
    }
    async ensureTensor(e, r, n, o) {
      let i = this.tensorManager.getMLContext(e), u = this.tensorManager.getMLOpSupportLimits(e), s;
      if (!u?.input.dataTypes.includes(r)) {
        if (s = bh.get(r), !s || !u?.input.dataTypes.includes(s)) throw new Error(`WebNN backend does not support data type: ${r}`);
        ae("verbose", () => `[WebNN] TensorIdTracker.ensureTensor: fallback dataType from ${r} to ${s}`);
      }
      if (this.wrapper) {
        if (this.wrapper.canReuseTensor(i, r, n)) return this.wrapper.tensor;
        if (o) {
          if (this.wrapper.byteLength !== Zs(r, n)) throw new Error("Unable to copy data to tensor with different size.");
          this.activeUpload = new Uint8Array(await this.wrapper.read());
        }
        this.tensorManager.releaseTensor(this.wrapper);
      }
      let d = typeof MLTensorUsage > "u" ? void 0 : MLTensorUsage.READ | MLTensorUsage.WRITE;
      return this.wrapper = await this.tensorManager.getCachedTensor(e, r, n, d, true, true, s), o && this.activeUpload && (this.wrapper.write(this.activeUpload), this.activeUpload = void 0), this.wrapper.tensor;
    }
    upload(e) {
      let r = e;
      if (this.wrapper) {
        if (this.wrapper.fallbackType) if (this.wrapper.fallbackType === "int32") r = gh(e, this.wrapper.type), this.wrapper.setIsDataConverted(true);
        else throw new Error(`Unsupported fallback data type: ${this.wrapper.fallbackType}`);
        if (e.byteLength === this.wrapper.byteLength) {
          this.wrapper.write(r);
          return;
        } else ae("verbose", () => "Data size does not match tensor size. Releasing tensor."), this.releaseTensor();
      }
      this.activeUpload ? this.activeUpload.set(r) : this.activeUpload = new Uint8Array(r);
    }
    async download(e) {
      if (this.activeUpload) {
        let r = this.wrapper?.isDataConverted ? js(this.activeUpload, this.wrapper?.type) : this.activeUpload;
        if (e) {
          e instanceof ArrayBuffer ? new Uint8Array(e).set(r) : new Uint8Array(e.buffer, e.byteOffset, e.byteLength).set(r);
          return;
        } else return r.buffer;
      }
      if (!this.wrapper) throw new Error("Tensor has not been created.");
      return e ? this.wrapper.read(e) : this.wrapper.read();
    }
  }, go = class {
    constructor(e) {
      this.backend = e;
      this.tensorTrackersById = /* @__PURE__ */ new Map();
      this.freeTensors = [];
      this.externalTensors = /* @__PURE__ */ new Set();
    }
    getMLContext(e) {
      let r = this.backend.getMLContext(e);
      if (!r) throw new Error("MLContext not found for session.");
      return r;
    }
    getMLOpSupportLimits(e) {
      return this.backend.getMLOpSupportLimits(e);
    }
    reserveTensorId() {
      let e = qs();
      return this.tensorTrackersById.set(e, new tn(this)), e;
    }
    releaseTensorId(e) {
      let r = this.tensorTrackersById.get(e);
      r && (this.tensorTrackersById.delete(e), r.tensorWrapper && this.releaseTensor(r.tensorWrapper));
    }
    async ensureTensor(e, r, n, o, i) {
      ae("verbose", () => `[WebNN] TensorManager.ensureTensor {tensorId: ${r}, dataType: ${n}, shape: ${o}, copyOld: ${i}}`);
      let u = this.tensorTrackersById.get(r);
      if (!u) throw new Error("Tensor not found.");
      return u.ensureTensor(e, n, o, i);
    }
    upload(e, r) {
      let n = this.tensorTrackersById.get(e);
      if (!n) throw new Error("Tensor not found.");
      n.upload(r);
    }
    async download(e, r) {
      ae("verbose", () => `[WebNN] TensorManager.download {tensorId: ${e}, dstBuffer: ${r?.byteLength}}`);
      let n = this.tensorTrackersById.get(e);
      if (!n) throw new Error("Tensor not found.");
      return n.download(r);
    }
    releaseTensorsForSession(e) {
      for (let r of this.freeTensors) r.sessionId === e && r.destroy();
      this.freeTensors = this.freeTensors.filter((r) => r.sessionId !== e);
    }
    registerTensor(e, r, n, o) {
      let i = this.getMLContext(e), u = qs(), s = new en({ sessionId: e, context: i, tensor: r, dataType: n, shape: o });
      return this.tensorTrackersById.set(u, new tn(this, s)), this.externalTensors.add(s), u;
    }
    async getCachedTensor(e, r, n, o, i, u, s) {
      let d = this.getMLContext(e);
      for (let [p, f] of this.freeTensors.entries()) if (f.canReuseTensor(d, r, n)) {
        ae("verbose", () => `[WebNN] Reusing tensor {dataType: ${r}, ${s ? `fallbackDataType: ${s},` : ""} shape: ${n}`);
        let g = this.freeTensors.splice(p, 1)[0];
        return g.sessionId = e, g;
      }
      ae("verbose", () => `[WebNN] MLContext.createTensor {dataType: ${r}, ${s ? `fallbackDataType: ${s},` : ""} shape: ${n}}`);
      let c = await d.createTensor({ dataType: s ?? r, shape: n, dimensions: n, usage: o, writable: i, readable: u });
      return new en({ sessionId: e, context: d, tensor: c, dataType: r, shape: n, fallbackDataType: s });
    }
    releaseTensor(e) {
      this.externalTensors.has(e) && this.externalTensors.delete(e), this.freeTensors.push(e);
    }
  }, Qs = (...t) => new go(...t);
});
var rn;
var _h;
var nn;
var Xs = V(() => {
  "use strict";
  X();
  St();
  ho();
  Ys();
  nt();
  rn = /* @__PURE__ */ new Map([[1, "float32"], [10, "float16"], [6, "int32"], [12, "uint32"], [7, "int64"], [13, "uint64"], [22, "int4"], [21, "uint4"], [3, "int8"], [2, "uint8"], [9, "uint8"]]), _h = (t, e) => {
    if (t === e) return true;
    if (t === void 0 || e === void 0) return false;
    let r = Object.keys(t).sort(), n = Object.keys(e).sort();
    return r.length === n.length && r.every((o, i) => o === n[i] && t[o] === e[o]);
  }, nn = class {
    constructor(e) {
      this.tensorManager = Qs(this);
      this.mlContextBySessionId = /* @__PURE__ */ new Map();
      this.sessionIdsByMLContext = /* @__PURE__ */ new Map();
      this.mlContextCache = [];
      this.sessionGraphInputs = /* @__PURE__ */ new Map();
      this.sessionGraphOutputs = /* @__PURE__ */ new Map();
      this.temporaryGraphInputs = [];
      this.temporaryGraphOutputs = [];
      this.temporarySessionTensorIds = /* @__PURE__ */ new Map();
      this.mlOpSupportLimitsBySessionId = /* @__PURE__ */ new Map();
      Yr(e.logLevel, !!e.debug);
    }
    get currentSessionId() {
      if (this.activeSessionId === void 0) throw new Error("No active session");
      return this.activeSessionId;
    }
    onRunStart(e) {
      ae("verbose", () => `[WebNN] onRunStart {sessionId: ${e}}`), this.activeSessionId = e;
    }
    onRunEnd(e) {
      ae("verbose", () => `[WebNN] onRunEnd {sessionId: ${e}}`);
      let r = this.temporarySessionTensorIds.get(e);
      if (r) {
        for (let n of r) ae("verbose", () => `[WebNN] releasing temporary tensor {tensorId: ${n}}`), this.tensorManager.releaseTensorId(n);
        this.temporarySessionTensorIds.delete(e), this.activeSessionId = void 0;
      }
    }
    async createMLContext(e) {
      if (e instanceof GPUDevice) {
        let n = this.mlContextCache.findIndex((o) => o.gpuDevice === e);
        if (n !== -1) return this.mlContextCache[n].mlContext;
        {
          let o = await navigator.ml.createContext(e);
          return this.mlContextCache.push({ gpuDevice: e, mlContext: o }), o;
        }
      } else if (e === void 0) {
        let n = this.mlContextCache.findIndex((o) => o.options === void 0 && o.gpuDevice === void 0);
        if (n !== -1) return this.mlContextCache[n].mlContext;
        {
          let o = await navigator.ml.createContext();
          return this.mlContextCache.push({ mlContext: o }), o;
        }
      }
      let r = this.mlContextCache.findIndex((n) => _h(n.options, e));
      if (r !== -1) return this.mlContextCache[r].mlContext;
      {
        let n = await navigator.ml.createContext(e);
        return this.mlContextCache.push({ options: e, mlContext: n }), n;
      }
    }
    registerMLContext(e, r) {
      this.mlContextBySessionId.set(e, r);
      let n = this.sessionIdsByMLContext.get(r);
      n || (n = /* @__PURE__ */ new Set(), this.sessionIdsByMLContext.set(r, n)), n.add(e), this.mlOpSupportLimitsBySessionId.has(e) || this.mlOpSupportLimitsBySessionId.set(e, r.opSupportLimits()), this.temporaryGraphInputs.length > 0 && (this.sessionGraphInputs.set(e, this.temporaryGraphInputs), this.temporaryGraphInputs = []), this.temporaryGraphOutputs.length > 0 && (this.sessionGraphOutputs.set(e, this.temporaryGraphOutputs), this.temporaryGraphOutputs = []);
    }
    onReleaseSession(e) {
      this.sessionGraphInputs.delete(e), this.sessionGraphOutputs.delete(e);
      let r = this.mlContextBySessionId.get(e);
      if (!r) return;
      this.tensorManager.releaseTensorsForSession(e), this.mlContextBySessionId.delete(e), this.mlOpSupportLimitsBySessionId.delete(e);
      let n = this.sessionIdsByMLContext.get(r);
      if (n.delete(e), n.size === 0) {
        this.sessionIdsByMLContext.delete(r);
        let o = this.mlContextCache.findIndex((i) => i.mlContext === r);
        o !== -1 && this.mlContextCache.splice(o, 1);
      }
    }
    getMLContext(e) {
      return this.mlContextBySessionId.get(e);
    }
    getMLOpSupportLimits(e) {
      return this.mlOpSupportLimitsBySessionId.get(e);
    }
    reserveTensorId() {
      return this.tensorManager.reserveTensorId();
    }
    releaseTensorId(e) {
      ae("verbose", () => `[WebNN] releaseTensorId {tensorId: ${e}}`), this.tensorManager.releaseTensorId(e);
    }
    async ensureTensor(e, r, n, o, i) {
      let u = rn.get(n);
      if (!u) throw new Error(`Unsupported ONNX data type: ${n}`);
      return this.tensorManager.ensureTensor(e ?? this.currentSessionId, r, u, o, i);
    }
    async createTemporaryTensor(e, r, n) {
      ae("verbose", () => `[WebNN] createTemporaryTensor {onnxDataType: ${r}, shape: ${n}}`);
      let o = rn.get(r);
      if (!o) throw new Error(`Unsupported ONNX data type: ${r}`);
      let i = this.tensorManager.reserveTensorId();
      await this.tensorManager.ensureTensor(e, i, o, n, false);
      let u = this.temporarySessionTensorIds.get(e);
      return u ? u.push(i) : this.temporarySessionTensorIds.set(e, [i]), i;
    }
    uploadTensor(e, r) {
      if (!pe().shouldTransferToMLTensor) throw new Error("Trying to upload to a MLTensor while shouldTransferToMLTensor is false");
      ae("verbose", () => `[WebNN] uploadTensor {tensorId: ${e}, data: ${r.byteLength}}`), this.tensorManager.upload(e, r);
    }
    async downloadTensor(e, r) {
      return this.tensorManager.download(e, r);
    }
    createMLTensorDownloader(e, r) {
      return async () => {
        let n = await this.tensorManager.download(e);
        return Jr(n, r);
      };
    }
    registerMLTensor(e, r, n, o) {
      let i = rn.get(n);
      if (!i) throw new Error(`Unsupported ONNX data type: ${n}`);
      let u = this.tensorManager.registerTensor(e, r, i, o);
      return ae("verbose", () => `[WebNN] registerMLTensor {tensor: ${r}, dataType: ${i}, dimensions: ${o}} -> {tensorId: ${u}}`), u;
    }
    registerGraphInput(e) {
      this.temporaryGraphInputs.push(e);
    }
    registerGraphOutput(e) {
      this.temporaryGraphOutputs.push(e);
    }
    isGraphInput(e, r) {
      let n = this.sessionGraphInputs.get(e);
      return n ? n.includes(r) : false;
    }
    isGraphOutput(e, r) {
      let n = this.sessionGraphOutputs.get(e);
      return n ? n.includes(r) : false;
    }
    isGraphInputOutputTypeSupported(e, r, n = true) {
      let o = rn.get(Tt(r)), i = this.mlOpSupportLimitsBySessionId.get(e);
      return typeof o > "u" ? false : n ? !!i?.input.dataTypes.includes(o) : !!i?.output.dataTypes.includes(o);
    }
    flush() {
    }
  };
});
var on = V(() => {
  "use strict";
});
var Js;
var yo;
var bo;
var wh;
var vh;
var eu;
var wo;
var _o;
var ru;
var nu = V(() => {
  "use strict";
  nt();
  on();
  Js = /* @__PURE__ */ new Map([[64, 250], [128, 200], [256, 200], [512, 200], [2048, 230], [4096, 200], [8192, 50], [16384, 50], [32768, 50], [65536, 50], [131072, 50], [262144, 50], [524288, 50], [1048576, 50], [2097152, 30], [4194304, 20], [8388608, 10], [12582912, 10], [16777216, 10], [26214400, 15], [33554432, 22], [44236800, 2], [58982400, 6], [67108864, 6], [134217728, 6], [167772160, 6]]), yo = [], bo = (t) => Math.ceil(Number(t) / 16) * 16, wh = (t) => {
    for (let e = 0; e < yo.length; e++) {
      let r = yo[e];
      if (t <= r) return r;
    }
    return Math.ceil(t / 16) * 16;
  }, vh = 1, eu = () => vh++, wo = async (t, e, r, n) => {
    let o = bo(r), i = t.device.createBuffer({ size: o, usage: GPUBufferUsage.COPY_DST | GPUBufferUsage.MAP_READ });
    try {
      let u = t.getCommandEncoder();
      t.endComputePass(), u.copyBufferToBuffer(e, 0, i, 0, o), t.flush(), await i.mapAsync(GPUMapMode.READ);
      let s = i.getMappedRange();
      if (n) {
        let d = n();
        return d.set(new Uint8Array(s, 0, r)), d;
      } else return new Uint8Array(s.slice(0, r));
    } finally {
      i.destroy();
    }
  }, _o = class {
    constructor(e) {
      this.backend = e;
      this.storageCache = /* @__PURE__ */ new Map(), this.freeBuffers = /* @__PURE__ */ new Map(), this.freeUniformBuffers = /* @__PURE__ */ new Map(), this.buffersPending = [], this.capturedPendingBuffers = /* @__PURE__ */ new Map();
      for (let [r] of Js) yo.push(r), this.freeBuffers.set(r, []), this.freeUniformBuffers.set(r, []);
      this.sessionCount = 0;
    }
    upload(e, r) {
      let n = r.buffer, o = r.byteOffset, i = r.byteLength, u = bo(i), s = this.storageCache.get(e);
      if (!s) throw new Error("gpu data for uploading does not exist");
      if (Number(s.originalSize) !== i) throw new Error(`inconsistent data size. gpu data size=${s.originalSize}, data size=${i}`);
      if (u === i && o % 4 === 0) this.backend.device.queue.writeBuffer(s.gpuData.buffer, 0, n, o, i);
      else {
        let d = new Uint8Array(u);
        d.set(r), this.backend.device.queue.writeBuffer(s.gpuData.buffer, 0, d, 0, u);
      }
      ae("verbose", () => `[WebGPU] GpuDataManager.upload(id=${e})`);
    }
    memcpy(e, r) {
      let n = this.storageCache.get(e);
      if (!n) throw new Error("source gpu data for memcpy does not exist");
      let o = this.storageCache.get(r);
      if (!o) throw new Error("destination gpu data for memcpy does not exist");
      if (n.originalSize !== o.originalSize) throw new Error("inconsistent source and destination gpu data size");
      let i = bo(n.originalSize), u = this.backend.getCommandEncoder();
      this.backend.endComputePass(), u.copyBufferToBuffer(n.gpuData.buffer, 0, o.gpuData.buffer, 0, i);
    }
    registerExternalBuffer(e, r, n) {
      let o;
      if (n) {
        if (o = n[0], e === n[1]) return ae("verbose", () => `[WebGPU] GpuDataManager.registerExternalBuffer(size=${r}) => id=${o}, buffer is the same, skip.`), o;
        if (this.backend.capturedCommandList.has(this.backend.currentSessionId)) throw new Error(`Registering a different external buffer under graph capture mode is not supported yet.
             Please use the previous external buffer!`);
      } else o = eu();
      return this.storageCache.set(o, { gpuData: { id: o, type: 0, buffer: e }, originalSize: r }), ae("verbose", () => `[WebGPU] GpuDataManager.registerExternalBuffer(size=${r}) => id=${o}, registered.`), o;
    }
    unregisterExternalBuffer(e) {
      e !== void 0 && (this.storageCache.delete(e), ae("verbose", () => `[WebGPU] GpuDataManager.unregisterExternalBuffer() => id=${e}`));
    }
    create(e, r = GPUBufferUsage.STORAGE | GPUBufferUsage.COPY_SRC | GPUBufferUsage.COPY_DST) {
      let n = wh(e), o, i = (r & GPUBufferUsage.STORAGE) === GPUBufferUsage.STORAGE, u = (r & GPUBufferUsage.UNIFORM) === GPUBufferUsage.UNIFORM;
      if (i || u) {
        let c = (i ? this.freeBuffers : this.freeUniformBuffers).get(n);
        c ? c.length > 0 ? o = c.pop() : o = this.backend.device.createBuffer({ size: n, usage: r }) : o = this.backend.device.createBuffer({ size: n, usage: r });
      } else o = this.backend.device.createBuffer({ size: n, usage: r });
      let s = { id: eu(), type: 0, buffer: o };
      return this.storageCache.set(s.id, { gpuData: s, originalSize: Number(e) }), ae("verbose", () => `[WebGPU] GpuDataManager.create(size=${e}) => id=${s.id}`), s;
    }
    get(e) {
      return this.storageCache.get(e)?.gpuData;
    }
    release(e) {
      let r = typeof e == "bigint" ? Number(e) : e, n = this.storageCache.get(r);
      if (!n) {
        if (this.storageCache.size === 0) return 0;
        throw new Error("releasing data does not exist");
      }
      return ae("verbose", () => `[WebGPU] GpuDataManager.release(id=${r}), gpuDataId=${n.gpuData.id}`), this.storageCache.delete(r), this.buffersPending.push(n.gpuData.buffer), n.originalSize;
    }
    async download(e, r) {
      let n = this.storageCache.get(Number(e));
      if (!n) throw new Error("data does not exist");
      await wo(this.backend, n.gpuData.buffer, n.originalSize, r);
    }
    refreshPendingBuffers() {
      if (this.buffersPending.length !== 0) if (this.backend.sessionStatus === "default") {
        for (let e of this.buffersPending) {
          let r = Js.get(e.size);
          if ((e.usage & GPUBufferUsage.STORAGE) === GPUBufferUsage.STORAGE) {
            let n = this.freeBuffers.get(e.size) || [];
            r === void 0 || n.length >= r ? e.destroy() : n.push(e);
          } else if ((e.usage & GPUBufferUsage.UNIFORM) === GPUBufferUsage.UNIFORM) {
            let n = this.freeUniformBuffers.get(e.size) || [];
            r === void 0 || n.length >= r ? e.destroy() : n.push(e);
          } else e.destroy();
        }
        this.buffersPending = [];
      } else {
        let e = this.capturedPendingBuffers.get(this.backend.currentSessionId);
        e || (e = [], this.capturedPendingBuffers.set(this.backend.currentSessionId, e));
        for (let r of this.buffersPending) e.push(r);
        this.buffersPending = [];
      }
    }
    dispose() {
      this.freeBuffers.forEach((e) => {
        e.forEach((r) => {
          r.destroy();
        });
      }), this.freeUniformBuffers.forEach((e) => {
        e.forEach((r) => {
          r.destroy();
        });
      }), this.storageCache.forEach((e) => {
        e.gpuData.buffer.destroy();
      }), this.capturedPendingBuffers.forEach((e) => {
        e.forEach((r) => {
          r.destroy();
        });
      }), this.storageCache = /* @__PURE__ */ new Map(), this.freeBuffers = /* @__PURE__ */ new Map(), this.freeUniformBuffers = /* @__PURE__ */ new Map(), this.capturedPendingBuffers = /* @__PURE__ */ new Map();
    }
    onCreateSession() {
      this.sessionCount += 1;
    }
    onReleaseSession(e) {
      let r = this.capturedPendingBuffers.get(e);
      r && (r.forEach((n) => {
        n.destroy();
      }), this.capturedPendingBuffers.delete(e)), this.sessionCount -= 1, this.sessionCount === 0 && (ae("warning", () => "[WebGPU] Clearing webgpu buffer cache"), this.storageCache.forEach((n) => {
        n.gpuData.buffer.destroy();
      }), this.storageCache = /* @__PURE__ */ new Map());
    }
  }, ru = (...t) => new _o(...t);
});
var vo;
var Q;
var Ie = V(() => {
  "use strict";
  vo = class {
    constructor(e) {
      Object.assign(this, e);
    }
    get cacheKey() {
      return this.key || (this.key = Object.getOwnPropertyNames(this).sort().map((e) => `${this[e]}`).join(";")), this.key;
    }
  }, Q = (t) => new vo(t);
});
var Ut;
var xo;
var $e;
var Ee;
var W;
var _e;
var So;
var Nt;
var Ze;
var K;
var an;
var O;
var R;
var ou;
var sn;
var $o;
var iu;
var oe = V(() => {
  "use strict";
  X();
  te();
  Ut = 64, xo = (t, e) => {
    if (e === 3) throw new Error("vec3 has same alignment as vec4, use vec4 instead");
    switch (Number(t)) {
      case 10:
        return e > 1 ? `vec${e}<f16>` : "f16";
      case 1:
        return e > 1 ? `vec${e}<f32>` : "f32";
      case 6:
        return e > 1 ? `vec${e}<i32>` : "i32";
      case 12:
        return e > 1 ? `vec${e}<u32>` : "u32";
      case 7:
        if (e > 1) throw new Error("currently not supported vecX of uint64 yet");
        return ["vec2<u32>", "i32"];
      case 13:
        if (e > 1) throw new Error("currently not supported vecX of uint64 yet");
        return ["vec2<u32>", "u32"];
      case 9:
        if (e !== 4) throw new Error("bool must be vec4");
        return ["u32", "vec4<bool>"];
      case 22:
        return "i32";
      case 21:
        return "u32";
      default:
        throw new Error(`Unknown data type: ${t}`);
    }
  }, $e = (t, e = 1) => {
    let r = xo(t, e);
    return typeof r == "string" ? r : r[0];
  }, Ee = (t, e = 1) => {
    let r = xo(t, e);
    return typeof r == "string" ? r : r[1];
  }, W = (...t) => {
    let e = [];
    return t.forEach((r) => {
      r.length !== 0 && e.push({ type: 12, data: r }, { type: 12, data: k.computeStrides(r) });
    }), e;
  }, _e = (t) => t % 4 === 0 ? 4 : t % 2 === 0 ? 2 : 1, So = (t = "f32", e, r = "0") => !e || e === 1 ? `${t}(${r})` : `vec${e}<${t}>(${r})`, Nt = (t, e, r) => t === "f32" ? r : e === 1 ? `f32(${r})` : `vec${e}<f32>(${r})`, Ze = (t, e) => e === 4 ? `(${t}.x + ${t}.y + ${t}.z + ${t}.w)` : e === 2 ? `(${t}.x + ${t}.y)` : e === 3 ? `(${t}.x + ${t}.y + ${t}.z)` : t, K = (t, e, r, n) => t.startsWith("uniforms.") && r > 4 ? typeof e == "string" ? n === "f16" ? `${t}[(${e}) / 8][(${e}) % 8 / 4][(${e}) % 8 % 4]` : `${t}[(${e}) / 4][(${e}) % 4]` : n === "f16" ? `${t}[${Math.floor(e / 8)}][${Math.floor(e % 8 / 4)}][${e % 8 % 4}]` : `${t}[${Math.floor(e / 4)}][${e % 4}]` : r > 1 ? `${t}[${e}]` : t, an = (t, e, r, n, o) => {
    let i = typeof r == "number", u = i ? r : r.length, s = [...new Array(u).keys()], d = u < 2 ? "u32" : u <= 4 ? `vec${u}<u32>` : `array<u32, ${u}>`, c = xo(e, o), p = typeof c == "string" ? c : c[1], f = typeof c == "string" ? c : c[0], g = { indices: d, value: p, storage: f, tensor: e }, b = (M) => typeof M == "string" ? M : `${M}u`, y = { offsetToIndices: false, indicesToOffset: false, broadcastedIndicesToOffset: false, set: false, setByIndices: false, get: false, getByIndices: false }, $ = i ? "uniforms." : "", T = `${$}${t}_shape`, _ = `${$}${t}_strides`, w = "";
    for (let M = 0; M < u - 1; M++) w += `
    let dim${M} = current / ${K(_, M, u)};
    let rest${M} = current % ${K(_, M, u)};
    indices[${M}] = dim${M};
    current = rest${M};
    `;
    w += `indices[${u - 1}] = current;`;
    let S = u < 2 ? "" : `
  fn o2i_${t}(offset: u32) -> ${g.indices} {
    var indices: ${g.indices};
    var current = offset;
    ${w}
    return indices;
  }`, I = (M) => (y.offsetToIndices = true, u < 2 ? M : `o2i_${t}(${M})`), C = [];
    if (u >= 2) for (let M = u - 1; M >= 0; M--) C.push(`${K(_, M, u)} * (indices[${M}])`);
    let E = u < 2 ? "" : `
  fn i2o_${t}(indices: ${g.indices}) -> u32 {
    return ${C.join("+")};
  }`, B = (M) => (y.indicesToOffset = true, u < 2 ? M : `i2o_${t}(${M})`), x = (...M) => u === 0 ? "0u" : `${g.indices}(${M.map(b).join(",")})`, U = (M, G) => u < 2 ? `${M}` : `${K(M, G, u)}`, N = (M, G, he) => u < 2 ? `${M}=${he};` : `${K(M, G, u)}=${he};`, F = {}, Z = (M, G) => {
      y.broadcastedIndicesToOffset = true;
      let he = `${G.name}broadcastedIndicesTo${t}Offset`;
      if (he in F) return `${he}(${M})`;
      let Ne = [];
      for (let Ae = u - 1; Ae >= 0; Ae--) {
        let ke = G.indicesGet("outputIndices", Ae + G.rank - u);
        Ne.push(`${U(_, Ae)} * (${ke} % ${U(T, Ae)})`);
      }
      return F[he] = `fn ${he}(outputIndices: ${G.type.indices}) -> u32 {
             return ${Ne.length > 0 ? Ne.join("+") : "0u"};
           }`, `${he}(${M})`;
    }, ee = (M, G) => (() => {
      if (g.storage === g.value) return `${t}[${M}]=${G};`;
      if (g.storage === "vec2<u32>" && g.value === "i32") return `${t}[${M}]=vec2<u32>(u32(${G}), select(0u, 0xFFFFFFFFu, ${G} < 0));`;
      if (g.storage === "vec2<u32>" && g.value === "u32") return `${t}[${M}]=vec2<u32>(u32(${G}), 0u);`;
      if (g.storage === "u32" && g.value === "vec4<bool>") return `${t}[${M}]=dot(vec4<u32>(0x1, 0x100, 0x10000, 0x1000000), vec4<u32>(${G}));`;
      throw new Error(`not supported combination of storage type ${g.storage} and value type ${g.value} yet`);
    })(), D = (M) => (() => {
      if (g.storage === g.value) return `${t}[${M}]`;
      if (g.storage === "vec2<u32>" && g.value === "i32") return `i32(${t}[${M}].x)`;
      if (g.storage === "vec2<u32>" && g.value === "u32") return `u32(${t}[${M}].x)`;
      if (g.storage === "u32" && g.value === "vec4<bool>") return `vec4<bool>(bool(${t}[${M}] & 0xFFu), bool(${t}[${M}] & 0xFF00u), bool(${t}[${M}] & 0xFF0000u), bool(${t}[${M}] & 0xFF000000u))`;
      throw new Error(`not supported combination of storage type ${g.storage} and value type ${g.value} yet`);
    })(), j = u < 2 ? "" : `
  fn get_${t}ByIndices(indices: ${g.indices}) -> ${p} {
    return ${D(`i2o_${t}(indices)`)};
  }`, Y = u < 2 ? "" : (() => {
      let M = s.map((he) => `d${he}: u32`).join(", "), G = s.map((he) => `d${he}`).join(", ");
      return `
  fn get_${t}(${M}) -> ${p} {
    return get_${t}ByIndices(${x(G)});
  }`;
    })(), L = (...M) => {
      if (M.length !== u) throw new Error(`indices length must be ${u}`);
      let G = M.map(b).join(",");
      return u === 0 ? D("0u") : u === 1 ? D(G[0]) : (y.get = true, y.getByIndices = true, y.indicesToOffset = true, `get_${t}(${G})`);
    }, J = (M) => u < 2 ? D(M) : (y.getByIndices = true, y.indicesToOffset = true, `get_${t}ByIndices(${M})`), le = u < 2 ? "" : `
  fn set_${t}ByIndices(indices: ${g.indices}, value: ${p}) {
    ${ee(`i2o_${t}(indices)`, "value")}
  }`, ne = u < 2 ? "" : (() => {
      let M = s.map((he) => `d${he}: u32`).join(", "), G = s.map((he) => `d${he}`).join(", ");
      return `
  fn set_${t}(${M}, value: ${p}) {
    set_${t}ByIndices(${x(G)}, value);
  }`;
    })();
    return { impl: () => {
      let M = [], G = false;
      return y.offsetToIndices && (M.push(S), G = true), y.indicesToOffset && (M.push(E), G = true), y.broadcastedIndicesToOffset && (Object.values(F).forEach((he) => M.push(he)), G = true), y.set && (M.push(ne), G = true), y.setByIndices && (M.push(le), G = true), y.get && (M.push(Y), G = true), y.getByIndices && (M.push(j), G = true), !i && G && M.unshift(`const ${T} = ${g.indices}(${r.join(",")});`, `const ${_} = ${g.indices}(${k.computeStrides(r).join(",")});`), M.join(`
`);
    }, type: g, offsetToIndices: I, indicesToOffset: B, broadcastedIndicesToOffset: Z, indices: x, indicesGet: U, indicesSet: N, set: (...M) => {
      if (M.length !== u + 1) throw new Error(`indices length must be ${u}`);
      let G = M[u];
      if (typeof G != "string") throw new Error("value must be string");
      let he = M.slice(0, u).map(b).join(",");
      return u === 0 ? ee("0u", G) : u === 1 ? ee(he[0], G) : (y.set = true, y.setByIndices = true, y.indicesToOffset = true, `set_${t}(${he}, ${G})`);
    }, setByOffset: ee, setByIndices: (M, G) => u < 2 ? ee(M, G) : (y.setByIndices = true, y.indicesToOffset = true, `set_${t}ByIndices(${M}, ${G});`), get: L, getByOffset: D, getByIndices: J, usage: n, name: t, strides: _, shape: T, rank: u };
  }, O = (t, e, r, n = 1) => an(t, e, r, "input", n), R = (t, e, r, n = 1) => an(t, e, r, "output", n), ou = (t, e, r) => an(t, e, r, "atomicOutput", 1), sn = (t, e, r, n = 1) => an(t, e, r, "internal", n), $o = class {
    constructor(e, r) {
      this.normalizedDispatchGroup = e;
      this.limits = r;
      this.internalVariables = [];
      this.variables = [];
      this.uniforms = [];
      this.variableIndex = 0;
    }
    guardAgainstOutOfBoundsWorkgroupSizes(e) {
      return `if (global_idx >= ${typeof e == "number" ? `${e}u` : e}) { return; }`;
    }
    mainStart(e = Ut) {
      let r = typeof e == "number" ? e : e[0], n = typeof e == "number" ? 1 : e[1], o = typeof e == "number" ? 1 : e[2];
      if (r > this.limits.maxComputeWorkgroupSizeX || n > this.limits.maxComputeWorkgroupSizeY || o > this.limits.maxComputeWorkgroupSizeZ) throw new Error(`workgroup size [${r}, ${n}, ${o}] exceeds the maximum workgroup size [${this.limits.maxComputeWorkgroupSizeX}, ${this.limits.maxComputeWorkgroupSizeY}, ${this.limits.maxComputeWorkgroupSizeZ}].`);
      if (r * n * o > this.limits.maxComputeInvocationsPerWorkgroup) throw new Error(`workgroup size [${r}, ${n}, ${o}] exceeds the maximum workgroup invocations ${this.limits.maxComputeInvocationsPerWorkgroup}.`);
      let i = this.normalizedDispatchGroup[1] === 1 && this.normalizedDispatchGroup[2] === 1, u = i ? `@builtin(global_invocation_id) global_id : vec3<u32>,
    @builtin(workgroup_id) workgroup_id : vec3<u32>,
    @builtin(local_invocation_index) local_idx : u32,
    @builtin(local_invocation_id) local_id : vec3<u32>` : `@builtin(global_invocation_id) global_id : vec3<u32>,
                                             @builtin(local_invocation_id) local_id : vec3<u32>,
    @builtin(local_invocation_index) local_idx : u32,
    @builtin(workgroup_id) workgroup_id : vec3<u32>,
    @builtin(num_workgroups) num_workgroups : vec3<u32>`, s = i ? `let global_idx = global_id.x;
         let workgroup_index = workgroup_id.x;` : `let workgroup_index = workgroup_id.z * num_workgroups[0] * num_workgroups[1] +
             workgroup_id.y * num_workgroups[0] + workgroup_id.x;
         let global_idx = workgroup_index * ${r * n * o}u + local_idx;`;
      return `@compute @workgroup_size(${r}, ${n}, ${o})
  fn main(${u}) {
    ${s}
  `;
    }
    appendVariableUniforms(e) {
      e.rank !== 0 && (e.shape.startsWith("uniforms.") && this.uniforms.push({ name: e.shape.replace("uniforms.", ""), type: "u32", length: e.rank }), e.strides.startsWith("uniforms.") && this.uniforms.push({ name: e.strides.replace("uniforms.", ""), type: "u32", length: e.rank }));
    }
    declareVariable(e, r) {
      if (e.usage === "internal") throw new Error("cannot use internal variable with declareVariable(). use registerInternalVariables() instead.");
      this.variables.push(e), this.appendVariableUniforms(e);
      let n = e.usage === "input" ? "read" : "read_write", o = e.usage === "atomicOutput" ? "atomic<i32>" : e.type.storage;
      return `@group(0) @binding(${r}) var<storage, ${n}> ${e.name}: array<${o}>;`;
    }
    declareVariables(...e) {
      return e.map((r) => this.declareVariable(r, this.variableIndex++)).join(`
`);
    }
    registerInternalVariable(e) {
      if (e.usage !== "internal") throw new Error("cannot use input or output variable with registerInternalVariable(). use declareVariables() instead.");
      this.internalVariables.push(e), this.appendVariableUniforms(e);
    }
    registerInternalVariables(...e) {
      return e.forEach((r) => this.registerInternalVariable(r)), this;
    }
    registerUniform(e, r, n = 1) {
      return this.uniforms.push({ name: e, type: r, length: n }), this;
    }
    registerUniforms(e) {
      return this.uniforms = this.uniforms.concat(e), this;
    }
    uniformDeclaration() {
      if (this.uniforms.length === 0) return "";
      let e = [];
      for (let { name: r, type: n, length: o } of this.uniforms) if (o && o > 4) n === "f16" ? e.push(`@align(16) ${r}:array<mat2x4<${n}>, ${Math.ceil(o / 8)}>`) : e.push(`${r}:array<vec4<${n}>, ${Math.ceil(o / 4)}>`);
      else {
        let i = o == null || o === 1 ? n : `vec${o}<${n}>`;
        e.push(`${r}:${i}`);
      }
      return `
      struct Uniforms { ${e.join(", ")} };
      @group(0) @binding(${this.variableIndex}) var<uniform> uniforms: Uniforms;`;
    }
    get additionalImplementations() {
      return this.uniformDeclaration() + this.variables.map((e) => e.impl()).join(`
`) + this.internalVariables.map((e) => e.impl()).join(`
`);
    }
    get variablesInfo() {
      if (this.uniforms.length === 0) return;
      let e = (r) => [12, 10, 1, 6][["u32", "f16", "f32", "i32"].indexOf(r)];
      return this.uniforms.map((r) => [e(r.type), r.length ?? 1]);
    }
  }, iu = (t, e) => new $o(t, e);
});
var $h;
var au;
var xh;
var Sh;
var Th;
var Ih;
var ze;
var su;
var uu;
var pt = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  $h = (t, e) => {
    if (!t || t.length !== 1) throw new Error("Transpose requires 1 input.");
    if (e.length !== 0 && e.length !== t[0].dims.length) throw new Error(`perm size ${e.length} does not match input rank ${t[0].dims.length}`);
  }, au = (t, e) => e.length !== 0 ? e : [...new Array(t).keys()].reverse(), xh = (t, e) => k.sortBasedOnPerm(t, au(t.length, e)), Sh = (t, e, r, n) => {
    let o = `fn perm(i: ${n.type.indices}) -> ${r.type.indices} {
    var a: ${r.type.indices};`;
    for (let i = 0; i < e; ++i) o += `a[${t[i]}]=i[${i}];`;
    return o += "return a;}";
  }, Th = (t, e) => {
    let r = [], n = [];
    for (let o = 0; o < t.length; ++o) t[o] !== 1 && r.push(t[o]), t[e[o]] !== 1 && n.push(e[o]);
    return { newShape: r, newPerm: n };
  }, Ih = (t, e) => {
    let r = 0;
    for (let n = 0; n < t.length; ++n) if (e[t[n]] !== 1) {
      if (t[n] < r) return false;
      r = t[n];
    }
    return true;
  }, ze = (t, e) => {
    let r = t.dataType, n = t.dims.length, o = au(n, e), i = xh(t.dims, o), u = t.dims, s = i, d = n < 2 || Ih(o, t.dims), c;
    if (d) return c = ($) => {
      let T = O("input", r, u, 4), _ = R("output", r, s, 4);
      return `
  ${$.registerUniform("output_size", "u32").declareVariables(T, _)}
  ${$.mainStart()}
    ${$.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
    output[global_idx] = input[global_idx];
  }`;
    }, { name: "TransposeCopy", shaderCache: { inputDependencies: ["type"] }, getRunData: () => {
      let $ = k.size(i);
      return { outputs: [{ dims: i, dataType: t.dataType }], dispatchGroup: { x: Math.ceil($ / 64 / 4) }, programUniforms: [{ type: 12, data: Math.ceil($ / 4) }] };
    }, getShaderSource: c };
    let { newShape: p, newPerm: f } = Th(t.dims, o), g = k.areEqual(f, [2, 3, 1]), b = k.areEqual(f, [3, 1, 2]);
    if (p.length === 2 || g || b) {
      u = g ? [p[0], p[1] * p[2]] : b ? [p[0] * p[1], p[2]] : p, s = [u[1], u[0]];
      let $ = 16;
      return c = (T) => {
        let _ = O("a", r, u.length), w = R("output", r, s.length);
        return `
  ${T.registerUniform("output_size", "u32").declareVariables(_, w)}
  var<workgroup> tile : array<array<${w.type.value}, ${$ + 1}>, ${$}>;
  ${T.mainStart([$, $, 1])}
    let stride = (uniforms.output_shape[1] - 1) / ${$} + 1;
    let workgroup_id_x = workgroup_index % stride;
    let workgroup_id_y = workgroup_index / stride;
    let input_col = workgroup_id_y * ${$}u + local_id.x;
    let input_row = workgroup_id_x * ${$}u + local_id.y;
    if (input_row < uniforms.a_shape[0] && input_col < uniforms.a_shape[1]) {
      tile[local_id.y][local_id.x] = ${_.getByIndices(`${_.type.indices}(input_row, input_col)`)};
    }
    workgroupBarrier();

    let output_col = workgroup_id_x * ${$}u + local_id.x;
    let output_row = workgroup_id_y * ${$}u + local_id.y;
    if (output_row < uniforms.output_shape[0] && output_col < uniforms.output_shape[1]) {
      ${w.setByIndices(`${w.type.indices}(output_row, output_col)`, "tile[local_id.x][local_id.y]")}
    }
  }`;
      }, { name: "TransposeShared", shaderCache: { inputDependencies: ["type"] }, getRunData: () => {
        let T = k.size(i);
        return { outputs: [{ dims: i, dataType: t.dataType }], dispatchGroup: { x: Math.ceil(s[1] / $), y: Math.ceil(s[0] / $) }, programUniforms: [{ type: 12, data: T }, ...W(u, s)] };
      }, getShaderSource: c };
    }
    return c = ($) => {
      let T = O("a", r, u.length), _ = R("output", r, s.length);
      return `
  ${$.registerUniform("output_size", "u32").declareVariables(T, _)}

  ${Sh(o, n, T, _)}

  ${$.mainStart()}
    ${$.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}

    let indices = ${_.offsetToIndices("global_idx")};
    let aIndices = perm(indices);

    ${_.setByOffset("global_idx", T.getByIndices("aIndices"))}
  }`;
    }, { name: "Transpose", shaderCache: { hint: `${e}`, inputDependencies: ["rank"] }, getRunData: () => {
      let $ = k.size(i);
      return { outputs: [{ dims: i, dataType: t.dataType }], dispatchGroup: { x: Math.ceil($ / 64) }, programUniforms: [{ type: 12, data: $ }, ...W(u, s)] };
    }, getShaderSource: c };
  }, su = (t, e) => {
    $h(t.inputs, e.perm), t.compute(ze(t.inputs[0], e.perm));
  }, uu = (t) => Q({ perm: t.perm });
});
var Ah;
var Ch;
var Eh;
var kh;
var Ph;
var Oh;
var Dh;
var Bh;
var zh;
var Mh;
var it;
var du;
var lu;
var cu;
var pu;
var mu;
var fu;
var hu;
var gu;
var yu;
var bu;
var _u = V(() => {
  "use strict";
  X();
  te();
  oe();
  un();
  pt();
  Ah = { max: "select(bestValue, candidate, candidate > bestValue)", min: "select(bestValue, candidate, candidate < bestValue)", mean: "bestValue + candidate", sum: "bestValue + candidate", prod: "bestValue * candidate", sumSquare: "bestValue + candidate * candidate", logSumExp: "bestValue + exp(candidate)", l1: "bestValue + abs(candidate)", l2: "bestValue + candidate * candidate", logSum: "bestValue + candidate" }, Ch = { max: "select(bestValue, candidate, candidate > bestValue)", min: "select(bestValue, candidate, candidate < bestValue)", mean: "bestValue + candidate", sum: "bestValue + candidate", prod: "bestValue * candidate", sumSquare: "bestValue + candidate", logSumExp: "bestValue + candidate", l1: "bestValue + candidate", l2: "bestValue + candidate", logSum: "bestValue + candidate" }, Eh = { max: "_A[offset]", min: "_A[offset]", mean: "0", sum: "0", prod: "1", sumSquare: "0", logSumExp: "0", l1: "0", l2: "0", logSum: "0" }, kh = { max: "bestValue", min: "bestValue", sum: "bestValue", prod: "bestValue", sumSquare: "bestValue", logSumExp: "log(bestValue)", l1: "bestValue", l2: "sqrt(bestValue)", logSum: "log(bestValue)" }, Ph = (t, e) => {
    let r = [];
    for (let n = e - t; n < e; ++n) r.push(n);
    return r;
  }, Oh = (t, e) => {
    let r = [], n = t.length;
    for (let i = 0; i < n; i++) e.indexOf(i) === -1 && r.push(t[i]);
    let o = e.map((i) => t[i]);
    return [r, o];
  }, Dh = (t, e) => {
    let r = t.length + e.length, n = [], o = 0;
    for (let i = 0; i < r; i++) e.indexOf(i) === -1 ? n.push(t[o++]) : n.push(1);
    return n;
  }, Bh = (t, e) => {
    for (let r = 0; r < t.length; ++r) if (t[t.length - r - 1] !== e - 1 - r) return false;
    return true;
  }, zh = (t, e) => {
    let r = [];
    if (!Bh(t, e)) {
      for (let n = 0; n < e; ++n) t.indexOf(n) === -1 && r.push(n);
      t.forEach((n) => r.push(n));
    }
    return r;
  }, Mh = (t, e, r, n, o, i, u) => {
    let s = r[0].dims, d = k.size(i), c = k.size(u), p = O("_A", r[0].dataType, s), f = R("output", o, i), g = 64;
    d === 1 && (g = 256);
    let b = `
          var<workgroup> aBestValues : array<f32, ${g}>;
       `, y = ($) => `
        ${$.registerUniform("reduceSize", "u32").declareVariables(p, f)}
        ${b}
        fn DIV_CEIL(a : u32, b : u32) -> u32 {
          return ((a - 1u) / b + 1u);
         }
         ${$.mainStart(g)}

          let outputIndex = global_idx / ${g};
          let offset = outputIndex * uniforms.reduceSize;

          var bestValue = f32(${Eh[n]});
          let Length = uniforms.reduceSize;
          for (var k = local_idx; k < Length; k = k + ${g}) {
           let candidate = f32(${p.getByOffset("offset + k")});
           bestValue = ${Ah[n]};
          }
          aBestValues[local_idx] = bestValue;
          workgroupBarrier();

         var reduceSize = min(Length, ${g}u);
         for (var currentSize = reduceSize / 2u; reduceSize > 1u;
             currentSize = reduceSize / 2u) {
           let interval = DIV_CEIL(reduceSize, 2u);
           if (local_idx < currentSize) {
            let candidate = aBestValues[local_idx + interval];
            bestValue = ${Ch[n]};
            aBestValues[local_idx] = bestValue;
           }
           reduceSize = interval;
           workgroupBarrier();
         }

         if (local_idx == 0u) {
          ${f.setByOffset("outputIndex", `${n === "mean" ? `${f.type.storage}(bestValue / f32(uniforms.reduceSize))` : `${f.type.storage}(${kh[n]})`}`)};
         }
        }`;
    return { name: t, shaderCache: { hint: `${e};${g}`, inputDependencies: ["type"] }, getShaderSource: y, getRunData: () => ({ outputs: [{ dims: i, dataType: o }], dispatchGroup: { x: d }, programUniforms: [{ type: 12, data: c }] }) };
  }, it = (t, e, r, n) => {
    let o = t.inputs.length === 1 ? r : To(t.inputs, r), i = o.axes;
    i.length === 0 && !o.noopWithEmptyAxes && (i = t.inputs[0].dims.map((b, y) => y));
    let u = k.normalizeAxes(i, t.inputs[0].dims.length), s = u, d = t.inputs[0], c = zh(s, t.inputs[0].dims.length);
    c.length > 0 && (d = t.compute(ze(t.inputs[0], c), { inputs: [0], outputs: [-1] })[0], s = Ph(s.length, d.dims.length));
    let [p, f] = Oh(d.dims, s), g = p;
    o.keepDims && (g = Dh(p, u)), t.compute(Mh(e, o.cacheKey, [d], n, t.inputs[0].dataType, g, f), { inputs: [d] });
  }, du = (t, e) => {
    it(t, "ReduceMeanShared", e, "mean");
  }, lu = (t, e) => {
    it(t, "ReduceL1Shared", e, "l1");
  }, cu = (t, e) => {
    it(t, "ReduceL2Shared", e, "l2");
  }, pu = (t, e) => {
    it(t, "ReduceLogSumExpShared", e, "logSumExp");
  }, mu = (t, e) => {
    it(t, "ReduceMaxShared", e, "max");
  }, fu = (t, e) => {
    it(t, "ReduceMinShared", e, "min");
  }, hu = (t, e) => {
    it(t, "ReduceProdShared", e, "prod");
  }, gu = (t, e) => {
    it(t, "ReduceSumShared", e, "sum");
  }, yu = (t, e) => {
    it(t, "ReduceSumSquareShared", e, "sumSquare");
  }, bu = (t, e) => {
    it(t, "ReduceLogSumShared", e, "logSum");
  };
});
var at;
var Rh;
var dn;
var To;
var st;
var Uh;
var Nh;
var Vh;
var Lh;
var Wh;
var Gh;
var Hh;
var Fh;
var qh;
var Kh;
var ut;
var wu;
var vu;
var $u;
var xu;
var Su;
var Tu;
var Iu;
var Au;
var Cu;
var Eu;
var un = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  _u();
  at = (t) => {
    if (!t || t.length === 0 || t.length > 2) throw new Error("Reduce op requires 1 or 2 inputs.");
    if (t.length === 2 && t[1].dims.length !== 1) throw new Error("Invalid axes input dims.");
  }, Rh = (t) => ["", "", `var value = ${t.getByIndices("input_indices")};`, ""], dn = (t, e, r, n, o, i, u = false, s = false) => {
    let d = [], c = r[0].dims, p = c.length, f = k.normalizeAxes(o, p), g = !s && f.length === 0;
    c.forEach((T, _) => {
      g || f.indexOf(_) >= 0 ? u && d.push(1) : d.push(T);
    });
    let b = d.length, y = k.size(d);
    return { name: t, shaderCache: e, getShaderSource: (T) => {
      let _ = [], w = O("_A", r[0].dataType, p), S = R("output", i, b), I = n(w, S, f), C = I[2];
      for (let E = 0, B = 0; E < p; E++) g || f.indexOf(E) >= 0 ? (u && B++, C = `for(var j${E}: u32 = 0; j${E} < ${c[E]}; j${E}++) {
                  ${I[2].includes("last_index") ? `let last_index = j${E};` : ""}
                  ${w.indicesSet("input_indices", E, `j${E}`)}
                  ${C}
                }`) : (_.push(`${w.indicesSet("input_indices", E, S.indicesGet("output_indices", B))};`), B++);
      return `

        ${T.registerUniform("output_size", "u32").declareVariables(w, S)}

        ${T.mainStart()}
          ${T.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
          var input_indices: ${w.type.indices};
          let output_indices = ${S.offsetToIndices("global_idx")};

          ${_.join(`
`)}
          ${I[0]}       // init ops for reduce max/min
          ${I[1]}
          ${C}
          ${I[3]}
          ${I.length === 4 ? S.setByOffset("global_idx", "value") : I.slice(4).join(`
`)}
        }`;
    }, getRunData: () => ({ outputs: [{ dims: d, dataType: i }], dispatchGroup: { x: Math.ceil(y / 64) }, programUniforms: [{ type: 12, data: y }, ...W(c, d)] }) };
  }, To = (t, e) => {
    let r = [];
    return t[1].dims[0] > 0 && t[1].getBigInt64Array().forEach((n) => r.push(Number(n))), Q({ axes: r, keepDims: e.keepDims, noopWithEmptyAxes: e.noopWithEmptyAxes });
  }, st = (t, e, r, n) => {
    let o = t.inputs, i = o.length === 1 ? r : To(o, r);
    t.compute(dn(e, { hint: i.cacheKey, inputDependencies: ["rank"] }, [o[0]], i.noopWithEmptyAxes && i.axes.length === 0 ? Rh : n, i.axes, o[0].dataType, i.keepDims, i.noopWithEmptyAxes), { inputs: [0] });
  }, Uh = (t, e) => {
    at(t.inputs), st(t, "ReduceLogSum", e, (n, o) => [`var value = ${o.type.storage}(0);`, "", `value += ${n.getByIndices("input_indices")};`, "value = log(value);"]);
  }, Nh = (t, e) => {
    at(t.inputs), st(t, "ReduceL1", e, (n, o) => [`var value = ${o.type.storage}(0);`, "", `value += abs(${n.getByIndices("input_indices")});`, ""]);
  }, Vh = (t, e) => {
    at(t.inputs), st(t, "ReduceL2", e, (n, o) => [`var t = ${o.type.value}(0); var value = ${o.type.value}(0);`, "", `t = ${n.getByIndices("input_indices")}; value += (t * t);`, "value = sqrt(value);"]);
  }, Lh = (t, e) => {
    at(t.inputs), st(t, "ReduceLogSumExp", e, (n, o) => [`var value = ${o.type.storage}(0);`, "", `value += exp(${n.getByIndices("input_indices")});`, "value = log(value);"]);
  }, Wh = (t, e) => {
    at(t.inputs), st(t, "ReduceMax", e, (n, o, i) => {
      let u = [];
      for (let s = 0; s < n.rank; s++) (i.indexOf(s) >= 0 || i.length === 0) && u.push(n.indicesSet("input_indices", s, 0));
      return [`${u.join(`
`)}`, `var value = ${n.getByIndices("input_indices")};`, `value = max(value, ${n.getByIndices("input_indices")});`, ""];
    });
  }, Gh = (t, e) => {
    at(t.inputs), st(t, "ReduceMean", e, (n, o, i) => {
      let u = 1;
      for (let s = 0; s < n.rank; s++) (i.indexOf(s) >= 0 || i.length === 0) && (u *= t.inputs[0].dims[s]);
      return ["var sum = f32(0);", "", `sum += f32(${n.getByIndices("input_indices")});`, `let value = ${o.type.value}(sum / ${u});`];
    });
  }, Hh = (t, e) => {
    at(t.inputs), st(t, "ReduceMin", e, (n, o, i) => {
      let u = [];
      for (let s = 0; s < n.rank; s++) (i.indexOf(s) >= 0 || i.length === 0) && u.push(`input_indices[${s}] = 0;`);
      return [`${u.join(`
`)}`, `var value = ${n.getByIndices("input_indices")};`, `value = min(value, ${n.getByIndices("input_indices")});`, ""];
    });
  }, Fh = (t, e) => {
    at(t.inputs), st(t, "ReduceProd", e, (n, o) => [`var value = ${o.type.storage}(1);`, "", `value *= ${n.getByIndices("input_indices")};`, ""]);
  }, qh = (t, e) => {
    at(t.inputs), st(t, "ReduceSum", e, (n, o) => [`var value = ${o.type.storage}(0);`, "", `value += ${n.getByIndices("input_indices")};`, ""]);
  }, Kh = (t, e) => {
    at(t.inputs), st(t, "ReduceSumSquare", e, (n, o) => [`var t = ${o.type.value}(0); var value = ${o.type.value}(0);`, "", `t = ${n.getByIndices("input_indices")}; value += t * t;`, ""]);
  }, ut = (t, e, r) => {
    if (e.length === 0) return r;
    let n = 1, o = 1;
    for (let i = 0; i < e.length; i++) e.indexOf(i) === -1 ? n *= t[i] : o *= t[i];
    return o < 32 && n > 1024;
  }, wu = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Gh(t, e) : du(t, e);
  }, vu = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Nh(t, e) : lu(t, e);
  }, $u = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Vh(t, e) : cu(t, e);
  }, xu = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Lh(t, e) : pu(t, e);
  }, Su = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Wh(t, e) : mu(t, e);
  }, Tu = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Hh(t, e) : fu(t, e);
  }, Iu = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Fh(t, e) : hu(t, e);
  }, Au = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? qh(t, e) : gu(t, e);
  }, Cu = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Kh(t, e) : yu(t, e);
  }, Eu = (t, e) => {
    ut(t.inputs[0].dims, e.axes, e.noopWithEmptyAxes) ? Uh(t, e) : bu(t, e);
  };
});
var ku;
var Pu;
var Ou;
var Io;
var Du = V(() => {
  "use strict";
  X();
  Ie();
  un();
  ku = (t) => {
    if (!t || t.length === 0 || t.length > 2) throw new Error("ArgMinMaxOp op requires 1 or 2 inputs.");
    if (t[0].dataType !== 1) throw new Error("Invalid input type.");
  }, Pu = (t, e) => {
    ku(t.inputs);
    let r = (n, o, i) => {
      let u = [];
      for (let s = 0; s < n.rank; s++) (i.indexOf(s) >= 0 || i.length === 0) && u.push(`input_indices[${s}] = 0;`);
      return [`${u.join(`
`)}`, `var value = ${n.getByIndices("input_indices")};
var best_index : i32 = 0;`, `if (${n.getByIndices("input_indices")} ${e.selectLastIndex > 0 ? "<=" : "<"} value) {
         value = ${n.getByIndices("input_indices")};
         best_index = i32(last_index);
       }`, "", o.setByOffset("global_idx", "best_index")];
    };
    t.compute(dn("ArgMin", { hint: e.cacheKey, inputDependencies: ["rank"] }, [t.inputs[0]], r, [e.axis], 7, e.keepDims), { inputs: [0] });
  }, Ou = (t, e) => {
    ku(t.inputs);
    let r = (n, o, i) => {
      let u = [];
      for (let s = 0; s < n.rank; s++) (i.indexOf(s) >= 0 || i.length === 0) && u.push(`input_indices[${s}] = 0;`);
      return [`${u.join(`
`)}`, `var value = ${n.getByIndices("input_indices")};
var best_index : i32 = 0;`, `if (${n.getByIndices("input_indices")} ${e.selectLastIndex > 0 ? ">=" : ">"} value) {
         value = ${n.getByIndices("input_indices")};
         best_index = i32(last_index);
       }`, "", o.setByOffset("global_idx", "best_index")];
    };
    t.compute(dn("argMax", { hint: e.cacheKey, inputDependencies: ["rank"] }, [t.inputs[0]], r, [e.axis], 7, e.keepDims), { inputs: [0] });
  }, Io = (t) => Q(t);
});
var jh;
var Ao;
var Zh;
var Qh;
var Yh;
var jt;
var Xh;
var Bu;
var ln = V(() => {
  "use strict";
  X();
  te();
  on();
  oe();
  jh = (t, e) => {
    let r = t[0], n = t[1], o = t[2], i = t[3], u = t[4], s = t[5];
    if (u && s) throw new Error("Attention cannot have both past and attention_bias");
    if (r.dims.length !== 3) throw new Error('Input "input" must have 3 dimensions');
    let d = r.dims[0], c = r.dims[1], p = r.dims[2];
    if (o.dims.length !== 1) throw new Error('Input "bias" is expected to have 1 dimensions');
    if (n.dims.length !== 2) throw new Error('Input "weights" is expected to have 2 dimensions');
    if (n.dims[0] !== p) throw new Error("Input 1 dimension 0 should have same length as dimension 2 of input 0");
    if (o.dims[0] !== n.dims[1]) throw new Error('Input "bias" dimension 0 should have same length as dimension 1 of input "weights"');
    let f = o.dims[0] / 3, g = f, b = g;
    if (e.qkvHiddenSizes.length > 0) {
      if (e.qkvHiddenSizes.length !== 3) throw new Error("qkv_hidden_sizes attribute should have 3 elements");
      for (let S of e.qkvHiddenSizes) if (S % e.numHeads !== 0) throw new Error("qkv_hidden_sizes should be divisible by num_heads");
      f = e.qkvHiddenSizes[0], g = e.qkvHiddenSizes[1], b = e.qkvHiddenSizes[2];
    }
    let y = c;
    if (f !== g) throw new Error("qkv_hidden_sizes first element should be same as the second");
    if (o.dims[0] !== f + g + b) throw new Error('Input "bias" dimension 0 should have same length as sum of Q/K/V hidden sizes');
    let $ = 0;
    if (u) {
      if (g !== b) throw new Error('Input "past" expect k_hidden_size == v_hidden_size');
      if (u.dims.length !== 5) throw new Error('Input "past" must have 5 dimensions');
      if (u.dims[0] !== 2) throw new Error('Input "past" first dimension must be 2');
      if (u.dims[1] !== d) throw new Error('Input "past" second dimension must be batch_size');
      if (u.dims[2] !== e.numHeads) throw new Error('Input "past" third dimension must be num_heads');
      if (u.dims[4] !== g / e.numHeads) throw new Error('Input "past" fifth dimension must be k_hidden_size / num_heads');
      e.pastPresentShareBuffer || ($ = u.dims[3]);
    }
    let T = y + $, _ = -1, w = 0;
    if (i) throw new Error("Mask not supported");
    if (u) throw new Error("past is not supported");
    if (s) {
      if (s.dims.length !== 4) throw new Error('Input "attention_bias" must have 4 dimensions');
      if (s.dims[0] !== d || s.dims[1] !== e.numHeads || s.dims[2] !== c || s.dims[3] !== T) throw new Error('Expect "attention_bias" shape (batch_size, num_heads, sequence_length, total_sequence_length)');
    }
    return { batchSize: d, sequenceLength: c, pastSequenceLength: $, kvSequenceLength: y, totalSequenceLength: T, maxSequenceLength: _, inputHiddenSize: p, hiddenSize: f, vHiddenSize: b, headSize: Math.floor(f / e.numHeads), vHeadSize: Math.floor(b / e.numHeads), numHeads: e.numHeads, isUnidirectional: false, pastPresentShareBuffer: false, maskFilterValue: e.maskFilterValue, maskType: w, scale: e.scale, broadcastResPosBias: false, passPastInKv: false, qkvFormat: 1 };
  }, Ao = (t, e, r) => e && t ? `
      let total_sequence_length_input = u32(${e.getByOffset("0")});
      let present_sequence_length = max(total_sequence_length_input, uniforms.past_sequence_length);
      let is_subsequent_prompt: bool = sequence_length > 1 && sequence_length != total_sequence_length_input;
      let is_first_prompt: bool = is_subsequent_prompt == false && sequence_length == total_sequence_length_input;
      total_sequence_length = u32(${t?.getByOffset("batchIdx")}) + 1;
      var past_sequence_length: u32 = 0;
      if (is_first_prompt == false) {
        past_sequence_length = total_sequence_length - sequence_length;
      }
       ` : `
    ${r ? "let past_sequence_length = uniforms.past_sequence_length" : ""};
    let present_sequence_length = total_sequence_length;
    `, Zh = (t, e, r, n, o, i, u, s) => {
    let d = _e(u ? 1 : i), c = 64, p = i / d;
    p < c && (c = 32);
    let f = Math.ceil(i / d / c), g = [{ type: 12, data: e }, { type: 12, data: r }, { type: 12, data: n }, { type: 12, data: o }, { type: 12, data: p }, { type: 12, data: f }], b = $e(t.dataType, d), y = Ee(1, d), $ = ["type"];
    u && $.push("type"), s && $.push("type");
    let T = (_) => {
      let w = R("x", t.dataType, t.dims, d), S = [w], I = u ? O("seq_lens", u.dataType, u.dims) : void 0;
      I && S.push(I);
      let C = s ? O("total_sequence_length_input", s.dataType, s.dims) : void 0;
      C && S.push(C);
      let E = Ee(t.dataType), B = [{ name: "batch_size", type: "u32" }, { name: "num_heads", type: "u32" }, { name: "past_sequence_length", type: "u32" }, { name: "sequence_length", type: "u32" }, { name: "total_sequence_length", type: "u32" }, { name: "elements_per_thread", type: "u32" }];
      return `
  var<workgroup> thread_max: array<f32, ${c}>;
  var<workgroup> thread_sum: array<f32, ${c}>;
  ${_.registerUniforms(B).declareVariables(...S)}
  ${_.mainStart([c, 1, 1])}
    let batchIdx = workgroup_id.z / uniforms.num_heads;
    let headIdx = workgroup_id.z % uniforms.num_heads;
    let sequence_length = uniforms.sequence_length;
    var total_sequence_length = uniforms.total_sequence_length;
    ${Ao(I, C, false)}
    let local_offset = local_idx * uniforms.elements_per_thread;
    let offset = (global_idx / ${c}) * uniforms.total_sequence_length + local_offset;
    let seq_causal_length = ${u ? "u32(past_sequence_length + workgroup_id.y + 1)" : "total_sequence_length"};
    var thread_max_vector = ${y}(-3.4028234663852886e+38f);
    for (var i: u32 = 0; i < uniforms.elements_per_thread && i + local_offset < seq_causal_length; i++) {
      thread_max_vector = max(${y}(x[offset + i]), thread_max_vector);
    }
    thread_max[local_idx] = ${(() => {
        switch (d) {
          case 1:
            return "thread_max_vector";
          case 2:
            return "max(thread_max_vector.x, thread_max_vector.y)";
          case 4:
            return "max(max(thread_max_vector.x, thread_max_vector.y), max(thread_max_vector.z, thread_max_vector.w))";
          default:
            throw new Error(`Unsupported components: ${d}`);
        }
      })()};
    workgroupBarrier();

    var max_value =  f32(-3.4028234663852886e+38f);
    for (var i = 0u; i < ${c}; i++) {
      max_value = max(thread_max[i], max_value);
    }

    var sum_vector = ${y}(0);
    for (var i: u32 = 0; i < uniforms.elements_per_thread && i + local_offset < seq_causal_length; i++) {
      sum_vector += exp(${y}(x[offset + i]) - max_value);
    }
    thread_sum[local_idx] = ${(() => {
        switch (d) {
          case 1:
            return "sum_vector";
          case 2:
            return "sum_vector.x + sum_vector.y";
          case 4:
            return "sum_vector.x + sum_vector.y + sum_vector.z + sum_vector.w";
          default:
            throw new Error(`Unsupported components: ${d}`);
        }
      })()};
    workgroupBarrier();

    var sum: f32 = 0;
    for (var i = 0u; i < ${c}; i++) {
      sum += thread_sum[i];
    }

    if (sum == 0) {
      for (var i: u32 = 0; i < uniforms.elements_per_thread && i + local_offset < seq_causal_length; i++) {
        x[offset + i] = ${w.type.value}(${E}(1.0) / ${E}(seq_causal_length));
      }
    } else {
      for (var i: u32 = 0; i < uniforms.elements_per_thread && i + local_offset < seq_causal_length; i++) {
        var f32input = ${y}(x[offset + i]);
        x[offset + i] = ${w.type.value}(exp(f32input - max_value) / sum);
      }
    }
      ${u ? `
        for (var total_seq_id: u32 = seq_causal_length; total_seq_id + local_offset < uniforms.total_sequence_length; total_seq_id++) {
          x[offset + total_seq_id] = ${w.type.value}(${E}(0));
        }` : ""};
  }`;
    };
    return { name: "AttentionProbsSoftmax", shaderCache: { hint: `${c};${b};${d}`, inputDependencies: $ }, getShaderSource: T, getRunData: () => ({ outputs: [], dispatchGroup: { x: 1, y: o, z: e * r }, programUniforms: g }) };
  }, Qh = (t, e, r, n, o, i, u, s, d) => {
    let c = u + i.kvSequenceLength, p = [i.batchSize, i.numHeads, i.sequenceLength, c], f = t > 1 && n, g = i.kvNumHeads ? i.kvNumHeads : i.numHeads, b = f ? [i.batchSize, g, c, i.headSize] : void 0, y = i.nReps ? i.nReps : 1, $ = i.scale === 0 ? 1 / Math.sqrt(i.headSize) : i.scale, T = _e(i.headSize), _ = i.headSize / T, w = 12, S = { x: Math.ceil(c / w), y: Math.ceil(i.sequenceLength / w), z: i.batchSize * i.numHeads }, I = [{ type: 12, data: i.sequenceLength }, { type: 12, data: _ }, { type: 12, data: c }, { type: 12, data: i.numHeads }, { type: 12, data: i.headSize }, { type: 1, data: $ }, { type: 12, data: u }, { type: 12, data: i.kvSequenceLength }, { type: 12, data: y }], C = f && n && k.size(n.dims) > 0, E = ["type", "type"];
    C && E.push("type"), o && E.push("type"), s && E.push("type"), d && E.push("type");
    let B = [{ dims: p, dataType: e.dataType, gpuDataType: 0 }];
    f && B.push({ dims: b, dataType: e.dataType, gpuDataType: 0 });
    let x = (U) => {
      let N = O("q", e.dataType, e.dims, T), F = O("key", r.dataType, r.dims, T), Z = [N, F];
      if (C) {
        let le = O("past_key", n.dataType, n.dims, T);
        Z.push(le);
      }
      o && Z.push(O("attention_bias", o.dataType, o.dims));
      let ee = s ? O("seq_lens", s.dataType, s.dims) : void 0;
      ee && Z.push(ee);
      let D = d ? O("total_sequence_length_input", d.dataType, d.dims) : void 0;
      D && Z.push(D);
      let j = R("output", e.dataType, p), Y = [j];
      f && Y.push(R("present_key", e.dataType, b, T));
      let L = Ee(1, T), J = [{ name: "M", type: "u32" }, { name: "K", type: "u32" }, { name: "N", type: "u32" }, { name: "num_heads", type: "u32" }, { name: "head_size", type: "u32" }, { name: "alpha", type: "f32" }, { name: "past_sequence_length", type: "u32" }, { name: "kv_sequence_length", type: "u32" }, { name: "n_reps", type: "u32" }];
      return `
  const TILE_SIZE = ${w}u;

  var<workgroup> tileQ: array<${N.type.storage}, ${w * w}>;
  var<workgroup> tileK: array<${N.type.storage}, ${w * w}>;
  ${U.registerUniforms(J).declareVariables(...Z, ...Y)}
  ${U.mainStart([w, w, 1])}
    // x holds the N and y holds the M
    let headIdx = workgroup_id.z % uniforms.num_heads;
    let kvHeadIdx = ${y === 1 ? "headIdx" : "headIdx / uniforms.n_reps"};
    let kv_num_heads = ${y === 1 ? "uniforms.num_heads" : "uniforms.num_heads / uniforms.n_reps"};
    let batchIdx = workgroup_id.z / uniforms.num_heads;
    let m = workgroup_id.y * TILE_SIZE;
    let n = workgroup_id.x * TILE_SIZE;
    let sequence_length = uniforms.M;
    var total_sequence_length = uniforms.N;
    ${Ao(ee, D, true)}
    let absKvHeadIdx = batchIdx * kv_num_heads + kvHeadIdx;
    let qOffset = workgroup_id.z * uniforms.M * uniforms.K + m * uniforms.K;
    ${C && f ? "let pastKeyOffset = absKvHeadIdx * uniforms.past_sequence_length * uniforms.K;" : ""};
    let kOffset = absKvHeadIdx * uniforms.kv_sequence_length * uniforms.K;
    ${f ? "let presentKeyOffset = absKvHeadIdx * uniforms.N * uniforms.K;" : ""}
    var value = ${L}(0);
    for (var w: u32 = 0u; w < uniforms.K; w += TILE_SIZE) {
      if (global_id.y < uniforms.M && w + local_id.x < uniforms.K) {
        tileQ[TILE_SIZE * local_id.y + local_id.x] = q[qOffset + local_id.y * uniforms.K + w + local_id.x];
      }
      if (n + local_id.y < uniforms.N && w + local_id.x < uniforms.K) {
        var idx = TILE_SIZE * local_id.y + local_id.x;
      ${C && f ? `
              if (n + local_id.y < past_sequence_length) {
                tileK[idx] = past_key[pastKeyOffset + (n + local_id.y) * uniforms.K + w + local_id.x];
              } else if (n + local_id.y - past_sequence_length < uniforms.kv_sequence_length) {
                tileK[idx] = key[kOffset + (n + local_id.y - past_sequence_length) * uniforms.K + w + local_id.x];
              }` : `
          if (n + local_id.y < uniforms.kv_sequence_length) {
            tileK[idx] = key[kOffset + (n + local_id.y) * uniforms.K + w + local_id.x];
          }`}
      ${f ? `if (n + local_id.y < present_sequence_length) {
        present_key[presentKeyOffset + (n + local_id.y) * uniforms.K + w + local_id.x] = tileK[idx];
      }` : ""}
      }
      workgroupBarrier();

      for (var k: u32 = 0u; k < TILE_SIZE && w+k < uniforms.K; k++) {
          value += ${L}(tileQ[TILE_SIZE * local_id.y + k] * tileK[TILE_SIZE * local_id.x + k]);
      }

      workgroupBarrier();
    }

    if (global_id.y < uniforms.M && global_id.x < total_sequence_length) {
      let headOffset = workgroup_id.z * uniforms.M * uniforms.N;
      let outputIdx = headOffset + global_id.y * uniforms.N + global_id.x;
      var sum: f32 = ${(() => {
        switch (T) {
          case 1:
            return "value";
          case 2:
            return "value.x + value.y";
          case 4:
            return "value.x + value.y + value.z + value.w";
          default:
            throw new Error(`Unsupported components: ${T}`);
        }
      })()};
        output[outputIdx] = ${j.type.value} (sum * uniforms.alpha) + ${o ? "attention_bias[outputIdx]" : "0.0"};
    }
  }`;
    };
    return { name: "AttentionProbs", shaderCache: { hint: `${T};${o !== void 0};${n !== void 0};${t}`, inputDependencies: E }, getRunData: () => ({ outputs: B, dispatchGroup: S, programUniforms: I }), getShaderSource: x };
  }, Yh = (t, e, r, n, o, i, u = void 0, s = void 0) => {
    let d = i + o.kvSequenceLength, c = o.nReps ? o.nReps : 1, p = o.vHiddenSize * c, f = t > 1 && n, g = o.kvNumHeads ? o.kvNumHeads : o.numHeads, b = f ? [o.batchSize, g, d, o.headSize] : void 0, y = [o.batchSize, o.sequenceLength, p], $ = 12, T = { x: Math.ceil(o.vHeadSize / $), y: Math.ceil(o.sequenceLength / $), z: o.batchSize * o.numHeads }, _ = [{ type: 12, data: o.sequenceLength }, { type: 12, data: d }, { type: 12, data: o.vHeadSize }, { type: 12, data: o.numHeads }, { type: 12, data: o.headSize }, { type: 12, data: p }, { type: 12, data: i }, { type: 12, data: o.kvSequenceLength }, { type: 12, data: c }], w = f && n && k.size(n.dims) > 0, S = ["type", "type"];
    w && S.push("type"), u && S.push("type"), s && S.push("type");
    let I = [{ dims: y, dataType: e.dataType, gpuDataType: 0 }];
    f && I.push({ dims: b, dataType: e.dataType, gpuDataType: 0 });
    let C = (E) => {
      let B = O("probs", e.dataType, e.dims), x = O("v", r.dataType, r.dims), U = [B, x];
      w && U.push(O("past_value", n.dataType, n.dims));
      let N = u ? O("seq_lens", u.dataType, u.dims) : void 0;
      u && U.push(N);
      let F = s ? O("total_sequence_length_input", s.dataType, s.dims) : void 0;
      s && U.push(F);
      let ee = [R("output", e.dataType, y)];
      f && ee.push(R("present_value", e.dataType, b));
      let D = [{ name: "M", type: "u32" }, { name: "K", type: "u32" }, { name: "N", type: "u32" }, { name: "num_heads", type: "u32" }, { name: "head_size", type: "u32" }, { name: "v_hidden_size", type: "u32" }, { name: "past_sequence_length", type: "u32" }, { name: "kv_sequence_length", type: "u32" }, { name: "n_reps", type: "u32" }];
      return `
  const TILE_SIZE = ${$}u;
  var<workgroup> tileQ: array<${B.type.value}, ${$ * $}>;
  var<workgroup> tileV: array<${B.type.value}, ${$ * $}>;
  ${E.registerUniforms(D).declareVariables(...U, ...ee)}
  ${E.mainStart([$, $, 1])}
   let headIdx = workgroup_id.z % uniforms.num_heads;
   let batchIdx = workgroup_id.z / uniforms.num_heads;
   let kvHeadIdx = ${c === 1 ? "headIdx" : "headIdx / uniforms.n_reps"};
   let kv_num_heads = ${c === 1 ? "uniforms.num_heads" : "uniforms.num_heads / uniforms.n_reps"};
   let m = global_id.y;
   let n = global_id.x;
   let sequence_length = uniforms.M;
   var total_sequence_length = uniforms.K;
   ${Ao(N, F, true)}
   let offsetA = workgroup_id.z * uniforms.M * uniforms.K + m * uniforms.K;
   let absKvHeadIdx = batchIdx * kv_num_heads + kvHeadIdx; // kvHeadIdx is relative to the batch
   ${w && f ? "let pastValueOffset = absKvHeadIdx * uniforms.N * uniforms.past_sequence_length + n;" : ""};
   let vOffset = absKvHeadIdx * uniforms.N * uniforms.kv_sequence_length + n;
   ${f ? "let presentValueOffset = absKvHeadIdx * uniforms.N * uniforms.K + n;" : ""}
   var value = ${B.type.storage}(0);
   for (var w: u32 = 0u; w < uniforms.K; w += TILE_SIZE) {
      if (m < uniforms.M && w + local_id.x < uniforms.K) {
        tileQ[TILE_SIZE * local_id.y + local_id.x] = probs[offsetA + w + local_id.x];
      }
      if (n < uniforms.N && w + local_id.y < uniforms.K) {
        var idx = TILE_SIZE * local_id.y + local_id.x;
        ${w && f ? `
        if (w + local_id.y < past_sequence_length) {
          tileV[idx] = past_value[pastValueOffset + (w + local_id.y) * uniforms.N];
        } else if (w + local_id.y - past_sequence_length < uniforms.kv_sequence_length) {
          tileV[idx] = v[vOffset + (w + local_id.y - past_sequence_length) * uniforms.N];
        }
      ` : `
            if (w + local_id.y < uniforms.kv_sequence_length) {
              tileV[idx] = v[vOffset + (w + local_id.y) * uniforms.N];
            }`}
        ${f ? `
            if (w + local_id.y < present_sequence_length) {
          present_value[presentValueOffset + (w + local_id.y) * uniforms.N] = tileV[idx];
        }` : ""}
      }
     workgroupBarrier();
     for (var k: u32 = 0u; k < TILE_SIZE && w+k < total_sequence_length; k++) {
       value += tileQ[TILE_SIZE * local_id.y + k] * tileV[TILE_SIZE * k + local_id.x];
     }
     workgroupBarrier();
   }

   // we need to transpose output from BNSH_v to BSND_v
   if (m < uniforms.M && n < uniforms.N) {
     let outputIdx = batchIdx * uniforms.M * uniforms.v_hidden_size + m * uniforms.v_hidden_size
       + headIdx * uniforms.N + n;
     output[outputIdx] = value;
   }
  }`;
    };
    return { name: "AttentionScore", shaderCache: { hint: `${n !== void 0};${t}`, inputDependencies: S }, getRunData: () => ({ outputs: I, dispatchGroup: T, programUniforms: _ }), getShaderSource: C };
  }, jt = (t, e, r, n, o, i, u, s, d, c, p = void 0, f = void 0) => {
    let g = Math.min(t.outputCount, 1 + (u ? 1 : 0) + (s ? 1 : 0)), b = g > 1 ? u : void 0, y = g > 1 ? s : void 0, $ = g > 1 ? c.pastSequenceLength : 0, T = $ + c.kvSequenceLength, _ = d && k.size(d.dims) > 0 ? d : void 0, w = [e, r];
    b && k.size(b.dims) > 0 && w.push(b), _ && w.push(_), p && w.push(p), f && w.push(f);
    let S = t.compute(Qh(g, e, r, b, _, c, $, p, f), { inputs: w, outputs: g > 1 ? [-1, 1] : [-1] })[0];
    t.compute(Zh(S, c.batchSize, c.numHeads, $, c.sequenceLength, T, p, f), { inputs: p && f ? [S, p, f] : [S], outputs: [] });
    let I = [S, n];
    y && k.size(y.dims) > 0 && I.push(y), p && I.push(p), f && I.push(f), t.compute(Yh(g, S, n, y, c, $, p, f), { inputs: I, outputs: g > 1 ? [0, 2] : [0] });
  }, Xh = (t, e) => {
    let r = [e.batchSize, e.numHeads, e.sequenceLength, e.headSize], n = e.sequenceLength, o = e.inputHiddenSize, i = e.headSize, u = 12, s = { x: Math.ceil(e.headSize / u), y: Math.ceil(e.sequenceLength / u), z: e.batchSize * e.numHeads }, d = [t.inputs[0], t.inputs[1], t.inputs[2]], c = [{ type: 12, data: n }, { type: 12, data: o }, { type: 12, data: i }, { type: 12, data: e.numHeads }, { type: 12, data: e.headSize }, { type: 12, data: e.hiddenSize }, { type: 12, data: e.hiddenSize + e.hiddenSize + e.vHiddenSize }], p = (f) => {
      let g = R("output_q", d[0].dataType, r), b = R("output_k", d[0].dataType, r), y = R("output_v", d[0].dataType, r), $ = O("input", d[0].dataType, d[0].dims), T = O("weight", d[1].dataType, d[1].dims), _ = O("bias", d[2].dataType, d[2].dims), w = $.type.storage, S = [{ name: "M", type: "u32" }, { name: "K", type: "u32" }, { name: "N", type: "u32" }, { name: "num_heads", type: "u32" }, { name: "head_size", type: "u32" }, { name: "hidden_size", type: "u32" }, { name: "ldb", type: "u32" }];
      return `
  const TILE_SIZE = ${u}u;
  var<workgroup> tileInput: array<${w}, ${u * u}>;
  var<workgroup> tileWeightQ: array<${w}, ${u * u}>;
  var<workgroup> tileWeightK: array<${w}, ${u * u}>;
  var<workgroup> tileWeightV: array<${w}, ${u * u}>;
  ${f.registerUniforms(S).declareVariables($, T, _, g, b, y)}
  ${f.mainStart([u, u, 1])}
    let batchIndex = workgroup_id.z / uniforms.num_heads;
    let headNumber = workgroup_id.z % uniforms.num_heads;
    let m = global_id.y;
    let n = global_id.x;

    let inputOffset = batchIndex * (uniforms.M * uniforms.K) + m * uniforms.K;
    let biasOffsetQ = headNumber * uniforms.head_size;
    let biasOffsetK = uniforms.hidden_size + biasOffsetQ;
    let biasOffsetV = uniforms.hidden_size + biasOffsetK;

    var valueQ = ${w}(0);
    var valueK = ${w}(0);
    var valueV = ${w}(0);
    for (var w: u32 = 0u; w < uniforms.K; w += TILE_SIZE) {
      if (m < uniforms.M && w + local_id.x < uniforms.K) {
        tileInput[TILE_SIZE * local_id.y + local_id.x] = input[inputOffset + w + local_id.x];
      }
      if (n < uniforms.N && w + local_id.y < uniforms.K) {
        let offset = n + (w + local_id.y) * uniforms.ldb;
        tileWeightQ[TILE_SIZE * local_id.y + local_id.x] = weight[biasOffsetQ + offset];
        tileWeightK[TILE_SIZE * local_id.y + local_id.x] = weight[biasOffsetK + offset];
        tileWeightV[TILE_SIZE * local_id.y + local_id.x] = weight[biasOffsetV + offset];
      }
      workgroupBarrier();
      for (var k: u32 = 0u; k<TILE_SIZE && w+k < uniforms.K; k++) {
        let inputTileOffset = TILE_SIZE * local_id.y + k;
        let weightTileOffset = TILE_SIZE * k + local_id.x;
        valueQ += tileInput[inputTileOffset] * tileWeightQ[weightTileOffset];
        valueK += tileInput[inputTileOffset] * tileWeightK[weightTileOffset];
        valueV += tileInput[inputTileOffset] * tileWeightV[weightTileOffset];
      }

      workgroupBarrier();
    }

    let headOffset = (m * uniforms.N + n) % uniforms.head_size;
    valueQ += bias[headOffset + biasOffsetQ];
    valueK += bias[headOffset + biasOffsetK];
    valueV += bias[headOffset + biasOffsetV];

    let offset = workgroup_id.z * uniforms.M * uniforms.N;
    if (m < uniforms.M && n < uniforms.N) {
      let outputIdx = offset + m * uniforms.N + n;
      output_q[outputIdx] = valueQ;
      output_k[outputIdx] = valueK;
      output_v[outputIdx] = valueV;
    }
  }`;
    };
    return t.compute({ name: "AttentionPrepare", shaderCache: { inputDependencies: ["type", "type", "type"] }, getRunData: () => ({ outputs: [{ dims: r, dataType: t.inputs[0].dataType, gpuDataType: 0 }, { dims: r, dataType: t.inputs[0].dataType, gpuDataType: 0 }, { dims: r, dataType: t.inputs[0].dataType, gpuDataType: 0 }], dispatchGroup: s, programUniforms: c }), getShaderSource: p }, { inputs: d, outputs: [-1, -1, -1] });
  }, Bu = (t, e) => {
    let r = jh(t.inputs, e), [n, o, i] = Xh(t, r);
    return jt(t, n, o, i, t.inputs[4], void 0, void 0, void 0, t.inputs[5], r);
  };
});
var Jh;
var eg;
var tg;
var zu;
var Mu = V(() => {
  "use strict";
  Ve();
  X();
  te();
  Ie();
  oe();
  Jh = (t, e) => {
    if (!t || t.length !== 5) throw new Error("BatchNormalization requires 5 inputs");
    let r = (n, o, i) => {
      let u = o.length;
      if (u !== n.length) throw new Error(`${i}: num dimensions != ${u}`);
      o.forEach((s, d) => {
        if (s !== n[d]) throw new Error(`${i}: dim[${d}] do not match`);
      });
    };
    if (t[0].dims.length > 1) {
      let n = e.format === "NHWC" ? e.spatial ? t[0].dims.slice(-1) : t[0].dims.slice(-1).concat(t[0].dims.slice(1, t[0].dims.length - 1)) : t[0].dims.slice(1, e.spatial ? 2 : void 0);
      r(t[1].dims, n, "Invalid input scale"), r(t[2].dims, n, "Invalid input B"), r(t[3].dims, n, "Invalid input mean"), r(t[4].dims, n, "Invalid input var");
    } else r(t[1].dims, [1], "Invalid input scale"), r(t[2].dims, [1], "Invalid input B"), r(t[3].dims, [1], "Invalid input mean"), r(t[4].dims, [1], "Invalid input var");
  }, eg = (t, e) => {
    let { epsilon: r, spatial: n, format: o } = e, i = t[0].dims, u = n ? _e(i[i.length - 1]) : 1, s = o === "NHWC" && i.length > 1 ? u : 1, d = k.size(i) / u, c = n, p = c ? i.length : i, f = O("x", t[0].dataType, t[0].dims, u), g = O("scale", t[1].dataType, t[1].dims, s), b = O("bias", t[2].dataType, t[2].dims, s), y = O("inputMean", t[3].dataType, t[3].dims, s), $ = O("inputVar", t[4].dataType, t[4].dims, s), T = R("y", t[0].dataType, p, u), _ = () => {
      let S = "";
      if (n) S = `let cOffset = ${i.length === 1 ? "0u" : o === "NHWC" ? `outputIndices[${i.length - 1}] / ${u}` : "outputIndices[1]"};`;
      else if (o === "NCHW") S = `
            ${T.indicesSet("outputIndices", "0", "0")}
            let cOffset = ${T.indicesToOffset("outputIndices")};`;
      else {
        S = `var cIndices = ${g.type.indices}(0);
                       cIndices[0] = outputIndices[${i.length - 1}];`;
        for (let I = 1; I < g.rank; I++) S += `cIndices[${I}] = outputIndices[${I}];`;
        S += `let cOffset = ${g.indicesToOffset("cIndices")};`;
      }
      return S;
    }, w = (S) => `
  const epsilon = ${r};
  ${S.registerUniform("outputSize", "u32").declareVariables(f, g, b, y, $, T)}
  ${S.mainStart()}
  ${S.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}
    var outputIndices = ${T.offsetToIndices(`global_idx * ${u}`)};
    ${_()}
    let scale = ${g.getByOffset("cOffset")};
    let bias = ${b.getByOffset("cOffset")};
    let inputMean = ${y.getByOffset("cOffset")};
    let inputVar = ${$.getByOffset("cOffset")};
    let x = ${f.getByOffset("global_idx")};
    let value = (x - inputMean) * inverseSqrt(inputVar + epsilon) * scale + bias;
    ${T.setByOffset("global_idx", "value")}
  }`;
    return { name: "BatchNormalization", shaderCache: { hint: `${e.epsilon}_${e.format}_${n}_${u}`, inputDependencies: c ? ["rank", "type", "type", "type", "type"] : void 0 }, getShaderSource: w, getRunData: () => ({ outputs: [{ dims: t[0].dims, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(d / 64) }, programUniforms: c ? [{ type: 12, data: d }, ...W(i)] : [{ type: 12, data: d }] }) };
  }, tg = (t) => Q(t), zu = (t, e) => {
    let { inputs: r, outputCount: n } = t, o = tg({ ...e, outputCount: n });
    if (ve.webgpu.validateInputContent && Jh(r, o), e.trainingMode) throw new Error("BatchNormalization trainingMode is not supported yet.");
    t.compute(eg(r, o));
  };
});
var rg;
var ng;
var Ru;
var Uu = V(() => {
  "use strict";
  te();
  oe();
  rg = (t) => {
    if (t[0].dims.length !== 3) throw new Error("input should have 3 dimensions");
    if (![320, 640, 1280].includes(t[0].dims[2])) throw new Error("number of channels should be 320, 640 or 1280");
    if (t[1].dims.length !== 1) throw new Error("bias is expected to have 1 dimensions");
    if (t[0].dims[2] !== t[1].dims[0]) throw new Error("last dimension of input and bias are not the same");
  }, ng = (t) => {
    let e = t[0].dims, r = t[0].dims[2], n = k.size(e) / 4, o = t[0].dataType, i = O("input", o, e, 4), u = O("bias", o, [r], 4), s = O("residual", o, e, 4), d = R("output", o, e, 4);
    return { name: "BiasAdd", getRunData: () => ({ outputs: [{ dims: e, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(n / 64) } }), getShaderSource: (p) => `
  const channels = ${r}u / 4;
  ${p.declareVariables(i, u, s, d)}

  ${p.mainStart()}
    ${p.guardAgainstOutOfBoundsWorkgroupSizes(n)}
    let value = ${i.getByOffset("global_idx")}
      + ${u.getByOffset("global_idx % channels")} + ${s.getByOffset("global_idx")};
    ${d.setByOffset("global_idx", "value")}
  }` };
  }, Ru = (t) => {
    rg(t.inputs), t.compute(ng(t.inputs));
  };
});
var og;
var we;
var Nu;
var Vu;
var Lu;
var Wu;
var Gu;
var Hu;
var Fu;
var qu;
var Ku;
var ig;
var ju;
var Zu;
var Qu;
var Yu;
var pr;
var Xu;
var cn;
var Ju;
var ed;
var td;
var rd;
var nd;
var od;
var id;
var ad;
var sd;
var ud;
var dd;
var ld;
var cd;
var pd;
var md;
var fd;
var hd;
var gd;
var yd;
var Co;
var Eo;
var bd;
var _d;
var wd;
var ag;
var sg;
var vd;
var pn = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  og = (t, e, r, n, o, i, u) => {
    let s = Math.ceil(e / 4), d = "";
    typeof o == "string" ? d = `${o}(a)` : d = o("a");
    let c = O("inputData", r, [s], 4), p = R("outputData", n, [s], 4), f = [{ name: "vec_size", type: "u32" }];
    return u && f.push(...u), `
      ${t.registerUniforms(f).declareVariables(c, p)}

  ${i ?? ""}

  ${t.mainStart()}
    ${t.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.vec_size")}

    let a = ${c.getByOffset("global_idx")};
    ${p.setByOffset("global_idx", d)}
  }`;
  }, we = (t, e, r, n, o, i = t.dataType, u, s) => {
    let d = [{ type: 12, data: Math.ceil(k.size(t.dims) / 4) }];
    return u && d.push(...u), { name: e, shaderCache: { hint: o, inputDependencies: ["type"] }, getShaderSource: (c) => og(c, k.size(t.dims), t.dataType, i, r, n, s), getRunData: (c) => ({ outputs: [{ dims: t.dims, dataType: i }], dispatchGroup: { x: Math.ceil(k.size(c[0].dims) / 64 / 4) }, programUniforms: d }) };
  }, Nu = (t) => {
    t.compute(we(t.inputs[0], "Abs", "abs"));
  }, Vu = (t) => {
    t.compute(we(t.inputs[0], "Acos", "acos"));
  }, Lu = (t) => {
    t.compute(we(t.inputs[0], "Acosh", "acosh"));
  }, Wu = (t) => {
    t.compute(we(t.inputs[0], "Asin", "asin"));
  }, Gu = (t) => {
    t.compute(we(t.inputs[0], "Asinh", "asinh"));
  }, Hu = (t) => {
    t.compute(we(t.inputs[0], "Atan", "atan"));
  }, Fu = (t) => {
    t.compute(we(t.inputs[0], "Atanh", "atanh"));
  }, qu = (t) => Q(t), Ku = (t, e) => {
    let r;
    switch (e.to) {
      case 10:
        r = "vec4<f16>";
        break;
      case 1:
        r = "vec4<f32>";
        break;
      case 12:
        r = "vec4<u32>";
        break;
      case 6:
        r = "vec4<i32>";
        break;
      case 9:
        r = "vec4<bool>";
        break;
      default:
        throw new RangeError(`not supported type (specified in attribute 'to' from 'Cast' operator): ${e.to}`);
    }
    t.compute(we(t.inputs[0], "Cast", r, void 0, e.cacheKey, e.to));
  }, ig = (t) => {
    let e, r, n = t.length >= 2 && t[1].data !== 0, o = t.length >= 3 && t[2].data !== 0;
    switch (t[0].dataType) {
      case 1:
        e = n ? t[1].getFloat32Array()[0] : -34028234663852886e22, r = o ? t[2].getFloat32Array()[0] : 34028234663852886e22;
        break;
      case 10:
        e = n ? t[1].getUint16Array()[0] : 64511, r = o ? t[2].getUint16Array()[0] : 31743;
        break;
      default:
        throw new Error("Unsupport data type");
    }
    return Q({ min: e, max: r });
  }, ju = (t, e) => {
    let r = e || ig(t.inputs), n = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "Clip", (o) => `clamp(${o}, vec4<${n}>(uniforms.min), vec4<${n}>(uniforms.max))`, void 0, r.cacheKey, void 0, [{ type: t.inputs[0].dataType, data: r.min }, { type: t.inputs[0].dataType, data: r.max }], [{ name: "min", type: n }, { name: "max", type: n }]), { inputs: [0] });
  }, Zu = (t) => {
    t.compute(we(t.inputs[0], "Ceil", "ceil"));
  }, Qu = (t) => {
    t.compute(we(t.inputs[0], "Cos", "cos"));
  }, Yu = (t) => {
    t.compute(we(t.inputs[0], "Cosh", "cosh"));
  }, pr = (t) => Q(t), Xu = (t, e) => {
    let r = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "Elu", (n) => `elu_vf32(${n})`, `
  const elu_alpha_ = ${r}(${e.alpha});

  fn elu_f32(a: ${r}) -> ${r} {
  return select((exp(a) - 1.0) * elu_alpha_, a, a >= 0.0);
  }

  fn elu_vf32(v: vec4<${r}>) -> vec4<${r}> {
  return vec4(elu_f32(v.x), elu_f32(v.y), elu_f32(v.z), elu_f32(v.w));
  }`, e.cacheKey));
  }, cn = (t = "f32") => `
const r0: ${t} = 0.3275911;
const r1: ${t} = 0.254829592;
const r2: ${t} = -0.284496736;
const r3: ${t} = 1.421413741;
const r4: ${t} = -1.453152027;
const r5: ${t} = 1.061405429;

fn erf_vf32(v: vec4<${t}>) -> vec4<${t}> {
  let absv = abs(v);
  let x = 1.0 / (1.0 + r0 * absv);
  return sign(v) * (1.0 - ((((r5 * x + r4) * x + r3) * x + r2) * x + r1) * x * exp(-absv * absv));
}`, Ju = (t) => {
    let e = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "Erf", (r) => `erf_vf32(${r})`, cn(e)));
  }, ed = (t) => {
    t.compute(we(t.inputs[0], "Exp", "exp"));
  }, td = (t) => {
    t.compute(we(t.inputs[0], "Floor", "floor"));
  }, rd = (t) => {
    let e = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "Gelu", (r) => `0.5 * ${r} * (1.0 + erf_vf32(${r} * 0.7071067811865475))`, cn(e)));
  }, nd = (t, e) => {
    let r = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "LeakyRelu", (n) => `select(leaky_relu_alpha_ * ${n}, ${n}, ${n} >= vec4<${r}>(0.0))`, `const leaky_relu_alpha_ = ${r}(${e.alpha});`, e.cacheKey));
  }, od = (t) => {
    t.compute(we(t.inputs[0], "Not", (e) => `!${e}`));
  }, id = (t) => {
    t.compute(we(t.inputs[0], "Neg", (e) => `-${e}`));
  }, ad = (t) => {
    t.compute(we(t.inputs[0], "Reciprocal", (e) => `1.0/${e}`));
  }, sd = (t) => {
    let e = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "Relu", (r) => `select(vec4<${e}>(0.0), ${r}, ${r} > vec4<${e}>(0.0))`));
  }, ud = (t) => {
    t.compute(we(t.inputs[0], "Sigmoid", (e) => `(1.0 / (1.0 + exp(-${e})))`));
  }, dd = (t) => Q(t), ld = (t, e) => {
    let r = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "HardSigmoid", (n) => `max(vec4<${r}>(0.0), min(vec4<${r}>(1.0), ${e.alpha} * ${n} + vec4<${r}>(${e.beta})))`, void 0, e.cacheKey));
  }, cd = (t) => {
    let e = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "HardSwish", (r) => `${r} * max(vec4<${e}>(0.0), min(vec4<${e}>(1.0), vec4<${e}>(${e}(1.0 / 6.0)) * ${r} + vec4<${e}>(0.5)))`));
  }, pd = (t) => {
    t.compute(we(t.inputs[0], "Sin", "sin"));
  }, md = (t) => {
    t.compute(we(t.inputs[0], "Sinh", "sinh"));
  }, fd = (t) => {
    t.compute(we(t.inputs[0], "Sqrt", "sqrt"));
  }, hd = (t) => {
    t.compute(we(t.inputs[0], "Tan", "tan"));
  }, gd = (t) => `sign(${t}) * (1 - exp(-2 * abs(${t}))) / (1 + exp(-2 * abs(${t})))`, yd = (t) => {
    t.compute(we(t.inputs[0], "Tanh", gd));
  }, Co = (t = "f32") => `
const fast_gelu_a: ${t} = 0.5;
const fast_gelu_b: ${t} = 0.7978845608028654;
const fast_gelu_c: ${t} = 0.035677408136300125;

fn tanh_v(v: vec4<${t}>) -> vec4<${t}> {
  return ${gd("v")};
}
`, Eo = (t) => `(fast_gelu_a + fast_gelu_a * tanh_v(${t} * (fast_gelu_c * ${t} * ${t} + fast_gelu_b))) * ${t}`, bd = (t) => {
    let e = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "FastGelu", Eo, Co(e), void 0, t.inputs[0].dataType));
  }, _d = (t, e) => {
    let r = Ee(t.inputs[0].dataType);
    return t.compute(we(t.inputs[0], "ThresholdedRelu", (n) => `select(vec4<${r}>(0.0), ${n}, ${n} > thresholded_relu_alpha_)`, `const thresholded_relu_alpha_ = vec4<${r}>(${e.alpha});`, e.cacheKey)), 0;
  }, wd = (t) => {
    t.compute(we(t.inputs[0], "Log", "log"));
  }, ag = (t, e) => `
const alpha = vec4<${t}>(${e});
const one = ${t}(1.0);
const zero = ${t}(0.0);

fn quick_gelu_impl(x: vec4<${t}>) -> vec4<${t}> {
  let v = x *alpha;
  var x1 : vec4<${t}>;
  for (var i = 0; i < 4; i = i + 1) {
    if (v[i] >= zero) {
      x1[i] = one / (one + exp(-v[i]));
    } else {
      x1[i] = one - one / (one + exp(v[i]));
    }
  }
  return x * x1;
}
`, sg = (t) => `quick_gelu_impl(${t})`, vd = (t, e) => {
    let r = Ee(t.inputs[0].dataType);
    t.compute(we(t.inputs[0], "QuickGelu", sg, ag(r, e.alpha), e.cacheKey, t.inputs[0].dataType));
  };
});
var ug;
var dg;
var xd;
var Sd = V(() => {
  "use strict";
  te();
  oe();
  pn();
  ug = (t) => {
    if (t[0].dims.length !== 3) throw new Error("input should have 3 dimensions");
    if (![2560, 5120, 10240].includes(t[0].dims[2])) throw new Error("hidden state should be 2560, 5120 or 10240");
    if (t[1].dims.length !== 1) throw new Error("bias is expected to have 1 dimensions");
    if (t[0].dims[2] !== t[1].dims[0]) throw new Error("last dimension of input and bias are not the same");
  }, dg = (t) => {
    let e = t[0].dims.slice();
    e[2] = e[2] / 2;
    let r = O("input", t[0].dataType, t[0].dims, 4), n = O("bias", t[0].dataType, [t[0].dims[2]], 4), o = R("output", t[0].dataType, e, 4), i = k.size(e) / 4, u = $e(t[0].dataType);
    return { name: "BiasSplitGelu", getRunData: () => ({ outputs: [{ dims: e, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(i / 64) } }), getShaderSource: (d) => `
  const M_SQRT2 = sqrt(2.0);
  const halfChannels = ${t[0].dims[2] / 4 / 2}u;

  ${d.declareVariables(r, n, o)}

  ${cn(u)}

  ${d.mainStart()}
    ${d.guardAgainstOutOfBoundsWorkgroupSizes(i)}
    let biasIdx = global_idx % halfChannels;
    let batchIndex = global_idx / halfChannels;
    let inputOffset = biasIdx + batchIndex * halfChannels * 2;
    let valueLeft = input[inputOffset] + bias[biasIdx];
    let valueRight = input[inputOffset + halfChannels] + bias[biasIdx + halfChannels];
    let geluRight = valueRight * 0.5 * (erf_vf32(valueRight / M_SQRT2) + 1);

    ${o.setByOffset("global_idx", "valueLeft * geluRight")}
  }` };
  }, xd = (t) => {
    ug(t.inputs), t.compute(dg(t.inputs));
  };
});
var lg;
var cg;
var dt;
var Td;
var Id;
var Ad;
var Cd;
var Ed;
var kd;
var Pd;
var Od;
var Dd;
var Bd;
var zd = V(() => {
  "use strict";
  X();
  te();
  oe();
  lg = (t, e, r, n, o, i, u, s, d, c, p, f) => {
    let g, b;
    typeof s == "string" ? g = b = (w, S) => `${s}((${w}),(${S}))` : typeof s == "function" ? g = b = s : (g = s.scalar, b = s.vector);
    let y = R("outputData", p, n.length, 4), $ = O("aData", d, e.length, 4), T = O("bData", c, r.length, 4), _;
    if (o) if (i) {
      let w = k.size(e) === 1, S = k.size(r) === 1, I = e.length > 0 && e[e.length - 1] % 4 === 0, C = r.length > 0 && r[r.length - 1] % 4 === 0;
      w || S ? _ = y.setByOffset("global_idx", b(w ? `${$.type.value}(${$.getByOffset("0")}.x)` : $.getByOffset("global_idx"), S ? `${T.type.value}(${T.getByOffset("0")}.x)` : T.getByOffset("global_idx"))) : _ = `
            let outputIndices = ${y.offsetToIndices("global_idx * 4u")};
            let offsetA = ${$.broadcastedIndicesToOffset("outputIndices", y)};
            let offsetB = ${T.broadcastedIndicesToOffset("outputIndices", y)};
            ${y.setByOffset("global_idx", b(u || I ? $.getByOffset("offsetA / 4u") : `${$.type.value}(${$.getByOffset("offsetA / 4u")}[offsetA % 4u])`, u || C ? T.getByOffset("offsetB / 4u") : `${T.type.value}(${T.getByOffset("offsetB / 4u")}[offsetB % 4u])`))}
          `;
    } else _ = y.setByOffset("global_idx", b($.getByOffset("global_idx"), T.getByOffset("global_idx")));
    else {
      if (!i) throw new Error("no necessary to use scalar implementation for element-wise binary op implementation.");
      let w = (S, I, C = "") => {
        let E = `aData[indexA${I}][componentA${I}]`, B = `bData[indexB${I}][componentB${I}]`;
        return `
            let outputIndices${I} = ${y.offsetToIndices(`global_idx * 4u + ${I}u`)};
            let offsetA${I} = ${$.broadcastedIndicesToOffset(`outputIndices${I}`, y)};
            let offsetB${I} = ${T.broadcastedIndicesToOffset(`outputIndices${I}`, y)};
            let indexA${I} = offsetA${I} / 4u;
            let indexB${I} = offsetB${I} / 4u;
            let componentA${I} = offsetA${I} % 4u;
            let componentB${I} = offsetB${I} % 4u;
            ${S}[${I}] = ${C}(${g(E, B)});
          `;
      };
      p === 9 ? _ = `
            var data = vec4<u32>(0);
            ${w("data", 0, "u32")}
            ${w("data", 1, "u32")}
            ${w("data", 2, "u32")}
            ${w("data", 3, "u32")}
            outputData[global_idx] = dot(vec4<u32>(0x1, 0x100, 0x10000, 0x1000000), vec4<u32>(data));` : _ = `
            ${w("outputData[global_idx]", 0)}
            ${w("outputData[global_idx]", 1)}
            ${w("outputData[global_idx]", 2)}
            ${w("outputData[global_idx]", 3)}
          `;
    }
    return `
        ${t.registerUniform("vec_size", "u32").declareVariables($, T, y)}

        ${f ?? ""}

        ${t.mainStart()}
        ${t.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.vec_size")}
        ${_}
      }`;
  }, cg = (t, e, r, n, o, i, u = r.dataType) => {
    let s = r.dims.map(Number), d = n.dims.map(Number), c = !k.areEqual(s, d), p = s, f = k.size(s), g = false, b = false, y = [c];
    if (c) {
      let $ = ot.calcShape(s, d, false);
      if (!$) throw new Error("Can't perform binary op on the given tensors");
      p = $.slice(), f = k.size(p);
      let T = k.size(s) === 1, _ = k.size(d) === 1, w = s.length > 0 && s[s.length - 1] % 4 === 0, S = d.length > 0 && d[d.length - 1] % 4 === 0;
      y.push(T), y.push(_), y.push(w), y.push(S);
      let I = 1;
      for (let C = 1; C < p.length; C++) {
        let E = s[s.length - C], B = d[d.length - C];
        if (E === B) I *= E;
        else break;
      }
      I % 4 === 0 ? (b = true, g = true) : (T || _ || w || S) && (g = true);
    } else g = true;
    return y.push(g), { name: t, shaderCache: { hint: e + y.map(($) => $.toString()).join("_"), inputDependencies: ["rank", "rank"] }, getShaderSource: ($) => lg($, s, d, p, g, c, b, o, r.dataType, n.dataType, u, i), getRunData: () => ({ outputs: [{ dims: p, dataType: u }], dispatchGroup: { x: Math.ceil(f / 64 / 4) }, programUniforms: [{ type: 12, data: Math.ceil(k.size(p) / 4) }, ...W(s, d, p)] }) };
  }, dt = (t, e, r, n, o, i) => {
    t.compute(cg(e, o ?? "", t.inputs[0], t.inputs[1], r, n, i));
  }, Td = (t) => {
    dt(t, "Add", (e, r) => `${e}+${r}`);
  }, Id = (t) => {
    dt(t, "Div", (e, r) => `${e}/${r}`);
  }, Ad = (t) => {
    dt(t, "Equal", { scalar: (e, r) => `u32(${e}==${r})`, vector: (e, r) => `vec4<u32>(${e}==${r})` }, void 0, void 0, 9);
  }, Cd = (t) => {
    dt(t, "Mul", (e, r) => `${e}*${r}`);
  }, Ed = (t) => {
    let e = O("input", t.inputs[0].dataType, t.inputs[0].dims).type.value;
    dt(t, "Pow", { scalar: (n, o) => `pow_custom(${n},${o})`, vector: (n, o) => `pow_vector_custom(${n},${o})` }, `
    fn pow_custom(a : ${e}, b : ${e}) -> ${e} {
      if (b == ${e}(0.0)) {
        return ${e}(1.0);
      } else if (a < ${e}(0.0) && f32(b) != floor(f32(b))) {
        return ${e}(pow(f32(a), f32(b))); // NaN
      }
      return select(sign(a), ${e}(1.0), round(f32(abs(b) % ${e}(2.0))) != 1.0) * ${e}(${e === "i32" ? "round" : ""}(pow(f32(abs(a)), f32(b))));
    }
    fn pow_vector_custom(a : vec4<${e}>, b : vec4<${e}>) -> vec4<${e}> {
      // TODO: implement vectorized pow
      return vec4<${e}>(pow_custom(a.x, b.x), pow_custom(a.y, b.y), pow_custom(a.z, b.z), pow_custom(a.w, b.w));
    }
      `);
  }, kd = (t) => {
    dt(t, "Sub", (e, r) => `${e}-${r}`);
  }, Pd = (t) => {
    dt(t, "Greater", { scalar: (e, r) => `u32(${e}>${r})`, vector: (e, r) => `vec4<u32>(${e}>${r})` }, void 0, void 0, 9);
  }, Od = (t) => {
    dt(t, "Less", { scalar: (e, r) => `u32(${e}<${r})`, vector: (e, r) => `vec4<u32>(${e}<${r})` }, void 0, void 0, 9);
  }, Dd = (t) => {
    dt(t, "GreaterOrEqual", { scalar: (e, r) => `u32(${e}>=${r})`, vector: (e, r) => `vec4<u32>(${e}>=${r})` }, void 0, void 0, 9);
  }, Bd = (t) => {
    dt(t, "LessOrEqual", { scalar: (e, r) => `u32(${e}<=${r})`, vector: (e, r) => `vec4<u32>(${e}<=${r})` }, void 0, void 0, 9);
  };
});
var mg;
var fg;
var Md;
var Rd;
var Ud = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  mg = (t, e) => {
    if (!t || t.length < 1) throw new Error("too few inputs");
    let r = 0, n = t[r], o = n.dataType, i = n.dims.length;
    t.forEach((u, s) => {
      if (s !== r) {
        if (u.dataType !== o) throw new Error("input tensors should be one type");
        if (u.dims.length !== i) throw new Error("input tensors should have the same shape");
        u.dims.forEach((d, c) => {
          if (c !== e && d !== n.dims[c]) throw new Error("non concat dimensions must match");
        });
      }
    });
  }, fg = (t, e, r, n, o = 0) => {
    let i = t.reduce((_, w) => _ + k.size(w.dims), 0), u = new Array(t.length), s = new Array(t.length), d = new Array(t.length), c = 0, p = o, f = [], g = [], b = [{ type: 12, data: i }];
    for (let _ = 0; _ < t.length; ++_) u[_] = c, s[_] = p, c += k.size(t[_].dims), p += t[_].dims[e], g.push(t[_].dims.length), d[_] = O(`input${_}`, n, g[_]), f.push("rank"), b.push({ type: 12, data: u[_] }), b.push({ type: 12, data: s[_] });
    for (let _ = 0; _ < t.length; ++_) b.push(...W(t[_].dims));
    b.push(...W(r));
    let y = R("output", n, r.length), $ = d.map((_, w) => {
      let I = `
        let inputOffset = ${`global_idx - uniforms.inputOffset${w}`};
        var outputIndices = ${_.offsetToIndices("inputOffset")};
        ${y.indicesGet("outputIndices", e)} += uniforms.outputAxisOffset${w};
        ${y.setByIndices("outputIndices", _.getByOffset("inputOffset"))}`;
      return t.length === 1 ? I : w === 0 ? `if (inputIndex == 0u) {${I}}` : w === t.length - 1 ? `else {${I}}` : `else if (inputIndex == ${w}u) {${I}}`;
    }).join(`
`), T = (_) => `

  ${(() => {
      _.registerUniform("outputSize", "u32");
      for (let w = 0; w < t.length; w++) _.registerUniform(`inputOffset${w}`, "u32"), _.registerUniform(`outputAxisOffset${w}`, "u32");
      return _.declareVariables(...d, y);
    })()}

  fn calculateInputIndex(global_idx: u32) -> u32 {
    ${d.slice(1).map((w, S) => `if (global_idx < uniforms.inputOffset${S + 1}) {
      return ${S}u;
    }`).join(`
`)}
    return ${t.length - 1}u;
  }

  ${_.mainStart()}
    ${_.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}

    let inputIndex = calculateInputIndex(global_idx);
    ${$}
  }`;
    return { name: "Concat", shaderCache: { hint: `${e}`, inputDependencies: f }, getRunData: () => ({ outputs: [{ dims: r, dataType: n }], dispatchGroup: { x: Math.ceil(i / 64) }, programUniforms: b }), getShaderSource: T };
  }, Md = (t, e) => {
    let r = t.inputs, n = r[0].dims, o = k.normalizeAxis(e.axis, n.length);
    mg(r, o);
    let i = n.slice();
    i[o] = r.reduce((c, p) => c + (p.dims.length > o ? p.dims[o] : 0), 0);
    let u = r.filter((c) => k.size(c.dims) > 0);
    if (u.length === 0) {
      t.output(0, i);
      return;
    }
    let s = t.deviceLimits.maxStorageBuffersPerShaderStage - 1, d = 0;
    for (let c = 0; c < u.length; c += s) {
      let p = u.slice(c, c + s);
      t.compute(fg(p, o, i, r[0].dataType, d), { inputs: p, outputs: [0] }), d += p.reduce((f, g) => f + g.dims[o], 0);
    }
  }, Rd = (t) => Q({ axis: t.axis });
});
var Qe;
var Ye;
var Xe;
var mn;
var At = V(() => {
  "use strict";
  X();
  te();
  Qe = (t, e, r = "f32") => {
    switch (t.activation) {
      case "Relu":
        return `value = max(value, ${e}(0.0));`;
      case "Sigmoid":
        return `value = (${e}(1.0) / (${e}(1.0) + exp(-value)));`;
      case "Clip":
        return `value = clamp(value, ${e}(${r}(uniforms.clip_min)), ${e}(${r}(uniforms.clip_max)));`;
      case "HardSigmoid":
        return `value = max(${e}(0.0), min(${e}(1.0), ${r}(uniforms.alpha) * value + ${r}(uniforms.beta)));`;
      case "LeakyRelu":
        return `value = select(${r}(uniforms.alpha) * value, value, value >= ${e}(0.0));`;
      case "Tanh":
        return `let e2x = exp(-2.0 * abs(value));
              value = sign(value) * (1.0 - e2x) / (1.0 + e2x);
        `;
      case "":
        return "";
      default:
        throw new Error(`Unsupported activation ${t.activation}`);
    }
  }, Ye = (t, e) => {
    t.activation === "Clip" ? e.push({ type: 1, data: t.clipMax }, { type: 1, data: t.clipMin }) : t.activation === "HardSigmoid" ? e.push({ type: 1, data: t.alpha }, { type: 1, data: t.beta }) : t.activation === "LeakyRelu" && e.push({ type: 1, data: t.alpha });
  }, Xe = (t, e) => {
    t.activation === "Clip" ? e.push({ name: "clip_max", type: "f32" }, { name: "clip_min", type: "f32" }) : t.activation === "HardSigmoid" ? e.push({ name: "alpha", type: "f32" }, { name: "beta", type: "f32" }) : t.activation === "LeakyRelu" && e.push({ name: "alpha", type: "f32" });
  }, mn = (t) => {
    let e = t?.activation || "";
    if (e === "HardSigmoid") {
      let [r, n] = t?.activation_params || [0.2, 0.5];
      return { activation: e, alpha: r, beta: n };
    } else if (e === "Clip") {
      let [r, n] = t?.activation_params || [Hs, Fs];
      return { activation: e, clipMax: n, clipMin: r };
    } else if (e === "LeakyRelu") {
      let [r] = t?.activation_params || [0.01];
      return { activation: e, alpha: r };
    }
    return { activation: e };
  };
});
var De;
var Nd;
var fn = V(() => {
  "use strict";
  De = (t, e) => {
    switch (t) {
      case 1:
        return e;
      case 2:
        return `vec2<${e}>`;
      case 3:
        return `vec3<${e}>`;
      case 4:
        return `vec4<${e}>`;
      default:
        throw new Error(`${t}-component is not supported.`);
    }
  }, Nd = (t) => `
      ${t ? "value = value + getBiasByOutputCoords(coords);" : ""}
      `;
});
var Vd;
var Ld = V(() => {
  "use strict";
  Vd = (t) => `
fn getIndexFromCoords4D(coords : vec4<i32>, shape : vec4<i32>) -> i32 {
  return dot(coords, vec4<i32>(
      shape.y * shape.z * shape.w, shape.z * shape.w, shape.w, 1));
}
fn getOutputIndexFromCoords(coords : vec4<i32>) -> i32 {
  return dot(coords, vec4<i32>(
    i32(${t}.x), i32(${t}.y), i32(${t}.z), 1));
}
`;
});
var mr;
var hn;
var gn = V(() => {
  "use strict";
  X();
  te();
  oe();
  At();
  mr = (t, e, r, n, o) => {
    let i = n - r;
    return `
      ${Array.from({ length: r }).map((u, s) => `
      if (${K(e.shape, s, e.rank)} != 1) {
        ${e.indicesSet(t, s, K(o, s + i, n))}
      } else {
        ${e.indicesSet(t, s, 0)}
      }`).join("")}
`;
  }, hn = (t, e, r, n, o = false, i) => {
    let u = t[0].dims, s = t[1].dims, d = u[u.length - 2], c = s[s.length - 1], p = u[u.length - 1], f = _e(c), g = _e(p), b = _e(d), y = k.size(r) / f / b, $ = t.length > 2, T = n ? n.slice(0, -2) : r.slice(0, -2), w = [k.size(T), d, c], S = [{ type: 12, data: y }, { type: 12, data: d }, { type: 12, data: c }, { type: 12, data: p }];
    Ye(e, S), S.push(...W(T, u, s)), $ && S.push(...W(t[2].dims)), S.push(...W(w));
    let I = (C) => {
      let E = sn("batch_dims", t[0].dataType, T.length), B = O("a", t[0].dataType, u.length, g), x = O("b", t[1].dataType, s.length, f), U = R("output", t[0].dataType, w.length, f), N = $e(U.type.tensor), F = Qe(e, U.type.value, N), Z = [B, x], ee = "";
      if ($) {
        let Y = o ? f : 1;
        Z.push(O("bias", t[2].dataType, t[2].dims.length, Y)), ee = `${o ? `value += bias[col / ${Y}];` : `value += ${U.type.value}(bias[row + i]);`}`;
      }
      let D = [{ name: "output_size", type: "u32" }, { name: "M", type: "u32" }, { name: "N", type: "u32" }, { name: "K", type: "u32" }];
      Xe(e, D);
      let j = () => {
        let Y = `var a_data: ${B.type.value};`;
        for (let L = 0; L < g; L++) Y += `
              let b_data${L} = b[(b_offset + (k + ${L}) * uniforms.N + col) / ${f}];`;
        for (let L = 0; L < b; L++) {
          Y += `a_data = a[(a_offset + (row + ${L}) * uniforms.K + k) / ${g}];`;
          for (let J = 0; J < g; J++) Y += `
            values[${L}] = fma(${x.type.value}(a_data${g === 1 ? "" : `[${J}]`}), b_data${J}, values[${L}]);
`;
        }
        return Y;
      };
      return `
  ${C.registerUniforms(D).registerInternalVariables(E).declareVariables(...Z, U)}
  ${C.mainStart()}
    ${C.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
    let col = (global_idx % (uniforms.N / ${f})) * ${f};
    var index1 = global_idx / (uniforms.N / ${f});
    let stride1 = uniforms.M / ${b};
    let row = (index1 % stride1) * ${b};
    let batch = index1 / stride1;

    ${r.length === 2 ? "" : `let batch_indices = ${E.offsetToIndices("batch")};`}

    var a_indices: ${B.type.indices};
    ${mr("a_indices", B, B.rank - 2, E.rank, "batch_indices")}
    ${B.indicesSet("a_indices", B.rank - 2, 0)}
    ${B.indicesSet("a_indices", B.rank - 1, 0)}
    let a_offset = ${B.indicesToOffset("a_indices")};

    var b_indices: ${x.type.indices};
    ${mr("b_indices", x, x.rank - 2, E.rank, "batch_indices")}
    ${x.indicesSet("b_indices", x.rank - 2, 0)}
    ${x.indicesSet("b_indices", x.rank - 1, 0)}
    let b_offset = ${x.indicesToOffset("b_indices")};
    var values: array<${U.type.value}, ${b}>;
    for (var k: u32 = 0u; k < uniforms.K; k = k + ${g}) {
      ${j()}
    }
    for (var i = 0u; i < ${b}u; i++) {
      var value = values[i];
      ${ee}
      ${F}
      let cur_indices = ${U.type.indices}(batch, row + i, col);
      let offset = ${U.indicesToOffset("cur_indices")};
      ${U.setByOffset(`offset / ${f}`, "value")};
    }
  }
  `;
    };
    return { name: "MatMulNaive", shaderCache: { hint: `${e.activation};${f};${g};${b};${o}`, inputDependencies: $ ? ["rank", "rank", "rank"] : ["rank", "rank"] }, getRunData: () => ({ outputs: [{ dims: i ? i(r) : r, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(y / 64) }, programUniforms: S }), getShaderSource: I };
  };
});
var hg;
var gg;
var ko;
var Wd;
var yg;
var Po;
var bg;
var fr;
var yn = V(() => {
  "use strict";
  X();
  te();
  oe();
  At();
  gn();
  fn();
  hg = (t, e) => t ? `
        mm_Asub[inputRow][inputCol] = mm_readA(batch,
          kStart + inputRow,
          globalRowStart / innerElementSize + inputCol${e ? ", batchIndices" : ""});
        ` : `
        mm_Asub[inputRow][inputCol] = mm_readA(batch,
          globalRow + innerRow,
          kStart / innerElementSize + inputCol${e ? ", batchIndices" : ""});
        `, gg = (t, e) => t ? `
        let ACached0 = mm_Asub[k * innerElementSize][localRow];
        let ACached1 = mm_Asub[k * innerElementSize + 1][localRow];
        let ACached2 = mm_Asub[k * innerElementSize + 2][localRow];
        ${e === 3 ? "" : "let ACached3 = mm_Asub[k * innerElementSize + 3][localRow];"}
        for (var i = 0; i < rowPerThread; i = i + 1) {
          acc[i] = BCached0 * ACached0[i] + acc[i];
          acc[i] = BCached1 * ACached1[i] + acc[i];
          acc[i] = BCached2 * ACached2[i] + acc[i];
          ${e === 3 ? "" : "acc[i] = BCached3 * ACached3[i] + acc[i];"}
        }` : `
        for (var i = 0; i < rowPerThread; i = i + 1) {
          let ACached = mm_Asub[tileRow + i][k];
          acc[i] = BCached0 * ACached.x + acc[i];
          acc[i] = BCached1 * ACached.y + acc[i];
          acc[i] = BCached2 * ACached.z + acc[i];
          ${e === 3 ? "" : "acc[i] = BCached3 * ACached.w + acc[i];"}
        }`, ko = (t, e, r = "f32", n, o = false, i = 32, u = false, s = 32) => {
    let d = e[1] * t[1], c = e[0] * t[0], p = o ? d : i, f = o ? i : d, g = p / e[0], b = i / e[1];
    if (!((o && g === 4 && t[1] === 4 || !o && (g === 3 || g === 4)) && p % e[0] === 0 && i % e[1] === 0 && t[0] === 4)) throw new Error(`If transposeA ${o} is true, innerElementSize ${g} and workPerThread[1] ${t[1]} must be 4.
      Otherwise, innerElementSize ${g} must be 3 or 4.
  tileAWidth ${p} must be divisible by workgroupSize[0]${e[0]}. tileInner ${i} must be divisible by workgroupSize[1] ${e[1]}. colPerThread ${t[0]} must be 4.`);
    return `
var<workgroup> mm_Asub: array<array<vec${g}<${r}>, ${p / g}>, ${f}>;
var<workgroup> mm_Bsub: array<array<vec4<${r}>, ${c / t[0]}>, ${i}>;

const rowPerThread = ${t[1]};
const colPerThread = ${t[0]};
const innerElementSize = ${g};
const tileInner = ${i};

@compute @workgroup_size(${e[0]}, ${e[1]}, ${e[2]})
fn main(@builtin(local_invocation_id) localId : vec3<u32>,
        @builtin(global_invocation_id) globalId : vec3<u32>,
        @builtin(workgroup_id) workgroupId : vec3<u32>) {
  let localRow = i32(localId.y);
  let tileRow = localRow * rowPerThread;
  let tileCol = i32(localId.x);

  let globalRow =i32(globalId.y) * rowPerThread;
  let globalCol = i32(globalId.x);
  let batch = ${u ? "0" : "i32(globalId.z)"};
  ${n ? `let batchIndices = ${n.offsetToIndices("u32(batch)")};` : ""}
  let globalRowStart = i32(workgroupId.y) * ${d};

  let num_tiles = ${u ? `${Math.ceil(s / i)}` : "(uniforms.dim_inner - 1) / tileInner + 1"};
  var kStart = ${u ? `i32(globalId.z) * ${s}` : "0"};

  var acc: array<vec4<${r}>, rowPerThread>;

  // Loop over shared dimension.
  let tileRowB = localRow * ${b};
  for (var t = 0; t < num_tiles; t = t + 1) {
      // Load one tile of A into local memory.
      for (var innerRow = 0; innerRow < rowPerThread; innerRow = innerRow + 1) {
          let inputRow = tileRow + innerRow;
          let inputCol = tileCol;
          ${hg(o, n)}
      }

      // Load one tile of B into local memory.
      for (var innerRow = 0; innerRow < ${b}; innerRow = innerRow + 1) {
          let inputRow = tileRowB + innerRow;
          let inputCol = tileCol;
          mm_Bsub[inputRow][inputCol] = mm_readB(batch, kStart + inputRow, globalCol${n ? ", batchIndices" : ""});
      }
      kStart = kStart + tileInner;
      workgroupBarrier();

      // Compute acc values for a single thread.
      for (var k = 0; k < tileInner / innerElementSize; k = k + 1) {
          let BCached0 = mm_Bsub[k * innerElementSize][tileCol];
          let BCached1 = mm_Bsub[k * innerElementSize + 1][tileCol];
          let BCached2 = mm_Bsub[k * innerElementSize + 2][tileCol];
          ${g === 3 ? "" : "let BCached3 = mm_Bsub[k * innerElementSize + 3][tileCol];"}

          ${gg(o, g)}
      }

      workgroupBarrier();
  }

  for (var innerRow = 0; innerRow < rowPerThread; innerRow = innerRow + 1) {
      mm_write(batch, globalRow + innerRow, globalCol, acc[innerRow]);
  }
}`;
  }, Wd = (t, e) => t ? `
            mm_Asub[inputRow][inputCol] = mm_readA(batch,
              kStart + inputRow,
              globalRowStart + inputCol${e ? ", batchIndices" : ""});
            ` : `
            mm_Asub[inputRow][inputCol] = mm_readA(batch,
              globalRowStart + inputRow,
              kStart + inputCol${e ? ", batchIndices" : ""});
            `, yg = (t) => t ? "let ACached = mm_Asub[k][tileRow + innerRow];" : "let ACached = mm_Asub[tileRow + innerRow][k];", Po = (t, e, r = "f32", n, o = false, i = 32, u = false, s = 32, d = false) => {
    let c = t[1] * e[1], p = t[0] * e[0], f = o ? c : i, g = o ? i : c;
    if (!(g % e[1] === 0 && f % e[0] === 0 && i % e[1] === 0)) throw new Error(`tileAHight ${g} must be divisible by workgroupSize[1]${e[1]}, tileAWidth ${f} must be divisible by workgroupSize[0]${e[0]}, tileInner ${i} must be divisible by workgroupSize[1]${e[1]}`);
    let b = g / e[1], y = f / e[0], $ = i / e[1], T = d ? `
    let localRow = i32(localId.y);
    let localCol = i32(localId.x);
    let globalRowStart = i32(workgroupId.y) * ${c};
    let globalColStart = i32(workgroupId.x) * ${p};

    // Loop over shared dimension.
    for (var t = 0; t < num_tiles; t = t + 1) {
      // Load one tile of A into local memory.
      for (var inputRow = localRow; inputRow < ${g}; inputRow = inputRow + ${e[1]}) {
        for (var inputCol = localCol; inputCol < ${f}; inputCol = inputCol + ${e[0]}) {
          ${Wd(o, n)}
        }
      }
      // Load one tile of B into local memory.
      for (var inputRow = localRow; inputRow < ${i}; inputRow = inputRow + ${e[1]}) {
            for (var inputCol = localCol; inputCol < ${p}; inputCol = inputCol + ${e[0]}) {
          mm_Bsub[inputRow][inputCol] = mm_readB(batch,
            kStart + inputRow,
            globalColStart + inputCol${n ? ", batchIndices" : ""});
        }
      }
      kStart = kStart + tileInner;
      workgroupBarrier();

      // Compute acc values for a single thread.
      var BCached : array<${r}, colPerThread>;
      for (var k = 0; k < tileInner; k = k + 1) {
        for (var inner = 0; inner < colPerThread; inner = inner + 1) {
          BCached[inner] = mm_Bsub[k][localCol + inner * ${e[0]}];
        }
        for (var innerRow = 0; innerRow < rowPerThread; innerRow = innerRow + 1) {
          let ACached = ${o ? `mm_Asub[k][localRow + innerRow * ${e[1]}];` : `mm_Asub[localRow + innerRow * ${e[1]}][k];`}
          for (var innerCol = 0; innerCol < colPerThread; innerCol = innerCol + 1) {
            acc[innerRow][innerCol] = acc[innerRow][innerCol] +
                ACached * BCached[innerCol];
          }
        }
      }
      workgroupBarrier();
    }
    for (var innerRow = 0; innerRow < rowPerThread; innerRow = innerRow + 1) {
      let gRow = globalRowStart + localRow + innerRow * ${e[1]};
      for (var innerCol = 0; innerCol < colPerThread; innerCol = innerCol + 1) {
        let gCol = globalColStart + localCol + innerCol * ${e[0]};
        mm_write(batch, gRow, gCol, acc[innerRow][innerCol]);
      }
    }
    ` : `
let tileRow = i32(localId.y) * rowPerThread;
let tileCol = i32(localId.x) * colPerThread;

let globalRow = i32(globalId.y) * rowPerThread;
let globalCol = i32(globalId.x) * colPerThread;
let globalRowStart = i32(workgroupId.y) * ${c};

let tileRowA = i32(localId.y) * ${b};
let tileColA = i32(localId.x) * ${y};
let tileRowB = i32(localId.y) * ${$};
// Loop over shared dimension.
for (var t = 0; t < num_tiles; t = t + 1) {
  // Load one tile of A into local memory.
  for (var innerRow = 0; innerRow < ${b}; innerRow = innerRow + 1) {
    for (var innerCol = 0; innerCol < ${y}; innerCol = innerCol + 1) {
      let inputRow = tileRowA + innerRow;
      let inputCol = tileColA + innerCol;
      ${Wd(o, n)}
    }
  }

  // Load one tile of B into local memory.
  for (var innerRow = 0; innerRow < ${$}; innerRow = innerRow + 1) {
    for (var innerCol = 0; innerCol < colPerThread; innerCol = innerCol + 1) {
      let inputRow = tileRowB + innerRow;
      let inputCol = tileCol + innerCol;
      mm_Bsub[inputRow][inputCol] = mm_readB(batch,
        kStart + inputRow,
        globalCol + innerCol${n ? ", batchIndices" : ""});
    }
  }
  kStart = kStart + tileInner;
  workgroupBarrier();

  // Compute acc values for a single thread.
  var BCached : array<${r}, colPerThread>;
  for (var k = 0; k < tileInner; k = k + 1) {
    for (var inner = 0; inner < colPerThread; inner = inner + 1) {
      BCached[inner] = mm_Bsub[k][tileCol + inner];
    }

    for (var innerRow = 0; innerRow < rowPerThread; innerRow = innerRow + 1) {
      ${yg(o)}
      for (var innerCol = 0; innerCol < colPerThread; innerCol = innerCol + 1) {
        acc[innerRow][innerCol] = acc[innerRow][innerCol] + ACached * BCached[innerCol];
      }
    }
  }

  workgroupBarrier();
}

for (var innerRow = 0; innerRow < rowPerThread; innerRow = innerRow + 1) {
  for (var innerCol = 0; innerCol < colPerThread; innerCol = innerCol + 1) {
    mm_write(batch, globalRow + innerRow, globalCol + innerCol,
        acc[innerRow][innerCol]);
  }
}
`;
    return `
  var<workgroup> mm_Asub : array<array<${r}, ${f}>, ${g}>;
  var<workgroup> mm_Bsub : array<array<${r}, ${p}>, ${i}>;
  const rowPerThread = ${t[1]};
  const colPerThread = ${t[0]};
  const tileInner = ${i};

@compute @workgroup_size(${e[0]}, ${e[1]}, ${e[2]})
fn main(@builtin(local_invocation_id) localId : vec3<u32>,
        @builtin(global_invocation_id) globalId : vec3<u32>,
        @builtin(workgroup_id) workgroupId : vec3<u32>) {
    let batch = ${u ? "0" : "i32(globalId.z)"};
    ${n ? `let batchIndices = ${n.offsetToIndices("u32(batch)")};` : ""}
    let num_tiles = ${u ? `${Math.ceil(s / i)}` : "(uniforms.dim_inner - 1) / tileInner + 1"};
    var kStart = ${u ? `i32(globalId.z) * ${s}` : "0"};

    var acc : array<array<${r}, colPerThread>, rowPerThread>;
    ${T}
  }
`;
  }, bg = (t, e, r, n, o = false) => {
    let [i, u, s, d] = n, c = $e(n[0].type.tensor);
    return `
    fn mm_readA(batch: i32, row: i32, colIn: i32, batchIndices: ${i.type.indices}) -> ${De(t, c)} {
      var value = ${De(t, c)}(0.0);
      let col = colIn * ${t};
      if(row < uniforms.dim_a_outer && col < uniforms.dim_inner)
      {
        var aIndices: ${u.type.indices};
        ${mr("aIndices", u, u.rank - 2, i.rank, "batchIndices")}
        ${u.indicesSet("aIndices", u.rank - 2, "u32(row)")}
        ${u.indicesSet("aIndices", u.rank - 1, "u32(colIn)")}
        value = ${u.getByIndices("aIndices")};
      }
      return value;
    }

    fn mm_readB(batch: i32, row: i32, colIn: i32, batchIndices: ${i.type.indices}) -> ${De(t, c)} {
      var value = ${De(t, c)}(0.0);
      let col = colIn * ${t};
      if(row < uniforms.dim_inner && col < uniforms.dim_b_outer)
      {
        var bIndices: ${s.type.indices};
        ${mr("bIndices", s, s.rank - 2, i.rank, "batchIndices")}
        ${s.indicesSet("bIndices", s.rank - 2, "u32(row)")}
        ${s.indicesSet("bIndices", s.rank - 1, "u32(colIn)")}
        value = ${s.getByIndices("bIndices")};
      }
      return value;
    }

    fn mm_write(batch: i32, row: i32, colIn: i32, valueIn: ${De(t, c)}) {
      let col = colIn * ${t};
      if (row < uniforms.dim_a_outer && col < uniforms.dim_b_outer) {
        var value = valueIn;
        let coords = vec3<i32>(batch, row, colIn);
        ${e ? `value = value + ${o ? "bias[colIn]" : `${De(t, c)}(bias[row])`};` : ""}
        ${r}
        ${d.setByIndices("vec3<u32>(coords)", "value")}
      }
    }
    `;
  }, fr = (t, e, r, n, o = false, i) => {
    let u = t[0].dims, s = t[1].dims, d = u.slice(0, -2), c = s.slice(0, -2), p = n ? n.slice(0, -2) : r.slice(0, -2), f = k.size(p), g = u[u.length - 2], b = u[u.length - 1], y = s[s.length - 1], $ = b % 4 === 0 && y % 4 === 0, T = g <= 8 ? [4, 1, 1] : [4, 4, 1], _ = [8, 8, 1], w = [Math.ceil(y / _[0] / T[0]), Math.ceil(g / _[1] / T[1]), Math.ceil(f / _[2] / T[2])], S = $ ? 4 : 1, I = [...d, g, b / S], C = I.length, E = [...c, b, y / S], B = E.length, x = [f, g, y / S], U = [{ type: 6, data: g }, { type: 6, data: y }, { type: 6, data: b }];
    Ye(e, U), U.push(...W(p, I, E));
    let N = ["rank", "rank"], F = t.length > 2;
    F && (U.push(...W(t[2].dims)), N.push("rank")), U.push(...W(x));
    let Z = (ee) => {
      let D = p.length, j = sn("batchDims", t[0].dataType, D, 1), Y = $e(t[0].dataType), L = O("a", t[0].dataType, C, S), J = O("b", t[1].dataType, B, S), le = R("result", t[0].dataType, x.length, S), ne = [L, J];
      if (F) {
        let G = o ? S : 1;
        ne.push(O("bias", t[2].dataType, t[2].dims.length, G));
      }
      let be = [{ name: "dim_a_outer", type: "i32" }, { name: "dim_b_outer", type: "i32" }, { name: "dim_inner", type: "i32" }];
      Xe(e, be);
      let fe = $e(le.type.tensor), ue = Qe(e, le.type.value, fe), M = bg(S, F, ue, [j, L, J, le], o);
      return `
  ${ee.registerUniforms(be).registerInternalVariables(j).declareVariables(...ne, le)}
  ${M}
  ${$ ? ko(T, _, Y, j) : Po(T, _, Y, j)}
                   `;
    };
    return { name: "MatMul", shaderCache: { hint: `${T};${e.activation};${$};${o}`, inputDependencies: N }, getRunData: () => ({ outputs: [{ dims: i ? i(r) : r, dataType: t[0].dataType }], dispatchGroup: { x: w[0], y: w[1], z: w[2] }, programUniforms: U }), getShaderSource: Z };
  };
});
var _g;
var Gd;
var Hd = V(() => {
  "use strict";
  X();
  nt();
  oe();
  At();
  fn();
  Ld();
  yn();
  _g = (t, e, r, n, o = false, i, u = 4, s = 4, d = 4, c = "f32") => {
    let p = (N) => {
      switch (N) {
        case 1:
          return "resData = x[xIndex];";
        case 3:
          return `resData = vec3<${c}>(x[xIndex], x[xIndex + 1], x[xIndex + 2]);`;
        case 4:
          return "resData = x[xIndex / 4];";
        default:
          throw new Error(`innerElementSize ${N} is not supported.`);
      }
    }, f = (N) => {
      switch (N) {
        case 1:
          return "return w[row * i32(uniforms.w_shape[3]) + colIn];";
        case 4:
          return "return w[row * i32(uniforms.w_shape[3]) / 4 + colIn];";
        default:
          throw new Error(`innerElementSize ${N} is not supported.`);
      }
    }, g = t ? `
    let coord = vec4<i32>(batch, xRow, xCol, xCh);
    ` : `
    let coord = vec4<i32>(batch, xCh, xRow, xCol);
    `, b = t ? `
    let coords = vec4<i32>(
      batch,
      row / outWidth,
      row % outWidth,
      col);
    ` : `
    let coords = vec4<i32>(
      batch,
      row,
      col / outWidth,
      col % outWidth);
    `, y = t ? "i32(uniforms.x_shape[1])" : "i32(uniforms.x_shape[2])", $ = t ? "i32(uniforms.x_shape[2])" : "i32(uniforms.x_shape[3])", T = t ? "row" : "col", _ = t ? "col" : "row", w = `
    let inChannels = i32(uniforms.w_shape[2]);
    let outWidth = ${t ? "i32(uniforms.result_shape[2])" : "i32(uniforms.result_shape[3])"};
    let outRow = ${T} / outWidth;
    let outCol = ${T} % outWidth;

    let WRow = ${_} / (i32(uniforms.w_shape[1]) * inChannels);
    let WCol = ${_} / inChannels % i32(uniforms.w_shape[1]);
    let xRow = outRow * uniforms.stride[0] + uniforms.dilation[0] * WRow - uniforms.pad[0];
    let xCol = outCol * uniforms.stride[1] + uniforms.dilation[1] * WCol - uniforms.pad[1];
    let xCh = ${_} % inChannels;
    var resData = ${De(u, c)}(0.0);
    // The bounds checking is always needed since we use it to pad zero for
    // the 'same' padding type.
    if (xRow >= 0 && xRow < ${y} && xCol >= 0 && xCol < ${$}) {
      ${g}
      let xIndex = getIndexFromCoords4D(coord, vec4<i32>(uniforms.x_shape));
      ${p(u)}
    }
    return resData;`, S = t ? e && n ? `
    let col = colIn * ${u};
    ${w}` : `
    let col = colIn * ${u};
    if (row < uniforms.dim_a_outer && col < uniforms.dim_inner) {
      ${w}
    }
    return ${De(u, c)}(0.0);` : n && r ? `
    let col = colIn * ${u};
    ${w}` : `
    let col = colIn * ${u};
    if (row < uniforms.dim_inner && col < uniforms.dim_b_outer) {
      ${w}
    }
    return ${De(u, c)}(0.0);`, I = t ? n && r ? f(s) : `
    let col = colIn * ${s};
    if (row < uniforms.dim_inner && col < uniforms.dim_b_outer) {
      ${f(s)}
    }
    return ${De(s, c)}(0.0);` : `
    let col = colIn * ${s};
    if (row < uniforms.dim_inner && col < uniforms.dim_a_outer) {
      ${f(s)}
    }
    return ${De(s, c)}(0.0);`, C = De(d, c), E = t ? De(u, c) : De(s, c), B = t ? De(s, c) : De(u, c), x = Qe(i, C, c);
    return `
    fn mm_readA(batch: i32, row : i32, colIn : i32) -> ${E} {
      ${t ? S : I}
    }

    fn mm_readB(batch: i32, row : i32, colIn : i32) -> ${B} {
      ${t ? I : S}
    }

    fn mm_write(batch: i32, row : i32, colIn : i32, valueIn : ${C}) {
      let col = colIn * ${d};
      if (row < uniforms.dim_a_outer && col < uniforms.dim_b_outer)
      {
      var value = valueIn;
      let outWidth = ${t ? "i32(uniforms.result_shape[2])" : "i32(uniforms.result_shape[3])"};
      ${b}
      ${Nd(o)}
      ${x}
      setOutputAtCoords(coords[0], coords[1], coords[2], coords[3], value);
      }
    }`;
  }, Gd = (t, e, r, n, o, i, u, s, d) => {
    let c = e.format === "NHWC", p = c ? t[0].dims[3] : t[0].dims[1], f = r[0], g = c ? r[2] : r[3], b = c ? r[1] : r[2], y = c ? r[3] : r[1], $ = c && (p % 4 === 0 || p % 3 === 0) && y % 4 === 0, T = c ? y : g * b, _ = c ? g * b : y, w = [8, 8, 1], S = n <= 8 ? [4, 1, 1] : [4, 4, 1], I = [Math.ceil(T / w[0] / S[0]), Math.ceil(_ / w[1] / S[1]), Math.ceil(f / w[2] / S[2])];
    ae("verbose", () => `[conv2d_mm_webgpu] dispatch = ${I}`);
    let C = $ ? c && p % 4 !== 0 ? 3 : 4 : 1, E = w[1] * S[1], B = w[0] * S[0], x = Math.max(w[0] * C, w[1]), U = n % E === 0, N = o % B === 0, F = i % x === 0, Z = $ ? [C, 4, 4] : [1, 1, 1], ee = [{ type: 6, data: n }, { type: 6, data: o }, { type: 6, data: i }, { type: 6, data: [e.pads[0], e.pads[1]] }, { type: 6, data: e.strides }, { type: 6, data: e.dilations }];
    Ye(e, ee), ee.push(...W(t[0].dims, t[1].dims));
    let D = ["rank", "rank"];
    u && (ee.push(...W(t[2].dims)), D.push("rank")), ee.push(...W(r));
    let j = (Y) => {
      let L = [{ name: "dim_a_outer", type: "i32" }, { name: "dim_b_outer", type: "i32" }, { name: "dim_inner", type: "i32" }, { name: "pad", type: "i32", length: 2 }, { name: "stride", type: "i32", length: 2 }, { name: "dilation", type: "i32", length: 2 }];
      Xe(e, L);
      let J = $ ? 4 : 1, le = $e(t[0].dataType), ne = `
      fn setOutputAtIndex(flatIndex : i32, value : ${$ ? `vec4<${le}>` : le}) {
        result[flatIndex] = ${$ ? `vec4<${le}>` : le}(value);
      }
      fn setOutputAtCoords(d0 : i32, d1 : i32, d2 : i32, d3 : i32, value : ${$ ? `vec4<${le}>` : le}) {
        let flatIndex = getOutputIndexFromCoords(vec4<i32>(d0, d1, d2, d3));
        setOutputAtIndex(flatIndex ${$ ? "/ 4" : ""}, value);
      }`, be = O("x", t[0].dataType, t[0].dims.length, C === 3 ? 1 : C), fe = O("w", t[1].dataType, t[1].dims.length, J), ue = [be, fe], M = R("result", t[0].dataType, r.length, J);
      if (u) {
        let G = O("bias", t[2].dataType, t[2].dims.length, J);
        ue.push(G), ne += `
        fn getBiasByOutputCoords(coords : vec4<i32>) -> ${$ ? `vec4<${le}>` : le} {
          return bias[coords.${c ? "w" : "y"}${$ ? "/ 4" : ""}];
        }`;
      }
      return `
        ${Vd("uniforms.result_strides")}
        //struct Uniforms { xShape : vec4<i32>, wShape : vec4<i32>, outShape : vec4<i32>,
        //  outShapeStrides: vec3<i32>, filterDims : vec2<i32>, pad : vec2<i32>, stride : vec2<i32>,
        //  dilation : vec2<i32>, dimAOuter : i32, dimBOuter : i32, dimInner : i32 };
        ${Y.registerUniforms(L).declareVariables(...ue, M)}
        ${ne}
        ${_g(c, U, N, F, u, e, Z[0], Z[1], Z[2], le)}
        ${$ ? ko(S, w, le, void 0, !c, x) : Po(S, w, le, void 0, !c, x, false, void 0, s)}`;
    };
    return { name: "Conv2DMatMul", shaderCache: { hint: `${e.cacheKey};${C};${$};${U};${N};${F};${E};${B};${x}`, inputDependencies: D }, getRunData: () => ({ outputs: [{ dims: d ? d(r) : r, dataType: t[0].dataType }], dispatchGroup: { x: I[0], y: I[1], z: I[2] }, programUniforms: ee }), getShaderSource: j };
  };
});
var wg;
var Fd;
var bn;
var vg;
var qd;
var $g;
var Kd;
var jd;
var Zd = V(() => {
  "use strict";
  X();
  nt();
  te();
  oe();
  At();
  fn();
  wg = (t) => {
    let e = 1;
    for (let r = 0; r < t.length; r++) e *= t[r];
    return e;
  }, Fd = (t) => typeof t == "number" ? [t, t, t] : t, bn = (t, e) => e <= 1 ? t : t + (t - 1) * (e - 1), vg = (t, e, r, n = 1) => {
    let o = bn(e, n);
    return Math.floor((t[0] * (r - 1) - r + o) / 2);
  }, qd = (t, e, r, n, o) => {
    o == null && (o = vg(t, e[0], n[0]));
    let i = [0, 0, 0, r];
    for (let u = 0; u < 3; u++) t[u] + 2 * o >= e[u] && (i[u] = Math.trunc((t[u] - e[u] + 2 * o) / n[u] + 1));
    return i;
  }, $g = (t, e, r, n, o, i, u, s, d, c) => {
    let p, f, g, b;
    if (t === "VALID" && (t = 0), typeof t == "number") {
      p = { top: t, bottom: t, left: t, right: t, front: t, back: t };
      let y = qd([e, r, n, 1], [s, d, c], 1, [o, i, u], t);
      f = y[0], g = y[1], b = y[2];
    } else if (Array.isArray(t)) {
      if (!t.every(($, T, _) => $ === _[0])) throw Error(`Unsupported padding parameter: ${t}`);
      p = { top: t[0], bottom: t[1], left: t[2], right: t[3], front: t[4], back: t[5] };
      let y = qd([e, r, n, 1], [s, d, c], 1, [o, i, u], t[0]);
      f = y[0], g = y[1], b = y[2];
    } else if (t === "SAME_UPPER") {
      f = Math.ceil(e / o), g = Math.ceil(r / i), b = Math.ceil(n / u);
      let y = (f - 1) * o + s - e, $ = (g - 1) * i + d - r, T = (b - 1) * u + c - n, _ = Math.floor(y / 2), w = y - _, S = Math.floor($ / 2), I = $ - S, C = Math.floor(T / 2), E = T - C;
      p = { top: S, bottom: I, left: C, right: E, front: _, back: w };
    } else throw Error(`Unknown padding parameter: ${t}`);
    return { padInfo: p, outDepth: f, outHeight: g, outWidth: b };
  }, Kd = (t, e, r, n, o, i = false, u = "channelsLast") => {
    let s, d, c, p, f;
    if (u === "channelsLast") [s, d, c, p, f] = t;
    else if (u === "channelsFirst") [s, f, d, c, p] = t;
    else throw new Error(`Unknown dataFormat ${u}`);
    let [g, , b, y, $] = e, [T, _, w] = Fd(r), [S, I, C] = Fd(n), E = bn(b, S), B = bn(y, I), x = bn($, C), { padInfo: U, outDepth: N, outHeight: F, outWidth: Z } = $g(o, d, c, p, T, _, w, E, B, x), ee = i ? g * f : g, D = [0, 0, 0, 0, 0];
    return u === "channelsFirst" ? D = [s, ee, N, F, Z] : u === "channelsLast" && (D = [s, N, F, Z, ee]), { batchSize: s, dataFormat: u, inDepth: d, inHeight: c, inWidth: p, inChannels: f, outDepth: N, outHeight: F, outWidth: Z, outChannels: ee, padInfo: U, strideDepth: T, strideHeight: _, strideWidth: w, filterDepth: b, filterHeight: y, filterWidth: $, effectiveFilterDepth: E, effectiveFilterHeight: B, effectiveFilterWidth: x, dilationDepth: S, dilationHeight: I, dilationWidth: C, inShape: t, outShape: D, filterShape: e };
  }, jd = (t, e, r, n, o, i) => {
    let u = i === "channelsLast", s = u ? t[0].dims[3] : t[0].dims[1], d = false, c = [64, 1, 1], p = { x: r.map((w, S) => S) }, f = [Math.ceil(wg(p.x.map((w) => r[w])) / c[0]), 1, 1];
    ae("verbose", () => `[conv3d_naive_webgpu] dispatch = ${f}`);
    let g = d ? u && s % 4 !== 0 ? 3 : 4 : 1, b = k.size(r), y = [{ type: 12, data: b }, { type: 12, data: n }, { type: 12, data: o }, { type: 12, data: e.strides }, { type: 12, data: e.dilations }];
    Ye(e, y), y.push(...W(t[0].dims, t[1].dims));
    let $ = ["rank", "rank"], T = t.length === 3;
    T && (y.push(...W(t[2].dims)), $.push("rank")), y.push(...W(r));
    let _ = (w) => {
      let S = [{ name: "output_size", type: "u32" }, { name: "filter_dims", type: "u32", length: n.length }, { name: "pads", type: "u32", length: o.length }, { name: "strides", type: "u32", length: e.strides.length }, { name: "dilations", type: "u32", length: e.dilations.length }];
      Xe(e, S);
      let I = d ? 4 : 1, C = $e(t[0].dataType), E = O("x", t[0].dataType, t[0].dims.length, g === 3 ? 1 : g), B = O("W", t[1].dataType, t[1].dims.length, I), x = [E, B], U = R("result", t[0].dataType, r.length, I), N = "";
      if (T) {
        let ee = O("bias", t[2].dataType, t[2].dims.length, I);
        x.push(ee), N += `
        fn getBiasByOutputCoords(coords : array<u32, 5>) -> ${d ? `vec4<${C}>` : C} {
          return bias[${u ? K("coords", 4, 5) : K("coords", 1, 5)}${d ? "/ 4" : ""}];
        }`;
      }
      let F = De(g, C), Z = Qe(e, F, C);
      return `
            ${N}
            fn getX(d0 : u32, d1 : u32, d2 : u32, d3 : u32, d4 : u32) -> ${C} {
              let aIndices = array<u32, 5>(d0, d1, d2, d3, d4);
              return ${E.getByIndices("aIndices")};
            }
            fn getW(d0 : u32, d1 : u32, d2 : u32, d3 : u32, d4 : u32) -> ${C} {
              let aIndices = array<u32, 5>(d0, d1, d2, d3, d4);
              return ${B.getByIndices("aIndices")};
            }
          ${w.registerUniforms(S).declareVariables(...x, U)}
          ${w.mainStart()}
          ${w.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
              let coords = ${U.offsetToIndices("global_idx")};
              let batch = ${K("coords", 0, E.rank)};
              let d2 = ${u ? K("coords", E.rank - 1, E.rank) : K("coords", 1, E.rank)};
              let xFRCCorner = vec3<u32>(${u ? K("coords", 1, E.rank) : K("coords", 2, E.rank)},
              ${u ? K("coords", 2, E.rank) : K("coords", 3, E.rank)},
              ${u ? K("coords", 3, E.rank) : K("coords", 4, E.rank)}) * uniforms.strides - uniforms.pads;
              let xFCorner = xFRCCorner.x;
              let xRCorner = xFRCCorner.y;
              let xCCorner = xFRCCorner.z;
              let xShapeY = ${u ? K("uniforms.x_shape", 1, E.rank) : K("uniforms.x_shape", 2, E.rank)};
              let xShapeZ = ${u ? K("uniforms.x_shape", 2, E.rank) : K("uniforms.x_shape", 3, E.rank)};
              let xShapeW = ${u ? K("uniforms.x_shape", 3, E.rank) : K("uniforms.x_shape", 4, E.rank)};
              let xShapeU = ${u ? K("uniforms.x_shape", 4, E.rank) : K("uniforms.x_shape", 1, E.rank)};
              let inputDepthNearestVec4 = (xShapeU / 4) * 4;
              let inputDepthVec4Remainder = xShapeU % 4;

              var value = ${C}(0);
              for (var wF = 0u; wF < uniforms.filter_dims[0]; wF++) {
                let xF = xFCorner + wF * uniforms.dilations[0];
                if (xF < 0 || xF >= xShapeY) {
                  continue;
                }

                for (var wR = 0u; wR < uniforms.filter_dims[1]; wR++) {
                  let xR = xRCorner + wR * uniforms.dilations[1];
                  if (xR < 0 || xR >= xShapeZ) {
                    continue;
                  }

                  for (var wC = 0u; wC < uniforms.filter_dims[2]; wC++) {
                    let xC = xCCorner + wC * uniforms.dilations[2];
                    if (xC < 0 || xC >= xShapeW) {
                      continue;
                    }

                    for (var d1 = 0u; d1 < inputDepthNearestVec4; d1 += 4) {
                      ${u ? `let xValues = vec4<${C}>(
                               getX(batch, xF, xR, xC, d1),
                               getX(batch, xF, xR, xC, d1 + 1),
                               getX(batch, xF, xR, xC, d1 + 2),
                               getX(batch, xF, xR, xC, d1 + 3));
                            ` : `let xValues = vec4<${C}>(
                               getX(batch, d1, xF, xR, xC),
                               getX(batch, d1 + 1, xF, xR, xC),
                               getX(batch, d1 + 2, xF, xR, xC),
                               getX(batch, d1 + 3, xF, xR, xC));
                            `}
                            let wValues = vec4<${C}>(
                              getW(d2, d1, wF, wR, wC),
                              getW(d2, d1 + 1, wF, wR, wC),
                              getW(d2, d1 + 2, wF, wR, wC),
                              getW(d2, d1 + 3, wF, wR, wC));
                      value += dot(xValues, wValues);
                    }
                    if (inputDepthVec4Remainder == 1) {
                        ${u ? `value += getX(batch, xF, xR, xC, inputDepthNearestVec4)
                          * getW(d2, inputDepthNearestVec4, wF, wR, wC);` : `value += getX(batch, inputDepthNearestVec4, xF, xR, xC)
                          * getW(d2, inputDepthNearestVec4, wF, wR, wC);`}
                    } else if (inputDepthVec4Remainder == 2) {
                      ${u ? `let xValues = vec2<${C}>(
                        getX(batch, xF, xR, xC, inputDepthNearestVec4),
                        getX(batch, xF, xR, xC, inputDepthNearestVec4 + 1));
                      ` : `let xValues = vec2<${C}>(
                        getX(batch, inputDepthNearestVec4, xF, xR, xC),
                        getX(batch, inputDepthNearestVec4 + 1, xF, xR, xC));
                    `}
                    let wValues = vec2<${C}>(
                      getW(d2, inputDepthNearestVec4, wF, wR, wC),
                      getW(d2, inputDepthNearestVec4 + 1, wF, wR, wC));
                      value += dot(xValues, wValues);
                    } else if (inputDepthVec4Remainder == 3) {
                      ${u ? `let xValues = vec3<${C}>(
                        getX(batch, xF, xR, xC, inputDepthNearestVec4),
                        getX(batch, xF, xR, xC, inputDepthNearestVec4 + 1),
                        getX(batch, xF, xR, xC, inputDepthNearestVec4 + 2));
                      ` : `let xValues = vec3<${C}>(
                        getX(batch, inputDepthNearestVec4, xF, xR, xC),
                        getX(batch, inputDepthNearestVec4 + 1, xF, xR, xC),
                        getX(batch, inputDepthNearestVec4 + 2, xF, xR, xC));
                    `}
                    let wValues = vec3<${C}>(
                      getW(d2, inputDepthNearestVec4, wF, wR, wC),
                      getW(d2, inputDepthNearestVec4 + 1, wF, wR, wC),
                      getW(d2, inputDepthNearestVec4 + 2, wF, wR, wC));
                      value += dot(xValues, wValues);
                    }
                  }
                }
              }
              ${T ? "value = value + getBiasByOutputCoords(coords)" : ""};
              ${Z}
              result[global_idx] = ${C}(value);
          }`;
    };
    return { name: "Conv3DNaive", shaderCache: { hint: `${e.cacheKey};${u};${g};${T}`, inputDependencies: $ }, getRunData: () => ({ outputs: [{ dims: r, dataType: t[0].dataType }], dispatchGroup: { x: f[0], y: f[1], z: f[2] }, programUniforms: y }), getShaderSource: _ };
  };
});
var Qd;
var Yd;
var Xd = V(() => {
  "use strict";
  X();
  te();
  oe();
  At();
  Qd = (t, e, r, n) => {
    let o = t.length > 2, i = o ? "value += b[output_channel];" : "", u = t[0].dims, s = t[1].dims, d = e.format === "NHWC", c = d ? r[3] : r[1], p = c / e.group, f = d && p >= 4 ? _e(c) : 1, g = k.size(r) / f, b = [{ type: 12, data: g }, { type: 12, data: e.dilations }, { type: 12, data: [e.strides[0], e.strides[1]] }, { type: 12, data: [e.pads[0], e.pads[1]] }, { type: 12, data: p }];
    Ye(e, b), b.push(...W(u, [s[0], s[1], s[2], s[3] / f]));
    let y = o ? ["rank", "rank", "rank"] : ["rank", "rank"];
    b.push(...W([r[0], r[1], r[2], r[3] / f]));
    let $ = (T) => {
      let _ = R("output", t[0].dataType, r.length, f), w = $e(_.type.tensor), S = Qe(e, _.type.value, w), I = O("x", t[0].dataType, u.length), C = O("w", t[1].dataType, s.length, f), E = [I, C];
      o && E.push(O("b", t[2].dataType, t[2].dims, f));
      let B = [{ name: "output_size", type: "u32" }, { name: "dilations", type: "u32", length: e.dilations.length }, { name: "strides", type: "u32", length: 2 }, { name: "pads", type: "u32", length: 2 }, { name: "output_channels_per_group", type: "u32" }];
      Xe(e, B);
      let x = d ? `
      for (var wHeight: u32 = 0u; wHeight < uniforms.w_shape[0]; wHeight++) {
        let xHeight = xRCCorner.x + wHeight * uniforms.dilations[0];

        if (xHeight < 0u || xHeight >= uniforms.x_shape[1]) {
          continue;
        }

        for (var wWidth: u32 = 0u; wWidth < uniforms.w_shape[1]; wWidth++) {
          let xWidth = xRCCorner.y + wWidth * uniforms.dilations[1];
          if (xWidth < 0u || xWidth >= uniforms.x_shape[2]) {
            continue;
          }

          for (var wInChannel: u32 = 0u; wInChannel < uniforms.w_shape[2]; wInChannel++) {
            let input_channel = in_channel_offset + wInChannel;
            let xVal = ${I.get("batch", "xHeight", "xWidth", "input_channel")};
            let wVal = ${C.get("wHeight", "wWidth", "wInChannel", "output_channel")};
            value += xVal * wVal;
          }
        }
      }
      ` : `
      for (var wInChannel: u32 = 0u; wInChannel < uniforms.w_shape[1]; wInChannel++) {
        let input_channel = in_channel_offset + wInChannel;
        for (var wHeight: u32 = 0u; wHeight < uniforms.w_shape[2]; wHeight++) {
          let xHeight = xRCCorner.x + wHeight * uniforms.dilations[0];

          if (xHeight < 0u || xHeight >= uniforms.x_shape[2]) {
            continue;
          }

          for (var wWidth: u32 = 0u; wWidth < uniforms.w_shape[3]; wWidth++) {
            let xWidth = xRCCorner.y + wWidth * uniforms.dilations[1];
            if (xWidth < 0u || xWidth >= uniforms.x_shape[3]) {
              continue;
            }

            let xVal = ${I.get("batch", "input_channel", "xHeight", "xWidth")};
            let wVal = ${C.get("output_channel", "wInChannel", "wHeight", "wWidth")};
            value += xVal * wVal;
          }
        }
      }
      `;
      return `
  ${T.registerUniforms(B).declareVariables(...E, _)}

  ${T.mainStart()}
    ${T.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}

    let outputIndices = ${_.offsetToIndices("global_idx")};
    let batch: u32 = outputIndices[0];
    let output_channel: u32 = outputIndices[${d ? 3 : 1}];
    let xRCCorner: vec2<u32> = vec2<u32>(outputIndices[${d ? 1 : 2}], outputIndices[${d ? 2 : 3}]) * uniforms.strides - uniforms.pads;
    let group_id: u32 = output_channel * ${f} / uniforms.output_channels_per_group;
    var in_channel_offset = group_id * uniforms.w_shape[${d ? 2 : 1}];

    var value: ${_.type.value} = ${_.type.value}(0);
    ${x}
    ${i}
    ${S}
    ${_.setByOffset("global_idx", "value")}
  }`;
    };
    return { name: "GroupedConv", shaderCache: { hint: `${e.cacheKey}_${f}`, inputDependencies: y }, getRunData: () => ({ outputs: [{ dims: n ? n(r) : r, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(g / 64) }, programUniforms: b }), getShaderSource: $ };
  }, Yd = (t, e, r, n) => {
    let o = t.length > 2, i = _e(r[3]), u = _e(r[2]), s = k.size(r) / i / u, d = [t[0].dims[0], t[0].dims[1], t[0].dims[2], t[0].dims[3] / i], c = [t[1].dims[0], t[1].dims[1], t[1].dims[2], t[1].dims[3] / i], p = [r[0], r[1], r[2], r[3] / i], f = [{ type: 12, data: s }, { type: 6, data: [e.strides[0], e.strides[1]] }, { type: 6, data: [e.pads[0], e.pads[1]] }];
    Ye(e, f), f.push(...W(d, c, p));
    let g = (u - 1) * e.strides[1] + c[1], b = (y) => {
      let $ = R("output", t[0].dataType, p.length, i), T = $e($.type.tensor), _ = Qe(e, $.type.value, T), w = O("x", t[0].dataType, d.length, i), S = O("w", t[1].dataType, c.length, i), I = [w, S];
      o && I.push(O("b", t[2].dataType, t[2].dims, i));
      let C = o ? "value += b[output_channel];" : "", E = [{ name: "output_size", type: "u32" }, { name: "strides", type: "i32", length: 2 }, { name: "pads", type: "i32", length: 2 }];
      return Xe(e, E), `
  ${y.registerUniforms(E).declareVariables(...I, $)}
  ${y.mainStart()}
    ${y.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
    let width0 = uniforms.output_shape[3];
    let output_channel = global_idx % width0;
    var index1 = global_idx / width0;
    let width1 = uniforms.output_shape[2] / ${u}u;
    let col = (index1 % width1) * ${u}u;
    index1 = index1 / width1;
    let row = index1 % uniforms.output_shape[1];
    let batch = index1 / uniforms.output_shape[1];

    let x_corner = vec2<i32>(i32(row), i32(col)) * uniforms.strides - uniforms.pads;

    var x_vals: array<${w.type.value}, ${g}>;
    var values: array<${$.type.value}, ${u}>;
    let input_channel = output_channel;
    // Use constant instead of uniform can give better performance for w's height/width.
    for (var w_height: u32 = 0u; w_height < ${c[0]}; w_height++) {
      let x_height = x_corner.x + i32(w_height);
      if (x_height >= 0 && u32(x_height) < uniforms.x_shape[1]) {
        for (var i = 0; i < ${g}; i++) {
          let x_width = x_corner.y + i;
          if (x_width >= 0 && u32(x_width) < uniforms.x_shape[2]) {
            x_vals[i] = ${w.get("batch", "u32(x_height)", "u32(x_width)", "input_channel")};
          } else {
            x_vals[i] = ${w.type.value}(0);
          }
        }
        for (var w_width: u32 = 0u; w_width < ${c[1]}; w_width++) {
          let w_val = ${S.get("w_height", "w_width", "0", "output_channel")};
          for (var i = 0u; i < ${u}u; i++) {
            values[i] = fma(x_vals[i * u32(uniforms.strides[1]) + w_width], w_val, values[i]);
          }
        }
      }
    }

    for (var i = 0u; i < ${u}u; i++) {
      var value = values[i];
      ${C}
      ${_}
      ${$.set("batch", "row", "col + i", "output_channel", "value")};
    }
  }`;
    };
    return { name: "GroupedConv-Vectorize", shaderCache: { hint: `${e.cacheKey};${i};${u};${g};${c[0]};${c[1]}`, inputDependencies: o ? ["rank", "rank", "type"] : ["rank", "rank"] }, getRunData: () => ({ outputs: [{ dims: n ? n(r) : r, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(s / 64) }, programUniforms: f }), getShaderSource: b };
  };
});
var xg;
var Oo;
var Sg;
var Do;
var Bo;
var Jd;
var Tg;
var Ig;
var zo;
var el = V(() => {
  "use strict";
  te();
  Hd();
  Zd();
  yn();
  Xd();
  At();
  gn();
  pt();
  xg = (t, e, r, n, o, i) => {
    let u = t[0], s = t.slice(i ? 1 : 2, i ? 3 : 4), d = s.length, c = e[0], f = e.slice(2).map((y, $) => y + (y - 1) * (r[$] - 1)), b = s.map((y, $) => y + n[$] + n[$ + d]).map((y, $) => Math.floor((y - f[$] + o[$]) / o[$]));
    return b.splice(0, 0, u), b.splice(i ? 3 : 1, 0, c), b;
  }, Oo = [2, 3, 1, 0], Sg = (t, e) => {
    if (!t || t.length !== 2 && t.length !== 3) throw new Error("Conv requires 2 or 3 inputs");
    if (t[0].dims.length > 5) throw new Error("greater than 5D is not supported");
    if (t[0].dims.length !== t[1].dims.length) throw new Error("filter does not have same dimension as input");
    let r = t[0].dims[e.format === "NHWC" ? t[0].dims.length - 1 : 1], n = t[1].dims[1] * e.group;
    if (r !== n) throw new Error("FILTER_IN_CHANNEL should be equal to DATA_CHANNEL");
    if (t.length === 3 && (t[2].dims.length !== 1 || t[1].dims[0] !== t[2].dims[0])) throw new Error("invalid bias");
    let o = t[0].dims.length - 2;
    if (e.dilations.length !== o) throw new Error(`dilations should be ${o}D`);
    if (e.strides.length !== o) throw new Error(`strides should be ${o}D`);
    if (e.pads.length !== o * 2) throw new Error(`pads should be ${o * 2}D`);
    if (e.kernelShape.length !== 0 && e.kernelShape.length !== t[1].dims.length - 2) throw new Error("invalid kernel shape");
  }, Do = (t, e) => {
    let r = t.kernelShape.slice();
    r.length < e[1].dims.length - 2 && r.push(...Array(e[1].dims.length - 2 - r.length).fill(0));
    for (let i = 2; i < e[1].dims.length; ++i) r[i - 2] === 0 && (r[i - 2] = e[1].dims[i]);
    let n = t.pads.slice();
    Rt.adjustPadsBasedOnAutoPad(e[0].dims, t.strides, t.dilations, r, n, t.format === "NHWC", t.autoPad);
    let o = Object.assign({}, t);
    return Object.assign(o, { kernelShape: r, pads: n }), o;
  }, Bo = (t) => {
    let e = mn(t), r = t.format, n = ["NOTSET", "VALID", "SAME_UPPER", "SAME_LOWER"][t.auto_pad], o = t.dilations, i = t.group, u = t.kernel_shape, s = t.pads, d = t.strides, c = t.w_is_const();
    return { autoPad: n, format: r, dilations: o, group: i, kernelShape: u, pads: s, strides: d, wIsConst: c, ...e, cacheKey: `${t.format};${e.activation};` };
  }, Jd = (t, e, r, n) => {
    let o = r.format === "NHWC", i = xg(e[0].dims, e[1].dims, r.dilations, r.pads, r.strides, o);
    if (r.group !== 1) {
      let E = [e[0]];
      if (o) {
        let x = t.kernelCustomData.wT ?? t.compute(ze(e[1], Oo), { inputs: [1], outputs: [r.wIsConst ? -2 : -1] })[0];
        r.wIsConst && !t.kernelCustomData.wT && (t.kernelCustomData.wT = x), E.push(x);
      } else E.push(e[1]);
      e.length === 3 && E.push(e[2]), !t.adapterInfo.isArchitecture("ampere") && o && e[1].dims[0] === r.group && e[1].dims[1] === 1 && r.dilations[0] === 1 && r.dilations[1] === 1 ? t.compute(Yd(E, r, i, n), { inputs: E }) : t.compute(Qd(E, r, i, n), { inputs: E });
      return;
    }
    let u = e.length === 3, s = e[0].dims[o ? 1 : 2], d = e[0].dims[o ? 2 : 3], c = e[0].dims[o ? 3 : 1], p = e[1].dims[2], f = e[1].dims[3], g = i[o ? 1 : 2], b = i[o ? 2 : 3], y = i[o ? 3 : 1], $ = o && p === s && f === d && r.pads[0] === 0 && r.pads[1] === 0;
    if ($ || p === 1 && f === 1 && r.dilations[0] === 1 && r.dilations[1] === 1 && r.strides[0] === 1 && r.strides[1] === 1 && r.pads[0] === 0 && r.pads[1] === 0) {
      let E = i[0], B, x, U, N = [];
      if (o) {
        let ee = t.kernelCustomData.wT ?? t.compute(ze(e[1], Oo), { inputs: [1], outputs: [r.wIsConst ? -2 : -1] })[0];
        if (r.wIsConst && !t.kernelCustomData.wT && (t.kernelCustomData.wT = ee), $) {
          let D = s * d * c;
          B = e[0].reshape([1, E, D]), x = ee.reshape([1, D, y]), U = [1, E, y];
        } else B = e[0].reshape([E, s * d, c]), x = ee.reshape([1, c, y]), U = [E, g * b, y];
        N.push(B), N.push(x);
      } else B = e[0].reshape([E, c, s * d]), x = e[1].reshape([1, y, c]), U = [E, y, g * b], N.push(x), N.push(B);
      u && N.push(e[2]);
      let F = U[2], Z = N[0].dims[N[0].dims.length - 1];
      F < 8 && Z < 8 ? t.compute(hn(N, r, i, U, o, n), { inputs: N }) : t.compute(fr(N, r, i, U, o, n), { inputs: N });
      return;
    }
    let T = true, _ = t.kernelCustomData.wT ?? t.compute(ze(e[1], Oo), { inputs: [1], outputs: [r.wIsConst ? -2 : -1] })[0];
    r.wIsConst && !t.kernelCustomData.wT && (t.kernelCustomData.wT = _);
    let w = [e[0], _];
    u && w.push(e[2]);
    let S = o ? g * b : y, I = o ? y : g * b, C = p * f * c;
    t.compute(Gd(w, r, i, S, I, C, u, T, n), { inputs: w });
  }, Tg = (t, e) => {
    let r = e.format === "NHWC", n = [t.inputs[0].reshape(r ? [t.inputs[0].dims[0], 1, t.inputs[0].dims[1], t.inputs[0].dims[2]] : [t.inputs[0].dims[0], t.inputs[0].dims[1], 1, t.inputs[0].dims[2]]), t.inputs[1].reshape([t.inputs[1].dims[0], t.inputs[1].dims[1], 1, t.inputs[1].dims[2]])];
    t.inputs.length === 3 && n.push(t.inputs[2]);
    let o = [0, e.pads[0], 0, e.pads[1]], i = [1].concat(e.strides), u = [1].concat(e.dilations), s = [1].concat(e.kernelShape), d = Do({ ...e, pads: o, strides: i, dilations: u, kernelShape: s }, n);
    Jd(t, n, d, (c) => r ? [c[0], c[2], c[3]] : [c[0], c[1], c[3]]);
  }, Ig = (t, e, r) => {
    let n = r.format === "NHWC" ? "channelsLast" : "channelsFirst", o = Do(r, e), i = r.autoPad === "NOTSET" ? r.pads : r.autoPad, u = Kd(e[0].dims, e[1].dims, r.strides, r.dilations, i, false, n);
    t.compute(jd(e, o, u.outShape, [u.filterDepth, u.filterHeight, u.filterWidth], [u.padInfo.front, u.padInfo.top, u.padInfo.left], n));
  }, zo = (t, e) => {
    if (Sg(t.inputs, e), t.inputs[0].dims.length === 3) Tg(t, e);
    else if (t.inputs[0].dims.length === 5) Ig(t, t.inputs, e);
    else {
      let r = Do(e, t.inputs);
      Jd(t, t.inputs, r);
    }
  };
});
var tl;
var rl = V(() => {
  "use strict";
  X();
  nt();
  te();
  oe();
  tl = (t, e, r) => {
    let n = t.length > 2, o = e.outputShape, i = e.format === "NHWC", u = e.group, s = t[1].dims, d = s[2] / u, c = s[3], p = i ? _e(d) : 1, f = i && c === 1 && d >= 4, g = f ? Math.floor(d / 4) * 4 : Math.floor(d / p) * p, b = d - g, y = i ? _e(c) : 1, $ = i ? c === 1 ? p : y : 1, T = k.size(o) / y, _ = [Math.ceil(T / 64), 1, 1];
    ae("verbose", () => `[conv2d_backprop_webgpu] dispatch = ${_}`);
    let w = ["rank", "rank"], S = [e.strides[0], e.strides[1]], I = [e.kernelShape[i ? 1 : 2], e.kernelShape[i ? 2 : 3]], C = [e.dilations[0], e.dilations[1]], E = [I[0] + (e.dilations[0] <= 1 ? 0 : (e.kernelShape[i ? 1 : 2] - 1) * (e.dilations[0] - 1)), I[1] + (e.dilations[1] <= 1 ? 0 : (e.kernelShape[i ? 2 : 3] - 1) * (e.dilations[1] - 1))], B = [E[0] - 1 - Math.floor((e.pads[0] + e.pads[2]) / 2), E[1] - 1 - Math.floor((e.pads[1] + e.pads[3]) / 2)], x = [{ type: 12, data: T }, { type: 12, data: S }, { type: 12, data: I }, { type: 12, data: C }, { type: 12, data: E }, { type: 6, data: B }, { type: 12, data: g }, { type: 12, data: d }, { type: 12, data: c }, ...W(t[0].dims, t[1].dims)];
    n && (x.push(...W(t[2].dims)), w.push("rank")), x.push(...W(o));
    let U = (N) => {
      let F = [{ name: "output_size", type: "u32" }, { name: "strides", type: "u32", length: S.length }, { name: "filter_dims", type: "u32", length: I.length }, { name: "dilations", type: "u32", length: I.length }, { name: "effective_filter_dims", type: "u32", length: E.length }, { name: "pads", type: "i32", length: B.length }, { name: "input_channels_per_group_int", type: "u32" }, { name: "input_channels_per_group", type: "u32" }, { name: "output_channels_per_group", type: "u32" }], Z = $e(t[0].dataType), ee = i ? 1 : 2, D = i ? 2 : 3, j = i ? 3 : 1, Y = O("W", t[1].dataType, t[1].dims.length, $), L = O("Dy", t[0].dataType, t[0].dims.length, p), J = [L, Y];
      n && J.push(O("bias", t[2].dataType, [o[j]].length, y));
      let le = R("result", t[0].dataType, o.length, y), ne = () => {
        let ue = "";
        if (f) p === 4 ? ue += `
        let xValue = ${L.getByOffset("x_offset")};
        let wValue = ${Y.getByOffset("w_offset")};
        dotProd = dotProd + dot(xValue, wValue);
        x_offset += 1u;
        w_offset += 1u;` : p === 2 ? ue += `
          dotProd = dotProd + dot(vec4<${Z}>(${L.getByOffset("x_offset")}, ${L.getByOffset("x_offset + 1u")}), vec4<${Z}>(${Y.getByOffset("w_offset")}, ${Y.getByOffset("w_offset + 1u")}));
          x_offset += 2u;
          w_offset += 2u;` : p === 1 && (ue += `
          dotProd = dotProd + dot(vec4<${Z}>(${L.getByOffset("x_offset")}, ${L.getByOffset("x_offset + 1u")}, ${L.getByOffset("x_offset + 2u")}, ${L.getByOffset("x_offset + 3u")}), vec4<${Z}>(${Y.getByOffset("w_offset")}, ${Y.getByOffset("w_offset + 1u")}, ${Y.getByOffset("w_offset + 2u")}, ${Y.getByOffset("w_offset + 3u")}));
          x_offset += 4u;
          w_offset += 4u;`);
        else if (ue += `
                  let xValue = ${i ? L.getByOffset(`${L.indicesToOffset(`${L.type.indices}(batch, idyR, idyC, inputChannel)`)} / ${p}`) : L.get("batch", "inputChannel", "idyR", "idyC")};
        `, p === 1) ue += `
          let w_offset = ${Y.indicesToOffset(`${Y.type.indices}(u32(wRPerm), u32(wCPerm), inputChannel, wOutChannel)`)};
          let wValue = ${Y.getByOffset(`w_offset / ${$}`)};
          dotProd = dotProd + xValue * wValue;`;
        else for (let M = 0; M < p; M++) ue += `
            let wValue${M} = ${Y.getByOffset(`${Y.indicesToOffset(`${Y.type.indices}(u32(wRPerm), u32(wCPerm), inputChannel + ${M}, wOutChannel)`)} / ${$}`)};
            dotProd = dotProd + xValue[${M}] * wValue${M};`;
        return ue;
      }, be = () => {
        if (b === 0) return "";
        if (!f) throw new Error(`packInputAs4 ${f} is not true.`);
        let ue = "";
        if (p === 1) {
          ue += "dotProd = dotProd";
          for (let M = 0; M < b; M++) ue += `
            + ${L.getByOffset(`x_offset + ${M}`)} * ${Y.getByOffset(`w_offset + ${M}`)}`;
          ue += ";";
        } else if (p === 2) {
          if (b !== 2) throw new Error(`Invalid inputChannelsRemainder ${b}.`);
          ue += `
          let xValue = ${L.getByOffset("x_offset")};
          let wValue = ${Y.getByOffset("w_offset")};
          dotProd = dotProd + dot(xValue, wValue);`;
        }
        return ue;
      }, fe = `
            let outputIndices = ${le.offsetToIndices(`global_idx * ${y}`)};
            let batch = ${le.indicesGet("outputIndices", 0)};
            let d1 = ${le.indicesGet("outputIndices", j)};
            let r = ${le.indicesGet("outputIndices", ee)};
            let c = ${le.indicesGet("outputIndices", D)};
            let dyCorner = vec2<i32>(i32(r), i32(c)) - uniforms.pads;
            let dyRCorner = dyCorner.x;
            let dyCCorner = dyCorner.y;
            let groupId = d1 / uniforms.output_channels_per_group;
            let wOutChannel = d1 - groupId * uniforms.output_channels_per_group;
            // Convolve dy(?, ?, d2) with w(:, :, d1, d2) to compute dx(xR, xC, d1).
            // ? = to be determined. : = across all values in that axis.
            var dotProd = ${le.type.value}(0.0);
            var wR: u32 = 0;
            if (uniforms.dilations.x == 1) {
              // Minimum wR >= 0 that satisfies (dyRCorner + wR) % (uniforms.strides.x) == 0
              wR = u32(((dyRCorner + i32(uniforms.strides.x) - 1) / i32(uniforms.strides.x)) * i32(uniforms.strides.x) - dyRCorner);
            }
            for (; wR < uniforms.effective_filter_dims.x; wR = wR + 1) {
              if (wR % uniforms.dilations.x != 0) {
                continue;
              }
              let dyR = (${Z}(dyRCorner) + ${Z}(wR)) / ${Z}(uniforms.strides[0]);
              let wRPerm = uniforms.filter_dims.x - 1 - wR / uniforms.dilations.x;
              if (dyR < 0.0 || dyR >= ${Z}(uniforms.Dy_shape[${ee}]) || fract(dyR) > 0.0 ||
                  wRPerm < 0) {
                continue;
              }
              let idyR: u32 = u32(dyR);
              var wC: u32 = 0;
              if (uniforms.dilations.y == 1) {
                // Minimum wC >= 0 that satisfies (dyCCorner + wC) % (uniforms.strides.y) == 0
                wC = u32(((dyCCorner + i32(uniforms.strides.y) - 1) / i32(uniforms.strides.y)) * i32(uniforms.strides.y) - dyCCorner);
              }
              for (; wC < uniforms.effective_filter_dims.y; wC = wC + 1) {
                if (wC % uniforms.dilations.y != 0) {
                  continue;
                }
                let dyC = (${Z}(dyCCorner) + ${Z}(wC)) / ${Z}(uniforms.strides.y);
                let wCPerm = uniforms.filter_dims.y - 1 - wC / uniforms.dilations.y;
                if (dyC < 0.0 || dyC >= ${Z}(uniforms.Dy_shape[${D}]) ||
                    fract(dyC) > 0.0 || wCPerm < 0) {
                  continue;
                }
                let idyC: u32 = u32(dyC);
                var inputChannel = groupId * uniforms.input_channels_per_group;
                ${f ? `
                var x_offset = ${L.indicesToOffset(`${L.type.indices}(batch, idyR, idyC, inputChannel)`)} / ${p};
                var w_offset = ${Y.indicesToOffset(`${Y.type.indices}(wRPerm, wCPerm, inputChannel, wOutChannel)`)} / ${$};
                  ` : ""}
                for (var d2: u32 = 0; d2 < uniforms.input_channels_per_group_int; d2 = d2 + ${f ? 4 : p}) {
                  ${ne()}
                  inputChannel = inputChannel + ${f ? 4 : p};
                }
                ${be()}
                wC = wC + uniforms.strides.y - 1;
              }
              wR = wR + uniforms.strides[0] - 1;
            }
            let value = dotProd${n ? ` + bias[d1 / ${y}]` : ""};
            ${le.setByOffset("global_idx", "value")};
          `;
      return `
    ${N.registerUniforms(F).declareVariables(...J, le)}
      ${N.mainStart()}
      ${N.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")};
    ${fe}}`;
    };
    return { name: "ConvTranspose2D", shaderCache: { hint: `${e.cacheKey};${p}${$}${y}${f}${b}`, inputDependencies: w }, getRunData: () => ({ dispatchGroup: { x: _[0], y: _[1], z: _[2] }, outputs: [{ dims: r ? r(o) : o, dataType: t[0].dataType }], programUniforms: x }), getShaderSource: U };
  };
});
var Ag;
var Cg;
var Eg;
var nl;
var ol;
var kg;
var il;
var Pg;
var al;
var sl = V(() => {
  "use strict";
  rl();
  At();
  pt();
  Ag = (t, e, r, n, o, i) => (t - 1) * e + r + (n - 1) * o + 1 - i, Cg = (t, e, r, n, o) => {
    let i = Math.floor(t / 2);
    e === "SAME_UPPER" ? (r[n] = i, r[o] = t - i) : e === "SAME_LOWER" && (r[n] = t - i, r[o] = i);
  }, Eg = (t, e, r, n, o, i, u, s, d, c) => {
    let p = t.length - 2, f = c.length === 0;
    d.length < p && d.push(...Array(p - d.length).fill(0));
    let g = t[0], b = e[s ? 3 : 1] * o;
    for (let y = 0, $ = t.length - p - (s ? 1 : 0); y < p; ++y, ++$) {
      let T = t[$], _ = f ? T * u[y] : c[y], w = Ag(T, u[y], i[y], e[$], r[y], _);
      Cg(w, n, i, y, y + p), f && c.push(u[y] * (T - 1) + d[y] + (e[$] - 1) * r[y] + 1 - i[y] - i[y + p]);
    }
    c.splice(0, 0, g), c.splice(s ? 3 : 1, 0, b);
  }, nl = (t, e) => {
    let r = t.kernelShape.slice();
    if (t.kernelShape.length === 0 || t.kernelShape.reduce((f, g) => f * g, 1) === 0) {
      r.length = 0;
      for (let f = 2; f < e[1].dims.length; ++f) r.push(e[1].dims[f]);
    }
    let n = t.format === "NHWC";
    r.splice(0, 0, e[1].dims[0]), r.splice(n ? 3 : 1, 0, e[1].dims[1]);
    let o = t.pads.slice(), i = t.outputShape.slice(), u = t.outputPadding.slice(), s = e[0].dims, d = t.dilations.slice();
    if (d.reduce((f, g) => f + g, 0) === 0) {
      let f = e[0].dims.length - 2;
      d = new Array(f).fill(1);
    }
    let c = t.strides.slice();
    if (c.reduce((f, g) => f + g, 0) === 0) {
      let f = e[0].dims.length - 2;
      c = new Array(f).fill(1);
    }
    Eg(s, r, d, t.autoPad, t.group, o, c, n, u, i);
    let p = Object.assign({}, t);
    return Object.assign(p, { kernelShape: r, pads: o, outputPadding: u, outputShape: i, dilations: d, strides: c }), p;
  }, ol = (t) => {
    let e = mn(t), r = t.format, n = ["NOTSET", "VALID", "SAME_UPPER", "SAME_LOWER"][typeof t.autoPad > "u" ? 0 : t.autoPad], o = t.dilations, i = t.group ?? 1, u = t.kernelShape, s = t.pads, d = t.strides, c = t.wIsConst(), p = t.outputPadding, f = t.outputShape;
    return { autoPad: n, format: r, dilations: o, group: i, kernelShape: u, outputPadding: p, outputShape: f, pads: s, strides: d, wIsConst: c, ...e, cacheKey: `${t.format};${e.activation};` };
  }, kg = (t, e) => {
    if (!t || t.length !== 2 && t.length !== 3) throw new Error("Conv requires 2 or 3 inputs");
    if (t[0].dims.length !== 4 && t[0].dims.length !== 3) throw new Error("currently only support 2-dimensional conv");
    if (t[0].dims.length !== t[1].dims.length) throw new Error("filter does not have same dimension as input");
    let r = t[0].dims[e.format === "NHWC" ? t[0].dims.length - 1 : 1], n = t[1].dims[0];
    if (r !== n) throw new Error("FILTER_IN_CHANNEL should be equal to DATA_CHANNEL");
    let o = t[1].dims[1] * e.group;
    if (t.length === 3 && (t[2].dims.length !== 1 || t[2].dims[0] !== o)) throw new Error("invalid bias");
    let i = t[0].dims.length - 2;
    if (e.dilations.reduce((p, f) => p + f, 0) > 0 && e.dilations.length !== i) throw new Error(`dilations should be ${i}D`);
    if (e.strides.reduce((p, f) => p + f, 0) > 0 && e.strides.length !== i) throw new Error(`strides should be ${i}D`);
    if (e.pads.reduce((p, f) => p + f, 0) > 0 && e.pads.length !== i * 2) throw new Error(`pads should be ${i * 2}D`);
    if (e.outputPadding.length !== i && e.outputPadding.length !== 0) throw new Error(`output_padding should be ${i}D`);
    if (e.kernelShape.reduce((p, f) => p + f, 0) > 0 && e.kernelShape.length !== 0 && e.kernelShape.length !== t[1].dims.length - 2) throw new Error("invalid kernel shape");
    if (e.outputShape.length !== 0 && e.outputShape.length !== t[0].dims.length - 2) throw new Error("invalid output shape");
  }, il = (t, e, r, n) => {
    let o = t.kernelCustomData.wT ?? t.compute(ze(e[1], [2, 3, 0, 1]), { inputs: [1], outputs: [r.wIsConst ? -2 : -1] })[0];
    r.wIsConst && !t.kernelCustomData.wT && (t.kernelCustomData.wT = o);
    let i = [e[0], o];
    e.length === 3 && i.push(e[2]), t.compute(tl(i, r, n), { inputs: i });
  }, Pg = (t, e) => {
    let r = e.format === "NHWC", n = [t.inputs[0].reshape(r ? [t.inputs[0].dims[0], 1, t.inputs[0].dims[1], t.inputs[0].dims[2]] : [t.inputs[0].dims[0], t.inputs[0].dims[1], 1, t.inputs[0].dims[2]]), t.inputs[1].reshape([t.inputs[1].dims[0], t.inputs[1].dims[1], 1, t.inputs[1].dims[2]])];
    t.inputs.length === 3 && n.push(t.inputs[2]);
    let o = e.kernelShape;
    (o.length === 0 || o[0] === 0) && (o = [t.inputs[1].dims[2]]);
    let i = e.dilations;
    (i.length === 0 || i[0] === 0) && (i = [1]);
    let u = e.strides;
    (u.length === 0 || u[0] === 0) && (u = [1]);
    let s = e.pads;
    s.length === 0 && (s = [0, 0]), s = [0, s[0], 0, s[1]], u = [1].concat(u), i = [1].concat(i), o = [1].concat(o);
    let d = e.outputPadding;
    d = [0].concat(d);
    let c = nl({ ...e, pads: s, strides: u, dilations: i, kernelShape: o, outputPadding: d }, n);
    il(t, n, c, (p) => r ? [p[0], p[2], p[3]] : [p[0], p[1], p[3]]);
  }, al = (t, e) => {
    if (kg(t.inputs, e), t.inputs[0].dims.length === 3) Pg(t, e);
    else {
      let r = nl(e, t.inputs);
      il(t, t.inputs, r);
    }
  };
});
var Og;
var ul;
var dl;
var ll = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Og = (t, e, r, n) => {
    let o = k.size(e), i = e.length, u = O("input", t, i), s = R("output", t, i), d = r.dataType === 6 ? r.getInt32Array()[0] : Number(r.getBigInt64Array()[0]), c = k.normalizeAxis(d, i), p = (f) => {
      let g = ` i32(${u.indicesGet("inputIndices", "uniforms.axis")}) `, b = K("uniforms.input_shape", "uniforms.axis", i), y = n.reverse ? g + (n.exclusive ? " + 1" : "") : "0", $ = n.reverse ? b : g + (n.exclusive ? "" : " + 1");
      return `
                ${f.registerUniform("outputSize", "u32").registerUniform("axis", "u32").declareVariables(u, s)}
                ${f.mainStart()}
                  ${f.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}
                  var inputIndices = ${s.offsetToIndices("global_idx")};
                  var sum = ${s.type.value}(0);
                  let first : i32 = ${y};
                  let last : i32 = ${$};
                  for (var i : i32 = first; i < last; i++) {
                    ${u.indicesSet("inputIndices", "uniforms.axis", "u32(i)")};
                    sum = sum + ${u.getByIndices("inputIndices")};
                  }
                  ${s.setByOffset("global_idx", "sum")};
                }`;
    };
    return { name: "CumSum", shaderCache: { hint: n.cacheKey, inputDependencies: ["rank"] }, getRunData: () => ({ outputs: [{ dims: e, dataType: t }], dispatchGroup: { x: Math.ceil(o / 64) }, programUniforms: [{ type: 12, data: o }, { type: 12, data: c }, ...W(e, e)] }), getShaderSource: p };
  }, ul = (t, e) => {
    let r = t.inputs[0].dims, n = t.inputs[0].dataType, o = t.inputs[1];
    t.compute(Og(n, r, o, e), { inputs: [0] });
  }, dl = (t) => {
    let e = t.exclusive === 1, r = t.reverse === 1;
    return Q({ exclusive: e, reverse: r });
  };
});
var Dg;
var Bg;
var zg;
var cl;
var pl;
var ml = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Dg = (t) => {
    if (!t || t.length !== 1) throw new Error("DepthToSpace requires 1 input.");
    if (t[0].dims.length !== 4) throw new Error("DepthToSpace requires 4D input.");
  }, Bg = (t, e, r, n) => {
    let o = [];
    o.push(`fn perm(i: ${n.type.indices}) -> ${r.type.indices} {
    var a: ${r.type.indices};`);
    for (let i = 0; i < e; ++i) o.push(r.indicesSet("a", t[i], `i[${i}]`));
    return o.push("return a;}"), o.join(`
`);
  }, zg = (t, e) => {
    let r, n, o, i, u, s, d = e.format === "NHWC", c = e.blocksize, p = e.mode === "DCR";
    d ? ([r, n, o, i] = t.dims, u = p ? [r, n, o, c, c, i / c ** 2] : [r, n, o, i / c ** 2, c, c], s = p ? [0, 1, 3, 2, 4, 5] : [0, 1, 4, 2, 5, 3]) : ([r, n, o, i] = [t.dims[0], t.dims[2], t.dims[3], t.dims[1]], u = p ? [r, c, c, i / c ** 2, n, o] : [r, i / c ** 2, c, c, n, o], s = p ? [0, 3, 4, 1, 5, 2] : [0, 1, 4, 2, 5, 3]);
    let f = t.reshape(u), g = f.dims.length, b = t.dataType, y = O("a", b, g), $ = R("output", b, g), T = (_) => `
  ${_.registerUniform("output_size", "u32").declareVariables(y, $)}

  ${Bg(s, g, y, $)}

  ${_.mainStart()}
    ${_.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}

    let indices = ${$.offsetToIndices("global_idx")};
    let aIndices = perm(indices);

    ${$.setByOffset("global_idx", y.getByIndices("aIndices"))}
  }`;
    return { name: "DepthToSpace", shaderCache: { hint: `${t.dims};${e.blocksize};${e.mode}`, inputDependencies: ["rank"] }, getRunData: (_) => {
      let w = d ? [r, n * c, o * c, i / c ** 2] : [r, i / c ** 2, n * c, o * c], S = k.size(w), I = f.dims, C = k.sortBasedOnPerm(I, s);
      return { outputs: [{ dims: w, dataType: _[0].dataType }], dispatchGroup: { x: Math.ceil(S / 64) }, programUniforms: [{ type: 12, data: S }, ...W(I, C)] };
    }, getShaderSource: T };
  }, cl = (t, e) => {
    Dg(t.inputs), t.compute(zg(t.inputs[0], e));
  }, pl = (t) => Q({ blocksize: t.blocksize, mode: t.mode, format: t.format });
});
var Ct;
var _n;
var Mo;
var hl;
var Vt;
var Mg;
var Rg;
var Ug;
var gl;
var yl;
var bl;
var Ng;
var Vg;
var fl;
var Lg;
var _l;
var wl;
var vl = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Ct = 256, _n = 512, Mo = 2 * Math.PI, hl = (t) => {
    let e = [], r = t;
    for (let n of [4, 2, 3, 5]) for (; r % n === 0; ) e.push(n), r /= n;
    return r === 1 ? e : void 0;
  }, Vt = (t) => {
    let e = t.toPrecision(9);
    return /[.eE]/.test(e) ? e : `${e}.0`;
  }, Mg = (t, e, r, n, o) => {
    let i = r / t, u = _n - n, s = (c) => `smem[${u}u + base + ${c * e}u]`, d = `  for (var t = local_idx; t < ${i}u; t += ${Ct}u) {
`;
    d += `    let twiddleIndex = t % ${e}u;
    let angleUnit = f32(twiddleIndex);
`, d += `    var leg: array<vec2<f32>, 5>;
`;
    for (let c = 0; c < t; c++) {
      let p = `${n}u + t + ${c * i}u`;
      if (c === 0) d += `    leg[0] = smem[${p}];
`;
      else {
        let f = o * Mo * c / (t * e);
        d += `    { let a = ${Vt(f)} * angleUnit; leg[${c}] = cmul(smem[${p}], vec2<f32>(cos(a), sin(a))); }
`;
      }
    }
    if (d += `    let base = (t / ${e}u) * ${e * t}u + twiddleIndex;
`, t === 2) d += `    ${s(0)} = leg[0] + leg[1];
    ${s(1)} = leg[0] - leg[1];
`;
    else if (t === 4) {
      let c = o < 0 ? "vec2<f32>(oddDiff.y, -oddDiff.x)" : "vec2<f32>(-oddDiff.y, oddDiff.x)";
      d += `    let evenSum = leg[0] + leg[2]; let evenDiff = leg[0] - leg[2];
`, d += `    let oddSum = leg[1] + leg[3]; let oddDiff = leg[1] - leg[3];
`, d += `    let oddRot = ${c};
`, d += `    ${s(0)} = evenSum + oddSum;
    ${s(1)} = evenDiff + oddRot;
`, d += `    ${s(2)} = evenSum - oddSum;
    ${s(3)} = evenDiff - oddRot;
`;
    } else for (let c = 0; c < t; c++) {
      let p = ["leg[0]"];
      for (let f = 1; f < t; f++) {
        let g = o * Mo * (f * c) / t, b = Vt(Math.cos(g)), y = Vt(Math.sin(g));
        p.push(`vec2<f32>(leg[${f}].x*${b} - leg[${f}].y*${y}, leg[${f}].x*${y} + leg[${f}].y*${b})`);
      }
      d += `    ${s(c)} = ${p.join(" + ")};
`;
    }
    return `${d}  }
  workgroupBarrier();
`;
  }, Rg = (t, e, r) => {
    let n = "", o = 1, i = 0;
    for (let u of t) n += Mg(u, o, e, i, r), o *= u, i = _n - i;
    return { code: n, resultOffset: i };
  }, Ug = (t, e, r, n, o) => {
    let i = t.dims, u = i.length, s = i[u - 1], d = i[e], c = r && n ? (d - 1) * 2 : d;
    o !== void 0 && (c = o);
    let p = r && n ? 1 : 2, f = n && !r ? Math.floor(c / 2) + 1 : c, g = i.slice();
    g[e] = f, g[u - 1] = p;
    let b = 1;
    for (let $ = e + 1; $ < u - 1; $++) b *= i[$];
    let y = k.size(i) / s / d;
    return { dataType: t.dataType, outputDims: g, length: c, signalLength: d, inner: b, batch: y, inputComponents: s, outputComponents: p, outputLength: f, inverse: r, onesided: n };
  }, gl = (t, e) => [e, t.length, t.inputComponents, t.outputComponents, t.inverse, t.onesided].join(";"), yl = (t) => [{ type: 12, data: t.batch }, { type: 12, data: t.signalLength }, { type: 12, data: t.inner }, { type: 12, data: t.outputLength }], bl = (t, e, r) => t.registerUniform("batch", "u32").registerUniform("signalLength", "u32").registerUniform("inner", "u32").registerUniform("outputLength", "u32").declareVariables(e, r), Ng = (t) => {
    let { dataType: e, length: r, inputComponents: n, outputComponents: o, inverse: i, onesided: u } = t, s = Ee(e), d = i ? 1 : -1, c = i ? 1 / r : 1, p = hl(r), f = (g) => {
      let b = O("x", e, [1]), y = R("y", e, [1]), $ = (C) => {
        let E = `inBase + (${C}) * uniforms.inner * ${n}u`, B = `f32(${b.getByOffset(E)})`, x = n === 2 ? `f32(${b.getByOffset(`${E} + 1u`)})` : "0.0";
        return `vec2<f32>(${B}, ${x})`;
      }, T;
      if (i && u) {
        let C = Math.floor(r / 2) + 1, E = r % 2 === 0 ? `select(provided, provided - 1u, provided == ${C}u)` : "provided";
        T = `
    let provided = min(uniforms.signalLength, ${C}u);
    for (var i = local_idx; i < ${r}u; i += ${Ct}u) {
      if (i < provided) { smem[i] = ${$("i")}; } else { smem[i] = vec2<f32>(0.0); }
    }
    workgroupBarrier();
    for (var k = local_idx + 1u; k < ${E}; k += ${Ct}u) {
      let h = smem[k];
      smem[${r}u - k] = vec2<f32>(h.x, -h.y);
    }
    workgroupBarrier();`;
      } else T = `
    let loadCount = min(uniforms.signalLength, ${r}u);
    for (var i = local_idx; i < ${r}u; i += ${Ct}u) {
      if (i < loadCount) { smem[i] = ${$("i")}; } else { smem[i] = vec2<f32>(0.0); }
    }
    workgroupBarrier();`;
      let { code: _, resultOffset: w } = Rg(p, r, d), S = c === 1 ? `smem[${w}u + i]` : `smem[${w}u + i] * ${Vt(c)}`, I = o === 2 ? y.setByOffset("off + 1u", `${s}(v.y)`) : "";
      return `
  ${bl(g, b, y)}
  var<workgroup> smem: array<vec2<f32>, ${2 * _n}>;
  fn cmul(a: vec2<f32>, b: vec2<f32>) -> vec2<f32> {
    return vec2<f32>(a.x * b.x - a.y * b.y, a.x * b.y + a.y * b.x);
  }
  ${g.mainStart(Ct)}
    let row = workgroup_index;
    if (row >= uniforms.batch) { return; }
    let outer = row / uniforms.inner;
    let within = row % uniforms.inner;
    let inBase = (outer * uniforms.signalLength * uniforms.inner + within) * ${n}u;
    let outBase = (outer * uniforms.outputLength * uniforms.inner + within) * ${o}u;
    ${T}
${_}    for (var i = local_idx; i < uniforms.outputLength; i += ${Ct}u) {
      let v = ${S};
      let off = outBase + i * uniforms.inner * ${o}u;
      ${y.setByOffset("off", `${s}(v.x)`)}
      ${I}
    }
  }`;
    };
    return { name: "DFT", shaderCache: { hint: gl(t, "fft"), inputDependencies: ["type"] }, getShaderSource: f, getRunData: () => ({ outputs: [{ dims: t.outputDims, dataType: e }], programUniforms: yl(t), dispatchGroup: { x: t.batch } }) };
  }, Vg = (t) => {
    let { dataType: e, length: r, inputComponents: n, outputComponents: o, inverse: i, onesided: u } = t, s = Ee(e), d = i ? 1 : -1, c = i ? 1 / r : 1, p = (f) => {
      let g = O("x", e, [1]), b = R("y", e, [1]), y = (S) => {
        let I = `inBase + (${S}) * uniforms.inner * ${n}u`, C = `f32(${g.getByOffset(I)})`, E = n === 2 ? `f32(${g.getByOffset(`${I} + 1u`)})` : "0.0";
        return `vec2<f32>(${C}, ${E})`;
      }, $ = i && u ? `fn spectrum(inBase: u32, k: u32) -> vec2<f32> {
    let provided = min(uniforms.signalLength, ${Math.floor(r / 2) + 1}u);
    if (k < provided) { return ${y("k")}; }
    let m = ${r}u - k;
    if (m < provided) {
      let h = ${y("m")};
      return vec2<f32>(h.x, -h.y);
    }
    return vec2<f32>(0.0, 0.0);
  }` : `fn spectrum(inBase: u32, n: u32) -> vec2<f32> {
    if (n < uniforms.signalLength) { return ${y("n")}; }
    return vec2<f32>(0.0, 0.0);
  }`, T = `
      let angle = ${Vt(d * Mo)} * f32(knMod) / ${Vt(r)};
      acc += cmul(spectrum(inBase, n), vec2<f32>(cos(angle), sin(angle)));
      knMod += k;
      if (knMod >= ${r}u) { knMod -= ${r}u; }`, _ = o === 2 ? b.setByOffset("off + 1u", `${s}(v.y)`) : "", w = c === 1 ? "acc" : `acc * ${Vt(c)}`;
      return `
  ${bl(f, g, b)}
  fn cmul(a: vec2<f32>, b: vec2<f32>) -> vec2<f32> {
    return vec2<f32>(a.x * b.x - a.y * b.y, a.x * b.y + a.y * b.x);
  }
  ${$}
  ${f.mainStart(Ct)}
    let row = workgroup_index;
    if (row >= uniforms.batch) { return; }
    let outer = row / uniforms.inner;
    let within = row % uniforms.inner;
    let inBase = (outer * uniforms.signalLength * uniforms.inner + within) * ${n}u;
    let outBase = (outer * uniforms.outputLength * uniforms.inner + within) * ${o}u;
    for (var k = local_idx; k < uniforms.outputLength; k += ${Ct}u) {
      var acc = vec2<f32>(0.0, 0.0);
      var knMod = 0u;
      for (var n = 0u; n < ${r}u; n++) {${T}
      }
      let v = ${w};
      let off = outBase + k * uniforms.inner * ${o}u;
      ${b.setByOffset("off", `${s}(v.x)`)}
      ${_}
    }
  }`;
    };
    return { name: "DFT", shaderCache: { hint: gl(t, "direct"), inputDependencies: ["type"] }, getShaderSource: p, getRunData: () => ({ outputs: [{ dims: t.outputDims, dataType: e }], programUniforms: yl(t), dispatchGroup: { x: t.batch } }) };
  }, fl = (t) => {
    if (!t || t.dataType === 0) return;
    if (k.size(t.dims) !== 1) throw new Error("DFT optional scalar inputs must have exactly 1 element.");
    if (t.dataType === 6) return t.getInt32Array()[0];
    let e = Number(t.getBigInt64Array()[0]);
    if (!Number.isSafeInteger(e)) throw new Error("DFT optional scalar inputs are out of JavaScript safe integer range.");
    return e;
  }, Lg = (t) => {
    if (!t || t.length < 1) throw new Error("DFT requires at least 1 input.");
    let e = t[0].dims;
    if (e.length < 2) throw new Error("DFT input must have at least 2 dimensions.");
    let r = e[e.length - 1];
    if (r !== 1 && r !== 2) throw new Error("DFT input's innermost dimension must be 1 (real) or 2 (complex).");
  }, _l = (t, e) => {
    Lg(t.inputs);
    let r = t.inputs[0], n = r.dims.length, o = e.inverse !== 0, i = e.onesided !== 0, u = fl(t.inputs[1]);
    if (u !== void 0 && u <= 0) throw new Error("dft_length must be greater than zero.");
    let s = k.normalizeAxis(fl(t.inputs[2]) ?? e.axis, n);
    if (s === n - 1) throw new Error("DFT axis must refer to a signal dimension, not the innermost (real/imaginary) dimension.");
    if (o && i && r.dims[n - 1] !== 2) throw new Error("Inverse one-sided DFT (IRFFT) requires complex-valued input (innermost dimension 2).");
    let d = Ug(r, s, o, i, u);
    if (d.length <= 0) throw new Error(`Invalid DFT length: ${d.length}`);
    let p = d.length <= _n && hl(d.length) !== void 0 ? Ng(d) : Vg(d);
    t.compute(p, { inputs: [0] });
  }, wl = (t) => Q({ axis: t.axis ?? 1, inverse: t.inverse ?? 0, onesided: t.onesided ?? 0 });
});
var Ro;
var wn;
var $l;
var Wg;
var Gg;
var Uo;
var No;
var xl;
var Hg;
var Sl;
var Tl;
var Il = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Ro = "[a-zA-Z]|\\.\\.\\.", wn = "(" + Ro + ")+", $l = "^" + wn + "$", Wg = "(" + wn + ",)*" + wn, Gg = "^" + Wg + "$", Uo = class {
    constructor(e = -1) {
      this.symbolToIndices = /* @__PURE__ */ new Map(), this.inputIndex = e;
    }
    addSymbol(e, r) {
      let n = this.symbolToIndices.get(e);
      n === void 0 ? n = [r] : n.push(r), this.symbolToIndices.set(e, n);
    }
  }, No = class {
    constructor(e, r) {
      this.equation = r;
      this.hasEllipsis = false, this.symbolToInfo = /* @__PURE__ */ new Map(), this.lhs = new Array(), this.outputDims = [];
      let [n, o] = r.includes("->") ? r.split("->", 2) : [r, ""];
      if (!n.match(RegExp(Gg))) throw new Error("Invalid LHS term");
      if (n.split(",").forEach((s, d) => {
        let c = e[d].dims.slice();
        if (!s.match(RegExp($l))) throw new Error("Invalid LHS term");
        let p = this.processTerm(s, true, c, d);
        this.lhs.push(p);
      }), o === "") o += [...this.symbolToInfo.entries()].filter(([s, d]) => d.count === 1 || s === "...").map(([s]) => s).join("");
      else if (!o.match(RegExp(wn))) throw new Error("Invalid RHS");
      o.match(RegExp(Ro, "g"))?.forEach((s) => {
        if (s === "...") this.outputDims = this.outputDims.concat(this.ellipsisDims);
        else {
          let d = this.symbolToInfo.get(s);
          if (d === void 0) throw new Error("Invalid RHS symbol");
          this.outputDims.push(d.dimValue);
        }
      }), this.rhs = this.processTerm(o, false, this.outputDims);
    }
    addSymbol(e, r, n) {
      let o = this.symbolToInfo.get(e);
      if (o !== void 0) {
        if (o.dimValue !== r && o.count !== 1) throw new Error("Dimension mismatch");
        o.count++, o.inputIndices.push(n);
      } else o = { count: 1, dimValue: r, inputIndices: [n] };
      this.symbolToInfo.set(e, o);
    }
    processTerm(e, r, n, o = -1) {
      let i = n.length, u = false, s = [], d = 0;
      if (!e.match(RegExp($l)) && !r && e !== "") throw new Error("Invalid LHS term");
      let c = e.match(RegExp(Ro, "g")), p = new Uo(o);
      return c?.forEach((f, g) => {
        if (f === "...") {
          if (u) throw new Error("Only one ellipsis is allowed per input term");
          u = true;
          let b = i - c.length + 1;
          if (b < 0) throw new Error("Ellipsis out of bounds");
          if (s = n.slice(d, d + b), this.hasEllipsis) {
            if (this.ellipsisDims.length !== s.length || this.ellipsisDims.toString() !== s.toString()) throw new Error("Ellipsis dimensions mismatch");
          } else if (r) this.hasEllipsis = true, this.ellipsisDims = s;
          else throw new Error("Ellipsis must be specified in the LHS");
          for (let y = 0; y < s.length; y++) {
            let $ = String.fromCharCode(48 + y);
            p.addSymbol($, g + y), this.addSymbol($, n[d++], o);
          }
        } else p.addSymbol(f, g + (this.hasEllipsis ? this.ellipsisDims.length - 1 : 0)), this.addSymbol(f, n[d++], o);
      }), p;
    }
  }, xl = (t) => t + "_max", Hg = (t, e, r, n) => {
    let i = t.map((p) => p.length).map((p, f) => O(`input${f}`, e, p)), u = k.size(n), s = R("output", e, n.length), d = [...r.symbolToInfo.keys()].filter((p) => !r.rhs.symbolToIndices.has(p)), c = (p) => {
      let f = [], g = "var prod = 1.0;", b = "var sum = 0.0;", y = "sum += prod;", $ = [], T = [], _ = [], w = [], S = r.symbolToInfo.size === r.rhs.symbolToIndices.size;
      r.symbolToInfo.forEach((C, E) => {
        if (r.rhs.symbolToIndices.has(E)) {
          let B = r.rhs.symbolToIndices.get(E)?.[0];
          B !== void 0 && r.lhs.forEach((x, U) => {
            if (C.inputIndices.includes(U)) {
              let N = x.symbolToIndices.get(E);
              if (N === void 0) throw new Error("Invalid symbol error");
              N.forEach((F) => {
                f.push(`${i[U].indicesSet(`input${U}Indices`, F, s.indicesGet("outputIndices", B))}`);
              });
            }
          });
        } else r.lhs.forEach((B, x) => {
          if (C.inputIndices.includes(x)) {
            let U = B.symbolToIndices.get(E);
            if (U === void 0) throw new Error("Invalid symbol error");
            U.forEach((N) => {
              $.push(`${i[x].indicesSet(`input${x}Indices`, N, `${E}`)}`);
            }), w.push(`prod *= ${i[x].getByIndices(`input${x}Indices`)};`);
          }
        }), T.push(`for(var ${E}: u32 = 0; ${E} < uniforms.${xl(E)}; ${E}++) {`), _.push("}");
      });
      let I = S ? [...f, `let sum = ${i.map((C, E) => C.getByIndices(`input${E}Indices`)).join(" * ")};`] : [...f, b, ...T, ...$, g, ...w, y, ..._];
      return `
            ${p.registerUniforms(d.map((C) => ({ name: `${xl(C)}`, type: "u32" }))).registerUniform("outputSize", "u32").declareVariables(...i, s)}

            ${p.mainStart()}
            ${p.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}
            var outputIndices = ${s.offsetToIndices("global_idx")};
            ${i.map((C, E) => `var input${E}Indices: ${i[E].type.indices};`).join(`
`)}
            ${I.join(`
`)};
            ${s.setByOffset("global_idx", "sum")};
          }`;
    };
    return { name: "Einsum", shaderCache: { hint: r.equation, inputDependencies: t.map(() => "rank") }, getRunData: () => {
      let p = d.filter((g) => r.symbolToInfo.has(g)).map((g) => ({ type: 12, data: r.symbolToInfo.get(g)?.dimValue || 0 }));
      p.push({ type: 12, data: u });
      let f = t.map((g, b) => [...W(g)]).reduce((g, b) => g.concat(b), p);
      return f.push(...W(n)), { outputs: [{ dims: n, dataType: e }], dispatchGroup: { x: Math.ceil(u / 64) }, programUniforms: f };
    }, getShaderSource: c };
  }, Sl = (t, e) => {
    let r = new No(t.inputs, e.equation), n = r.outputDims, o = t.inputs.map((i, u) => i.dims);
    t.compute(Hg(o, t.inputs[0].dataType, r, n));
  }, Tl = (t) => {
    let e = t.equation.replace(/\s+/g, "");
    return Q({ equation: e });
  };
});
var Fg;
var Al;
var qg;
var Kg;
var Cl;
var El = V(() => {
  "use strict";
  X();
  te();
  oe();
  Fg = (t) => {
    if (!t || t.length !== 2) throw new Error("Expand requires 2 input.");
    let e = t[0].dims, r = Array.from(t[1].getBigInt64Array(), Number), n = r.length < e.length ? 0 : r.length - e.length, o = e.length < r.length ? 0 : e.length - r.length;
    for (; n < r.length && o < e.length; ++n, ++o) if (r[n] !== e[o] && r[n] !== 1 && e[o] !== 1) throw new Error("Expand requires shape to be broadcastable to input");
  }, Al = (t, e) => {
    let r = t.length - e.length, n = [];
    for (let o = 0; o < r; ++o) n.push(t[o]);
    for (let o = 0; o < e.length; ++o) n.push(e[o] === 1 ? t[o + r] : e[o]);
    return n;
  }, qg = (t, e) => t.length > e.length ? Al(t, e) : Al(e, t), Kg = (t) => {
    let e = t[0].dims, r = Array.from(t[1].getBigInt64Array(), Number), n = qg(e, r), o = t[0].dataType, i = o === 9 || k.size(e) === 1, u = o === 9 || e.length > 0 && e[e.length - 1] % 4 === 0 ? 4 : 1, s = i || n.length > 0 && n[n.length - 1] % 4 === 0 ? 4 : 1, d = Math.ceil(k.size(n) / s), c = (f) => {
      let g = O("input", o, e.length, u), b = R("output", o, n.length, s), y;
      if (o === 9) {
        let $ = (T, _, w = "") => `
          let outputIndices${_} = ${b.offsetToIndices(`outputOffset + ${_}u`)};
          let offset${_} = ${g.broadcastedIndicesToOffset(`outputIndices${_}`, b)};
          let index${_} = offset${_} / 4u;
          let component${_} = offset${_} % 4u;
          ${T}[${_}] = ${w}(${g.getByOffset(`index${_}`)}[component${_}]);
        `;
        y = `
        let outputOffset = global_idx * ${s};
        var data = vec4<u32>(0);
        ${$("data", 0, "u32")}
        ${$("data", 1, "u32")}
        ${$("data", 2, "u32")}
        ${$("data", 3, "u32")}
        ${b.setByOffset("global_idx", "data")}
      }`;
      } else y = `
        let outputIndices = ${b.offsetToIndices(`global_idx * ${s}`)};
        let inputOffset = ${g.broadcastedIndicesToOffset("outputIndices", b)};
        let data = ${b.type.value}(${g.getByOffset(`inputOffset / ${u}`)});
        ${b.setByOffset("global_idx", "data")}
      }`;
      return `
    ${f.registerUniform("vec_size", "u32").declareVariables(g, b)}
    ${f.mainStart()}
    ${f.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.vec_size")}
    ${y}`;
    }, p = [{ type: 12, data: d }, ...W(e, n)];
    return { name: "Expand", shaderCache: { hint: `${n.length};${u}${s}`, inputDependencies: ["rank"] }, getShaderSource: c, getRunData: () => ({ outputs: [{ dims: n, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(d / 64) }, programUniforms: p }) };
  }, Cl = (t) => {
    Fg(t.inputs), t.compute(Kg(t.inputs), { inputs: [0] });
  };
});
var jg;
var kl;
var Pl = V(() => {
  "use strict";
  X();
  te();
  oe();
  pn();
  jg = (t) => {
    let e = t[0].dataType, r = k.size(t[0].dims), n = k.size(t[1].dims), o = n % 4 === 0, i = (u) => {
      let s = O("x", e, [1], 4), d = O("bias", e, [1], 4), c = R("y", e, [1], 4), p = [{ name: "output_vec_size", type: "u32" }, { name: "bias_size", type: "u32" }], f = (b) => `
      let bias${b}_offset: u32 = (global_idx * 4 + ${b}) % uniforms.bias_size;
      let bias${b} = ${d.getByOffset(`bias${b}_offset / 4`)}[bias${b}_offset % 4];`, g = o ? `
      let bias = ${d.getByOffset("global_idx % (uniforms.bias_size / 4)")};` : `${f(0)}${f(1)}${f(2)}${f(3)}
      let bias = ${s.type.value}(bias0, bias1, bias2, bias3);`;
      return `${u.registerUniforms(p).declareVariables(s, d, c)}

    ${Co(Ee(e))}

    ${u.mainStart(Ut)}
      ${u.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_vec_size")}

      let x = ${s.getByOffset("global_idx")};
      ${g}
      let x_in = x + bias;
      ${c.setByOffset("global_idx", Eo("x_in"))}
    }`;
    };
    return { name: "FastGeluWithBias", shaderCache: { hint: `${o}`, inputDependencies: ["type", "type"] }, getShaderSource: i, getRunData: (u) => ({ outputs: [{ dims: u[0].dims, dataType: u[0].dataType }], programUniforms: [{ type: 12, data: Math.ceil(r / 4) }, { type: 12, data: n }], dispatchGroup: { x: Math.ceil(r / Ut / 4) } }) };
  }, kl = (t) => {
    t.inputs.length < 2 || k.size(t.inputs[1].dims) === 0 ? bd(t) : t.compute(jg(t.inputs));
  };
});
var Zg;
var Qg;
var Ol;
var Dl;
var Bl = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Zg = (t) => {
    if (!t || t.length !== 2) throw new Error("Gather requires 2 inputs.");
  }, Qg = (t, e) => {
    let r = t[0].dims, n = t[1].dims, o = r.length, i = k.normalizeAxis(e.axis, o), u = r.slice(0);
    u.splice(i, 1, ...n);
    let s = r[i], d = t[0].dataType === 9 ? 4 : 1, c = Math.ceil(k.size(u) / d), p = [{ type: 12, data: c }, { type: 6, data: s }, { type: 12, data: i }, ...W(t[0].dims, t[1].dims, u)], f = (g) => {
      let b = O("data", t[0].dataType, t[0].dims.length, d), y = O("inputIndices", t[1].dataType, t[1].dims.length), $ = R("output", t[0].dataType, u.length, d), T = (w) => {
        let S = n.length, I = `var indicesIndices${w}  = ${y.type.indices}(0);`;
        for (let C = 0; C < S; C++) I += `${S > 1 ? `indicesIndices${w}[${C}]` : `indicesIndices${w}`} = ${u.length > 1 ? `outputIndices${w}[uniforms.axis + ${C}]` : `outputIndices${w}`};`;
        I += `
          var idx${w} = ${y.getByIndices(`indicesIndices${w}`)};
          if (idx${w} < 0) {
            idx${w} = idx${w} + uniforms.axisDimLimit;
          }
          var dataIndices${w} : ${b.type.indices};
        `;
        for (let C = 0, E = 0; C < o; C++) C === i ? (I += `${o > 1 ? `dataIndices${w}[${C}]` : `dataIndices${w}`} = u32(idx${w});`, E += S) : (I += `${o > 1 ? `dataIndices${w}[${C}]` : `dataIndices${w}`} = ${u.length > 1 ? `outputIndices${w}[${E}]` : `outputIndices${w}`};`, E++);
        return I;
      }, _;
      if (t[0].dataType === 9) {
        let w = (S, I, C = "") => `
          let outputIndices${I} = ${$.offsetToIndices(`outputOffset + ${I}u`)};
          ${T(I)};
          let offset${I} = ${b.indicesToOffset(`dataIndices${I}`)};
          let index${I} = offset${I} / 4u;
          let component${I} = offset${I} % 4u;
          ${S}[${I}] = ${C}(${b.getByOffset(`index${I}`)}[component${I}]);
        `;
        _ = `
        let outputOffset = global_idx * ${d};
        var value = vec4<u32>(0);
        ${w("value", 0, "u32")}
        ${w("value", 1, "u32")}
        ${w("value", 2, "u32")}
        ${w("value", 3, "u32")}
        ${$.setByOffset("global_idx", "value")}
      `;
      } else _ = `
      let outputIndices = ${$.offsetToIndices("global_idx")};
      ${T("")};
      let value = ${b.getByIndices("dataIndices")};
      ${$.setByOffset("global_idx", "value")};
      `;
      return `
      ${g.registerUniform("outputSize", "u32").registerUniform("axisDimLimit", "i32").registerUniform("axis", "u32").declareVariables(b, y, $)}
      ${g.mainStart()}
        ${g.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}
        ${_}
      }`;
    };
    return { name: "Gather", shaderCache: { hint: e.cacheKey, inputDependencies: ["rank", "rank"] }, getRunData: () => ({ outputs: [{ dims: u, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(c / 64) }, programUniforms: p }), getShaderSource: f };
  }, Ol = (t) => Q({ axis: t.axis }), Dl = (t, e) => {
    let r = t.inputs;
    Zg(r), t.compute(Qg(t.inputs, e));
  };
});
var Yg;
var zl;
var Ml;
var Rl = V(() => {
  "use strict";
  X();
  te();
  oe();
  Yg = (t, e, r, n, o, i, u, s, d) => {
    let c = [{ type: 12, data: i }, { type: 12, data: n }, { type: 12, data: o }, { type: 12, data: r }, { type: 12, data: u }, { type: 12, data: s }, { type: 12, data: d }], p = [i];
    c.push(...W(e.dims, p));
    let f = (g) => {
      let b = O("indices_data", e.dataType, e.dims.length), y = R("input_slice_offsets_data", 12, 1, 1), $ = [b, y], T = [{ name: "output_size", type: "u32" }, { name: "batch_dims", type: "u32" }, { name: "input_dims", type: "u32", length: o.length }, { name: "sizes_from_slice_dims_data", type: "u32", length: r.length }, { name: "num_slices_per_batch", type: "u32" }, { name: "input_batch_stride", type: "u32" }, { name: "num_slice_dims", type: "u32" }];
      return `
  ${g.registerUniforms(T).declareVariables(...$)}
  ${g.mainStart()}
    ${g.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
    let batch_idx = global_idx / uniforms.num_slices_per_batch;
    let base_offset = batch_idx * uniforms.input_batch_stride;

    let slice_indices_base_offset = global_idx * uniforms.num_slice_dims;
    var relative_slice_offset = 0;
    for (var dim_idx = 0u; dim_idx < uniforms.num_slice_dims; dim_idx ++) {
      var index = i32(indices_data[dim_idx + slice_indices_base_offset].x);
      let input_dim_idx = uniforms.batch_dims + dim_idx;
      if (index < 0) {
        ${o.length === 1 ? "index += i32(uniforms.input_dims);" : "index += i32(uniforms.input_dims[input_dim_idx]);"}
      }
      ${r.length === 1 ? "relative_slice_offset += index * i32(uniforms.sizes_from_slice_dims_data);" : "relative_slice_offset += index * i32(uniforms.sizes_from_slice_dims_data[dim_idx]);"}
    }

    input_slice_offsets_data[global_idx] =  base_offset + u32(relative_slice_offset);
  }`;
    };
    return t.compute({ name: "computeSliceOffsets", shaderCache: { hint: `${o.length}_${r.length}`, inputDependencies: ["rank"] }, getRunData: () => ({ outputs: [{ dims: p, dataType: t.inputs[1].dataType }], dispatchGroup: { x: Math.ceil(i / 64) }, programUniforms: c }), getShaderSource: f }, { inputs: [e], outputs: [-1] })[0];
  }, zl = (t, e) => {
    let r = t.inputs, n = r[0].dims, o = r[0].dataType, i = r[1].dims, u = i[i.length - 1], s = k.sizeToDimension(i, i.length - 1), d = k.sizeFromDimension(n, e.batchDims + u), c = k.sizeToDimension(n, e.batchDims), p = k.sizeFromDimension(n, e.batchDims), f = s / c, g = new Array(u), b = d;
    for (let I = 0; I < u; ++I) g[u - 1 - I] = b, b *= n[e.batchDims + u - 1 - I];
    let y = Yg(t, r[1], g, e.batchDims, n, s, f, p, u), $ = e.batchDims + u;
    if ($ > n.length) throw new Error("last dimension of indices must not be larger than rank of input tensor");
    let T = i.slice(0, -1).concat(n.slice($)), _ = k.size(T), w = [{ type: 12, data: _ }, { type: 12, data: d }, ...W(r[0].dims, y.dims, T)], S = (I) => {
      let C = O("data", r[0].dataType, r[0].dims.length), E = O("slice_offsets", 12, y.dims.length), B = R("output", r[0].dataType, T.length);
      return `
          ${I.registerUniform("output_size", "u32").registerUniform("slice_size", "u32").declareVariables(C, E, B)}
            ${I.mainStart()}
            ${I.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
          let slice_offset = slice_offsets[global_idx / uniforms.slice_size];
          output[global_idx] = data[u32(slice_offset) + global_idx % uniforms.slice_size];
        }`;
    };
    t.compute({ name: "GatherND", shaderCache: { hint: e.cacheKey, inputDependencies: ["rank", "rank"] }, getRunData: () => ({ outputs: [{ dims: T, dataType: o }], dispatchGroup: { x: Math.ceil(_ / 64) }, programUniforms: w }), getShaderSource: S }, { inputs: [r[0], y] });
  }, Ml = (t) => ({ batchDims: t.batch_dims, cacheKey: "" });
});
var Xg;
var Jg;
var Ul;
var Nl;
var Vl = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Xg = (t, e) => {
    if (t.length < 3 || t.length > 4) throw new Error("GatherBlockQuantized requires 3 or 4 inputs.");
    let r = k.normalizeAxis(e.quantizeAxis, t[0].dims.length), n = e.blockSize, o = t[0], i = t[2], u = t.length === 4 ? t[3] : void 0;
    if (i.dims.length !== o.dims.length || !o.dims.map((s, d) => d === r ? Math.ceil(s / n) === i.dims[d] : s === i.dims[d]).reduce((s, d) => s && d, true)) throw new Error("Scales must have the same rank as the input tensor and the dims should match except on gatherAxis.");
    if (u) {
      if (u.dataType !== o.dataType) throw new Error("Zero point must have the same data type as the input tensor.");
      if (u.dims.length !== i.dims.length || !u.dims.map((s, d) => s === i.dims[d]).reduce((s, d) => s && d, true)) throw new Error("Zero point must have the same rank as the input tensor and the dims should match except on quantizeAxis.");
    }
  }, Jg = (t, e) => {
    let r = t[0].dims, n = t[1].dims, o = r.length, i = k.normalizeAxis(e.gatherAxis, o), u = k.normalizeAxis(e.quantizeAxis, o), s = r.slice(0);
    s.splice(i, 1, ...n);
    let d = k.size(s), c = t[2].dataType, f = t[0].dataType === 22, g = [{ type: 12, data: d }, { type: 12, data: u }, { type: 12, data: i }, { type: 12, data: e.blockSize }, ...W(...t.map((y, $) => y.dims), s)], b = (y) => {
      let $ = O("data", t[0].dataType, t[0].dims.length), T = O("inputIndices", t[1].dataType, t[1].dims.length), _ = O("scales", t[2].dataType, t[2].dims.length), w = t.length > 3 ? O("zeroPoint", t[3].dataType, t[3].dims.length) : void 0, S = R("output", c, s.length), I = [$, T, _];
      w && I.push(w);
      let C = [{ name: "output_size", type: "u32" }, { name: "quantize_axis", type: "u32" }, { name: "gather_axis", type: "u32" }, { name: "block_size", type: "u32" }];
      return `
        ${y.registerUniforms(C).declareVariables(...I, S)}
        ${y.mainStart()}
        let output_indices = ${S.offsetToIndices("global_idx")};
        var indices_indices = ${T.type.indices}(0);
        ${n.length > 1 ? `
          for (var i: u32 = 0; i < ${n.length}; i++) {
            let index = ${S.indicesGet("output_indices", "uniforms.gather_axis + i")};
            ${T.indicesSet("indices_indices", "i", "index")};
          }` : `indices_indices = ${S.indicesGet("output_indices", "uniforms.gather_axis")};`};
        var data_indices = ${$.type.indices}(0);
        for (var i: u32 = 0; i < uniforms.gather_axis; i++) {
          let index = ${S.indicesGet("output_indices", "i")};
          ${$.indicesSet("data_indices", "i", "index")};
        }
        var index_from_indices = ${T.getByIndices("indices_indices")};
        if (index_from_indices < 0) {
          index_from_indices += ${r[i]};
        }
        ${$.indicesSet("data_indices", "uniforms.gather_axis", "u32(index_from_indices)")};
        for (var i = uniforms.gather_axis + 1; i < ${s.length}; i++) {
          let index = ${S.indicesGet("output_indices", `i + ${n.length} - 1`)};
          ${$.indicesSet("data_indices", "i", "index")};
        }
        let data_offset = ${$.indicesToOffset("data_indices")};
        let data_index = data_offset % 8;
        // Convert 4-bit packed data to 8-bit packed data.
        let packed_4bit_quantized_data = ${$.getByOffset("data_offset / 8")};
        let packed_8bit_quantized_data = (packed_4bit_quantized_data >> (4 * (data_index % 2))) & 0x0f0f0f0f;
        let quantized_data_vec = ${f ? "unpack4xI8" : "unpack4xU8"}(u32(packed_8bit_quantized_data));
        let quantized_data = quantized_data_vec[data_index / 2];
        var scale_indices = data_indices;
        let quantize_axis_index = ${_.indicesGet("data_indices", "uniforms.quantize_axis")} / uniforms.block_size;
        ${_.indicesSet("scale_indices", "uniforms.quantize_axis", "quantize_axis_index")};
        var scale = ${_.getByIndices("scale_indices")};
        ${w ? `
              let zero_point_indices = scale_indices;
              let zero_point_offset = ${w.indicesToOffset("zero_point_indices")};
              let zero_point_index = zero_point_offset % 8;
              let packed_4bit_zero_points = ${w.getByOffset("zero_point_offset / 8")};
              let packed_8bit_zero_points = (packed_4bit_zero_points >> (4 * (zero_point_index % 2))) & 0x0f0f0f0f;
              let zero_point_vec = ${f ? "unpack4xI8" : "unpack4xU8"}(u32(packed_8bit_zero_points));
              let zero_point = zero_point_vec[zero_point_index / 2];` : "var zero_point = 0"};
        let dequantized_data = ${Ee(c)}(quantized_data - zero_point) * scale;
        ${S.setByOffset("global_idx", "dequantized_data")};
    }`;
    };
    return { name: "GatherBlockQuantized", shaderCache: { hint: `${e.cacheKey};${t.filter((y, $) => $ !== 1).map((y) => y.dims.join("_")).join(";")}`, inputDependencies: Array.from({ length: t.length }, (y, $) => "rank") }, getRunData: () => ({ outputs: [{ dims: s, dataType: c }], dispatchGroup: { x: Math.ceil(d / 64) }, programUniforms: g }), getShaderSource: b };
  }, Ul = (t, e) => {
    let r = t.inputs;
    Xg(r, e), t.compute(Jg(t.inputs, e));
  }, Nl = (t) => Q({ blockSize: t.blockSize, gatherAxis: t.gatherAxis, quantizeAxis: t.quantizeAxis });
});
var ey;
var ty;
var Ll;
var Wl;
var Gl = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  ey = (t) => {
    if (!t || t.length !== 2) throw new Error("GatherElements requires 2 inputs.");
    if (t[0].dims.length < 1) throw new Error("GatherElements requires that the data input be rank >= 1.");
    if (t[0].dims.length !== t[1].dims.length) throw new Error(`GatherElements requires that the data input and
                     indices input tensors be of same rank.`);
  }, ty = (t, e) => {
    let r = t[0].dims, n = t[0].dataType, o = r.length, i = t[1].dims, u = t[1].dataType, s = k.normalizeAxis(e.axis, o), d = r[s], c = i.slice(0), p = k.size(c), f = O("input", n, o), g = O("indicesInput", u, i.length), b = R("output", n, c.length), y = [{ type: 12, data: p }, { type: 6, data: d }, { type: 12, data: s }];
    return y.push(...W(r, i, c)), { name: "GatherElements", shaderCache: { inputDependencies: ["rank", "rank"] }, getRunData: () => ({ outputs: [{ dims: c, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(p / 64) }, programUniforms: y }), getShaderSource: (_) => `
      ${_.registerUniform("outputSize", "u32").registerUniform("axisDimLimit", "i32").registerUniform("axis", "u32").declareVariables(f, g, b)}
      ${_.mainStart()}
      ${_.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}

      let outputIndices = ${b.offsetToIndices("global_idx")};

      var idx = ${g.getByOffset("global_idx")};
      if (idx < 0) {
        idx = idx + uniforms.axisDimLimit;
      }
      var inputIndices = ${f.type.indices}(outputIndices);
      ${f.indicesSet("inputIndices", "uniforms.axis", "u32(idx)")};
      let value = ${f.getByIndices("inputIndices")};

      ${b.setByOffset("global_idx", "value")};
  }` };
  }, Ll = (t) => Q({ axis: t.axis }), Wl = (t, e) => {
    let r = t.inputs;
    ey(r), t.compute(ty(t.inputs, e));
  };
});
var ry;
var ny;
var Hl;
var Fl;
var ql = V(() => {
  "use strict";
  X();
  te();
  oe();
  ry = (t) => {
    if (!t) throw new Error("Input is missing");
    if (t.length < 2 || t.length > 3) throw new Error("Invaid input number.");
    if (t.length === 3 && t[2].dims.length > 2) throw new Error("Invalid input shape of C");
    if (t[0].dataType !== t[1].dataType || t.length === 3 && t[0].dataType !== t[2].dataType) throw new Error("Input types are mismatched");
  }, ny = (t, e) => {
    let r = t[0].dims.slice(), n = t[1].dims.slice(), [o, i, u] = Xr.getShapeOfGemmResult(r, e.transA, n, e.transB, t.length === 3 ? t[2].dims : void 0), s = [o, i];
    if (!s) throw new Error("Can't use gemm on the given tensors");
    let d = 16, c = Math.ceil(i / d), p = Math.ceil(o / d), f = true, g = k.size(s), b = [{ type: 12, data: f ? c : g }, { type: 12, data: o }, { type: 12, data: i }, { type: 12, data: u }, { type: 1, data: e.alpha }, { type: 1, data: e.beta }], y = ["type", "type"];
    t.length === 3 && (b.push(...W(t[2].dims)), y.push("rank")), b.push(...W(s));
    let $ = (_) => {
      let w = "";
      e.transA && e.transB ? w = "value += a[k * uniforms.M + m] * b[n * uniforms.K + k];" : e.transA && !e.transB ? w = "value += a[k * uniforms.M + m] * b[k * uniforms.N + n];" : !e.transA && e.transB ? w = "value += a[m * uniforms.K + k] * b[n * uniforms.K + k];" : !e.transA && !e.transB && (w = "value += a[m * uniforms.K + k] * b[k * uniforms.N + n];");
      let S = e.alpha === 1 ? "" : "value *= uniforms.alpha;", I = O("a", t[0].dataType, t[0].dims), C = O("b", t[1].dataType, t[1].dims), E = I.type.value, B = null, x = [I, C];
      t.length === 3 && (B = O("c", t[2].dataType, t[2].dims.length), x.push(B));
      let U = R("output", t[0].dataType, s.length);
      x.push(U);
      let N = [{ name: "output_size", type: "u32" }, { name: "M", type: "u32" }, { name: "N", type: "u32" }, { name: "K", type: "u32" }, { name: "alpha", type: "f32" }, { name: "beta", type: "f32" }];
      return `
  ${_.registerUniforms(N).declareVariables(...x)}

  ${_.mainStart()}
    ${_.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}

    let m = global_idx / uniforms.N;
    let n = global_idx % uniforms.N;

    var value = ${E}(0);
    for (var k: u32 = 0u; k < uniforms.K; k++) {
      ${w}
    }

    ${S}
    ${B != null ? `let cOffset = ${B.broadcastedIndicesToOffset("vec2(m, n)", U)}; value += ${E}(uniforms.beta) * ${B.getByOffset("cOffset")};` : ""}
    output[global_idx] = value;
  }`;
    }, T = (_) => {
      let w = O("a", t[0].dataType, t[0].dims), S = O("b", t[1].dataType, t[1].dims), I = null, C = [w, S];
      t.length === 3 && (I = O("c", t[2].dataType, t[2].dims.length), C.push(I));
      let E = R("output", t[0].dataType, s.length);
      C.push(E);
      let B = [{ name: "num_tile_n", type: "u32" }, { name: "M", type: "u32" }, { name: "N", type: "u32" }, { name: "K", type: "u32" }, { name: "alpha", type: "f32" }, { name: "beta", type: "f32" }], x = "", U = "";
      e.transA && e.transB ? (U = `
      var col = tile_row_start + local_id.x;
      var row = k_start + local_id.y;
      if (col < uniforms.M && row < uniforms.K) {
        tile_a[local_id.y][local_id.x] = a[row * uniforms.M + col];
      } else {
        tile_a[local_id.y][local_id.x] = ${w.type.value}(0);
      }

      col = k_start + local_id.x;
      row = tile_col_start + local_id.y;
      if (col < uniforms.K && row < uniforms.N) {
        tile_b[local_id.y][local_id.x] = b[row * uniforms.K + col];
      } else {
        tile_b[local_id.y][local_id.x] = ${S.type.value}(0);
      }
      `, x = "value += tile_a[k][local_id.y] * tile_b[local_id.x][k];") : e.transA && !e.transB ? (U = `
      var col = tile_row_start + local_id.x;
      var row = k_start + local_id.y;
      if (col < uniforms.M && row < uniforms.K) {
        tile_a[local_id.y][local_id.x] = a[row * uniforms.M + col];
      } else {
        tile_a[local_id.y][local_id.x] = ${w.type.value}(0);
      }

      col = tile_col_start + local_id.x;
      row = k_start + local_id.y;
      if (col < uniforms.N && row < uniforms.K) {
        tile_b[local_id.y][local_id.x] = b[row * uniforms.N + col];
      } else {
        tile_b[local_id.y][local_id.x] = ${S.type.value}(0);
      }
      `, x = "value += tile_a[k][local_id.y] * tile_b[k][local_id.x];") : !e.transA && e.transB ? (U = `
      var col = k_start + local_id.x;
      var row = tile_row_start + local_id.y;
      if (col < uniforms.K && row < uniforms.M) {
        tile_a[local_id.y][local_id.x] = a[row * uniforms.K + col];
      } else {
        tile_a[local_id.y][local_id.x] = ${w.type.value}(0);
      }

      col = k_start + local_id.x;
      row = tile_col_start + local_id.y;
      if (col < uniforms.K && row < uniforms.N) {
        tile_b[local_id.y][local_id.x] = b[row * uniforms.K + col];
      } else {
        tile_b[local_id.y][local_id.x] = ${S.type.value}(0);
      }
      `, x = "value += tile_a[local_id.y][k] * tile_b[local_id.x][k];") : !e.transA && !e.transB && (U = `
      var col = k_start + local_id.x;
      var row = tile_row_start + local_id.y;
      if (col < uniforms.K && row < uniforms.M) {
        tile_a[local_id.y][local_id.x] = a[row * uniforms.K + col];
      } else {
        tile_a[local_id.y][local_id.x] = ${w.type.value}(0);
      }

      col = tile_col_start + local_id.x;
      row = k_start + local_id.y;
      if (col < uniforms.N && row < uniforms.K) {
        tile_b[local_id.y][local_id.x] = b[row * uniforms.N + col];
      } else {
        tile_b[local_id.y][local_id.x] = ${S.type.value}(0);
      }
      `, x = "value += tile_a[local_id.y][k] * tile_b[k][local_id.x];");
      let N = e.alpha === 1 ? "" : "value *= uniforms.alpha;";
      return `
  ${_.registerUniforms(B).declareVariables(...C)}
  var<workgroup> tile_a: array<array<${w.type.storage}, ${d}>, ${d}>;
  var<workgroup> tile_b: array<array<${S.type.storage}, ${d}>, ${d}>;
  ${_.mainStart([d, d, 1])}
    let tile_col_start = (workgroup_index % uniforms.num_tile_n) * ${d};
    let tile_row_start = (workgroup_index / uniforms.num_tile_n) * ${d};
    let num_tiles = (uniforms.K - 1) / ${d} + 1;
    var k_start = 0u;
    var value = ${E.type.value}(0);
    for (var t: u32 = 0u; t < num_tiles; t++) {
      ${U}
      k_start = k_start + ${d};
      workgroupBarrier();

      for (var k: u32 = 0u; k < ${d}; k++) {
        ${x}
      }
      workgroupBarrier();
    }

    ${N}
    let m = tile_row_start + local_id.y;
    let n = tile_col_start + local_id.x;
    ${I != null ? `let cOffset = ${I.broadcastedIndicesToOffset("vec2(m, n)", E)}; value += ${E.type.value}(uniforms.beta) * ${I.getByOffset("cOffset")};` : ""}
    if (m < uniforms.M && n < uniforms.N) {
      output[m * uniforms.N + n] = value;
    }
  }`;
    };
    return f ? { name: "GemmShared", shaderCache: { hint: `${e.cacheKey}`, inputDependencies: y }, getRunData: () => ({ outputs: [{ dims: s, dataType: t[0].dataType }], dispatchGroup: { x: c * p }, programUniforms: b }), getShaderSource: T } : { name: "Gemm", shaderCache: { hint: `${e.cacheKey}`, inputDependencies: y }, getRunData: () => ({ outputs: [{ dims: s, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(g / 64) }, programUniforms: b }), getShaderSource: $ };
  }, Hl = (t) => {
    let e = t.transA, r = t.transB, n = t.alpha, o = t.beta;
    return { transA: e, transB: r, alpha: n, beta: o, cacheKey: `${t.transA};${t.transB};${t.alpha === 1}` };
  }, Fl = (t, e) => {
    ry(t.inputs), t.compute(ny(t.inputs, e));
  };
});
var mt;
var Et;
var Zt;
var Qt;
var oy;
var iy;
var ay;
var sy;
var uy;
var dy;
var ly;
var cy;
var Kl;
var jl;
var Zl = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  [mt, Et, Zt, Qt] = [0, 1, 2, 3], oy = (t) => {
    if (t[0].dims.length !== 4) throw new Error("only 4-D tensor is supported.");
    if (t[0].dims.length !== t[1].dims.length) throw new Error("input dimensions must be equal to grid dimensions");
    if (t[0].dims.length - 2 !== t[1].dims[t[1].dims.length - 1]) throw new Error(`last dimension of grid must be equal to ${t[0].dims.length - 2}`);
    if (t[0].dims[0] !== t[1].dims[0]) throw new Error("grid batch size must match input batch size");
  }, iy = `
  fn gs_get_cubic_coeffs(x: f32) -> vec4<f32> {
    let cubic_alpha = -0.75f;
    let x_abs = abs(x);
    var coeffs: vec4<f32>;
    coeffs[0] = (((cubic_alpha * (x_abs + 1) - 5 * cubic_alpha) * (x_abs + 1) + 8 * cubic_alpha) * (x_abs + 1) - 4 * cubic_alpha);
    coeffs[1] = (((cubic_alpha + 2) * x_abs - (cubic_alpha + 3)) * x_abs * x_abs + 1);
    coeffs[2] = (((cubic_alpha + 2) * (1 - x_abs) - (cubic_alpha + 3)) * (1 - x_abs) * (1 - x_abs) + 1);
    coeffs[3] = (((cubic_alpha * (2 - x_abs) - 5 * cubic_alpha) * (2 - x_abs) + 8 * cubic_alpha) * (2 - x_abs) - 4 * cubic_alpha);
    return coeffs;
  }
`, ay = (t) => `
  fn gs_bicubic_interpolate(p: mat4x4<${t}>, x: f32, y: f32) -> ${t} {
    var v: vec4<f32>;
    var coeffs = gs_get_cubic_coeffs(x);
    for (var i = 0; i < 4; i++) {
      v[i] = coeffs[0] * p[i][0] + coeffs[1] * p[i][1] + coeffs[2] * p[i][2] + coeffs[3] * p[i][3];
    }
    coeffs = gs_get_cubic_coeffs(y);
    let pixel = ${t}(coeffs[0] * v[0] + coeffs[1] * v[1] + coeffs[2] * v[2] + coeffs[3] * v[3]);
    return pixel;
  }
`, sy = (t) => `
  fn gs_denormalize(n: f32, length: i32) -> f32 {
    ${t.alignCorners === 0 ? `
    // alignCorners: false => [-1, 1] to [-0.5, length - 0.5]
    return ((n + 1.0) * f32(length) - 1.0) / 2.0;
    ` : `
    // alignCorners: true => [-1, 1] to [0, length - 1]
    return (n + 1.0) / 2.0 * (f32(length - 1));
    `}
  }
`, uy = (t) => `
  ${t.paddingMode === "reflection" ? `
      fn gs_reflect(x: i32, x_min: f32, x_max: f32) -> u32 {
        var dx = 0.0;
        var fx = f32(x);
        let range = x_max - x_min;
        if (fx < x_min) {
          dx = x_min - fx;
          let n = u32(dx / range);
          let r = dx - f32(n) * range;
          if (n % 2 == 0) {
            fx = x_min + r;
          } else {
            fx = x_max - r;
          }
        } else if (fx > x_max) {
          dx = fx - x_max;
          let n = u32(dx / range);
          let r = dx - f32(n) * range;
          if (n % 2 == 0) {
            fx = x_max - r;
          } else {
            fx = x_min + r;
          }
        }
        return u32(fx);
      }` : ""}
`, dy = (t, e, r) => `
  fn pixel_at_grid(r: i32, c: i32, H: i32, W: i32, batch: u32, channel: u32, border: vec4<f32>) -> ${e} {
     var pixel = ${e}(0);
     var indices = vec4<u32>(0);
     indices[${mt}] = batch;
     indices[${Et}] = channel;` + (() => {
    switch (r.paddingMode) {
      case "zeros":
        return `
          if (r >= 0 && r < H && c >=0 && c < W) {
            indices[${Zt}] = u32(r);
            indices[${Qt}] = u32(c);
          } else {
            return ${e}(0);
          }
        `;
      case "border":
        return `
          indices[${Zt}] = u32(clamp(r, 0, H - 1));
          indices[${Qt}] = u32(clamp(c, 0, W - 1));
        `;
      case "reflection":
        return `
          indices[${Zt}] = gs_reflect(r, border[1], border[3]);
          indices[${Qt}] = gs_reflect(c, border[0], border[2]);
        `;
      default:
        throw new Error(`padding mode ${r.paddingMode} is not supported`);
    }
  })() + `
    return ${t.getByIndices("indices")};
  }
`, ly = (t, e, r) => (() => {
    switch (r.mode) {
      case "nearest":
        return `
          let result = pixel_at_grid(i32(round(y)), i32(round(x)), H_in, W_in, indices[${mt}], indices[${Et}], border);
        `;
      case "bilinear":
        return `
          let x1 = i32(floor(x));
          let y1 = i32(floor(y));
          let x2 = x1 + 1;
          let y2 = y1 + 1;

          let p11 = pixel_at_grid(y1, x1, H_in, W_in, indices[${mt}], indices[${Et}], border);
          let p12 = pixel_at_grid(y1, x2, H_in, W_in, indices[${mt}], indices[${Et}], border);
          let p21 = pixel_at_grid(y2, x1, H_in, W_in, indices[${mt}], indices[${Et}], border);
          let p22 = pixel_at_grid(y2, x2, H_in, W_in, indices[${mt}], indices[${Et}], border);

          let dx2 = ${e}(f32(x2) - x);
          let dx1 = ${e}(x - f32(x1));
          let dy2 = ${e}(f32(y2) - y);
          let dy1 = ${e}(y - f32(y1));
          let result = dy2 * (dx2 * p11 + dx1 * p12) + dy1 * (dx2 * p21 + dx1 * p22);
        `;
      case "bicubic":
        return `
          let x0 = i32(floor(x)) - 1;
          let y0 = i32(floor(y)) - 1;
          var p: mat4x4<${e}>;
          for (var h = 0; h < 4; h++) {
            for (var w = 0; w < 4; w++) {
              p[h][w] = pixel_at_grid(h + y0, w + x0, H_in, W_in, indices[${mt}], indices[${Et}], border);
            }
          }

          let dx = x - f32(x0 + 1);
          let dy = y - f32(y0 + 1);
          let result = gs_bicubic_interpolate(p, dx, dy);
        `;
      default:
        throw new Error(`mode ${r.mode} is not supported`);
    }
  })() + `${t.setByOffset("global_idx", "result")}`, cy = (t, e) => {
    let r = O("x", t[0].dataType, t[0].dims.length), n = [t[1].dims[0], t[1].dims[1], t[1].dims[2]], o = O("grid", t[1].dataType, n.length, 2), i = [t[0].dims[0], t[0].dims[1], t[1].dims[1], t[1].dims[2]];
    e.format === "NHWC" && (i = [t[0].dims[0], t[1].dims[1], t[1].dims[2], t[0].dims[3]], [mt, Et, Zt, Qt] = [0, 3, 1, 2]);
    let u = R("output", t[0].dataType, i.length), s = r.type.value, d = k.size(i), c = [{ type: 12, data: d }, ...W(t[0].dims, n, i)], p = (f) => `
  ${f.registerUniform("output_size", "u32").declareVariables(r, o, u)}
  ${iy}
  ${ay(s)}
  ${sy(e)}
  ${uy(e)}
  ${dy(r, s, e)}

  ${f.mainStart()}
    ${f.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
      let H_in = i32(uniforms.x_shape[${Zt}]);
      let W_in = i32(uniforms.x_shape[${Qt}]);

      ${e.alignCorners === 0 ? `
      let x_min = -0.5;
      let x_max = f32(W_in) - 0.5;
      let y_min = -0.5;
      let y_max = f32(H_in) - 0.5;
      ` : `
      let x_min = 0.0;
      let x_max = f32(W_in) - 1.0;
      let y_min = 0.0;
      let y_max = f32(H_in) - 1.0;
      `};
      let border = vec4<f32>(x_min, y_min, x_max, y_max);

      let indices = ${u.offsetToIndices("global_idx")};
      var grid_indices = vec3<u32>(indices[${mt}], indices[${Zt}], indices[${Qt}]);
      let nxy = ${o.getByIndices("grid_indices")};
      var x = gs_denormalize(f32(nxy[0]), W_in);
      var y = gs_denormalize(f32(nxy[1]), H_in);

      ${ly(u, s, e)}
  }`;
    return { name: "GridSample", shaderCache: { hint: `${e.cacheKey}`, inputDependencies: ["type", "type"] }, getRunData: (f) => {
      let g = k.size(i);
      return { outputs: [{ dims: i, dataType: f[0].dataType }], dispatchGroup: { x: Math.ceil(g / 64) }, programUniforms: c };
    }, getShaderSource: p };
  }, Kl = (t, e) => {
    oy(t.inputs), t.compute(cy(t.inputs, e));
  }, jl = (t) => Q({ alignCorners: t.align_corners, mode: t.mode, paddingMode: t.padding_mode, format: t.format });
});
var Le;
var fy;
var Yl;
var Ql;
var hy;
var hr;
var Xl;
var Vo = V(() => {
  "use strict";
  X();
  te();
  Ie();
  on();
  ln();
  oe();
  pt();
  Le = (t, e) => t.length > e && t[e].dims.length > 0 ? t[e] : void 0, fy = (t, e) => {
    let r = t[0], n = Le(t, 1), o = Le(t, 2), i = Le(t, 3), u = Le(t, 4), s = Le(t, 5), d = Le(t, 6), c = Le(t, 7);
    if (r.dims.length !== 3 && r.dims.length !== 5) throw new Error("Input query is expected to have 3 or 5 dimensions");
    let p = r.dims[0], f = r.dims[1], g = r.dims.length === 3 ? r.dims[2] : e.numHeads * r.dims[4], b = f, y = 0, $ = 0, T = Math.floor(g / e.numHeads);
    if (d && c && k.size(d.dims) && k.size(c.dims)) {
      if (d.dims.length !== 4) throw new Error('Input "past_key" is expected to have 4 dimensions');
      if (d.dims[0] !== p || d.dims[1] !== e.numHeads || d.dims[3] !== T) throw new Error('Input "past_key" shape (batch_size, num_heads, past_sequence_length, head_size)');
      if (c.dims[0] !== p || c.dims[1] !== e.numHeads || c.dims[3] !== T) throw new Error('Input "past_value" shape (batch_size, num_heads, past_sequence_length, head_size)');
      if (d.dims[2] !== c.dims[2]) throw new Error('Input "past_key" and "past_value" shall have same dim 2 (past_sequence_length)');
      if (c.dims.length !== 4) throw new Error('Input "past_value" is expected to have 4 dimensions');
      y = d.dims[2], $ = d.dims[2];
    } else if (d && k.size(d.dims) || c && k.size(c.dims)) throw new Error('Input "past_key" and "past_value" shall be both present or both absent');
    let _;
    if (n && k.size(n.dims) > 0) {
      if (r.dims.length !== 3) throw new Error('Input "query" is expected to have 3 dimensions when key is given');
      if (n.dims.length < 3 || n.dims.length > 5) throw new Error('Input "key" is expected to have 3, 4, or 5 dimensions');
      if (r.dims[0] !== n.dims[0]) throw new Error('Input "query" and "key" shall have same dim 0 (batch size)');
      if (n.dims.length === 3) {
        if (n.dims[2] !== r.dims[2]) throw new Error('Input "query" and "key" shall have same dim 2 (hidden_size)');
        _ = 2, b = n.dims[1];
      } else if (n.dims.length === 5) {
        if (n.dims[2] !== e.numHeads || n.dims[3] !== 2 || n.dims[4] !== T) throw new Error('Expect "key" shape (batch_size, kv_sequence_length, num_heads, 2, head_size) for packed kv');
        if (o) throw new Error('Expect "value" be none when "key" has packed kv format.');
        _ = 5, b = n.dims[1];
      } else {
        if (n.dims[1] !== e.numHeads || n.dims[3] !== T) throw new Error('Expect "key" shape (batch_size, num_heads, kv_sequence_length, head_size) for past_key');
        _ = 0, b = n.dims[2];
      }
    } else {
      if (r.dims.length !== 5) throw new Error('Input "query" is expected to have 5 dimensions when key is empty');
      if (r.dims[2] !== e.numHeads || r.dims[3] !== 3) throw new Error('Expect "query" shape (batch_size, kv_sequence_length, num_heads, 3, head_size) for packed kv');
      _ = 3;
    }
    if (i && k.size(i.dims) > 0) {
      if (i.dims.length !== 1) throw new Error('Input "bias" is expected to have 1 dimension');
      if (n && n.dims.length === 5 && n.dims[3] === 2) throw new Error("bias is not allowed for packed kv.");
    }
    let w = y + b, S = 0;
    if (u && k.size(u.dims) > 0) {
      S = 8;
      let B = u.dims;
      throw B.length === 1 ? B[0] === p ? S = 1 : B[0] === 3 * p + 2 && (S = 3) : B.length === 2 && B[0] === p && B[1] === w && (S = 5), S === 8 ? new Error('Input "key_padding_mask" shape shall be (batch_size) or (batch_size, total_sequence_length)') : new Error("Mask not supported");
    }
    let I = false, C = g;
    if (o && k.size(o.dims) > 0) {
      if (o.dims.length !== 3 && o.dims.length !== 4) throw new Error('Input "value" is expected to have 3 or 4 dimensions');
      if (r.dims[0] !== o.dims[0]) throw new Error('Input "query" and "value" shall have same dim 0 (batch_size)');
      if (o.dims.length === 3) {
        if (b !== o.dims[1]) throw new Error('Input "key" and "value" shall have the same dim 1 (kv_sequence_length)');
        C = o.dims[2];
      } else {
        if (b !== o.dims[2]) throw new Error('Input "key" and "value" shall have the same dim 2 (kv_sequence_length)');
        C = o.dims[1] * o.dims[3], I = true;
      }
    }
    let E = false;
    if (u && k.size(u.dims) > 0) throw new Error("Key padding mask is not supported");
    if (s && k.size(s.dims) > 0) {
      if (s.dims.length !== 4) throw new Error('Input "attention_bias" is expected to have 4 dimensions');
      if (s.dims[0] !== p || s.dims[1] !== e.numHeads || s.dims[2] !== f || s.dims[3] !== w) throw new Error('Expect "attention_bias" shape (batch_size, num_heads, sequence_length, total_sequence_length)');
    }
    return { batchSize: p, sequenceLength: f, pastSequenceLength: y, kvSequenceLength: b, totalSequenceLength: w, maxSequenceLength: $, inputHiddenSize: 0, hiddenSize: g, vHiddenSize: C, headSize: T, vHeadSize: Math.floor(C / e.numHeads), numHeads: e.numHeads, isUnidirectional: false, pastPresentShareBuffer: false, maskFilterValue: e.maskFilterValue, maskType: S, scale: e.scale, broadcastResPosBias: E, passPastInKv: I, qkvFormat: _ };
  }, Yl = (t) => Q({ ...t }), Ql = Q({ perm: [0, 2, 1, 3] }), hy = (t, e, r, n, o, i, u) => {
    let s = [n, o, i], d = k.size(s), c = [{ type: 12, data: d }, { type: 12, data: u }, { type: 12, data: i }], p = (f) => {
      let g = R("qkv_with_bias", e.dataType, s), b = O("qkv", e.dataType, s), y = O("bias", r.dataType, s), $ = [{ name: "output_size", type: "u32" }, { name: "bias_offset", type: "u32" }, { name: "hidden_size", type: "u32" }];
      return `
  ${f.registerUniforms($).declareVariables(b, y, g)}
  ${f.mainStart()}
    ${f.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
    let bias_offset_idx = (global_idx % uniforms.hidden_size) + uniforms.bias_offset;

    qkv_with_bias[global_idx] = qkv[global_idx] + bias[bias_offset_idx];
  }`;
    };
    return t.compute({ name: "MultiHeadAttentionAddBias", shaderCache: { inputDependencies: ["type", "type"] }, getRunData: () => ({ outputs: [{ dims: s, dataType: e.dataType, gpuDataType: 0 }], dispatchGroup: { x: Math.ceil(d / 64) }, programUniforms: c }), getShaderSource: p }, { inputs: [e, r], outputs: [-1] })[0];
  }, hr = (t, e, r, n, o, i, u, s) => {
    let d = i;
    if (u && k.size(u.dims) > 0) {
      if (n === 1) throw new Error("AddBiasReshape is not implemented. Please export your model with packed QKV or KV");
      return d = hy(t, i, u, e, n, r * o, s), d = d.reshape([e, n, r, o]), r === 1 || n === 1 ? d : t.compute(ze(d, Ql.perm), { inputs: [d], outputs: [-1] })[0];
    } else return i.dims.length === 3 && (d = i.reshape([e, n, r, o])), r === 1 || n === 1 ? d : t.compute(ze(d, Ql.perm), { inputs: [d], outputs: [-1] })[0];
  }, Xl = (t, e) => {
    let r = fy(t.inputs, e), n = t.inputs[0], o = Le(t.inputs, 1), i = Le(t.inputs, 2), u = Le(t.inputs, 3), s = Le(t.inputs, 4), d = Le(t.inputs, 5), c = Le(t.inputs, 6), p = Le(t.inputs, 7);
    if (n.dims.length === 5) throw new Error("Packed QKV is not implemented");
    if (o?.dims.length === 5) throw new Error("Packed KV is not implemented");
    let f = o && i && o.dims.length === 4 && i.dims.length === 4, g = hr(t, r.batchSize, r.numHeads, r.sequenceLength, r.headSize, n, u, 0);
    if (f) return jt(t, g, o, i, s, void 0, c, p, d, r);
    if (!o || !i) throw new Error("key and value must be provided");
    let b = hr(t, r.batchSize, r.numHeads, r.kvSequenceLength, r.headSize, o, u, r.hiddenSize), y = hr(t, r.batchSize, r.numHeads, r.kvSequenceLength, r.vHeadSize, i, u, 2 * r.hiddenSize);
    jt(t, g, b, y, s, void 0, c, p, d, r);
  };
});
var gy;
var yy;
var by;
var _y;
var Lo;
var Jl;
var ec;
var Wo = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  gy = (t) => {
    if (!t || t.length < 1) throw new Error("too few inputs");
  }, yy = (t, e) => {
    let r = [], n = e.numOutputs;
    return t[1].dims[0] > 0 && (t[1].getBigInt64Array().forEach((o) => r.push(Number(o))), n = r.length), Q({ numOutputs: n, axis: e.axis, splitSizes: r });
  }, by = (t) => `
fn calculateOutputIndex(index: u32) -> u32 {
    for (var i: u32 = 0u; i < ${t}u; i += 1u ) {
    if (index < ${K("uniforms.size_in_split_axis", "i", t)}) {
        return i;
    }
    }
    return ${t}u;
}`, _y = (t) => {
    let e = t.length, r = [];
    for (let n = 0; n < e; ++n) {
      let o = t[n].setByIndices("indices", "input[global_idx]");
      e === 1 ? r.push(o) : n === 0 ? r.push(`if (output_number == ${n}u) { ${o} }`) : n === e - 1 ? r.push(`else { ${o} }`) : r.push(`else if (output_number == ${n}) { ${o} }`);
    }
    return `
      fn writeBufferData(output_number: u32, indices: ${t[0].type.indices}, global_idx: u32) {
        ${r.join(`
`)}
      }`;
  }, Lo = (t, e) => {
    let r = t[0].dims, n = k.size(r), o = t[0].dataType, i = k.normalizeAxis(e.axis, r.length), u = new Array(e.numOutputs), s = O("input", o, r.length), d = new Array(e.numOutputs), c = [], p = [], f = 0, g = [{ type: 12, data: n }];
    for (let y = 0; y < e.numOutputs; y++) {
      f += e.splitSizes[y], d[y] = f;
      let $ = r.slice();
      $[i] = e.splitSizes[y], p.push($), u[y] = R(`output${y}`, o, $.length), c.push({ dims: p[y], dataType: t[0].dataType });
    }
    g.push({ type: 12, data: d }, ...W(r, ...p));
    let b = (y) => `
  ${y.registerUniform("input_size", "u32").registerUniform("size_in_split_axis", "u32", d.length).declareVariables(s, ...u)}
  ${by(d.length)}
  ${_y(u)}

  ${y.mainStart()}
    ${y.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.input_size")}

    var indices = ${s.offsetToIndices("global_idx")};
    var index = ${s.indicesGet("indices", i)};
    let output_number = calculateOutputIndex(index);
    if (output_number != 0) {
      index -= ${K("uniforms.size_in_split_axis", "output_number - 1u", d.length)};
      ${s.indicesSet("indices", i, "index")};
    }
    writeBufferData(output_number, indices, global_idx);
  }`;
    return { name: "Split", shaderCache: { hint: e.cacheKey, inputDependencies: ["rank"] }, getShaderSource: b, getRunData: () => ({ outputs: c, dispatchGroup: { x: Math.ceil(n / 64) }, programUniforms: g }) };
  }, Jl = (t, e) => {
    gy(t.inputs);
    let r = t.inputs.length === 1 ? e : yy(t.inputs, e);
    t.compute(Lo(t.inputs, r), { inputs: [0] });
  }, ec = (t) => {
    let e = t.axis, r = t.splitSizes, n = t.numOutputs < 0 ? r.length : t.numOutputs;
    if (n !== r.length) throw new Error("numOutputs and splitSizes length must be equal");
    return Q({ axis: e, numOutputs: n, splitSizes: r });
  };
});
var wy;
var vn;
var tc;
var Go = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  wy = (t, e) => {
    let [r, n, o, i] = t, { numHeads: u, rotaryEmbeddingDim: s } = e;
    if (r.dims.length !== 3 && r.dims.length !== 4) throw new Error(`Input 'x' is expected to have 3 or 4 dimensions, got ${r.dims.length}`);
    if (!k.areEqual(n.dims, []) && !k.areEqual(n.dims, [1]) && n.dims.length !== 2) throw new Error(`Input 'position_ids' is expected to have 0, 1, or 2 dimensions, got ${n.dims.length}`);
    if (o.dims.length !== 2) throw new Error(`Input 'cos_cache' is expected to have 2 dimensions, got ${o.dims.length}`);
    if (i.dims.length !== 2) throw new Error(`Input 'sin_cache' is expected to have 2 dimensions, got ${i.dims.length}`);
    if (!k.areEqual(o.dims, i.dims)) throw new Error("Inputs 'cos_cache' and 'sin_cache' are expected to have the same shape");
    if (s > 0 && u === 0) throw new Error("num_heads must be provided if rotary_embedding_dim is specified");
    let d = r.dims[0], c = r.dims[r.dims.length - 2], p = o.dims[0], f = k.sizeFromDimension(r.dims, 1) / c, g = s === 0 ? o.dims[1] * 2 : f / u;
    if (s > g) throw new Error("rotary_embedding_dim must be less than or equal to head_size");
    if (n.dims.length === 2) {
      if (d !== n.dims[0]) throw new Error(`Input 'position_ids' dimension 0 should be of size batch_size, got ${n.dims[0]}`);
      if (c !== n.dims[1]) throw new Error(`Input 'position_ids' dimension 1 should be of size sequence_length, got ${n.dims[1]}`);
    }
    if (c > p) throw new Error("Updating cos_cache and sin_cache in RotaryEmbedding is not currently supported");
    if (g / 2 !== o.dims[1] && s / 2 !== o.dims[1]) throw new Error(`Input 'cos_cache' dimension 1 should be same as head_size / 2 or rotary_embedding_dim / 2, got ${o.dims[1]}`);
  }, vn = (t, e) => {
    let { interleaved: r, numHeads: n, rotaryEmbeddingDim: o, scale: i } = e, u = t[0].dims[0], s = k.sizeFromDimension(t[0].dims, 1), d = t[0].dims[t[0].dims.length - 2], c = s / d, p = t[2].dims[1], f = o === 0 ? p * 2 : c / n, g = new Array(u, d, c / f, f - p), b = k.computeStrides(g), y = [{ type: 1, data: i }, { type: 12, data: g }, { type: 12, data: b }, ...t[0].dims.length === 3 ? new Array({ type: 12, data: [s, c, f, 1] }) : [], ...t[0].dims.length === 4 ? new Array({ type: 12, data: [s, f, d * f, 1] }) : [], ...W(t[0].dims, t[1].dims, t[2].dims, t[3].dims, t[0].dims)], $ = (T) => {
      let _ = O("input", t[0].dataType, t[0].dims.length), w = O("position_ids", t[1].dataType, t[1].dims.length), S = O("cos_cache", t[2].dataType, t[2].dims.length), I = O("sin_cache", t[3].dataType, t[3].dims.length), C = R("output", t[0].dataType, t[0].dims.length);
      return T.registerUniforms([{ name: "scale", type: "f32" }, { name: "global_shape", type: "u32", length: g.length }, { name: "global_strides", type: "u32", length: b.length }, { name: "input_output_strides", type: "u32", length: b.length }]), `
        ${T.declareVariables(_, w, S, I, C)}

        ${T.mainStart(Ut)}
          let half_rotary_emb_dim = uniforms.${S.name}_shape[1];
          let bsnh = global_idx / uniforms.global_strides % uniforms.global_shape;
          let size = uniforms.global_shape[0] * uniforms.global_strides[0];
          ${T.guardAgainstOutOfBoundsWorkgroupSizes("size")}

          if (bsnh[3] < half_rotary_emb_dim) {
            let position_ids_idx =
                ${w.broadcastedIndicesToOffset("bsnh.xy", R("", w.type.tensor, 2))};
            let position_id =
                u32(${w.getByOffset("position_ids_idx")}) + select(0, bsnh[1], position_ids_idx == 0);
            let i = dot(bsnh, uniforms.input_output_strides) + select(0, bsnh[3], ${r});
            let j = i + select(half_rotary_emb_dim, 1, ${r});
            let re = ${_.getByOffset("i")} * ${S.get("position_id", "bsnh[3]")} -
                ${_.getByOffset("j")} * ${I.get("position_id", "bsnh[3]")};
            ${C.setByOffset("i", "re")}
            let im = ${_.getByOffset("i")} * ${I.get("position_id", "bsnh[3]")} +
                ${_.getByOffset("j")} * ${S.get("position_id", "bsnh[3]")};
            ${C.setByOffset("j", "im")}
          } else {
            let k = dot(bsnh, uniforms.input_output_strides) + half_rotary_emb_dim;
            ${C.setByOffset("k", _.getByOffset("k"))}
          }
        }`;
    };
    return { name: "RotaryEmbedding", shaderCache: { hint: Q({ interleaved: r }).cacheKey, inputDependencies: ["rank", "rank", "rank", "rank"] }, getShaderSource: $, getRunData: () => ({ outputs: [{ dims: t[0].dims, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(k.size(g) / Ut) }, programUniforms: y }) };
  }, tc = (t, e) => {
    wy(t.inputs, e), t.compute(vn(t.inputs, e));
  };
});
var vy;
var $y;
var rc;
var xy;
var nc;
var oc = V(() => {
  "use strict";
  Ie();
  X();
  ln();
  Vo();
  Wo();
  pt();
  Go();
  oe();
  vy = (t, e) => {
    if (e.doRotary && t.length <= 7) throw new Error("cos_cache and sin_cache inputs are required if do_rotary is specified");
    let r = t[0], n = t[1], o = t[2], i = t[3], u = t[4];
    if (e.doRotary !== 0 && t.length <= 7) throw new Error("cos_cast and sin_cache are expected if do_rotary attribute is non-zero");
    if (e.localWindowSize !== -1) throw new Error("Local attention is not supported");
    if (e.softcap !== 0) throw new Error("Softcap is not supported");
    if (e.rotaryInterleaved !== 0) throw new Error("Rotary interleaved is not supported");
    if (e.smoothSoftmax) throw new Error("Smooth softmax is not supported");
    if (r.dims.length !== 3 && r.dims.length !== 5) throw new Error("Input query is expected to have 3 or 5 dimensions");
    let s = false, d = r.dims[0], c = r.dims[1], p = r.dims.length === 3 ? s ? r.dims[2] / 3 : r.dims[2] : e.numHeads * r.dims[4], f = c, g = 0, b = !n || n.dims.length === 0, y = Math.floor(b ? p / (e.numHeads + 2 * e.kvNumHeads) : p / e.numHeads);
    b && (p = y * e.numHeads);
    let $ = i && i.dims.length !== 0, T = u && u.dims.length !== 0;
    if ($ && i.dims.length === 4 && i.dims[0] === d && i.dims[1] !== e.kvNumHeads && i.dims[2] === e.kvNumHeads && i.dims[3] === y) throw new Error("BSNH pastKey/pastValue is not supported");
    if ($ && T) {
      if (i.dims.length !== 4) throw new Error('Input "past_key" is expected to have 4 dimensions');
      if (u.dims.length !== 4) throw new Error('Input "past_value" is expected to have 4 dimensions');
      g = i.dims[2];
    } else if ($ || T) throw new Error('Input "past_key" and "past_value" shall be both present or both absent');
    let w = 1;
    if (n && n.dims.length > 0) {
      if (r.dims.length !== 3) throw new Error('Input "query" is expected to have 3 dimensions when key is given');
      if (n.dims.length < 3 || n.dims.length > 5) throw new Error('Input "key" is expected to have 3, 4, or 5 dimensions');
      if (r.dims[0] !== n.dims[0]) throw new Error('Input "query" and "key" shall have same dim 0 (batch size)');
      if (n.dims.length === 3) {
        if (r.dims[2] % n.dims[2] !== 0) throw new Error('Dimension 2 of "query" should be a multiple of "key"');
        f = n.dims[1];
      } else if (n.dims.length === 5) {
        if (n.dims[2] !== e.numHeads || n.dims[3] !== 2 || n.dims[4] !== y) throw new Error('Expect "key" shape (batch_size, kv_sequence_length, num_heads, 2, head_size) for packed kv');
        if (o) throw new Error('Expect "value" be none when "key" has packed kv format.');
        f = n.dims[1];
      } else {
        if (n.dims[1] !== e.numHeads || n.dims[3] !== y) throw new Error('Expect "key" shape (batch_size, num_heads, kv_sequence_length, head_size) for past_key');
        f = n.dims[2];
      }
    } else {
      if (r.dims.length !== 3 && r.dims.length !== 5) throw new Error('Input "query" is expected to have 3 or 5 dimensions when key is empty');
      if (r.dims.length === 5 && (r.dims[2] !== e.numHeads || r.dims[3] !== 3)) throw new Error('Expect "query" shape (batch_size, kv_sequence_length, num_heads, 3, head_size) for packed kv');
      w = 3;
    }
    let S = 0, I = false, C = e.kvNumHeads ? y * e.kvNumHeads : p;
    if (o && o.dims.length > 0) {
      if (o.dims.length !== 3 && o.dims.length !== 4) throw new Error('Input "value" is expected to have 3 or 4 dimensions');
      if (r.dims[0] !== o.dims[0]) throw new Error('Input "query" and "value" shall have same dim 0 (batch_size)');
      if (o.dims.length === 3) {
        if (f !== o.dims[1]) throw new Error('Input "key" and "value" shall have the same dim 1 (kv_sequence_length)');
        C = o.dims[2];
      } else {
        if (f !== o.dims[2]) throw new Error('Input "past_key" and "past_value" shall have the same dim 2 (kv_sequence_length)');
        C = o.dims[1] * o.dims[3], I = true;
      }
    }
    let E = t.length > 4 ? t[5] : void 0;
    if (E) {
      if (E.dims.length === 0) throw new Error("seqlens_k must be at least 1D, got scalar.");
      let N = E.dims.reduce((F, Z) => F * Z, 1);
      if (N !== d) throw new Error(`seqlens_k must have batch_size (${d}) elements, got ${N}.`);
      for (let F = 0; F < E.dims.length; F++) if (E.dims[F] !== 1 && E.dims[F] !== d) throw new Error(`seqlens_k has unexpected shape. Each dimension must be 1 or batch_size (${d}), got dims[${F}] = ${E.dims[F]}.`);
    }
    return { batchSize: d, sequenceLength: c, pastSequenceLength: g, kvSequenceLength: f, totalSequenceLength: -1, maxSequenceLength: -1, inputHiddenSize: 0, hiddenSize: p, vHiddenSize: C, headSize: y, vHeadSize: Math.floor(C / e.kvNumHeads), numHeads: e.numHeads, kvNumHeads: e.kvNumHeads, nReps: e.numHeads / e.kvNumHeads, pastPresentShareBuffer: false, maskType: S, scale: e.scale, broadcastResPosBias: false, passPastInKv: I, qkvFormat: w };
  }, $y = Q({ perm: [0, 2, 1, 3] }), rc = (t, e, r) => {
    let n = e, o = r.kvNumHeads;
    return e.dims.length === 3 && r.kvSequenceLength !== 0 && (n = e.reshape([r.batchSize, r.kvSequenceLength, o, r.headSize]), n = t.compute(ze(n, $y.perm), { inputs: [n], outputs: [-1] })[0]), n;
  }, xy = (t, e, r, n) => {
    let o = 7, i = ["type", "type"], u = [t * e], s = t * e, d = [{ type: 12, data: s }, { type: 12, data: e }, { type: 12, data: t }], c = (p) => {
      let f = O("seq_lens", r.dataType, r.dims), g = O("total_seq_lens", n.dataType, n.dims), b = R("pos_ids", o, u), y = [{ name: "output_size", type: "u32" }, { name: "sequence_length", type: "u32" }, { name: "batch_size", type: "u32" }];
      return `
  ${p.registerUniforms(y).declareVariables(f, g, b)}
  ${p.mainStart()}
    ${p.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
    let total_sequence_length = u32(${g.getByOffset("0")});
    let is_subsequent_prompt = uniforms.sequence_length > 1 && uniforms.sequence_length != total_sequence_length;
    let is_first_prompt = !is_subsequent_prompt && uniforms.sequence_length == total_sequence_length;
    let batch_idx = global_idx / uniforms.sequence_length;
    let sequence_idx = i32(global_idx % uniforms.sequence_length);
    var pos_id: i32 = 0;
    let seqlen = ${f.getByOffset("batch_idx")};
    let total_seqlen = seqlen + 1;
    if (is_first_prompt) {
      if (sequence_idx < total_seqlen) {
        pos_id = sequence_idx;
      } else {
        pos_id = 1;
      }
      ${b.setByOffset("global_idx", "pos_id")}
    } else if (is_subsequent_prompt) {
      let past_seqlen = total_seqlen - i32(uniforms.sequence_length);
      if (past_seqlen + sequence_idx < total_seqlen) {
        pos_id = past_seqlen + sequence_idx;
      } else {
        pos_id = 1;
      }
      ${b.setByOffset("global_idx", "pos_id")}
    } else if (global_idx < uniforms.batch_size) {
      ${b.setByOffset("global_idx", "seqlen")}
    };
  }
  `;
    };
    return { name: "GeneratePositionIds", shaderCache: { hint: `${t};${e}`, inputDependencies: i }, getRunData: () => ({ outputs: [{ dims: u, dataType: o }], dispatchGroup: { x: Math.ceil(s / 64) }, programUniforms: d }), getShaderSource: c };
  }, nc = (t, e) => {
    if (t.inputs.length > 14 && t.inputs[14] || t.inputs.length > 15 && t.inputs[15]) throw new Error("GroupQueryAttention (JSEP): q_norm_weight / k_norm_weight inputs are not supported. The per-head Q/K RMS normalization prologue is implemented only on the CUDA and native WebGPU EPs.");
    let r = vy(t.inputs, e);
    if (t.inputs[0].dims.length === 5) throw new Error("Packed QKV is not implemented");
    if (t.inputs[1]?.dims.length === 5) throw new Error("Packed KV is not implemented");
    let n = t.inputs[0], o = t.inputs[1] && t.inputs[1].dims.length > 0 ? t.inputs[1] : void 0, i = t.inputs[2] && t.inputs[2].dims.length > 0 ? t.inputs[2] : void 0, u = t.inputs[3] && t.inputs[3].dims.length !== 0 ? t.inputs[3] : void 0, s = t.inputs[4] && t.inputs[4].dims.length !== 0 ? t.inputs[4] : void 0, d = t.inputs.length > 4 ? t.inputs[5] : void 0, c = t.inputs.length > 5 ? t.inputs[6] : void 0, p = r.kvNumHeads ? r.kvNumHeads : r.numHeads, f = Q({ axis: 2, numOutputs: 3, splitSizes: [r.numHeads * r.headSize, p * r.headSize, p * r.headSize] }), [g, b, y] = !o && !i ? t.compute(Lo([n], f), { inputs: [n], outputs: [-1, -1, -1] }) : [n, o, i], $, T;
    if (e.doRotary) {
      let I = t.compute(xy(r.batchSize, r.sequenceLength, d, c), { inputs: [d, c], outputs: [-1] })[0], C = t.inputs[7], E = t.inputs[8], B = Q({ interleaved: e.rotaryInterleaved !== 0, numHeads: r.numHeads, rotaryEmbeddingDim: 0, scale: e.scale }), x = [g, I, C, E], U = [-1];
      $ = t.compute(vn(x, B), { inputs: x, outputs: U })[0], x.splice(0, 1, b);
      let N = Q({ interleaved: e.rotaryInterleaved !== 0, numHeads: r.kvNumHeads, rotaryEmbeddingDim: 0, scale: e.scale });
      T = t.compute(vn(x, N), { inputs: x, outputs: U })[0];
    }
    let _ = hr(t, r.batchSize, r.numHeads, r.sequenceLength, r.headSize, e.doRotary ? $ : g, void 0, 0), w = rc(t, e.doRotary ? T : b, r), S = rc(t, y, r);
    jt(t, _, w, S, void 0, void 0, u, s, void 0, r, d, c);
  };
});
var ic;
var Sy;
var Ty;
var ac;
var sc = V(() => {
  "use strict";
  X();
  te();
  pt();
  oe();
  ic = (t, e, r, n, o, i, u, s) => {
    let d = _e(i), c = d === 1 ? "f32" : `vec${d}f`, p = d === 1 ? "vec2f" : `mat2x${d}f`, f = o * u, g = 64;
    f === 1 && (g = 256);
    let b = [o, u, i / d], y = [o, u, 2], $ = ["rank", "type", "type"], T = [];
    T.push(...W(b, y));
    let _ = (w) => {
      let S = O("x", e.dataType, 3, d), I = O("scale", r.dataType, r.dims), C = O("bias", n.dataType, n.dims), E = R("output", 1, 3, 2), B = [S, I, C, E];
      return `
  var<workgroup> workgroup_shared : array<${p}, ${g}>;
  const workgroup_size = ${g}u;
  ${w.declareVariables(...B)}
  ${w.mainStart(g)}
    let batch = workgroup_index / uniforms.x_shape[1];
    let channel = workgroup_index % uniforms.x_shape[1];
    let hight = uniforms.x_shape[2];
    // initialize workgroup memory
    var sum = ${c}(0);
    var squared_sum = ${c}(0);
    for (var h = local_idx; h < hight; h += workgroup_size) {
      let value = ${c}(${S.get("batch", "channel", "h")});
      sum += value;
      squared_sum += value * value;
    }
    workgroup_shared[local_idx] = ${p}(sum, squared_sum);
    workgroupBarrier();

    for (var currSize = workgroup_size >> 1;  currSize > 0; currSize = currSize >> 1) {
      if (local_idx < currSize) {
        workgroup_shared[local_idx] = workgroup_shared[local_idx] + workgroup_shared[local_idx + currSize];
      }
      workgroupBarrier();
    }
    if (local_idx == 0) {
      let sum_final = ${Ze("workgroup_shared[0][0]", d)} / f32(hight * ${d});
      let squared_sum_final = ${Ze("workgroup_shared[0][1]", d)} / f32(hight * ${d});

      let inv_std_dev = inverseSqrt(squared_sum_final - sum_final * sum_final + f32(${s}));
      let channel_scale = inv_std_dev * f32(scale[channel]);
      let channel_shift = f32(bias[channel]) - sum_final * channel_scale;
      output[workgroup_index] = vec2f(channel_scale, channel_shift);
    }
  }`;
    };
    return t.compute({ name: "InstanceNormComputeChannelScaleShift", shaderCache: { hint: `${d};${s};${g}`, inputDependencies: $ }, getRunData: () => ({ outputs: [{ dims: y, dataType: 1 }], dispatchGroup: { x: f }, programUniforms: T }), getShaderSource: _ }, { inputs: [e, r, n], outputs: [-1] })[0];
  }, Sy = (t, e, r) => {
    let n = e[0].dims, o = n, i = 2, u = n[0], s = n[1], d = k.sizeFromDimension(n, i), c = _e(d), p = k.size(o) / c, f = ic(t, e[0], e[1], e[2], u, d, s, r.epsilon), g = [u, s, d / c], b = [u, s], y = ["type", "none"], $ = (T) => {
      let _ = O("x", e[0].dataType, g.length, c), w = O("scale_shift", 1, b.length, 2), S = R("output", e[0].dataType, g.length, c), I = [_, w, S];
      return `
  ${T.registerUniform("output_size", "u32").declareVariables(...I)}
  ${T.mainStart()}
  ${T.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
      let outputIndices = ${S.offsetToIndices("global_idx")};
      let batch = outputIndices[0];
      let channel = outputIndices[1];
      let scale_shift = ${w.getByIndices("vec2<u32>(batch, channel)")};
      let value = ${_.getByOffset("global_idx")} * ${S.type.value}(scale_shift.x) + ${S.type.value}(scale_shift.y);
      ${S.setByOffset("global_idx", "value")};
  }`;
    };
    t.compute({ name: "InstanceNormalization", shaderCache: { hint: `${c}`, inputDependencies: y }, getRunData: () => ({ outputs: [{ dims: o, dataType: e[0].dataType }], dispatchGroup: { x: Math.ceil(p / 64) }, programUniforms: [{ type: 12, data: p }, ...W(g, b, g)] }), getShaderSource: $ }, { inputs: [e[0], f] });
  }, Ty = (t, e, r) => {
    let n = e[0].dims, o = n, i = n[0], u = n[n.length - 1], s = k.sizeFromDimension(n, 1) / u, d = _e(u), c = k.size(o) / d, p = [{ type: 12, data: s }, { type: 12, data: Math.floor(u / d) }], f = ["type", "type"], g = false, b = [0, n.length - 1];
    for (let _ = 0; _ < n.length - 2; _++) g = g || n[_ + 1] !== 1, b.push(_ + 1);
    g = g && n[n.length - 1] !== 1;
    let y = g ? t.compute(ze(t.inputs[0], b), { inputs: [t.inputs[0]], outputs: [-1] })[0] : t.inputs[0].reshape(Array.from({ length: n.length }, (_, w) => n[b[w]])), $ = ic(t, y, e[1], e[2], i, s, u, r.epsilon), T = (_) => {
      let w = $e(e[0].dataType), S = d === 1 ? "vec2f" : `mat${d}x2f`, I = (B) => {
        let x = B === 0 ? "x" : "y", U = d === 1 ? "f32" : `vec${d}f`;
        switch (d) {
          case 1:
            return `${w}(${U}(scale.${x}))`;
          case 2:
            return `vec2<${w}>(${U}(scale[0].${x}, scale[1].${x}))`;
          case 4:
            return `vec4<${w}>(${U}(scale[0].${x}, scale[1].${x}, scale[2].${x}, scale[3].${x}))`;
          default:
            throw new Error(`Not supported compoents ${d}`);
        }
      }, C = O("input", e[0].dataType, e[0].dims, d), E = R("output", e[0].dataType, o, d);
      return `
  @group(0) @binding(0) var<storage, read> input : array<${C.type.storage}>;
  @group(0) @binding(1) var<storage, read> scale_input : array<${S}>;
  @group(0) @binding(2) var<storage, read_write> output : array<${E.type.storage}>;
  struct Uniforms {H: u32, C : u32};
  @group(0) @binding(3) var<uniform> uniforms: Uniforms;

  ${_.mainStart()}
    let current_image_number = global_idx / (uniforms.C * uniforms.H);
    let current_channel_number = global_idx % uniforms.C;

    let scale_offset = current_image_number * uniforms.C + current_channel_number;
    let scale = scale_input[scale_offset];
    output[global_idx] = fma(input[global_idx], ${I(0)}, ${I(1)});
  }`;
    };
    t.compute({ name: "InstanceNormalizationNHWC", shaderCache: { hint: `${d}`, inputDependencies: f }, getRunData: () => ({ outputs: [{ dims: o, dataType: e[0].dataType }], dispatchGroup: { x: Math.ceil(c / 64) }, programUniforms: p }), getShaderSource: T }, { inputs: [e[0], $] });
  }, ac = (t, e) => {
    e.format === "NHWC" ? Ty(t, t.inputs, e) : Sy(t, t.inputs, e);
  };
});
var Iy;
var Ay;
var uc;
var dc = V(() => {
  "use strict";
  X();
  te();
  oe();
  Iy = (t) => {
    if (!t || t.length < 2) throw new Error("layerNorm requires at least 2 inputs.");
  }, Ay = (t, e, r) => {
    let n = e.simplified, o = t[0].dims, i = t[1], u = !n && t[2], s = o, d = k.normalizeAxis(e.axis, o.length), c = k.sizeToDimension(o, d), p = k.sizeFromDimension(o, d), f = k.size(i.dims), g = u ? k.size(u.dims) : 0;
    if (f !== p || u && g !== p) throw new Error(`Size of X.shape()[axis:] == ${p}.
       Size of scale and bias (if provided) must match this.
       Got scale size of ${f} and bias size of ${g}`);
    let b = [];
    for (let C = 0; C < o.length; ++C) C < d ? b.push(o[C]) : b.push(1);
    let y = _e(p), $ = ["type", "type"], T = [{ type: 12, data: c }, { type: 1, data: p }, { type: 12, data: Math.floor(p / y) }, { type: 1, data: e.epsilon }];
    u && $.push("type");
    let _ = r > 1, w = r > 2, S = (C) => {
      let E = $e(t[0].dataType), B = [O("x", t[0].dataType, t[0].dims, y), O("scale", i.dataType, i.dims, y)];
      u && B.push(O("bias", u.dataType, u.dims, y)), B.push(R("output", t[0].dataType, s, y)), _ && B.push(R("mean_data_output", 1, b)), w && B.push(R("inv_std_output", 1, b));
      let x = [{ name: "norm_count", type: "u32" }, { name: "norm_size", type: "f32" }, { name: "norm_size_vectorized", type: "u32" }, { name: "epsilon", type: "f32" }];
      return `
  ${C.registerUniforms(x).declareVariables(...B)}
  ${C.mainStart()}
    ${C.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.norm_count")}
    let offset = global_idx * uniforms.norm_size_vectorized;
    var mean_vector = ${So("f32", y)};
    var mean_square_vector = ${So("f32", y)};

    for (var h: u32 = 0u; h < uniforms.norm_size_vectorized; h++) {
      let value = ${Nt(E, y, "x[h + offset]")};
      mean_vector += value;
      mean_square_vector += value * value;
    }
    let mean = ${Ze("mean_vector", y)} / uniforms.norm_size;
    let inv_std_dev = inverseSqrt(${Ze("mean_square_vector", y)} / uniforms.norm_size ${n ? "" : "- mean * mean"} + uniforms.epsilon);

    for (var j: u32 = 0; j < uniforms.norm_size_vectorized; j++) {
      let f32input = ${Nt(E, y, "x[j + offset]")};
      let f32scale = ${Nt(E, y, "scale[j]")};
      output[j + offset] = ${B[0].type.value}((f32input ${n ? "" : "- mean"}) * inv_std_dev * f32scale
        ${u ? `+ ${Nt(E, y, "bias[j]")}` : ""}
      );
    }

    ${_ ? "mean_data_output[global_idx] = mean" : ""};
    ${w ? "inv_std_output[global_idx] = inv_std_dev" : ""};
  }`;
    }, I = [{ dims: s, dataType: t[0].dataType }];
    return _ && I.push({ dims: b, dataType: 1 }), w && I.push({ dims: b, dataType: 1 }), { name: "LayerNormalization", shaderCache: { hint: `${y};${r};${n}`, inputDependencies: $ }, getRunData: () => ({ outputs: I, dispatchGroup: { x: Math.ceil(c / 64) }, programUniforms: T }), getShaderSource: S };
  }, uc = (t, e) => {
    Iy(t.inputs), t.compute(Ay(t.inputs, e, t.outputCount));
  };
});
var Cy;
var lc;
var cc = V(() => {
  "use strict";
  te();
  gn();
  yn();
  Cy = (t) => {
    if (!t || t.length !== 2) throw new Error("MatMul requires 2 inputs.");
    if (t[0].dims[t[0].dims.length - 1] !== t[1].dims[t[1].dims.length - 2]) throw new Error("shared dimension does not match.");
  }, lc = (t) => {
    Cy(t.inputs);
    let e = ot.calcShape(t.inputs[0].dims, t.inputs[1].dims, true);
    if (!e) throw new Error("Can't use matmul on the given tensors");
    let r = e[e.length - 1], n = t.inputs[0].dims[t.inputs[0].dims.length - 1];
    if (r < 8 && n < 8) t.compute(hn(t.inputs, { activation: "" }, e));
    else {
      let o = e[e.length - 2], i = k.size(t.inputs[0].dims.slice(0, -2)), u = k.size(t.inputs[1].dims.slice(0, -2));
      if (i !== 1 && o === 1 && u === 1) {
        let s = t.inputs[0].reshape([1, i, n]), d = t.inputs[1].reshape([1, n, r]), c = [1, i, r], p = [s, d];
        t.compute(fr(p, { activation: "" }, e, c), { inputs: p });
      } else t.compute(fr(t.inputs, { activation: "" }, e));
    }
  };
});
var Ey;
var ky;
var Py;
var pc;
var mc;
var fc = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Ey = (t, e) => {
    if (t.length < 3 || t.length > 4) throw new Error("MatMulNBits requires 3 or 4 inputs");
    let r = t[0], n = r.dims.length;
    if (r.dims[n - 1] !== e.k) throw new Error("The last dim of input shape does not match the k value");
    let o = Math.floor((e.k + e.blockSize - 1) / e.blockSize), i = e.blockSize / 8 * e.bits, u = t[1];
    if (!k.areEqual(u.dims, [e.n, o, i])) throw new Error("The second inputs must be 3D tensor with shape N X nBlocksPerCol X blobSize");
    let d = t[2].dims;
    if (k.size(d) !== e.n * o) throw new Error("scales input size error.");
    if (t.length === 4) {
      let p = t[3].dims, f = e.n * (e.bits === 8 ? o : Math.floor((o * e.bits + 7) / 8));
      if (k.size(p) !== f) throw new Error("zeroPoints input size error.");
    }
  }, ky = (t, e) => {
    let r = t[0].dims, n = r.length, o = r[n - 2], i = e.k, u = e.n, s = r.slice(0, n - 2), d = k.size(s), p = t[1].dims[2] / 4, f = t[0].dataType, g = _e(e.k), b = _e(p), y = _e(u), $ = s.concat([o, u]), T = o > 1 && u / y % 2 === 0 ? 2 : 1, _ = k.size($) / y / T, w = 64, S = [], I = [d, o, i / g], C = k.convertShape(t[1].dims).slice();
    C.splice(-1, 1, p / b), S.push(...W(I)), S.push(...W(C)), S.push(...W(t[2].dims)), t.length === 4 && S.push(...W(k.convertShape(t[3].dims)));
    let E = [d, o, u / y];
    S.push(...W(E));
    let B = (x) => {
      let U = I.length, N = O("a", t[0].dataType, U, g), F = O("b", 12, C.length, b), Z = O("scales", t[2].dataType, t[2].dims.length), ee = [N, F, Z], D = t.length === 4 ? O("zero_points", 12, t[3].dims.length) : void 0;
      D && ee.push(D);
      let j = E.length, Y = R("output", t[0].dataType, j, y), L = $e(t[0].dataType), J = (() => {
        switch (g) {
          case 1:
            return `array<${L}, 8>`;
          case 2:
            return `mat4x2<${L}>`;
          case 4:
            return `mat2x4<${L}>`;
          default:
            throw new Error(`${g}-component is not supported.`);
        }
      })(), le = Math.floor(32 / e.bits), ne = Math.floor(le / 8), be = () => {
        let M = "";
        for (let G = 0; G < ne; G++) {
          let he = G * e.bits * 4, Ne = he + e.bits;
          M += `
          // reuse a data (pass ${G})
            var input_offset${G > 0 ? G : ""} = ${G === 0 ? N.indicesToOffset(`${N.type.indices}(batch, row, word_offset)`) : "input_offset"};
            var a_data${G > 0 ? G : ""}: ${J};
            for (var j${G > 0 ? G : ""}: u32 = 0; j${G > 0 ? G : ""} < ${8 / g}; j${G > 0 ? G : ""}++) {
              a_data${G > 0 ? G : ""}[j${G > 0 ? G : ""}] = ${N.getByOffset(`input_offset${G > 0 ? G : ""}`)};
              input_offset${G > 0 ? G : ""}++;
            }
          `;
          for (let Ae = 0; Ae < y * T; Ae++) M += `
            b_value = ${b === 1 ? `b${Ae}_data` : `b${Ae}_data[i]`};
            ${e.bits === 2 ? `{
              let half_word = b_value >> ${G * 16}u;
              let byte_lo = half_word & 0xFFu;
              let byte_hi = (half_word >> 8u) & 0xFFu;
              let spread_word = (byte_lo & 0xFu) | ((byte_lo >> 4u) << 8u) | ((byte_hi & 0xFu) << 16u) | ((byte_hi >> 4u) << 24u);
              b_value_lower = unpack4xU8(spread_word & b_mask);
              b_value_upper = unpack4xU8((spread_word >> 2u) & b_mask);
            }` : `b_value_lower = unpack4xU8((b_value >> ${he}u) & b_mask);
            b_value_upper = unpack4xU8((b_value >> ${Ne}u) & b_mask);`}
            b_quantized_values = ${J}(${Array.from({ length: 4 }, (ke, Ce) => `${L}(b_value_lower[${Ce}]), ${L}(b_value_upper[${Ce}])`).join(", ")});
            b_dequantized_values = ${g === 1 ? `${J}(${Array.from({ length: 8 }, (ke, Ce) => `(b_quantized_values[${Ce}] - ${D ? `zero_point${Ae}` : "zero_point"}) * scale${Ae}`).join(", ")});` : `(b_quantized_values - ${J}(${Array(8).fill(`${D ? `zero_point${Ae}` : "zero_point"}`).join(",")})) * scale${Ae};`};
            workgroup_shared[local_id.x * ${T} + ${Math.floor(Ae / y)}]${y > 1 ? `[${Ae % y}]` : ""} += ${Array.from({ length: 8 / g }, (ke, Ce) => `${g === 1 ? `a_data${G > 0 ? G : ""}[${Ce}] * b_dequantized_values[${Ce}]` : `dot(a_data${G > 0 ? G : ""}[${Ce}], b_dequantized_values[${Ce}])`}`).join(" + ")};
          `;
        }
        return M;
      }, fe = () => {
        let M = `
            var col_index = col * ${y};
            ${D ? `
            let zero_point_values_per_byte: u32 = ${Math.floor(8 / e.bits)}u;
            let zero_point_bytes_per_col = (nBlocksPerCol + zero_point_values_per_byte - 1u) / zero_point_values_per_byte;
            var zero_point_byte_count: u32;
            var zero_point_word_index: u32;
            var zero_point_byte_offset: u32;
            let zero_point_sub_offset: u32 = block % zero_point_values_per_byte;
            var zero_point_bits_offset: u32;
            var zero_point_word: u32;` : `
            // The default zero point is ${Math.pow(2, e.bits - 1)} for unsigned ${e.bits}-bit quantization.
            let zero_point = ${L}(${Math.pow(2, e.bits - 1).toFixed(1)});`}
            `;
        for (let G = 0; G < y * T; G++) M += `
            let scale${G} = ${Z.getByOffset("col_index * nBlocksPerCol + block")};
            ${D ? `
            zero_point_byte_count = col_index * zero_point_bytes_per_col + (block / zero_point_values_per_byte);
            zero_point_word_index = zero_point_byte_count >> 0x2u;
            zero_point_byte_offset = zero_point_byte_count & 0x3u;
            zero_point_bits_offset = (zero_point_byte_offset << 3) + (zero_point_sub_offset * ${e.bits}u);
            zero_point_word = ${D.getByOffset("zero_point_word_index")} >> zero_point_bits_offset;
            let zero_point${G} = ${L}((zero_point_word) & ${e.bits === 2 ? "0x3u" : "0xFu"});` : ""}
            col_index += 1;`;
        return M;
      }, ue = () => {
        let M = `col_index = col * ${y};`;
        for (let G = 0; G < y * T; G++) M += `
            let b${G}_data = ${F.getByIndices(`${F.type.indices}(col_index, block, word)`)};
            col_index += 1;`;
        return M += `
            var b_value: u32;
            let b_mask: u32 = ${e.bits === 2 ? "0x03030303u" : "0x0F0F0F0Fu"};
            var b_value_lower: vec4<u32>;
            var b_value_upper: vec4<u32>;
            var b_quantized_values: ${J};
            var b_dequantized_values: ${J};`, M;
      };
      return `
        var<workgroup> workgroup_shared: array<${Y.type.value}, ${T * w}>;
        ${x.declareVariables(...ee, Y)}
        ${x.mainStart([w, 1, 1])}
          let output_indices = ${Y.offsetToIndices(`(global_idx / ${w}) * ${T}`)};
          let col = output_indices[2];
          let row = output_indices[1];
          let batch = output_indices[0];
          let nBlocksPerCol = uniforms.b_shape[1];

          for (var block = local_id.x; block < nBlocksPerCol; block += ${w}) {
            //process one block
            var word_offset: u32 = block * ${e.blockSize / g};
            ${fe()}
            for (var word: u32 = 0; word < ${p}; word += ${b}) {
              ${ue()}
              for (var i: u32 = 0; i < ${b}; i++) {
                ${be()}
                word_offset += ${le / g};
              }
            }
          }
          workgroupBarrier();

          if (local_id.x < ${T}) {
            var output_value: ${Y.type.value} = ${Y.type.value}(0);
            var workgroup_shared_offset: u32 = local_id.x;
            for (var b: u32 = 0u; b < ${w}u; b++) {
              output_value += workgroup_shared[workgroup_shared_offset];
              workgroup_shared_offset += ${T};
            }
            ${Y.setByIndices(`${Y.type.indices}(batch, row, col + local_id.x)`, "output_value")};
          }
        }`;
    };
    return { name: "MatMulNBits", shaderCache: { hint: `${e.blockSize};${e.bits};${g};${b};${y};${T};${w}`, inputDependencies: Array(t.length).fill("rank") }, getRunData: () => ({ outputs: [{ dims: $, dataType: f }], dispatchGroup: { x: _ }, programUniforms: S }), getShaderSource: B };
  }, Py = (t, e) => {
    let r = t[0].dims, n = r.length, o = r[n - 2], i = e.k, u = e.n, s = r.slice(0, n - 2), d = k.size(s), p = t[1].dims[2] / 4, f = t[0].dataType, g = _e(e.k), b = _e(p), y = s.concat([o, u]), $ = 128, T = u % 8 === 0 ? 8 : u % 4 === 0 ? 4 : 1, _ = $ / T, w = Math.floor(32 / e.bits), S = _ * b * w, I = S / g, C = S / e.blockSize, E = k.size(y) / T, B = [], x = [d, o, i / g], U = k.convertShape(t[1].dims).slice();
    U.splice(-1, 1, p / b), B.push(...W(x)), B.push(...W(U)), B.push(...W(t[2].dims)), t.length === 4 && B.push(...W(k.convertShape(t[3].dims)));
    let N = [d, o, u];
    B.push(...W(N));
    let F = (Z) => {
      let ee = x.length, D = O("a", t[0].dataType, ee, g), j = O("b", 12, U.length, b), Y = O("scales", t[2].dataType, t[2].dims.length), L = [D, j, Y], J = t.length === 4 ? O("zero_points", 12, t[3].dims.length) : void 0;
      J && L.push(J);
      let le = N.length, ne = R("output", t[0].dataType, le), be = $e(t[0].dataType), fe = () => {
        switch (g) {
          case 1:
            return `
          let a_data0 = vec4<${be}>(sub_a[word_offset], sub_a[word_offset + 1], sub_a[word_offset + 2], sub_a[word_offset + 3]);
          let a_data1 = vec4<${be}>(sub_a[word_offset + 4], sub_a[word_offset + 5], sub_a[word_offset + 6], sub_a[word_offset + 7]);`;
          case 2:
            return `
          let a_data0 = vec4<${be}>(sub_a[word_offset], sub_a[word_offset + 1]);
          let a_data1 = vec4<${be}>(sub_a[word_offset + 2], sub_a[word_offset + 3]);`;
          case 4:
            return `
          let a_data0 = sub_a[word_offset];
          let a_data1 = sub_a[word_offset + 1];`;
          default:
            throw new Error(`${g}-component is not supported.`);
        }
      };
      return `
        var<workgroup> sub_a: array<${D.type.value}, ${I}>;
        var<workgroup> inter_results: array<array<${ne.type.value}, ${_}>, ${T}>;
        ${Z.declareVariables(...L, ne)}
        ${Z.mainStart([_, T, 1])}
          let output_indices = ${ne.offsetToIndices(`workgroup_index * ${T}`)};
          let col = output_indices[2];
          let row = output_indices[1];
          let batch = output_indices[0];
          let n_blocks_per_col = uniforms.b_shape[1];
          let num_tiles =  (n_blocks_per_col - 1) / ${C} + 1;

          // Loop over shared dimension.
          for (var tile: u32 = 0; tile < num_tiles; tile += 1) {
            let a_col_start = tile * ${I};
            // load one tile A data into shared memory.
            for (var a_offset = local_idx; a_offset < ${I}; a_offset += ${$})
            {
              let a_col = a_col_start + a_offset;
              if (a_col < uniforms.a_shape[2])
              {
                sub_a[a_offset] = ${D.getByIndices(`${D.type.indices}(batch, row, a_col)`)};
              } else {
                sub_a[a_offset] = ${D.type.value}(0);
              }
            }
            workgroupBarrier();

            // each thread process one block
            let b_row = col + local_id.y;
            let block = tile * ${C} + local_id.x;
            ${J ? `
            let zero_point_values_per_byte: u32 = ${Math.floor(8 / e.bits)}u;
            let zero_point_bytes_per_col = (n_blocks_per_col + zero_point_values_per_byte - 1u) / zero_point_values_per_byte;
            let zero_point_byte_count = b_row * zero_point_bytes_per_col + (block / zero_point_values_per_byte);
            let zero_point_word_index = zero_point_byte_count >> 0x2u;
            let zero_point_byte_offset = zero_point_byte_count & 0x3u;
            let zero_point_sub_offset: u32 = block % zero_point_values_per_byte;
            let zero_point_bits_offset = (zero_point_byte_offset << 3) + (zero_point_sub_offset * ${e.bits}u);
            let zero_point_word = ${J.getByOffset("zero_point_word_index")} >> zero_point_bits_offset;
            let zero_point = ${be}((zero_point_word) & ${e.bits === 2 ? "0x3u" : "0xFu"});` : `
            // The default zero point is ${Math.pow(2, e.bits - 1)} for unsigned ${e.bits}-bit quantization.
            let zero_point = ${be}(${Math.pow(2, e.bits - 1).toFixed(1)});`}
            let scale = ${Y.getByOffset("b_row * n_blocks_per_col + block")};
            let b_data = ${j.getByIndices(`${j.type.indices}(b_row, block, 0)`)};
            var word_offset = local_id.x * ${e.blockSize / g};
            for (var i: u32 = 0; i < ${b}; i++) {
              let b_value = ${b === 1 ? "b_data" : "b_data[i]"};
              ${(() => {
        let ue = Math.floor(w / 8), M = "";
        for (let G = 0; G < ue; G++) {
          let he = G * e.bits * 4, Ne = he + e.bits;
          M += `
              ${fe()}
              {${e.bits === 2 ? `
                let half_word = b_value >> ${G * 16}u;
                let byte_lo = half_word & 0xFFu;
                let byte_hi = (half_word >> 8u) & 0xFFu;
                let spread_word = (byte_lo & 0xFu) | ((byte_lo >> 4u) << 8u) | ((byte_hi & 0xFu) << 16u) | ((byte_hi >> 4u) << 24u);
                let b_value_lower = unpack4xU8(spread_word & 0x03030303u);
                let b_value_upper = unpack4xU8((spread_word >> 2u) & 0x03030303u);` : `
                let b_value_lower = unpack4xU8((b_value >> ${he}u) & 0x0F0F0F0Fu);
                let b_value_upper = unpack4xU8((b_value >> ${Ne}u) & 0x0F0F0F0Fu);`}
                let b_quantized_values = mat2x4<${be}>(${Array.from({ length: 4 }, (Ae, ke) => `${be}(b_value_lower[${ke}]), ${be}(b_value_upper[${ke}])`).join(", ")});
                let b_dequantized_values = (b_quantized_values - mat2x4<${be}>(${Array(8).fill("zero_point").join(",")})) * scale;
                inter_results[local_id.y][local_id.x] += ${Array.from({ length: 2 }, (Ae, ke) => `${`dot(a_data${ke}, b_dequantized_values[${ke}])`}`).join(" + ")};
              }
              word_offset += ${8 / g};`;
        }
        return M;
      })()}
            }
            workgroupBarrier();
          }

          if (local_idx < ${T}) {
            var output_value: ${ne.type.value} = ${ne.type.value}(0);
            for (var b = 0u; b < ${_}; b++) {
              output_value += inter_results[local_idx][b];
            }
            if (col + local_idx < uniforms.output_shape[2])
            {
              ${ne.setByIndices(`${ne.type.indices}(batch, row, col + local_idx)`, "output_value")}
            }
          }
        }`;
    };
    return { name: "BlockwiseMatMulNBits32", shaderCache: { hint: `${e.blockSize};${g};${b};${_};${T}`, inputDependencies: Array(t.length).fill("rank") }, getRunData: () => ({ outputs: [{ dims: y, dataType: f }], dispatchGroup: { x: E }, programUniforms: B }), getShaderSource: F };
  }, pc = (t, e) => {
    Ey(t.inputs, e), e.blockSize === 32 && t.adapterInfo.isVendor("intel") && t.adapterInfo.isArchitecture("gen-12lp") ? t.compute(Py(t.inputs, e)) : t.compute(ky(t.inputs, e));
  }, mc = (t) => Q(t);
});
var Oy;
var Dy;
var By;
var zy;
var My;
var Ry;
var Uy;
var Ny;
var hc;
var gc = V(() => {
  "use strict";
  X();
  te();
  oe();
  Oy = (t) => {
    if (!t || t.length < 1) throw new Error("Too few inputs");
    if (t[0].dataType !== 1 && t[0].dataType !== 10) throw new Error("Input type must be float or float16.");
    if (t.length >= 2) {
      let e = t[0].dims.length * 2 === t[1].dims[0];
      if (t.length === 4 && (e = t[3].dims[0] * 2 === t[1].dims[0]), !e) throw new Error("The pads should be a 1D tensor of shape [2 * input_rank] or [2 * num_axes].");
    }
  }, Dy = (t, e, r) => {
    let n = "";
    for (let o = e - 1; o >= 0; --o) n += `
            k = i32(${t.indicesGet("indices", o)}) - ${K("uniforms.pads", o, r)};
            if (k < 0) {
              break;
            }
            if (k >= i32(${K("uniforms.x_shape", o, e)})) {
              break;
            }
            offset += k * i32(${K("uniforms.x_strides", o, e)});
        `;
    return `
          value = ${t.type.value}(uniforms.constant_value);
          for (var i = 0; i < 1; i++) {
            var offset = 0;
            var k = 0;
            ${n}
            value = x[offset];
          }
      `;
  }, By = (t, e, r) => {
    let n = "";
    for (let o = e - 1; o >= 0; --o) n += `
                k = i32(${t.indicesGet("indices", o)}) - ${K("uniforms.pads", o, r)};
                if (k < 0) {
                  k = -k;
                }
                {
                  let _2n_1 = 2 * (i32(${K("uniforms.x_shape", o, e)}) - 1);
                  k = k % _2n_1;
                  if(k >= i32(${K("uniforms.x_shape", o, e)})) {
                    k = _2n_1 - k;
                  }
                }
                offset += k * i32(${K("uniforms.x_strides", o, e)});
            `;
    return `
              var offset = 0;
              var k = 0;
              ${n}
              value = x[offset];
          `;
  }, zy = (t, e, r) => {
    let n = "";
    for (let o = e - 1; o >= 0; --o) n += `
                k = i32(${t.indicesGet("indices", o)}) - ${K("uniforms.pads", o, r)};
                if (k < 0) {
                  k = 0;
                }
                if (k >= i32(${K("uniforms.x_shape", o, e)})) {
                  k = i32(${K("uniforms.x_shape", o, e)}) - 1;
                }
                offset += k * i32(${K("uniforms.x_strides", o, e)});
            `;
    return `
              var offset = 0;
              var k = 0;
              ${n}
              value = x[offset];
          `;
  }, My = (t, e, r) => {
    let n = "";
    for (let o = e - 1; o >= 0; --o) n += `
                k = i32(${t.indicesGet("indices", o)}) - ${K("uniforms.pads", o, r)};
                if (k < 0)  {
                  k += i32(${K("uniforms.x_shape", o, e)}]);
                }
                if (k >= i32(${K("uniforms.x_shape", o, e)})) {
                  k -= i32(${K("uniforms.x_shape", o, e)});
                }
                offset += k * i32(${K("uniforms.x_strides", o, e)});
            `;
    return `
              var offset = 0;
              var k = 0;
              ${n}
              value = x[offset];
          `;
  }, Ry = (t, e, r) => {
    switch (r.mode) {
      case 0:
        return Dy(t, e, r.pads.length);
      case 1:
        return By(t, e, r.pads.length);
      case 2:
        return zy(t, e, r.pads.length);
      case 3:
        return My(t, e, r.pads.length);
      default:
        throw new Error("Invalid mode");
    }
  }, Uy = (t, e) => {
    let r = k.padShape(t[0].dims.slice(), e.pads), n = t[0].dims, o = k.size(r), i = [{ type: 12, data: o }, { type: 6, data: e.pads }], u = t.length >= 3 && t[2].data;
    e.mode === 0 && i.push({ type: u ? t[2].dataType : 1, data: e.value }), i.push(...W(t[0].dims, r));
    let s = ["rank"], d = (c) => {
      let p = R("output", t[0].dataType, r.length), f = O("x", t[0].dataType, n.length), g = f.type.value, b = Ry(p, n.length, e), y = [{ name: "output_size", type: "u32" }, { name: "pads", type: "i32", length: e.pads.length }];
      return e.mode === 0 && y.push({ name: "constant_value", type: u ? g : "f32" }), `
            ${c.registerUniforms(y).declareVariables(f, p)}
            ${c.mainStart()}
            ${c.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}

            let indices = ${p.offsetToIndices("global_idx")};

            var value = ${g}(0);
            ${b}
            output[global_idx] = value;
        }`;
    };
    return { name: "Pad", shaderCache: { hint: `${e.mode}${u}`, inputDependencies: s }, getRunData: () => ({ outputs: [{ dims: r, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(k.size(r) / 64) }, programUniforms: i }), getShaderSource: d };
  }, Ny = (t, e) => {
    if (t.length > 1) {
      let r = t[1].getBigInt64Array(), n = t.length >= 3 && t[2].data ? t[2].dataType === 10 ? t[2].getUint16Array()[0] : t[2].getFloat32Array()[0] : 0, o = t[0].dims.length, i = new Int32Array(2 * o).fill(0);
      if (t.length >= 4) {
        let s = t[3].getBigInt64Array();
        for (let d = 0; d < s.length; d++) i[Number(s[d])] = Number(r[d]), i[Number(s[d]) + o] = Number(r[d + s.length]);
      } else r.forEach((s, d) => i[Number(d)] = Number(s));
      let u = [];
      return i.forEach((s) => u.push(s)), { mode: e.mode, value: n, pads: u };
    } else return e;
  }, hc = (t, e) => {
    Oy(t.inputs);
    let r = Ny(t.inputs, e);
    t.compute(Uy(t.inputs, r), { inputs: [0] });
  };
});
var $n;
var yc;
var bc;
var _c;
var wc;
var Vy;
var Ly;
var vc;
var $c;
var xc;
var Sc;
var Tc;
var Ic;
var Ac;
var Cc;
var Ec;
var kc;
var Pc;
var Oc;
var Dc = V(() => {
  "use strict";
  Ve();
  X();
  te();
  oe();
  $n = (t) => {
    if (ve.webgpu.validateInputContent && (!t || t.length !== 1)) throw new Error("Pool ops requires 1 input.");
  }, yc = (t, e, r) => {
    let n = e.format === "NHWC", o = t.dims.slice();
    n && o.splice(1, 0, o.pop());
    let i = Object.hasOwnProperty.call(e, "dilations"), u = e.kernelShape.slice(), s = e.strides.slice(), d = i ? e.dilations.slice() : [], c = e.pads.slice();
    Rt.adjustPoolAttributes(r, o, u, s, d, c);
    let p = Rt.computePoolOutputShape(r, o, s, d, u, c, e.autoPad, e.ceilMode), f = Object.assign({}, e);
    i ? Object.assign(f, { kernelShape: u, strides: s, pads: c, dilations: d, cacheKey: e.cacheKey }) : Object.assign(f, { kernelShape: u, strides: s, pads: c, cacheKey: e.cacheKey });
    let g = p.slice();
    return g.push(g.splice(1, 1)[0]), [f, n ? g : p];
  }, bc = (t, e) => {
    let r = e.format === "NHWC", n = k.size(t), o = k.size(e.kernelShape), i = [{ type: 12, data: n }, { type: 12, data: o }], u = [{ name: "outputSize", type: "u32" }, { name: "kernelSize", type: "u32" }];
    if (e.kernelShape.length <= 2) {
      let s = e.kernelShape[e.kernelShape.length - 1], d = e.strides[e.strides.length - 1], c = e.pads[e.pads.length / 2 - 1], p = e.pads[e.pads.length - 1], f = !!(c + p);
      i.push({ type: 12, data: s }, { type: 12, data: d }, { type: 12, data: c }, { type: 12, data: p }), u.push({ name: "kw", type: "u32" }, { name: "sw", type: "u32" }, { name: "pwStart", type: "u32" }, { name: "pwEnd", type: "u32" });
      let g = false;
      if (e.kernelShape.length === 2) {
        let b = e.kernelShape[e.kernelShape.length - 2], y = e.strides[e.strides.length - 2], $ = e.pads[e.pads.length / 2 - 2], T = e.pads[e.pads.length - 2];
        g = !!($ + T), i.push({ type: 12, data: b }, { type: 12, data: y }, { type: 12, data: $ }, { type: 12, data: T }), u.push({ name: "kh", type: "u32" }, { name: "sh", type: "u32" }, { name: "phStart", type: "u32" }, { name: "phEnd", type: "u32" });
      }
      return [i, u, true, f, g];
    } else {
      if (r) throw new Error("Pooling with kernelShape.length > 2 is not supported for NHWC format.");
      let s = k.computeStrides(e.kernelShape);
      i.push({ type: 12, data: s }, { type: 12, data: e.pads }, { type: 12, data: e.strides }), u.push({ name: "kernelStrides", type: "u32", length: s.length }, { name: "pads", type: "u32", length: e.pads.length }, { name: "strides", type: "u32", length: e.strides.length });
      let d = e.pads.reduce((c, p) => c + p);
      return [i, u, !!d, false, false];
    }
  }, _c = (t, e, r, n, o, i, u, s, d, c, p, f) => {
    let g = o.format === "NHWC", b = e.type.value, y = R("output", e.type.tensor, n);
    if (o.kernelShape.length <= 2) {
      let $ = "", T = "", _ = "", w = r - (g ? 2 : 1);
      if (p ? $ = `
                for (var i: u32 = 0u; i < uniforms.kw; i++) {
                  xIndices[${w}] = indices[${w}] * uniforms.sw - uniforms.pwStart + i;
                  if (xIndices[${w}] < 0 || xIndices[${w}]
                      >= uniforms.x_shape[${w}]) {
                    pad++;
                    continue;
                  }
                  let x_val = x[${e.indicesToOffset("xIndices")}];
                  ${i}
                }` : $ = `
                for (var i: u32 = 0u; i < uniforms.kw; i++) {
                  xIndices[${w}] = indices[${w}] * uniforms.sw - uniforms.pwStart + i;
                  let x_val = x[${e.indicesToOffset("xIndices")}];
                  ${i}
                }`, o.kernelShape.length === 2) {
        let I = r - (g ? 3 : 2);
        f ? T = `
                for (var j: u32 = 0u; j < uniforms.kh; j++) {
                  xIndices[${I}] = indices[${I}] * uniforms.sh - uniforms.phStart + j;
                  if (xIndices[${I}] < 0 || xIndices[${I}] >= uniforms.x_shape[${I}]) {
                    pad += i32(uniforms.kw);
                    continue;
                  }
              ` : T = `
                for (var j: u32 = 0u; j < uniforms.kh; j++) {
                  xIndices[${I}] = indices[${I}] * uniforms.sh - uniforms.phStart + j;
                `, _ = `
              }
            `;
      }
      return `
            ${t.registerUniforms(d).declareVariables(e, y)}

            ${t.mainStart()}
              ${t.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}

              let indices = ${y.offsetToIndices("global_idx")};
              var xIndices = ${y.offsetToIndices("global_idx")};

              var value = ${b}(${s});
              var pad = 0;
              ${T}
              ${$}
              ${_}
              ${u}

              output[global_idx] = value;
            }`;
    } else {
      if (g) throw new Error("Pooling with kernelShape.length > 2 is not supported for NHWC format.");
      let $ = o.kernelShape.length, T = o.pads.length, _ = "";
      return c ? _ = `
                if (xIndices[j] >= uniforms.x_shape[j]) {
                  pad++;
                  isPad = true;
                  break;
                }
              }
              if (!isPad) {
                let x_val = x[${e.indicesToOffset("xIndices")}];
                ${i}
              }` : _ = `
              }
              let x_val = x[${e.indicesToOffset("xIndices")}];
              ${i}
            `, `
            ${t.registerUniforms(d).declareVariables(e, y)}

            ${t.mainStart()}
              ${t.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}
              let indices = ${y.offsetToIndices("global_idx")};
              var xIndices = ${y.offsetToIndices("global_idx")};

              var offsets: array<u32, ${$}>;

              var value = ${b}(${s});
              var pad = 0;
              var isPad = false;

              for (var i: u32 = 0u; i < uniforms.kernelSize; i++) {
                var offset = i;
                for (var j = 0u; j < ${$ - 1}u; j++) {
                  offsets[j] = offset / ${K("uniforms.kernelStrides", "j", $)};
                  offset -= offsets[j] * ${K("uniforms.kernelStrides", "j", $)};
                }
                offsets[${$ - 1}] = offset;

                isPad = false;
                for (var j = ${r - $}u; j < ${r}u; j++) {
                  xIndices[j] = indices[j] * ${K("uniforms.strides", `j - ${r - $}u`, $)}
                    + offsets[j - ${r - $}u] - ${K("uniforms.pads", "j - 2u", T)};
                  ${_}
              }
              ${u}

              output[global_idx] = value;
            }`;
    }
  }, wc = (t) => `${t.format};${t.ceilMode};${t.autoPad};${t.kernelShape.length}`, Vy = (t) => `${wc(t)};${t.countIncludePad}`, Ly = (t) => `${wc(t)};${t.storageOrder};${t.dilations}`, vc = (t) => ({ format: t.format, autoPad: ["NOTSET", "VALID", "SAME_UPPER", "SAME_LOWER"][t.auto_pad], ceilMode: t.ceil_mode, kernelShape: t.kernel_shape, strides: t.strides, pads: t.pads }), $c = (t, e, r, n) => {
    let [o, i] = yc(e, n, r), u = O("x", e.dataType, e.dims.length), s = u.type.value, d = "value += x_val;", c = "";
    o.countIncludePad ? c += `value /= ${s}(uniforms.kernelSize);` : c += `value /= ${s}(i32(uniforms.kernelSize) - pad);`;
    let [p, f, g, b, y] = bc(i, o);
    p.push(...W(e.dims, i));
    let $ = ["rank"];
    return { name: t, shaderCache: { hint: `${n.cacheKey};${g};${b};${y}`, inputDependencies: $ }, getRunData: () => ({ outputs: [{ dims: i, dataType: e.dataType }], dispatchGroup: { x: Math.ceil(k.size(i) / 64) }, programUniforms: p }), getShaderSource: (T) => _c(T, u, e.dims.length, i.length, o, d, c, 0, f, g, b, y) };
  }, xc = (t) => {
    let e = t.count_include_pad !== 0, r = vc(t);
    if (r.ceilMode !== 0) throw new Error("ceil_mode output-shape is computed, but ceil_mode kernel execution (padding/divisor) is not yet implemented in the WebGPU AveragePool kernel");
    let n = { countIncludePad: e, ...r, cacheKey: "" };
    return { ...n, cacheKey: Vy(n) };
  }, Sc = (t, e) => {
    $n(t.inputs), t.compute($c("AveragePool", t.inputs[0], false, e));
  }, Tc = { autoPad: "", ceilMode: 0, countIncludePad: false, kernelShape: [], strides: [], pads: [], storageOrder: 0, dilations: [] }, Ic = (t) => {
    let e = t.format;
    return { format: e, ...Tc, cacheKey: e };
  }, Ac = (t, e) => {
    $n(t.inputs), t.compute($c("GlobalAveragePool", t.inputs[0], true, e));
  }, Cc = (t, e, r, n) => {
    let [o, i] = yc(e, n, r), u = `
      value = max(x_val, value);
    `, s = "", d = O("x", e.dataType, e.dims.length), c = ["rank"], [p, f, g, b, y] = bc(i, o);
    return p.push(...W(e.dims, i)), { name: t, shaderCache: { hint: `${n.cacheKey};${g};${b};${y}`, inputDependencies: c }, getRunData: () => ({ outputs: [{ dims: i, dataType: e.dataType }], dispatchGroup: { x: Math.ceil(k.size(i) / 64) }, programUniforms: p }), getShaderSource: ($) => _c($, d, e.dims.length, i.length, o, u, s, e.dataType === 10 ? -65504 : -1e5, f, g, b, y) };
  }, Ec = (t, e) => {
    $n(t.inputs), t.compute(Cc("MaxPool", t.inputs[0], false, e));
  }, kc = (t) => {
    let e = t.storage_order, r = t.dilations, n = vc(t);
    if (e !== 0) throw new Error("column major storage order is not yet supported for MaxPool");
    if (n.ceilMode !== 0) throw new Error("ceil_mode output-shape is computed, but ceil_mode kernel execution (padding) is not yet implemented in the WebGPU MaxPool kernel");
    let o = { storageOrder: e, dilations: r, ...n, cacheKey: "" };
    return { ...o, cacheKey: Ly(o) };
  }, Pc = (t) => {
    let e = t.format;
    return { format: e, ...Tc, cacheKey: e };
  }, Oc = (t, e) => {
    $n(t.inputs), t.compute(Cc("GlobalMaxPool", t.inputs[0], true, e));
  };
});
var Gy;
var Hy;
var Bc;
var zc;
var Mc = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Gy = (t, e) => {
    if (t.length < 2 || t.length > 3) throw new Error("DequantizeLinear requires 2 or 3 inputs.");
    if (t.length === 3 && t[1].dims === t[2].dims) throw new Error("x-scale and x-zero-point must have the same shape.");
    if (t.length === 3 && t[0].dataType !== t[2].dataType) throw new Error("x and x-zero-point must have the same data type.");
    if (t[1].dims.length !== 0 && t[1].dims.length !== 1 && t[1].dims.length !== t[0].dims.length) throw new Error("scale input must be a scalar, a 1D tensor, or have the same rank as the input tensor.");
    if (t.length > 2) {
      if (t[0].dataType !== t[2].dataType) throw new Error("x and x-zero-point must have the same data type.");
      if (t[1].dims.length !== t[2].dims.length) throw new Error("scale and zero-point inputs must have the same rank.");
      if (!t[1].dims.map((r, n) => r === t[2].dims[n]).reduce((r, n) => r && n, true)) throw new Error("scale and zero-point inputs must have the same shape.");
    }
    if (e.blockSize > 0) {
      if (t[1].dims.length === 0 || t[1].dims.length === 1 && t[1].dims[0] === 1) throw new Error("blockSize must be set only for block quantization.");
      if (!t[1].dims.map((o, i) => i === e.axis || o === t[0].dims[i]).reduce((o, i) => o && i, true)) throw new Error("For block qunatization, scale input shape to match the input shape except for the axis");
      if (t[1].dims.length !== t[0].dims.length) throw new Error("For block qunatization the scale input rank must be the same as the x rank.");
      let r = t[0].dims[e.axis], n = t[1].dims[e.axis];
      if (e.blockSize < Math.ceil(r / n) || e.blockSize > Math.ceil(r / (n - 1) - 1)) throw new Error("blockSize must be with in the range [ceil(dI / Si), ceil(dI / (Si - 1) - 1)].");
    }
  }, Hy = (t, e) => {
    let r = k.normalizeAxis(e.axis, t[0].dims.length), n = t[0].dataType, o = n === 3, i = t[0].dims, u = t[1].dataType, s = k.size(i), d = n === 3 || n === 2, c = d ? [Math.ceil(k.size(t[0].dims) / 4)] : t[0].dims, p = t[1].dims, f = t.length > 2 ? t[2] : void 0, g = f ? d ? [Math.ceil(k.size(f.dims) / 4)] : f.dims : void 0, b = p.length === 0 || p.length === 1 && p[0] === 1, y = b === false && p.length === 1, $ = _e(s), T = b && (!d || $ === 4), _ = T ? $ : 1, w = T && !d ? $ : 1, S = O("input", d ? 12 : n, c.length, w), I = O("scale", u, p.length), C = f ? O("zero_point", d ? 12 : n, g.length) : void 0, E = R("output", u, i.length, _), B = [S, I];
    C && B.push(C);
    let x = [c, p];
    f && x.push(g);
    let U = [{ type: 12, data: s / _ }, { type: 12, data: r }, { type: 12, data: e.blockSize }, ...W(...x, i)], N = (F) => {
      let Z = [{ name: "output_size", type: "u32" }, { name: "axis", type: "u32" }, { name: "block_size", type: "u32" }];
      return `
      ${F.registerUniforms(Z).declareVariables(...B, E)}
      ${F.mainStart()}
          ${F.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
          let output_indices = ${E.offsetToIndices("global_idx")};

          // Set input x
          ${d ? `
            let input = ${S.getByOffset("global_idx / 4")};
            let x_vec = ${o ? "unpack4xI8(input)" : "unpack4xU8(input)"};
            let x_value = ${_ === 1 ? "x_vec[global_idx % 4]" : "x_vec"};` : `let x_value = ${S.getByOffset("global_idx")};`};

          // Set scale input
          ${b ? `let scale_value= ${I.getByOffset("0")}` : y ? `
            let scale_index = ${E.indicesGet("output_indices", "uniforms.axis")};
            let scale_value= ${I.getByOffset("scale_index")};` : `
            var scale_indices: ${I.type.indices} = output_indices;
            let index = ${I.indicesGet("scale_indices", "uniforms.axis")} / uniforms.block_size;
            ${I.indicesSet("scale_indices", "uniforms.axis", "index")};
            let scale_value= ${I.getByIndices("scale_indices")};`};

          // Set zero-point input
          ${C ? b ? d ? `
                let zero_point_input = ${C.getByOffset("0")};
                let zero_point_vec =  ${o ? "unpack4xI8(zero_point_input)" : "unpack4xU8(zero_point_input)"};
                let zero_point_value= zero_point_vec[0]` : `let zero_point_value = ${C.getByOffset("0")}` : y ? d ? `
                let zero_point_index = ${E.indicesGet("output_indices", "uniforms.axis")};
                let zero_point_input = ${C.getByOffset("zero_point_index / 4")};
                let zero_point_vec =  ${o ? "unpack4xI8(zero_point_input)" : "unpack4xU8(zero_point_input)"};
                let zero_point_value = zero_point_vec[zero_point_index % 4]` : `
                let zero_point_index = ${E.indicesGet("output_indices", "uniforms.axis")};
                let zero_point_value = ${C.getByOffset("zero_point_index")};` : d ? `
                let zero_point_offset = ${I.indicesToOffset("scale_indices")};
                let zero_point_input = ${C.getByOffset("zero_point_offset / 4")};
                let zero_point_vec = ${o ? "unpack4xI8(zero_point_input)" : "unpack4xU8(zero_point_input)"};
                let zero_point_value = zero_point_vec[zero_point_offset % 4];` : `let zero_point_value = ${C.getByIndices("scale_indices")};` : `let zero_point_value = ${d ? o ? "i32" : "u32" : S.type.value}(0);`};
      // Compute and write output
      ${E.setByOffset("global_idx", `${E.type.value}(x_value - zero_point_value) * scale_value`)};
      }`;
    };
    return { name: "DequantizeLinear", shaderCache: { hint: e.cacheKey, inputDependencies: C ? ["rank", "rank", "rank"] : ["rank", "rank"] }, getShaderSource: N, getRunData: () => ({ outputs: [{ dims: i, dataType: u }], dispatchGroup: { x: Math.ceil(s / _ / 64), y: 1, z: 1 }, programUniforms: U }) };
  }, Bc = (t, e) => {
    Gy(t.inputs, e), t.compute(Hy(t.inputs, e));
  }, zc = (t) => Q({ axis: t.axis, blockSize: t.blockSize });
});
var Fy;
var qy;
var Rc;
var Uc = V(() => {
  "use strict";
  Ve();
  X();
  oe();
  Fy = (t, e, r) => {
    let n = t === e, o = t < e && r < 0, i = t > e && r > 0;
    if (n || o || i) throw new Error("Range these inputs' contents are invalid.");
  }, qy = (t, e, r, n) => {
    let o = Math.abs(Math.ceil((e - t) / r)), i = [o], u = o, s = [{ type: 12, data: u }, { type: n, data: t }, { type: n, data: r }, ...W(i)], d = (c) => {
      let p = R("output", n, i.length), f = p.type.value, g = [{ name: "outputSize", type: "u32" }, { name: "start", type: f }, { name: "delta", type: f }];
      return `
        ${c.registerUniforms(g).declareVariables(p)}
        ${c.mainStart()}
        ${c.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}
        output[global_idx] = uniforms.start + ${f}(global_idx) * uniforms.delta;
      }`;
    };
    return { name: "Range", shaderCache: { hint: `${n}` }, getShaderSource: d, getRunData: () => ({ outputs: [{ dims: i, dataType: n }], dispatchGroup: { x: Math.ceil(u / 64) }, programUniforms: s }) };
  }, Rc = (t) => {
    let e = 0, r = 0, n = 0;
    t.inputs[0].dataType === 6 ? (e = t.inputs[0].getInt32Array()[0], r = t.inputs[1].getInt32Array()[0], n = t.inputs[2].getInt32Array()[0]) : t.inputs[0].dataType === 1 && (e = t.inputs[0].getFloat32Array()[0], r = t.inputs[1].getFloat32Array()[0], n = t.inputs[2].getFloat32Array()[0]), ve.webgpu.validateInputContent && Fy(e, r, n), t.compute(qy(e, r, n, t.inputs[0].dataType), { inputs: [] });
  };
});
var Ky;
var jy;
var Nc;
var Vc;
var Lc = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Ky = (t, e, r, n) => {
    if (t !== "none" && n !== "i32" && n !== "u32" && n !== "f32") throw new Error(`Input ${n} is not supported with reduction ${t}.`);
    let o = `{
                var oldValue = 0;
                loop {
                  let newValueF32 =`, i = `;
                  let newValue = bitcast<i32>(newValueF32);
                  let res = atomicCompareExchangeWeak(&${e}, oldValue, newValue);
                  if res.exchanged {
                    break;
                  }
                  oldValue = res.old_value;
                }
              }`;
    switch (t) {
      case "none":
        return `${e}=${r};`;
      case "add":
        return n === "i32" || n === "u32" ? `atomicAdd(&${e}, bitcast<${n}>(${r}));` : `
              ${o}bitcast<${n}>(oldValue) + (${r})${i}`;
      case "max":
        return n === "i32" || n === "u32" ? `atomicMax(&${e}, bitcast<${n}>(${r}));` : `
                ${o}max(bitcast<f32>(oldValue), (${r}))${i}`;
      case "min":
        return n === "i32" || n === "u32" ? `atomicMin(&${e}, bitcast<${n}>(${r}));` : `${o}min(bitcast<${n}>(oldValue), (${r}))${i}`;
      case "mul":
        return `${o}(bitcast<${n}>(oldValue) * (${r}))${i}`;
      default:
        throw new Error(`Reduction ${t} is not supported.`);
    }
  }, jy = (t, e) => {
    let r = t[0].dims, n = t[1].dims, o = r, i = 1, u = Math.ceil(k.sizeToDimension(n, n.length - 1) / i), s = n[n.length - 1], d = k.sizeFromDimension(r, s), c = [{ type: 12, data: u }, { type: 12, data: s }, { type: 12, data: d }, ...W(t[1].dims, t[2].dims, o)], p = (f) => {
      let g = O("indices", t[1].dataType, t[1].dims.length), b = O("updates", t[2].dataType, t[2].dims.length, i), y = e.reduction !== "none" && e.reduction !== "" ? ou("output", t[0].dataType, o.length) : R("output", t[0].dataType, o.length, i);
      return `
      ${f.registerUniform("output_size", "u32").registerUniform("last_index_dimension", "u32").registerUniform("num_updates_elements", "u32").declareVariables(g, b, y)}
      ${f.mainStart()}
        ${f.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
  var data_offset = 0u;
  let indices_start = uniforms.last_index_dimension * global_idx;
  let indices_end = indices_start + uniforms.last_index_dimension;
  for (var i = indices_start; i < indices_end; i++) {
    var index = i32(indices[i].x);
    ${t[0].dims.length === 1 ? `
    let element_count_dim = uniforms.output_strides;
    let dim_value = uniforms.output_shape;` : `
    let element_count_dim = uniforms.output_strides[i - indices_start];
    let dim_value = uniforms.output_shape[i - indices_start];`}
    if (index >= 0) {
      if (index >= i32(dim_value)) {
        index = i32(dim_value - 1);
      }
    } else {
      if (index < -i32(dim_value)) {
        index = 0;
      } else {
        index += i32(dim_value);
      }
    }
    data_offset += u32((u32(index) * element_count_dim));
  }

  for (var i = 0u; i < uniforms.num_updates_elements; i++) {
    let value = updates[uniforms.num_updates_elements * global_idx + i];
    ${Ky(e.reduction, "output[data_offset + i]", "value", y.type.value)}
  }

      }`;
    };
    return { name: "ScatterND", shaderCache: { hint: `${e.cacheKey}_${e.reduction}`, inputDependencies: ["rank", "rank"] }, getRunData: () => ({ outputs: [{ dims: o, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(u / 64) }, programUniforms: c }), getShaderSource: p };
  }, Nc = (t) => Q({ reduction: t.reduction }), Vc = (t, e) => {
    t.compute(jy(t.inputs, e), { inputs: [t.inputs[1], t.inputs[2]], outputs: [] });
  };
});
var Zy;
var Qy;
var Yy;
var Wc;
var Xy;
var Jy;
var eb;
var tb;
var rb;
var nb;
var ob;
var ib;
var Gc;
var ab;
var sb;
var ub;
var db;
var lb;
var Hc;
var Fc;
var qc = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  Zy = (t, e) => {
    if (t.every((r) => r > 0 || (() => {
      throw new Error("Resize requires scales input values to be positive");
    })), t.length > 0) {
      if (e.mode === "linear") {
        if (!(t.length === 2 || t.length === 3 || t.length === 4 && t[0] === 1 && t[1] === 1 || t.length === 4 && t[0] === 1 && t[3] === 1 || t.length === 5 && t[0] === 1 && t[1] === 1)) throw new Error(`For linear mode, Resize requires scales to be 2D, 3D, 4D with either two outermost or one innermost and
            one outermost scale values equal to 1, or 5D with two outermost scale values equal to 1`);
      } else if (e.mode === "cubic" && !(t.length === 2 || t.length === 4 && t[0] === 1 && t[1] === 1 || t.length === 4 && t[0] === 1 && t[3] === 1)) throw new Error("Resize requires scales input size to be 2 or 4 for cubic mode");
    }
  }, Qy = (t, e, r) => {
    e.every((o) => o >= 0 && o < r || (() => {
      throw new Error("Resize requires axes input values to be positive and less than rank");
    }));
    let n = new Array(r).fill(1);
    return e.forEach((o, i) => n[o] = t[i]), n;
  }, Yy = (t, e, r, n, o, i) => {
    let [u, s, d] = r > 10 ? [1, 2, 3] : [-1, t.length > 1 ? 1 : -1, -1], c = t[0].dims.length;
    if (u > 0 && t.length > u && t[u].dims.length > 0) t[u].getFloat32Array().forEach((p) => i.push(p));
    else if (e.coordinateTransformMode === "tf_crop_and_resize") throw new Error("Resize requires RoI input to be specified when coordinateTransformMode is tfCropAndResize");
    if (s > 0 && t.length > s && t[s].dims.length === 1 && t[s].dims[0] > 0) {
      if (t[s].getFloat32Array().forEach((p) => n.push(p)), n.length !== 0 && n.length !== c && r >= 18 && n.length !== e.axes.length) throw new Error("Resize requires scales input size to be same as input rank or axes size for opset 18 and up");
      Zy(n, e), e.axes.length > 0 && Qy(n, e.axes, c).forEach((p, f) => n[f] = p);
    }
    if (d > 0 && t.length > d && t[d].dims.length === 1 && t[d].dims[0] > 0 && (t[d].getBigInt64Array().forEach((p) => o.push(Number(p))), o.length !== 0 && o.length !== c && r >= 18 && o.length !== e.axes.length)) throw new Error("Resize requires sizes input size to be same as input rank or axes size for opset 18 and up");
    if (e.axes.length > 0) {
      if (n.length !== 0 && n.length !== e.axes.length) throw new Error('Resize requires "scales" input size to be of axes rank when axes attributes is specified');
      if (o.length !== 0 && o.length !== e.axes.length) throw new Error('Resize requires "sizes" input size to be of rank axes rank when axes attributes is specified');
    }
    if (typeof n < "u" && typeof o < "u" && n.length > 0 && o.length > c) throw new Error("Resize requires only of scales or sizes to be specified");
  }, Wc = (t, e, r, n) => `
  // The whole part and the fractional part are calculated separately due to inaccuracy of floating
  // point division. As an example, f32(21) / f32(7) may evaluate to 2.99... instead of 3, causing an
  // offset-by-one error later in floor().
  let big = (${t}) * (${e});
  let whole = ${n}(big / (${r}));
  let fract = ${n}(big % (${r})) / ${n}(${r});
  return whole + fract;
`, Xy = (t, e) => `fn getOriginalCoordinateFromResizedCoordinate(xResized: u32, xScale: f32, lengthResized: u32,
     lengthOriginal: u32, roiStart: f32, roiEnd: f32) -> ${e} { ` + (() => {
    switch (t) {
      case "asymmetric":
        return `
          if (xScale < 1.0 || floor(xScale) != xScale) {
            return ${e}(xResized) / ${e}(xScale);
          } else {
            ${Wc("xResized", "lengthOriginal", "lengthResized", e)}
          }
        `;
      case "pytorch_half_pixel":
        return `if (lengthResized > 1) {
                    return (${e}(xResized) + 0.5) / ${e}(xScale) - 0.5;
                  } else {
                    return 0.0;
                  }`;
      case "tf_half_pixel_for_nn":
        return `return (${e}(xResized) + 0.5) / ${e}(xScale);`;
      case "align_corners":
        return `if (lengthResized == 1) {
                    return 0.0;
                  } else {
                    ${Wc("xResized", "lengthOriginal - 1", "lengthResized - 1", e)}
                  }`;
      case "tf_crop_and_resize":
        return `if (lengthResized > 1) {
                    return ${e}(roiStart) * ${e}(lengthOriginal - 1) +
                        (${e}(xResized) * ${e}(roiEnd - roiStart) * ${e}(lengthOriginal - 1)) /
                        ${e}(lengthResized - 1);
                  } else {
                    return 0.5 * ${e}(roiStart + roiEnd) * ${e}(lengthOriginal - 1);
                  }`;
      case "half_pixel_symmetric":
        return `const outputWidth = ${e}xScale * ${e}(lengthResized);
                  const adjustment = ${e}(lengthResized) / outputWidth;
                  const center = ${e}(lengthOriginal) / 2;
                  const offset = center * (1 - adjustment);
                  return offset + ((${e}(xResized) + 0.5) / ${e}(xScale)) - 0.5;`;
      case "half_pixel":
        return `return ((${e}(xResized) + 0.5) / ${e}(xScale)) - 0.5;`;
      default:
        throw new Error(`Coordinate transform mode ${t} is not supported`);
    }
  })() + "}", Jy = (t, e, r) => `fn getNearestPixelFromOriginal(xOriginal: ${r}, isDownSample: bool) -> ${r} {` + (() => {
    switch (t) {
      case "round_prefer_ceil":
        return "if (fract(xOriginal) == 0.5) {             return ceil(xOriginal);           } else {             return round(xOriginal);           }";
      case "floor":
        return "return floor(xOriginal);";
      case "ceil":
        return "return ceil(xOriginal);";
      case "round_prefer_floor":
        return "if (fract(xOriginal) == 0.5) {                     return floor(xOriginal);                   } else {                     return round(xOriginal);                   }";
      default:
        if (e < 11) return "if (isDownSample)                     {                       return ceil(xOriginal);                     } else {                       return xOriginal;                     }";
        throw new Error(`Nearest mode ${t} is not supported`);
    }
  })() + "}", eb = (t, e, r) => {
    let n = new Array(r).fill(0).concat(new Array(r).fill(1)), o = t.length === 0 ? n : t.slice();
    return e.length > 0 ? (e.forEach((i, u) => {
      n[i] = o[u], n[u + r] = o[e.length + u];
    }), n) : o;
  }, tb = (t, e, r, n) => {
    let o = [];
    if (r.length > 0) if (n.length > 0) {
      if (t.forEach((i) => o.push(i)), Math.max(...n) > t.length) throw new Error("axes is out of bound");
      n.forEach((i, u) => o[i] = r[u]);
    } else r.forEach((i) => o.push(i));
    else {
      if (e.length === 0) throw new Error("Resize requires either scales or sizes.");
      o = t.map((i, u) => Math.round(i * e[u]));
    }
    return o;
  }, rb = (t, e, r) => {
    let n = (() => {
      switch (r.keepAspectRatioPolicy) {
        case "not_larger":
          return r.axes.length > 0 ? Math.min(...r.axes.map((i) => e[i]), Number.MAX_VALUE) : Math.min(...e, Number.MAX_VALUE);
        case "not_smaller":
          return r.axes.length > 0 ? Math.max(...r.axes.map((i) => e[i]), Number.MIN_VALUE) : Math.max(...e, Number.MIN_VALUE);
        default:
          throw new Error(`Keep aspect ratio policy ${r.keepAspectRatioPolicy} is not supported`);
      }
    })();
    e.fill(1, 0, e.length);
    let o = t.slice();
    return r.axes.length > 0 ? (r.axes.forEach((i) => e[i] = n), r.axes.forEach((i) => o[i] = Math.round(t[i] * e[i]))) : (e.fill(n, 0, e.length), o.forEach((i, u) => o[u] = Math.round(i * e[u]))), o;
  }, nb = (t, e, r, n, o) => `
    fn calculateOriginalIndicesFromOutputIndices(output_indices: ${t.type.indices}) -> array<${t.type.value}, ${r.length}> {
      var original_indices: array<${t.type.value}, ${r.length}>;
      for (var i:u32 = 0; i < ${r.length}; i++) {
        var output_index = ${t.indicesGet("output_indices", "i")};
        var scale = ${K("uniforms.scales", "i", n)};
        var roi_low = ${K("uniforms.roi", "i", o)};
        var roi_hi = ${K("uniforms.roi", `i + ${e.length}`, o)};
        if (scale == 1.0) {
          original_indices[i] = ${t.type.value}(output_index);
        } else {
          var input_shape_i = ${K("uniforms.input_shape", "i", e.length)};
          var output_shape_i = ${K("uniforms.output_shape", "i", r.length)};
          original_indices[i] = getOriginalCoordinateFromResizedCoordinate(output_index, scale, output_shape_i,
                                                                           input_shape_i, roi_low, roi_hi);
        }
      }
      return original_indices;
    }`, ob = (t, e, r, n, o, i, u) => `
    fn calculateInputIndicesFromOutputIndices(output_indices: ${e.type.indices}) -> ${t.type.indices} {
      var input_indices: ${t.type.indices};
      for (var i:u32 = 0; i < ${n.length}; i++) {
        var output_index = ${e.indicesGet("output_indices", "i")};
        var input_index: u32;
        var scale = ${K("uniforms.scales", "i", o)};
        if (scale == 1.0) {
          input_index = output_index;
        } else {
          var roi_low = ${K("uniforms.roi", "i", i)};
          var roi_hi = ${K("uniforms.roi", `i + ${r.length}`, i)};
          var input_shape_i = ${K("uniforms.input_shape", "i", r.length)};
          var output_shape_i = ${K("uniforms.output_shape", "i", n.length)};
          var original_idx = getOriginalCoordinateFromResizedCoordinate(output_index, scale, output_shape_i,
                                                                        input_shape_i, roi_low, roi_hi);
          if (!${u} || (original_idx >= 0 && original_idx < ${e.type.value}(input_shape_i))) {
            if (original_idx < 0) {
              input_index = 0;
            } else if (original_idx > ${e.type.value}(input_shape_i - 1)) {
              input_index = input_shape_i - 1;
            } else {
              input_index = u32(getNearestPixelFromOriginal(original_idx, scale < 1));
            }
          } else {
            input_index = u32(original_idx);
          }
        }
        ${t.indicesSet("input_indices", "i", "input_index")}
      }
      return input_indices;
    }`, ib = (t, e) => `
    fn checkInputIndices(input_indices: ${t.type.indices}) -> bool {
      for (var i:u32 = 0; i < ${e.length}; i++) {
        var input_index = ${t.indicesGet("input_indices", "i")};
        if (input_index < 0 || input_index >= ${K("uniforms.input_shape", "i", e.length)}) {
          return false;
        }
      }
      return true;
    }`, Gc = (t, e, r, n) => t.rank > n ? `
    ${t.indicesSet("input_indices", e, "channel")};
    ${t.indicesSet("input_indices", r, "batch")};
` : "", ab = (t, e, r, n, o) => {
    let [u, s, d, c] = r.length === 2 ? [-1, 0, 1, -1] : [0, 2, 3, 1], p = t.type.value;
    return `
    fn getInputValue(batch: u32, channel: u32, row: u32, col: u32) -> ${p} {
      var input_indices: ${t.type.indices};
      ${t.indicesSet("input_indices", s, `max(0, min(row, ${r[s]} - 1))`)};
      ${t.indicesSet("input_indices", d, `max(0, min(col, ${r[d]} - 1))`)};
      ${Gc(t, c, u, 2)}
      return ${t.getByIndices("input_indices")};
    }

    fn bilinearInterpolation(output_indices: ${e.type.indices}) -> ${p} {
      var originalIndices = calculateOriginalIndicesFromOutputIndices(output_indices);
      var row:${p} = originalIndices[${s}];
      var col:${p} = originalIndices[${d}];
      ${n ? `if (row < 0 || row > (${r[s]} - 1) || col < 0 || col > (${r[d]} - 1)) {
        return ${o};
      }` : ""};
      row = max(0, min(row, ${r[s]} - 1));
      col = max(0, min(col, ${r[d]} - 1));
      var row1: u32 = u32(row);
      var col1: u32 = u32(col);
      var row2: u32 = u32(row + 1);
      var col2: u32 = u32(col + 1);
      var channel: u32 = ${r.length > 2 ? `u32(originalIndices[${c}])` : "0"};
      var batch: u32 =  ${r.length > 2 ? `u32(originalIndices[${u}])` : "0"};
      var x11: ${p} = getInputValue(batch, channel, row1, col1);
      var x12: ${p} = getInputValue(batch, channel, row1, col2);
      var x21: ${p} = getInputValue(batch, channel, row2, col1);
      var x22: ${p} = getInputValue(batch, channel, row2, col2);
      var dx1: ${p} = abs(row - ${p}(row1));
      var dx2: ${p} = abs(${p}(row2) - row);
      var dy1: ${p} = abs(col - ${p}(col1));
      var dy2: ${p} = abs(${p}(col2) - col);
      if (row1 == row2) {
        dx1 = 0.5;
        dx2 = 0.5;
      }
      if (col1 == col2) {
        dy1 = 0.5;
        dy2 = 0.5;
      }
      return (x11 * dx2 * dy2 + x12 * dx2 * dy1 + x21 * dx1 * dy2 + x22 * dx1 * dy1);
    }`;
  }, sb = (t, e, r, n, o, i, u, s, d, c) => {
    let p = r.length === 2, f = true, [g, b] = p ? [0, 1] : f ? [2, 3] : [1, 2], y = t.type.value, $ = (T) => {
      let _ = T === g ? "row" : "col";
      return `
      fn ${_}CubicInterpolation(input_indices: ${t.type.indices}, output_indices: ${e.type.indices}) -> ${y} {
        var output_index = ${e.indicesGet("output_indices", T)};
        var originalIdx: ${y} = getOriginalCoordinateFromResizedCoordinate(output_index, ${o[T]},
        ${n[T]}, ${r[T]}, ${i[T]}, ${i[T]} + ${r.length});
        var fractOriginalIdx: ${y} = originalIdx - floor(originalIdx);
        var coefs = getCubicInterpolationCoefs(fractOriginalIdx);

        if (${s} && (originalIdx < 0 || originalIdx > (${r[T]} - 1))) {
          return ${d};
        }
        var data: array<${y}, 4> = array<${y}, 4>(0.0, 0.0, 0.0, 0.0);
        for (var i: i32 = -1; i < 3; i++) {
          var ${_}: ${y} = originalIdx + ${y}(i);
          if (${_} < 0 || ${_} >= ${r[T]}) {
            ${c ? `coefs[i + 1] = 0.0;
                        continue;` : s ? `return ${d};` : `${_} = max(0, min(${_}, ${r[T]} - 1));`};
          }
        var input_indices_copy: ${t.type.indices} = input_indices;
          ${t.indicesSet("input_indices_copy", T, `u32(${_})`)};
          data[i + 1] = ${T === g ? t.getByIndices("input_indices_copy") : "rowCubicInterpolation(input_indices_copy, output_indices)"};
        }
        return cubicInterpolation1D(data, coefs);
      }`;
    };
    return `
    ${$(g)};
    ${$(b)};
  fn getCubicInterpolationCoefs(s: ${y}) -> array<${y}, 4> {
    var absS = abs(s);
    var coeffs: array<${y}, 4> = array<${y}, 4>(0.0, 0.0, 0.0, 0.0);
    var oneMinusAbsS: ${y} = 1.0 - absS;
    var twoMinusAbsS: ${y} = 2.0 - absS;
    var onePlusAbsS: ${y} = 1.0 + absS;
    coeffs[0] = ((${u} * onePlusAbsS - 5 * ${u}) * onePlusAbsS + 8 * ${u}) * onePlusAbsS - 4 * ${u};
    coeffs[1] = ((${u} + 2) * absS - (${u} + 3)) * absS * absS + 1;
    coeffs[2] = ((${u} + 2) * oneMinusAbsS - (${u} + 3)) * oneMinusAbsS * oneMinusAbsS + 1;
    coeffs[3] = ((${u} * twoMinusAbsS - 5 * ${u}) * twoMinusAbsS + 8 * ${u}) * twoMinusAbsS - 4 * ${u};
    return coeffs;
  }

  fn cubicInterpolation1D(x: array<${y}, 4>, coefs: array<${y}, 4>) -> ${y} {
    var coefsSum: ${y} = coefs[0] + coefs[1] + coefs[2] + coefs[3];
    return (x[0] * coefs[0] + x[1] * coefs[1]+ x[2] * coefs[2]+ x[3] * coefs[3]) / coefsSum;
  }

  fn bicubicInterpolation(output_indices: ${e.type.indices}) -> ${y} {
    var input_indices: ${t.type.indices} = output_indices;
    return colCubicInterpolation(input_indices, output_indices);
  }
    `;
  }, ub = (t, e, r, n, o) => {
    let [u, s, d, c, p] = r.length === 3 ? [-1, 0, 1, 2, -1] : [0, 2, 3, 4, 1], f = t.type.value;
    return `
    fn getInputValue(batch: u32, channel: u32, depth:u32, height: u32, width: u32) -> ${f} {
      var input_indices: ${t.type.indices};
      ${t.indicesSet("input_indices", s, `max(0, min(depth, ${r[s]} - 1))`)};
      ${t.indicesSet("input_indices", d, `max(0, min(height, ${r[d]} - 1))`)};
      ${t.indicesSet("input_indices", c, `max(0, min(width, ${r[c]} - 1))`)};
      ${Gc(t, p, u, 3)}
      return ${t.getByIndices("input_indices")};
    }

    fn trilinearInterpolation(output_indices: ${e.type.indices}) -> ${f} {
      var originalIndices = calculateOriginalIndicesFromOutputIndices(output_indices);
      var depth:${f} = originalIndices[${s}];
      var height:${f} = originalIndices[${d}];
      var width:${f} = originalIndices[${c}];
      ${n ? `if (depth < 0 || depth > (${r[s]} - 1) || height < 0 || height > (${r[d]} - 1) || width < 0 || (width > ${r[c]} - 1)) {
      return ${o};
        }` : ""};

    depth = max(0, min(depth, ${r[s]} - 1));
      height = max(0, min(height, ${r[d]} - 1));
      width = max(0, min(width, ${r[c]} - 1));
      var depth1: u32 = u32(depth);
      var height1: u32 = u32(height);
      var width1: u32 = u32(width);
      var depth2: u32 = u32(depth + 1);
      var height2: u32 = u32(height + 1);
      var width2: u32 = u32(width + 1);
      var channel: u32 = ${r.length > 3 ? `u32(originalIndices[${p}])` : "0"};
      var batch: u32 =  ${r.length > 3 ? `u32(originalIndices[${u}])` : "0"};

      var x111: ${f} = getInputValue(batch, channel, depth1, height1, width1);
      var x112: ${f} = getInputValue(batch, channel, depth1, height1, width2);
      var x121: ${f} = getInputValue(batch, channel, depth1, height2, width1);
      var x122: ${f} = getInputValue(batch, channel, depth1, height2, width2);
      var x211: ${f} = getInputValue(batch, channel, depth2, height1, width1);
      var x212: ${f} = getInputValue(batch, channel, depth2, height1, width2);
      var x221: ${f} = getInputValue(batch, channel, depth2, height2, width1);
      var x222: ${f} = getInputValue(batch, channel, depth2, height2, width2);
      var dx1: ${f} = abs(depth - ${f}(depth1));
      var dx2: ${f} = abs(${f}(depth2) - depth);
      var dy1: ${f} = abs(height - ${f}(height1));
      var dy2: ${f} = abs(${f}(height2) - height);
      var dz1: ${f} = abs(width - ${f}(width1));
      var dz2: ${f} = abs(${f}(width2) - width);
      if (depth1 == depth2) {
        dx1 = 0.5;
        dx2 = 0.5;
      }
      if (height1 == height2) {
        dy1 = 0.5;
        dy2 = 0.5;
      }
      if (width1 == width2) {
        dz1 = 0.5;
        dz2 = 0.5;
      }
      return (x111 * dx2 * dy2 * dz2 + x112 * dx2 * dy2 * dz1 + x121 * dx2 * dy1 *dz2 + x122 * dx2 * dy1 * dz1 +
              x211 * dx1 * dy2 * dz2 + x212 * dx1 * dy2 * dz1 + x221 * dx1 * dy1 *dz2 + x222 * dx1 * dy1 * dz1);
    }`;
  }, db = (t, e, r, n, o, i) => {
    let u = t.dims, s = eb(i, e.axes, u.length), d = tb(u, n, o, e.axes), c = n.slice();
    n.length === 0 && (c = u.map((w, S) => w === 0 ? 1 : d[S] / w), e.keepAspectRatioPolicy !== "stretch" && (d = rb(u, c, e)));
    let p = R("output", t.dataType, d.length), f = O("input", t.dataType, u.length), g = k.size(d), b = u.length === d.length && u.every((w, S) => w === d[S]), y = e.coordinateTransformMode === "tf_crop_and_resize", $ = e.extrapolationValue, T = f.type.value, _ = (w) => `
      ${b ? "" : `
      ${Xy(e.coordinateTransformMode, T)};
      ${(() => {
      switch (e.mode) {
        case "nearest":
          return `
              ${ib(f, u)};
              ${Jy(e.nearestMode, r, T)};
              ${ob(f, p, u, d, c.length, s.length, y)};
              `;
        case "linear":
          return `
              ${nb(p, u, d, c.length, s.length)};
              ${(() => {
            if (u.length === 2 || u.length === 4) return `${ab(f, p, u, y, $)}`;
            if (u.length === 3 || u.length === 5) return `${ub(f, p, u, y, $)}`;
            throw Error("Linear mode only supports input dims 2, 3, 4 and 5 are supported in linear mode.");
          })()};
            `;
        case "cubic":
          return `
            ${(() => {
            if (u.length === 2 || u.length === 4) return `${sb(f, p, u, d, c, s, e.cubicCoeffA, y, e.extrapolationValue, e.excludeOutside)}`;
            throw Error("Cubic mode only supports input dims 2 and 4 are supported in linear mode.");
          })()};
            `;
        default:
          throw Error("Invalid resize mode");
      }
    })()};
      `}
      ${w.registerUniform("output_size", "u32").registerUniform("scales", "f32", c.length).registerUniform("roi", "f32", s.length).declareVariables(f, p)}
      ${w.mainStart()}
        ${w.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
        ${b ? "output[global_idx] = input[global_idx];" : `
        let output_indices = ${p.offsetToIndices("global_idx")};
        var input_indices: ${f.type.indices};
        ${(() => {
      switch (e.mode) {
        case "nearest":
          return `input_indices = calculateInputIndicesFromOutputIndices(output_indices);
                if (checkInputIndices(input_indices)) {
                  output[global_idx] = ${f.getByIndices("input_indices")};
                } else {
                  output[global_idx] = ${e.extrapolationValue};
                }`;
        case "linear":
          return `output[global_idx] = ${u.length === 2 || u.length === 4 ? "bilinearInterpolation" : "trilinearInterpolation"}(output_indices);`;
        case "cubic":
          return "output[global_idx] = bicubicInterpolation(output_indices);";
        default:
          throw Error(`Unsupported resize mode: ${e.mode}`);
      }
    })()};
`}
      }`;
    return { name: "Resize", shaderCache: { hint: `${e.cacheKey}|${r}|${c.length > 0 ? e.mode === "cubic" ? c : c.length : ""}|${o.length > 0 ? o : ""}|${s.length > 0 ? s : ""}|${b}|${e.mode === "nearest" ? u.length : u}`, inputDependencies: ["rank"] }, getShaderSource: _, getRunData: () => ({ outputs: [{ dims: d, dataType: t.dataType }], dispatchGroup: { x: Math.ceil(g / 64) }, programUniforms: [{ type: 12, data: g }, { type: 1, data: c }, { type: 1, data: s }, ...W(u, d)] }) };
  }, lb = (t) => {
    let e = t.customDataBuffer;
    return new Uint32Array(e.buffer, e.byteOffset, 1)[0];
  }, Hc = (t, e) => {
    let r = [], n = [], o = [], i = lb(t);
    if (e.antialias !== 0) throw Error("Only default value (0) for Antialias attribute is supported");
    Yy(t.inputs, e, i, r, n, o), t.compute(db(t.inputs[0], e, i, r, n, o), { inputs: [0] });
  }, Fc = (t) => {
    let e = t.antialias, r = t.axes, n = t.coordinateTransformMode, o = t.cubicCoeffA, i = t.excludeOutside !== 0, u = t.extrapolationValue, s = t.keepAspectRatioPolicy, d = t.mode, c = t.nearestMode === "" ? "simple" : t.nearestMode;
    return Q({ antialias: e, axes: r, coordinateTransformMode: n, cubicCoeffA: o, excludeOutside: i, extrapolationValue: u, keepAspectRatioPolicy: s, mode: d, nearestMode: c });
  };
});
var cb;
var pb;
var Kc;
var jc = V(() => {
  "use strict";
  X();
  te();
  oe();
  cb = (t) => {
    if (!t || t.length < 3) throw new Error("layerNorm requires at least 3 inputs.");
    let e = t[0], r = t[1], n = t[2];
    if (e.dataType !== r.dataType || e.dataType !== n.dataType) throw new Error("All inputs must have the same data type");
    if (e.dims.length !== 3 && e.dims.length !== 2) throw new Error("Input must be 2D or 3D");
    if (r.dims.length !== 3 && r.dims.length !== 2) throw new Error("Skip must be 2D or 3D");
    let o = e.dims[e.dims.length - 1], i = e.dims[e.dims.length - 2];
    if (r.dims[r.dims.length - 1] !== o) throw new Error("Skip must have the same hidden size as input");
    if (r.dims[r.dims.length - 2] !== i) throw new Error("Skip must have the same sequence length as input");
    if (n.dims.length !== 1) throw new Error("Gamma must be 1D");
    if (n.dims[n.dims.length - 1] !== o) throw new Error("Gamma must have the same hidden size as input");
    if (t.length > 3) {
      let u = t[3];
      if (u.dims.length !== 1) throw new Error("Beta must be 1D");
      if (u.dims[u.dims.length - 1] !== o) throw new Error("Beta must have the same hidden size as input");
    }
    if (t.length > 4) {
      let u = t[4];
      if (u.dims.length !== 1) throw new Error("Bias must be 1D");
      if (u.dims[u.dims.length - 1] !== o) throw new Error("Bias must have the same hidden size as input");
    }
  }, pb = (t, e, r, n) => {
    let o = e.simplified, i = t[0].dims, u = k.size(i), s = i, d = u, c = i.slice(-1)[0], p = n ? i.slice(0, -1).concat(1) : [], f = !o && t.length > 3, g = t.length > 4, b = n && r > 1, y = n && r > 2, $ = r > 3, T = 64, _ = _e(c), w = [{ type: 12, data: d }, { type: 12, data: _ }, { type: 12, data: c }, { type: 1, data: e.epsilon }], S = (C) => {
      let E = [{ name: "output_size", type: "u32" }, { name: "components", type: "u32" }, { name: "hidden_size", type: "u32" }, { name: "epsilon", type: "f32" }], B = [O("x", t[0].dataType, t[0].dims, _), O("skip", t[1].dataType, t[1].dims, _), O("gamma", t[2].dataType, t[2].dims, _)];
      f && B.push(O("beta", t[3].dataType, t[3].dims, _)), g && B.push(O("bias", t[4].dataType, t[4].dims, _)), B.push(R("output", t[0].dataType, s, _)), b && B.push(R("mean_output", 1, p)), y && B.push(R("inv_std_output", 1, p)), $ && B.push(R("input_skip_bias_sum", t[0].dataType, s, _));
      let x = $e(t[0].dataType), U = $e(1, _);
      return `

      ${C.registerUniforms(E).declareVariables(...B)}
      var<workgroup> sum_shared : array<${U}, ${T}>;
      var<workgroup> sum_squared_shared : array<${U}, ${T}>;

      ${C.mainStart([T, 1, 1])}
        let ix = local_id.x;
        let iy = global_id.x / ${T};

        let hidden_size_vectorized: u32 = uniforms.hidden_size / uniforms.components;
        var stride = hidden_size_vectorized / ${T};
        let offset = ix * stride + iy * hidden_size_vectorized;
        let offset1d = stride * ix;
        if (ix == ${T - 1}) {
          stride = hidden_size_vectorized - stride * ix;
        }
        for (var i: u32 = 0; i < stride; i++) {
          let skip_value = skip[offset + i];
          let bias_value = ${g ? "bias[offset1d + i]" : x + "(0.0)"};
          let input_value = x[offset + i];
          let value = input_value + skip_value + bias_value;
          ${$ ? "input_skip_bias_sum[offset + i] = value;" : ""}
          output[offset + i] = value;
          let f32_value = ${Nt(x, _, "value")};
          sum_shared[ix] += f32_value;
          sum_squared_shared[ix] += f32_value * f32_value;
        }
        workgroupBarrier();

        var reduce_size : u32 = ${T};
        for (var curr_size = reduce_size >> 1;  curr_size > 0; curr_size = reduce_size >> 1) {
          reduce_size = curr_size + (reduce_size & 1);
          if (ix < curr_size) {
            sum_shared[ix] += sum_shared[ix + reduce_size];
            sum_squared_shared[ix] += sum_squared_shared[ix + reduce_size];
          }
          workgroupBarrier();
        }

        let sum = sum_shared[0];
        let square_sum = sum_squared_shared[0];
        let mean = ${Ze("sum", _)} / f32(uniforms.hidden_size);
        let inv_std_dev = inverseSqrt(${Ze("square_sum", _)} / f32(uniforms.hidden_size) ${o ? "" : "- mean * mean"} + uniforms.epsilon);
        ${b ? "mean_output[global_idx] = mean;" : ""}
        ${y ? "inv_std_output[global_idx] = inv_std_dev;" : ""}

        for (var i: u32 = 0; i < stride; i++) {
          output[offset + i] = (output[offset + i] ${o ? "" : `- ${x}(mean)`}) *
            ${x}(inv_std_dev) * gamma[offset1d + i]
            ${f ? "+ beta[offset1d + i]" : ""};
        }
      }`;
    }, I = [{ dims: s, dataType: t[0].dataType }];
    return r > 1 && I.push({ dims: p, dataType: 1 }), r > 2 && I.push({ dims: p, dataType: 1 }), r > 3 && I.push({ dims: i, dataType: t[0].dataType }), { name: "SkipLayerNormalization", shaderCache: { hint: `${_};${b};${y};${$}`, inputDependencies: t.map((C, E) => "type") }, getShaderSource: S, getRunData: () => ({ outputs: I, dispatchGroup: { x: Math.ceil(d / c) }, programUniforms: w }) };
  }, Kc = (t, e) => {
    cb(t.inputs);
    let n = [0];
    t.outputCount > 1 && n.push(-3), t.outputCount > 2 && n.push(-3), t.outputCount > 3 && n.push(3), t.compute(pb(t.inputs, e, t.outputCount, false), { outputs: n });
  };
});
var mb;
var xn;
var fb;
var Zc;
var hb;
var gb;
var Qc;
var Yc;
var Xc = V(() => {
  "use strict";
  X();
  te();
  Ie();
  oe();
  mb = (t, e) => {
    if (!t || t.length < 1) throw new Error("too few inputs");
    if (e.axes.length !== 0) {
      if (e.axes.length !== e.starts.length || e.axes.length !== e.ends.length) throw new Error("axes, starts and ends must have the same length");
    } else if (e.starts.length !== e.ends.length) throw new Error("starts and ends must have the same length");
    t.slice(1).forEach((r, n) => {
      if (t[n + 1].dataType !== 6 && t[n + 1].dataType !== 7) throw new Error(`Input ${n} must be an array of int32 or int64`);
    });
  }, xn = (t, e) => {
    let r = [];
    if (t.length > e) if (t[e].dataType === 7) t[e].getBigInt64Array().forEach((n) => r.push(Number(n)));
    else if (t[e].dataType === 6) t[e].getInt32Array().forEach((n) => r.push(Number(n)));
    else throw new Error(`Input ${e} must be an array of int32 or int64`);
    return r;
  }, fb = (t, e) => {
    if (t.length > 1) {
      let r = xn(t, 1), n = xn(t, 2), o = xn(t, 3);
      return o.length === 0 && (o = [...Array(t[0].dims.length).keys()]), Q({ starts: r, ends: n, axes: o });
    } else return e;
  }, Zc = (t, e, r, n, o) => {
    let i = t;
    return t < 0 && (i += r[n[e]]), o[e] < 0 ? Math.max(0, Math.min(i, r[n[e]] - 1)) : Math.max(0, Math.min(i, r[n[e]]));
  }, hb = (t, e, r) => `fn calculateInputIndices(output_indices: ${e.type.indices}) -> ${t.type.indices} {
          var input_indices: ${t.type.indices};
          var carry = 0u;
          for (var i = ${r.length - 1}; i >= 0; i--) {
            let input_shape_i = ${K("uniforms.input_shape", "i", r.length)};
            let steps_i = ${K("uniforms.steps", "i", r.length)};
            let signs_i = ${K("uniforms.signs", "i", r.length)};
            let starts_i = ${K("uniforms.starts", "i", r.length)};
            var output_index = ${e.indicesGet("output_indices", "i")};
            var input_index = output_index * steps_i + starts_i + carry;
            carry = input_index / input_shape_i;
            input_index = input_index % input_shape_i;
            if (signs_i < 0) {
              input_index = input_shape_i - input_index - 1u + starts_i;
            }
            ${t.indicesSet("input_indices", "i", "input_index")};
          }
          return input_indices;
      }`, gb = (t, e) => {
    let r = t[0].dims, n = k.size(r), o = e.axes.length > 0 ? k.normalizeAxes(e.axes, r.length) : [...Array(r.length).keys()], i = xn(t, 4);
    i.forEach((_) => _ !== 0 || (() => {
      throw new Error("step cannot be 0");
    })), i.length === 0 && (i = Array(o.length).fill(1));
    let u = e.starts.map((_, w) => Zc(_, w, r, o, i)), s = e.ends.map((_, w) => Zc(_, w, r, o, i));
    if (o.length !== u.length || o.length !== s.length) throw new Error("start, ends and axes should have the same number of elements");
    if (o.length !== r.length) for (let _ = 0; _ < r.length; ++_) o.includes(_) || (u.splice(_, 0, 0), s.splice(_, 0, r[_]), i.splice(_, 0, 1));
    let d = i.map((_) => Math.sign(_));
    i.forEach((_, w, S) => {
      if (_ < 0) {
        let I = (s[w] - u[w]) / _, C = u[w], E = C + I * i[w];
        u[w] = E, s[w] = C, S[w] = -_;
      }
    });
    let c = r.slice(0);
    o.forEach((_, w) => {
      c[_] = Math.ceil((s[_] - u[_]) / i[_]);
    });
    let p = { dims: c, dataType: t[0].dataType }, f = R("output", t[0].dataType, c.length), g = O("input", t[0].dataType, t[0].dims.length), b = k.size(c), y = [{ name: "outputSize", type: "u32" }, { name: "starts", type: "u32", length: u.length }, { name: "signs", type: "i32", length: d.length }, { name: "steps", type: "u32", length: i.length }], $ = [{ type: 12, data: b }, { type: 12, data: u }, { type: 6, data: d }, { type: 12, data: i }, ...W(t[0].dims, c)], T = (_) => `
      ${_.registerUniforms(y).declareVariables(g, f)}
        ${hb(g, f, r)}
        ${_.mainStart()}
          ${_.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.outputSize")}
          let output_indices = ${f.offsetToIndices("global_idx")};
          let input_indices = calculateInputIndices(output_indices);
          ${f.setByOffset("global_idx", g.getByIndices("input_indices"))}
      }`;
    return { name: "Slice", shaderCache: { hint: `${d.length}_${u.length}_${i.length}`, inputDependencies: ["rank"] }, getShaderSource: T, getRunData: () => ({ outputs: [p], dispatchGroup: { x: Math.ceil(n / 64) }, programUniforms: $ }) };
  }, Qc = (t, e) => {
    mb(t.inputs, e);
    let r = fb(t.inputs, e);
    t.compute(gb(t.inputs, r), { inputs: [0] });
  }, Yc = (t) => {
    let e = t.starts, r = t.ends, n = t.axes;
    return Q({ starts: e, ends: r, axes: n });
  };
});
var yb;
var bb;
var Jc;
var ep;
var tp = V(() => {
  "use strict";
  X();
  te();
  Ie();
  pt();
  oe();
  yb = (t) => {
    if (!t || t.length !== 1) throw new Error("Softmax op requires 1 input.");
  }, bb = (t, e) => {
    let r = t.inputs[0], n = r.dims, o = k.size(n), i = n.length, u = k.normalizeAxis(e.axis, i), s = u < n.length - 1, d, c = [];
    s ? (c = Array.from({ length: i }, (B, x) => x), c[u] = i - 1, c[i - 1] = u, d = t.compute(ze(r, c), { inputs: [r], outputs: [-1] })[0]) : d = r;
    let p = d.dims, f = p[i - 1], g = o / f, b = _e(f), y = f / b, $ = 64;
    g === 1 && ($ = 256);
    let T = (B, x) => x === 4 ? `max(max(${B}.x, ${B}.y), max(${B}.z, ${B}.w))` : x === 2 ? `max(${B}.x, ${B}.y)` : x === 3 ? `max(max(${B}.x, ${B}.y), ${B}.z)` : B, _ = O("x", d.dataType, d.dims, b), w = R("result", d.dataType, d.dims, b), S = _.type.value, I = $e(d.dataType) === "f32" ? `var threadMax = ${S}(-3.4028234663852886e+38f);` : `var threadMax = ${S}(-65504.0h);`, C = (B) => `
      var<workgroup> rowMaxShared : ${S};
      var<workgroup> rowSumShared : ${S};
      var<workgroup> threadShared : array<${S}, ${$}>;

      fn getValue(row: i32, col: i32, row_stride: i32) -> ${S} {
        let index = row * row_stride + col;
        return x[index];
      }

      fn setValue(row: i32, col: i32, row_stride: i32, value: ${S}) {
        let index = row * row_stride + col;
        result[index] = value;
      }
      ${B.registerUniform("packedCols", "i32").declareVariables(_, w)}
      ${B.mainStart($)}
        let gindex = i32(global_idx);
        let lindex = i32(local_idx);
        const wg = ${$};
        let row = gindex / wg;
        let cols = uniforms.packedCols;
        let row_stride : i32 = uniforms.packedCols;

        // find the rows max
        ${I}
        for (var col = lindex; col < cols; col += wg) {
          let value = getValue(row, col, row_stride);
          threadMax = max(threadMax, value);
        }
        if (lindex < cols) {
          threadShared[lindex] = threadMax;
        }
        workgroupBarrier();

        var reduceSize = min(cols, wg);
        for (var currSize = reduceSize >> 1;  currSize > 0; currSize = reduceSize >> 1) {
          reduceSize = currSize + (reduceSize & 1);
          if (lindex < currSize) {
            threadShared[lindex] = max(threadShared[lindex], threadShared[lindex + reduceSize]);
          }
          workgroupBarrier();
        }
        if (lindex == 0) {
          rowMaxShared = ${S}(${T("threadShared[0]", b)});
        }
        workgroupBarrier();

        // find the rows sum
        var threadSum = ${S}(0.0);
        for (var col = lindex; col < cols; col += wg) {
          let subExp = exp(getValue(row, col, row_stride) - rowMaxShared);
          threadSum += subExp;
        }
        threadShared[lindex] = threadSum;
        workgroupBarrier();

        for (var currSize = wg >> 1;  currSize > 0; currSize = currSize >> 1) {
          if (lindex < currSize) {
            threadShared[lindex] = threadShared[lindex] + threadShared[lindex + currSize];
          }
          workgroupBarrier();
        }
        if (lindex == 0) {
          rowSumShared = ${S}(${Ze("threadShared[0]", b)});
        }
        workgroupBarrier();

        // calculate final value for each element in the row
        for (var col = lindex; col < cols; col += wg) {
          var value = exp(getValue(row, col, row_stride) - rowMaxShared) / rowSumShared;
          // max operation protects against NaN since all values should be >=0
          value = max(value, ${S}(0.0));
          setValue(row, col, row_stride, value);
        }
      }`, E = t.compute({ name: "Softmax", shaderCache: { hint: `${b};${$}`, inputDependencies: ["type"] }, getRunData: () => ({ outputs: [{ dims: p, dataType: d.dataType }], dispatchGroup: { x: g }, programUniforms: [{ type: 6, data: y }] }), getShaderSource: C }, { inputs: [d], outputs: [s ? -1 : 0] })[0];
    s && t.compute(ze(E, c), { inputs: [E] });
  }, Jc = (t, e) => {
    yb(t.inputs), bb(t, e);
  }, ep = (t) => Q({ axis: t.axis });
});
var rp;
var _b;
var wb;
var vb;
var np;
var op = V(() => {
  "use strict";
  X();
  te();
  oe();
  rp = (t) => Array.from(t.getBigInt64Array(), Number), _b = (t) => {
    if (!t || t.length !== 2) throw new Error("Tile requires 2 inputs.");
    if (t[0].dataType !== 1 && t[0].dataType !== 10 && t[0].dataType !== 6 && t[0].dataType !== 12) throw new Error("Tile only support float, float16, int32, and uint32 data types");
    if (t[1].dataType !== 7) throw new Error("Tile `repeats` input should be of int64 data type");
    if (t[1].dims.length !== 1) throw new Error("Tile `repeats` input should be 1-D");
    if (rp(t[1]).length !== t[0].dims.length) throw new Error("Tile `repeats` input should have same number of elements as rank of input data tensor");
  }, wb = (t, e) => {
    let r = [];
    for (let n = 0; n < t.length; ++n) r.push(t[n] * e[n]);
    return r;
  }, vb = (t, e) => {
    let r = t[0].dims, n = e ?? rp(t[1]), o = wb(r, n), i = k.size(o), u = t[0].dataType, s = O("input", u, r.length), d = R("output", u, o.length), c = (p) => `
      const inputShape = ${s.indices(...r)};
      ${p.registerUniform("output_size", "u32").declareVariables(s, d)}
      ${p.mainStart()}
      ${p.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.output_size")}
      let output_indices = ${d.offsetToIndices("global_idx")};
      var input_indices: ${s.type.indices};
      for (var i = 0; i < ${r.length}; i++) {
        let input_dim_i = ${s.indicesGet("uniforms.input_shape", "i")};
        let input_dim_value = ${d.indicesGet("output_indices", "i")}  % input_dim_i;

        ${s.indicesSet("input_indices", "i", "input_dim_value")}
      }
      ${d.setByOffset("global_idx", s.getByIndices("input_indices"))}
    }`;
    return { name: "Tile", shaderCache: { hint: `${n}`, inputDependencies: ["rank"] }, getRunData: () => ({ outputs: [{ dims: o, dataType: t[0].dataType }], dispatchGroup: { x: Math.ceil(i / 64) }, programUniforms: [{ type: 12, data: i }, ...W(t[0].dims, o)] }), getShaderSource: c };
  }, np = (t) => {
    _b(t.inputs), t.compute(vb(t.inputs), { inputs: [0] });
  };
});
var $b;
var xb;
var ip;
var ap = V(() => {
  "use strict";
  X();
  te();
  oe();
  $b = (t, e, r, n, o) => {
    let i = R("output_data", o, r.length, 4), u = O("a_data", e[1].dataType, e[1].dims.length, 4), s = O("b_data", e[2].dataType, e[2].dims.length, 4), d = O("c_data", e[0].dataType, e[0].dims.length, 4), c, p = (f, g, b) => `select(${g}, ${f}, ${b})`;
    if (!n) c = i.setByOffset("global_idx", p(u.getByOffset("global_idx"), s.getByOffset("global_idx"), d.getByOffset("global_idx")));
    else {
      let f = (g, b, y = "") => {
        let $ = `a_data[index_a${b}][component_a${b}]`, T = `b_data[index_b${b}][component_b${b}]`, _ = `bool(c_data[index_c${b}] & (0xffu << (component_c${b} * 8)))`;
        return `
            let output_indices${b} = ${i.offsetToIndices(`global_idx * 4u + ${b}u`)};
            let offset_a${b} = ${u.broadcastedIndicesToOffset(`output_indices${b}`, i)};
            let offset_b${b} = ${s.broadcastedIndicesToOffset(`output_indices${b}`, i)};
            let offset_c${b} = ${d.broadcastedIndicesToOffset(`output_indices${b}`, i)};
            let index_a${b} = offset_a${b} / 4u;
            let index_b${b} = offset_b${b} / 4u;
            let index_c${b} = offset_c${b} / 4u;
            let component_a${b} = offset_a${b} % 4u;
            let component_b${b} = offset_b${b} % 4u;
            let component_c${b} = offset_c${b} % 4u;
            ${g}[${b}] = ${y}(${p($, T, _)});
          `;
      };
      o === 9 ? c = `
            var data = vec4<u32>(0);
            ${f("data", 0, "u32")}
            ${f("data", 1, "u32")}
            ${f("data", 2, "u32")}
            ${f("data", 3, "u32")}
            output_data[global_idx] = dot(vec4<u32>(0x1, 0x100, 0x10000, 0x1000000), vec4<u32>(data));` : c = `
            ${f("output_data[global_idx]", 0)}
            ${f("output_data[global_idx]", 1)}
            ${f("output_data[global_idx]", 2)}
            ${f("output_data[global_idx]", 3)}
          `;
    }
    return `
        ${t.registerUniform("vec_size", "u32").declareVariables(d, u, s, i)}
        ${t.mainStart()}
        ${t.guardAgainstOutOfBoundsWorkgroupSizes("uniforms.vec_size")}
        ${c}
      }`;
  }, xb = (t) => {
    let e = t[1].dims, r = t[2].dims, n = t[0].dims, o = t[1].dataType, i = !(k.areEqual(e, r) && k.areEqual(r, n)), u = e, s = k.size(e);
    if (i) {
      let c = ot.calcShape(ot.calcShape(e, r, false), n, false);
      if (!c) throw new Error("Can't perform where op on the given tensors");
      u = c, s = k.size(u);
    }
    let d = Math.ceil(s / 4);
    return { name: "Where", shaderCache: { inputDependencies: ["rank", "rank", "rank"] }, getShaderSource: (c) => $b(c, t, u, i, o), getRunData: () => ({ outputs: [{ dims: u, dataType: o }], dispatchGroup: { x: Math.ceil(s / 64 / 4) }, programUniforms: [{ type: 12, data: d }, ...W(n, e, r, u)] }) };
  }, ip = (t) => {
    t.compute(xb(t.inputs));
  };
});
var sp;
var up = V(() => {
  "use strict";
  Du();
  ln();
  Mu();
  Uu();
  Sd();
  zd();
  Ud();
  el();
  sl();
  ll();
  ml();
  vl();
  Il();
  El();
  Pl();
  Bl();
  Rl();
  Vl();
  Gl();
  ql();
  Zl();
  oc();
  sc();
  dc();
  cc();
  fc();
  Vo();
  gc();
  Dc();
  Mc();
  Uc();
  Lc();
  un();
  qc();
  Go();
  jc();
  Xc();
  tp();
  Wo();
  op();
  pt();
  pn();
  ap();
  sp = /* @__PURE__ */ new Map([["Abs", [Nu]], ["Acos", [Vu]], ["Acosh", [Lu]], ["Add", [Td]], ["ArgMax", [Ou, Io]], ["ArgMin", [Pu, Io]], ["Asin", [Wu]], ["Asinh", [Gu]], ["Atan", [Hu]], ["Atanh", [Fu]], ["Attention", [Bu]], ["AveragePool", [Sc, xc]], ["BatchNormalization", [zu]], ["BiasAdd", [Ru]], ["BiasSplitGelu", [xd]], ["Cast", [Ku, qu]], ["Ceil", [Zu]], ["Clip", [ju]], ["Concat", [Md, Rd]], ["Conv", [zo, Bo]], ["ConvTranspose", [al, ol]], ["Cos", [Qu]], ["Cosh", [Yu]], ["CumSum", [ul, dl]], ["DepthToSpace", [cl, pl]], ["DequantizeLinear", [Bc, zc]], ["DFT", [_l, wl]], ["Div", [Id]], ["Einsum", [Sl, Tl]], ["Elu", [Xu, pr]], ["Equal", [Ad]], ["Erf", [Ju]], ["Exp", [ed]], ["Expand", [Cl]], ["FastGelu", [kl]], ["Floor", [td]], ["FusedConv", [zo, Bo]], ["Gather", [Dl, Ol]], ["GatherElements", [Wl, Ll]], ["GatherBlockQuantized", [Ul, Nl]], ["GatherND", [zl, Ml]], ["Gelu", [rd]], ["Gemm", [Fl, Hl]], ["GlobalAveragePool", [Ac, Ic]], ["GlobalMaxPool", [Oc, Pc]], ["Greater", [Pd]], ["GreaterOrEqual", [Dd]], ["GridSample", [Kl, jl]], ["GroupQueryAttention", [nc]], ["HardSigmoid", [ld, dd]], ["HardSwish", [cd]], ["InstanceNormalization", [ac]], ["LayerNormalization", [uc]], ["LeakyRelu", [nd, pr]], ["Less", [Od]], ["LessOrEqual", [Bd]], ["Log", [wd]], ["MatMul", [lc]], ["MatMulNBits", [pc, mc]], ["MaxPool", [Ec, kc]], ["Mul", [Cd]], ["MultiHeadAttention", [Xl, Yl]], ["Neg", [id]], ["Not", [od]], ["Pad", [hc]], ["Pow", [Ed]], ["QuickGelu", [vd, pr]], ["Range", [Rc]], ["Reciprocal", [ad]], ["ReduceMin", [Tu]], ["ReduceMean", [wu]], ["ReduceMax", [Su]], ["ReduceSum", [Au]], ["ReduceProd", [Iu]], ["ReduceL1", [vu]], ["ReduceL2", [$u]], ["ReduceLogSum", [Eu]], ["ReduceLogSumExp", [xu]], ["ReduceSumSquare", [Cu]], ["Relu", [sd]], ["Resize", [Hc, Fc]], ["RotaryEmbedding", [tc]], ["ScatterND", [Vc, Nc]], ["Sigmoid", [ud]], ["Sin", [pd]], ["Sinh", [md]], ["Slice", [Qc, Yc]], ["SkipLayerNormalization", [Kc]], ["Split", [Jl, ec]], ["Sqrt", [fd]], ["Softmax", [Jc, ep]], ["Sub", [kd]], ["Tan", [hd]], ["Tanh", [yd]], ["ThresholdedRelu", [_d, pr]], ["Tile", [np]], ["Transpose", [su, uu]], ["Where", [ip]]]);
});
var Sn;
var dp = V(() => {
  "use strict";
  Ve();
  nt();
  oe();
  Sn = class {
    constructor(e) {
      this.backend = e;
      this.repo = /* @__PURE__ */ new Map(), this.attributesBound = false;
    }
    getArtifact(e) {
      return this.repo.get(e);
    }
    setArtifact(e, r) {
      this.repo.set(e, r);
    }
    run(e, r, n, o, i) {
      Re(e.programInfo.name);
      let u = this.backend.device, s = this.backend.getComputePassEncoder();
      this.backend.writeTimestamp(this.backend.pendingDispatchNumber * 2);
      let d = [];
      for (let p of r) d.push({ binding: d.length, resource: { buffer: p.buffer } });
      for (let p of n) d.push({ binding: d.length, resource: { buffer: p.buffer } });
      i && d.push({ binding: d.length, resource: i });
      let c = u.createBindGroup({ layout: e.computePipeline.getBindGroupLayout(0), entries: d, label: e.programInfo.name });
      if (this.backend.sessionStatus === "capturing") {
        let p = { kernelId: this.backend.currentKernelId, computePipeline: e.computePipeline, bindGroup: c, dispatchGroup: o };
        this.backend.capturedCommandList.get(this.backend.currentSessionId).push(p);
      }
      s.setPipeline(e.computePipeline), s.setBindGroup(0, c), s.dispatchWorkgroups(...o), this.backend.writeTimestamp(this.backend.pendingDispatchNumber * 2 + 1), this.backend.pendingDispatchNumber++, (this.backend.pendingDispatchNumber >= this.backend.maxDispatchNumber || this.backend.queryType === "at-passes") && this.backend.endComputePass(), this.backend.pendingDispatchNumber >= this.backend.maxDispatchNumber && this.backend.flush(), Me(e.programInfo.name);
    }
    dispose() {
    }
    build(e, r) {
      Re(e.name);
      let n = this.backend.device, o = [];
      [{ feature: "shader-f16", extension: "f16" }, { feature: "subgroups", extension: "subgroups" }].forEach((f) => {
        n.features.has(f.feature) && o.push(`enable ${f.extension};`);
      });
      let u = iu(r, this.backend.device.limits), s = e.getShaderSource(u), d = `${o.join(`
`)}
${u.additionalImplementations}
${s}`, c = n.createShaderModule({ code: d, label: e.name });
      ae("verbose", () => `[WebGPU] ${e.name} shader code: ${d}`);
      let p = n.createComputePipeline({ compute: { module: c, entryPoint: "main" }, layout: "auto", label: e.name });
      return Me(e.name), { programInfo: e, computePipeline: p, uniformVariablesInfo: u.variablesInfo };
    }
    normalizeDispatchGroupSize(e) {
      let r = typeof e == "number" ? e : e.x, n = typeof e == "number" ? 1 : e.y || 1, o = typeof e == "number" ? 1 : e.z || 1, i = this.backend.device.limits.maxComputeWorkgroupsPerDimension;
      if (r <= i && n <= i && o <= i) return [r, n, o];
      let u = r * n * o, s = Math.ceil(Math.sqrt(u));
      if (s > i) {
        if (s = Math.ceil(Math.cbrt(u)), s > i) throw new Error("Total dispatch size exceeds WebGPU maximum.");
        return [s, s, s];
      } else return [s, s, 1];
    }
  };
});
var lp = {};
Ht(lp, { WebGpuBackend: () => Fo });
var Sb;
var Tb;
var Ho;
var Fo;
var cp = V(() => {
  "use strict";
  Ve();
  X();
  nt();
  ho();
  nu();
  up();
  dp();
  Sb = (t, e) => {
    if (e.length !== t.length) throw new Error(`inputDependencies length ${e.length} is not equal to inputTensors length ${t.length}.`);
    let r = [];
    for (let n = 0; n < t.length; ++n) {
      let o = t[n].dataType;
      switch (e[n]) {
        case "none": {
          r.push("");
          break;
        }
        case "type": {
          r.push(`${o}`);
          break;
        }
        case "rank": {
          let i = t[n].dims.length;
          r.push(`${o};${i}`);
          break;
        }
        case "dims": {
          let i = t[n].dims.join(",");
          r.push(`${o};${i}`);
          break;
        }
        default:
          throw new Error(`unsupported input dependency: ${e[n]}`);
      }
    }
    return r.join("|");
  }, Tb = (t, e, r) => {
    let n = t.name;
    return t.shaderCache?.hint && (n += "[" + t.shaderCache.hint + "]"), n += ":" + r + `:${Sb(e, t.shaderCache?.inputDependencies ?? new Array(e.length).fill("dims"))}`, n;
  }, Ho = class {
    constructor(e) {
      e && (this.architecture = e.architecture, this.vendor = e.vendor);
    }
    isArchitecture(e) {
      return this.architecture === e;
    }
    isVendor(e) {
      return this.vendor === e;
    }
  }, Fo = class {
    constructor() {
      this.currentSessionId = null;
      this.currentKernelId = null;
      this.commandEncoder = null;
      this.computePassEncoder = null;
      this.maxDispatchNumber = 16;
      this.pendingDispatchNumber = 0;
      this.pendingKernels = [];
      this.pendingQueries = /* @__PURE__ */ new Map();
      this.sessionStatus = "default";
      this.capturedCommandList = /* @__PURE__ */ new Map();
      this.capturedPendingKernels = /* @__PURE__ */ new Map();
      this.sessionExternalDataMapping = /* @__PURE__ */ new Map();
    }
    get currentKernelCustomData() {
      if (this.currentKernelId === null) throw new Error("currentKernelCustomData(): currentKernelId is null. (should not happen)");
      let e = this.kernelCustomData.get(this.currentKernelId);
      return e || (e = {}, this.kernelCustomData.set(this.currentKernelId, e)), e;
    }
    async initialize(e, r) {
      this.env = e;
      let n = [], o = { requiredLimits: { maxComputeWorkgroupStorageSize: r.limits.maxComputeWorkgroupStorageSize, maxComputeWorkgroupsPerDimension: r.limits.maxComputeWorkgroupsPerDimension, maxStorageBufferBindingSize: r.limits.maxStorageBufferBindingSize, maxBufferSize: r.limits.maxBufferSize, maxComputeInvocationsPerWorkgroup: r.limits.maxComputeInvocationsPerWorkgroup, maxComputeWorkgroupSizeX: r.limits.maxComputeWorkgroupSizeX, maxComputeWorkgroupSizeY: r.limits.maxComputeWorkgroupSizeY, maxComputeWorkgroupSizeZ: r.limits.maxComputeWorkgroupSizeZ }, requiredFeatures: n }, i = (d) => r.features.has(d) && n.push(d) && true;
      i("chromium-experimental-timestamp-query-inside-passes") || i("timestamp-query"), i("shader-f16"), i("subgroups"), this.device = await r.requestDevice(o);
      let u = r, s = r.info ?? (typeof u.requestAdapterInfo == "function" ? await u.requestAdapterInfo() : void 0);
      this.adapterInfo = new Ho(s), this.gpuDataManager = ru(this), this.programManager = new Sn(this), this.kernels = /* @__PURE__ */ new Map(), this.kernelPersistentData = /* @__PURE__ */ new Map(), this.kernelCustomData = /* @__PURE__ */ new Map(), Yr(e.logLevel, !!e.debug), this.device.onuncapturederror = (d) => {
        d.error instanceof GPUValidationError && console.error(`An uncaught WebGPU validation error was raised: ${d.error.message}`);
      }, Object.defineProperty(this.env.webgpu, "device", { value: this.device, writable: false, enumerable: true, configurable: true }), Object.defineProperty(this.env.webgpu, "adapter", { value: r, writable: false, enumerable: true, configurable: false }), this.setQueryType();
    }
    dispose() {
      typeof this.querySet < "u" && this.querySet.destroy(), this.gpuDataManager.dispose(), this.device && this.env?.webgpu && this.device.lost.then(() => {
        delete this.env.webgpu.device;
      });
    }
    getCommandEncoder() {
      return this.commandEncoder || (this.commandEncoder = this.device.createCommandEncoder()), this.commandEncoder;
    }
    getComputePassEncoder() {
      if (!this.computePassEncoder) {
        let e = this.getCommandEncoder(), r = {};
        this.queryType === "at-passes" && (r.timestampWrites = { querySet: this.querySet, beginningOfPassWriteIndex: this.pendingDispatchNumber * 2, endOfPassWriteIndex: this.pendingDispatchNumber * 2 + 1 }), this.computePassEncoder = e.beginComputePass(r);
      }
      return this.computePassEncoder;
    }
    endComputePass() {
      this.computePassEncoder && (this.computePassEncoder.end(), this.computePassEncoder = null);
    }
    flush() {
      if (!this.commandEncoder) return;
      Re(), this.endComputePass();
      let e;
      this.queryType !== "none" && (this.commandEncoder.resolveQuerySet(this.querySet, 0, this.pendingDispatchNumber * 2, this.queryResolveBuffer, 0), e = this.device.createBuffer({ size: this.pendingDispatchNumber * 2 * 8, usage: GPUBufferUsage.MAP_READ | GPUBufferUsage.COPY_DST }), this.pendingQueries.set(e, this.pendingKernels), this.pendingKernels = [], this.commandEncoder.copyBufferToBuffer(this.queryResolveBuffer, 0, e, 0, this.pendingDispatchNumber * 2 * 8)), this.device.queue.submit([this.commandEncoder.finish()]), this.gpuDataManager.refreshPendingBuffers(), this.commandEncoder = null, this.pendingDispatchNumber = 0, this.queryType !== "none" && e.mapAsync(GPUMapMode.READ).then(() => {
        let r = new BigUint64Array(e.getMappedRange()), n = this.pendingQueries.get(e);
        for (let o = 0; o < r.length / 2; o++) {
          let i = n[o], u = i.kernelId, s = this.kernels.get(u), d = s.kernelType, c = s.kernelName, p = i.programName, f = i.inputTensorViews, g = i.outputTensorViews, b = r[o * 2], y = r[o * 2 + 1];
          typeof this.queryTimeBase > "u" && (this.queryTimeBase = b);
          let $ = Number(b - this.queryTimeBase), T = Number(y - this.queryTimeBase);
          if (!Number.isSafeInteger($) || !Number.isSafeInteger(T)) throw new RangeError("incorrect timestamp range");
          if (this.env.webgpu.profiling?.ondata) this.env.webgpu.profiling.ondata({ version: 1, inputsMetadata: f.map((_) => ({ dims: _.dims, dataType: rt(_.dataType) })), outputsMetadata: g.map((_) => ({ dims: _.dims, dataType: rt(_.dataType) })), kernelId: u, kernelType: d, kernelName: c, programName: p, startTime: $, endTime: T });
          else {
            let _ = "";
            f.forEach((S, I) => {
              _ += `input[${I}]: [${S.dims}] | ${rt(S.dataType)}, `;
            });
            let w = "";
            g.forEach((S, I) => {
              w += `output[${I}]: [${S.dims}] | ${rt(S.dataType)}, `;
            }), console.log(`[profiling] kernel "${u}|${d}|${c}|${p}" ${_}${w}start time: ${$} ns, execution time: ${T - $} ns`);
          }
          Or("GPU", `${p}::${b}::${y}`);
        }
        e.unmap(), this.pendingQueries.delete(e);
      }), Me();
    }
    run(e, r, n, o, i, u) {
      Re(e.name);
      let s = [];
      for (let S = 0; S < r.length; ++S) {
        let I = r[S].data;
        if (I === 0) continue;
        let C = this.gpuDataManager.get(I);
        if (!C) throw new Error(`no GPU data for input: ${I}`);
        s.push(C);
      }
      let { outputs: d, dispatchGroup: c, programUniforms: p } = e.getRunData(r), f = n.length === 0 ? d.map((S, I) => I) : n;
      if (f.length !== d.length) throw new Error(`Output size ${f.length} must be equal to ${d.length}.`);
      let g = [], b = [];
      for (let S = 0; S < d.length; ++S) {
        if (!Number.isInteger(f[S]) || f[S] < -3 || f[S] >= u) throw new Error(`Invalid output index: ${f[S]}`);
        if (f[S] === -3) continue;
        let I = f[S] === -1, C = f[S] === -2, E = I || C ? i(d[S].dataType, d[S].dims) : o(f[S], d[S].dataType, d[S].dims);
        if (g.push(E), E.data === 0) continue;
        let B = this.gpuDataManager.get(E.data);
        if (!B) throw new Error(`no GPU data for output: ${E.data}`);
        if (I && this.temporaryData.push(B), C) {
          let x = this.kernelPersistentData.get(this.currentKernelId);
          x || (x = [], this.kernelPersistentData.set(this.currentKernelId, x)), x.push(B);
        }
        b.push(B);
      }
      if (s.length !== r.length || b.length !== g.length) {
        if (b.length === 0) return Me(e.name), g;
        throw new Error(`Program ${e.name} has zero-sized tensor(s) in inputs or outputs. This is not supported now.`);
      }
      let y;
      if (p) {
        let S = 0, I = [];
        p.forEach((x) => {
          let U = typeof x.data == "number" ? [x.data] : x.data;
          if (U.length === 0) return;
          let N = x.type === 10 ? 2 : 4, F, Z;
          x.type === 10 ? (Z = U.length > 4 ? 16 : U.length > 2 ? 8 : U.length * N, F = U.length > 4 ? 16 : N * U.length) : (Z = U.length <= 2 ? U.length * N : 16, F = 16), S = Math.ceil(S / Z) * Z, I.push(S);
          let ee = x.type === 10 ? 8 : 4;
          S += U.length > 4 ? Math.ceil(U.length / ee) * F : U.length * N;
        });
        let C = 16;
        S = Math.ceil(S / C) * C;
        let E = new ArrayBuffer(S);
        p.forEach((x, U) => {
          let N = I[U], F = typeof x.data == "number" ? [x.data] : x.data;
          if (x.type === 6) new Int32Array(E, N, F.length).set(F);
          else if (x.type === 12) new Uint32Array(E, N, F.length).set(F);
          else if (x.type === 10) new Uint16Array(E, N, F.length).set(F);
          else if (x.type === 1) new Float32Array(E, N, F.length).set(F);
          else throw new Error(`Unsupported uniform type: ${rt(x.type)}`);
        });
        let B = this.gpuDataManager.create(S, GPUBufferUsage.COPY_DST | GPUBufferUsage.UNIFORM);
        this.device.queue.writeBuffer(B.buffer, 0, E, 0, S), this.gpuDataManager.release(B.id), y = { offset: 0, size: S, buffer: B.buffer };
      }
      let $ = this.programManager.normalizeDispatchGroupSize(c), T = $[1] === 1 && $[2] === 1, _ = Tb(e, r, T), w = this.programManager.getArtifact(_);
      if (w || (w = this.programManager.build(e, $), this.programManager.setArtifact(_, w), ae("info", () => `[artifact] key: ${_}, programName: ${e.name}`)), p && w.uniformVariablesInfo) {
        if (p.length !== w.uniformVariablesInfo.length) throw new Error(`Uniform variables count mismatch: expect ${w.uniformVariablesInfo.length}, got ${p.length} in program "${w.programInfo.name}".`);
        for (let S = 0; S < p.length; S++) {
          let I = p[S], C = I.type, E = typeof I.data == "number" ? 1 : I.data.length, [B, x] = w.uniformVariablesInfo[S];
          if (C !== B || E !== x) throw new Error(`Uniform variable ${S} mismatch: expect type ${B} with size ${x}, got type ${C} with size ${E} in program "${w.programInfo.name}".`);
        }
      }
      if (ae("info", () => `[ProgramManager] run "${e.name}" (key=${_}) with ${$[0]}x${$[1]}x${$[2]}`), this.queryType !== "none" || this.sessionStatus === "capturing") {
        let S = { kernelId: this.currentKernelId, programName: w.programInfo.name, inputTensorViews: r, outputTensorViews: g };
        this.pendingKernels.push(S), this.sessionStatus === "capturing" && this.capturedPendingKernels.get(this.currentSessionId).push(S);
      }
      return this.programManager.run(w, s, b, $, y), Me(e.name), g;
    }
    upload(e, r) {
      this.gpuDataManager.upload(e, r);
    }
    memcpy(e, r) {
      this.gpuDataManager.memcpy(e, r);
    }
    async download(e, r) {
      await this.gpuDataManager.download(e, r);
    }
    alloc(e) {
      return this.gpuDataManager.create(e).id;
    }
    free(e) {
      return this.gpuDataManager.release(e);
    }
    createKernel(e, r, n, o) {
      let i = sp.get(e);
      if (!i) throw new Error(`kernel not implemented: ${e}`);
      let u = { kernelType: e, kernelName: o, kernelEntry: i[0], attributes: [i[1], n] };
      this.kernels.set(r, u);
    }
    releaseKernel(e) {
      let r = this.kernelPersistentData.get(e);
      if (r) {
        for (let n of r) this.gpuDataManager.release(n.id);
        this.kernelPersistentData.delete(e);
      }
      this.kernelCustomData.delete(e), this.kernels.delete(e);
    }
    computeKernel(e, r, n) {
      let o = this.kernels.get(e);
      if (!o) throw new Error(`kernel not created: ${e}`);
      let i = o.kernelType, u = o.kernelName, s = o.kernelEntry, d = o.attributes;
      if (this.currentKernelId !== null) throw new Error(`kernel "[${i}] ${u}" is not allowed to be called recursively`);
      this.currentKernelId = e, d[0] && (d[1] = d[0](d[1]), d[0] = void 0), ae("info", () => `[WebGPU] Start to run kernel "[${i}] ${u}"...`);
      let c = this.env.debug;
      this.temporaryData = [];
      try {
        return c && this.device.pushErrorScope("validation"), s(r, d[1]), 0;
      } catch (p) {
        return n.push(Promise.resolve(`[WebGPU] Kernel "[${i}] ${u}" failed. ${p}`)), 1;
      } finally {
        c && n.push(this.device.popErrorScope().then((p) => p ? `GPU validation error for kernel "[${i}] ${u}": ${p.message}` : null));
        for (let p of this.temporaryData) this.gpuDataManager.release(p.id);
        this.temporaryData = [], this.currentKernelId = null;
      }
    }
    registerBuffer(e, r, n, o) {
      let i = this.sessionExternalDataMapping.get(e);
      i || (i = /* @__PURE__ */ new Map(), this.sessionExternalDataMapping.set(e, i));
      let u = i.get(r), s = this.gpuDataManager.registerExternalBuffer(n, o, u);
      return i.set(r, [s, n]), s;
    }
    unregisterBuffers(e) {
      let r = this.sessionExternalDataMapping.get(e);
      r && (r.forEach((n) => this.gpuDataManager.unregisterExternalBuffer(n[0])), this.sessionExternalDataMapping.delete(e));
    }
    getBuffer(e) {
      let r = this.gpuDataManager.get(e);
      if (!r) throw new Error(`no GPU data for buffer: ${e}`);
      return r.buffer;
    }
    createDownloader(e, r, n) {
      return async () => {
        let o = await wo(this, e, r);
        return Jr(o.buffer, n);
      };
    }
    writeTimestamp(e) {
      this.queryType === "inside-passes" && this.computePassEncoder.writeTimestamp(this.querySet, e);
    }
    setQueryType() {
      this.queryType = "none", (this.env.webgpu.profiling?.mode === "default" || (typeof this.env.trace > "u" ? this.env.wasm.trace : this.env.trace)) && (this.device.features.has("chromium-experimental-timestamp-query-inside-passes") ? this.queryType = "inside-passes" : this.device.features.has("timestamp-query") && (this.queryType = "at-passes"), this.queryType !== "none" && typeof this.querySet > "u" && (this.querySet = this.device.createQuerySet({ type: "timestamp", count: this.maxDispatchNumber * 2 }), this.queryResolveBuffer = this.device.createBuffer({ size: this.maxDispatchNumber * 2 * 8, usage: GPUBufferUsage.COPY_SRC | GPUBufferUsage.QUERY_RESOLVE })));
    }
    captureBegin() {
      ae("info", "captureBegin"), this.capturedCommandList.get(this.currentSessionId) || this.capturedCommandList.set(this.currentSessionId, []), this.capturedPendingKernels.get(this.currentSessionId) || this.capturedPendingKernels.set(this.currentSessionId, []), this.flush(), this.sessionStatus = "capturing";
    }
    captureEnd() {
      ae("info", "captureEnd"), this.flush(), this.sessionStatus = "default";
    }
    replay() {
      ae("info", "replay"), this.sessionStatus = "replaying";
      let e = this.capturedCommandList.get(this.currentSessionId), r = this.capturedPendingKernels.get(this.currentSessionId), n = e.length;
      this.pendingKernels = [];
      for (let o = 0; o < n; o++) {
        let i = this.getComputePassEncoder(), u = e[o];
        this.writeTimestamp(this.pendingDispatchNumber * 2), i.setPipeline(u.computePipeline), i.setBindGroup(0, u.bindGroup), i.dispatchWorkgroups(...u.dispatchGroup), this.writeTimestamp(this.pendingDispatchNumber * 2 + 1), this.pendingDispatchNumber++, this.queryType !== "none" && this.pendingKernels.push(r[o]), (this.pendingDispatchNumber >= this.maxDispatchNumber || this.queryType === "at-passes") && this.endComputePass(), this.pendingDispatchNumber >= this.maxDispatchNumber && this.flush();
      }
      this.flush(), this.sessionStatus = "default";
    }
    onCreateSession() {
      this.gpuDataManager.onCreateSession();
    }
    onReleaseSession(e) {
      this.unregisterBuffers(e), this.capturedCommandList.has(e) && this.capturedCommandList.delete(e), this.capturedPendingKernels.has(e) && this.capturedPendingKernels.delete(e), this.gpuDataManager.onReleaseSession(e);
    }
    onRunStart(e) {
      this.currentSessionId = e, this.setQueryType();
    }
  };
});
var pp = {};
Ht(pp, { init: () => Ib });
var gr;
var qo;
var Ib;
var mp = V(() => {
  "use strict";
  X();
  nt();
  te();
  Xs();
  gr = class t {
    constructor(e, r, n, o) {
      this.module = e;
      this.dataType = r;
      this.data = n;
      this.dims = o;
    }
    getFloat32Array() {
      if (this.dataType !== 1) throw new Error("Invalid data type");
      let e = k.size(this.dims);
      return e === 0 ? new Float32Array() : new Float32Array(this.module.HEAP8.buffer, this.data, e);
    }
    getBigInt64Array() {
      if (this.dataType !== 7) throw new Error("Invalid data type");
      let e = k.size(this.dims);
      return e === 0 ? new BigInt64Array() : new BigInt64Array(this.module.HEAP8.buffer, this.data, e);
    }
    getInt32Array() {
      if (this.dataType !== 6) throw new Error("Invalid data type");
      let e = k.size(this.dims);
      return e === 0 ? new Int32Array() : new Int32Array(this.module.HEAP8.buffer, this.data, e);
    }
    getUint16Array() {
      if (this.dataType !== 10 && this.dataType !== 4) throw new Error("Invalid data type");
      let e = k.size(this.dims);
      return e === 0 ? new Uint16Array() : new Uint16Array(this.module.HEAP8.buffer, this.data, e);
    }
    reshape(e) {
      if (k.size(e) !== k.size(this.dims)) throw new Error("Invalid new shape");
      return new t(this.module, this.dataType, this.data, e);
    }
  }, qo = class {
    constructor(e, r, n) {
      this.module = e;
      this.backend = r;
      this.customDataOffset = 0;
      this.customDataSize = 0;
      this.adapterInfo = r.adapterInfo, this.deviceLimits = r.device.limits;
      let o = e.PTR_SIZE, i = n / e.PTR_SIZE, u = o === 4 ? "i32" : "i64";
      this.opKernelContext = Number(e.getValue(o * i++, u));
      let s = Number(e.getValue(o * i++, u));
      this.outputCount = Number(e.getValue(o * i++, u)), this.customDataOffset = Number(e.getValue(o * i++, "*")), this.customDataSize = Number(e.getValue(o * i++, u));
      let d = [];
      for (let c = 0; c < s; c++) {
        let p = Number(e.getValue(o * i++, u)), f = Number(e.getValue(o * i++, "*")), g = Number(e.getValue(o * i++, u)), b = [];
        for (let y = 0; y < g; y++) b.push(Number(e.getValue(o * i++, u)));
        d.push(new gr(e, p, f, b));
      }
      this.inputs = d;
    }
    get kernelCustomData() {
      return this.backend.currentKernelCustomData;
    }
    get customDataBuffer() {
      return this.module.HEAPU8.subarray(this.customDataOffset, this.customDataOffset + this.customDataSize);
    }
    compute(e, r) {
      let n = r?.inputs?.map((s) => typeof s == "number" ? this.inputs[s] : s) ?? this.inputs, o = r?.outputs ?? [], i = (s, d, c) => new gr(this.module, d, this.output(s, c), c), u = (s, d) => {
        let c = It(s, d);
        if (!c) throw new Error(`Unsupported data type: ${s}`);
        let p = c > 0 ? this.backend.gpuDataManager.create(c).id : 0;
        return new gr(this.module, s, p, d);
      };
      return this.backend.run(e, n, o, i, u, this.outputCount);
    }
    output(e, r) {
      let n = this.module.stackSave();
      try {
        let o = this.module.PTR_SIZE, i = o === 4 ? "i32" : "i64", u = this.module.stackAlloc((1 + r.length) * o);
        this.module.setValue(u, r.length, i);
        for (let s = 0; s < r.length; s++) this.module.setValue(u + o * (s + 1), r[s], i);
        return this.module._JsepOutput(this.opKernelContext, e, u);
      } catch (o) {
        throw new Error(`Failed to generate kernel's output[${e}] with dims [${r}]. If you are running with pre-allocated output, please make sure the output type/dims are correct. Error: ${o}`);
      } finally {
        this.module.stackRestore(n);
      }
    }
  }, Ib = async (t, e, r, n) => {
    let o = e.jsepInit;
    if (!o) throw new Error("Failed to initialize JSEP. The WebAssembly module is not built with JSEP support.");
    if (t === "webgpu") {
      let i = (cp(), ar(lp)).WebGpuBackend, u = new i();
      await u.initialize(r, n), o("webgpu", [u, (s) => u.alloc(Number(s)), (s) => u.free(s), (s, d, c, p = false) => {
        if (p) ae("verbose", () => `[WebGPU] jsepCopyGpuToGpu: src=${Number(s)}, dst=${Number(d)}, size=${Number(c)}`), u.memcpy(Number(s), Number(d));
        else {
          ae("verbose", () => `[WebGPU] jsepCopyCpuToGpu: dataOffset=${Number(s)}, gpuDataId=${Number(d)}, size=${Number(c)}`);
          let f = e.HEAPU8.subarray(Number(s >>> 0), Number(s >>> 0) + Number(c));
          u.upload(Number(d), f);
        }
      }, async (s, d, c) => {
        ae("verbose", () => `[WebGPU] jsepCopyGpuToCpu: gpuDataId=${s}, dataOffset=${d}, size=${c}`), await u.download(Number(s), () => e.HEAPU8.subarray(Number(d) >>> 0, Number(d + c) >>> 0));
      }, (s, d, c) => u.createKernel(s, Number(d), c, e.UTF8ToString(e._JsepGetNodeName(Number(d)))), (s) => u.releaseKernel(s), (s, d, c, p) => {
        ae("verbose", () => `[WebGPU] jsepRun: sessionHandle=${c}, kernel=${s}, contextDataOffset=${d}`);
        let f = new qo(e, u, Number(d));
        return u.computeKernel(Number(s), f, p);
      }, () => u.captureBegin(), () => u.captureEnd(), () => u.replay()]);
    } else {
      let i = new nn(r);
      o("webnn", [i, () => i.reserveTensorId(), (u) => i.releaseTensorId(u), async (u, s, d, c, p) => i.ensureTensor(u, s, d, c, p), (u, s) => {
        i.uploadTensor(u, s);
      }, async (u, s) => i.downloadTensor(u, s), (u, s) => i.registerMLContext(u, s), !!r.trace]);
    }
  };
});
var Ab;
var Nr;
var Vr;
var Lt;
var Cb;
var fp;
var dr;
var Lr;
var Wr;
var Tn;
var Eb;
var Yt;
var gp;
var yp;
var hp;
var Gr;
var Hr;
var Fr;
var so = V(() => {
  "use strict";
  Ve();
  Ns();
  Ls();
  X();
  St();
  Kr();
  Qr();
  Ab = (t, e) => {
    pe()._OrtInit(t, e) !== 0 && me("Can't initialize onnxruntime.");
  }, Nr = async (t) => {
    Ab(t.wasm.numThreads, cr(t.logLevel));
  }, Vr = async (t, e) => {
    pe().asyncInit?.();
    let r = t.webgpu.adapter;
    if (e === "webgpu") {
      if (typeof navigator > "u" || !navigator.gpu) throw new Error("WebGPU is not supported in current environment");
      if (r) {
        if (typeof r.limits != "object" || typeof r.features != "object" || typeof r.requestDevice != "function") throw new Error("Invalid GPU adapter set in `env.webgpu.adapter`. It must be a GPUAdapter object.");
      } else {
        let n = t.webgpu.powerPreference;
        if (n !== void 0 && n !== "low-power" && n !== "high-performance") throw new Error(`Invalid powerPreference setting: "${n}"`);
        let o = t.webgpu.forceFallbackAdapter;
        if (o !== void 0 && typeof o != "boolean") throw new Error(`Invalid forceFallbackAdapter setting: "${o}"`);
        if (r = await navigator.gpu.requestAdapter({ powerPreference: n, forceFallbackAdapter: o }), !r) throw new Error('Failed to get GPU adapter. You may need to enable flag "--enable-unsafe-webgpu" if you are using Chrome.');
      }
    }
    if (e === "webnn" && (typeof navigator > "u" || !navigator.ml)) throw new Error("WebNN is not supported in current environment");
    {
      let n = (mp(), ar(pp)).init;
      e === "webgpu" && await n("webgpu", pe(), t, r), e === "webnn" && await n("webnn", pe(), t);
    }
  }, Lt = /* @__PURE__ */ new Map(), Cb = (t) => {
    let e = pe(), r = e.stackSave();
    try {
      let n = e.PTR_SIZE, o = e.stackAlloc(2 * n);
      e._OrtGetInputOutputCount(t, o, o + n) !== 0 && me("Can't get session input/output count.");
      let u = n === 4 ? "i32" : "i64";
      return [Number(e.getValue(o, u)), Number(e.getValue(o + n, u))];
    } finally {
      e.stackRestore(r);
    }
  }, fp = (t, e) => {
    let r = pe(), n = r.stackSave(), o = 0;
    try {
      let i = r.PTR_SIZE, u = r.stackAlloc(2 * i);
      r._OrtGetInputOutputMetadata(t, e, u, u + i) !== 0 && me("Can't get session input/output metadata.");
      let d = Number(r.getValue(u, "*"));
      o = Number(r.getValue(u + i, "*"));
      let c = r.HEAP32[o / 4];
      if (c === 0) return [d, 0];
      let p = r.HEAPU32[o / 4 + 1], f = [];
      for (let g = 0; g < p; g++) {
        let b = Number(r.getValue(o + 8 + g * i, "*"));
        f.push(b !== 0 ? r.UTF8ToString(b) : Number(r.getValue(o + 8 + (g + p) * i, "*")));
      }
      return [d, c, f];
    } finally {
      r.stackRestore(n), o !== 0 && r._OrtFree(o);
    }
  }, dr = (t) => {
    let e = pe(), r = e._malloc(t.byteLength);
    if (r === 0) throw new Error(`Can't create a session. failed to allocate a buffer of size ${t.byteLength}.`);
    return e.HEAPU8.set(t, r), [r, t.byteLength];
  }, Lr = async (t, e) => {
    let r, n, o = pe();
    Array.isArray(t) ? [r, n] = t : t.buffer === o.HEAPU8.buffer ? [r, n] = [t.byteOffset, t.byteLength] : [r, n] = dr(t);
    let i = 0, u = 0, s = 0, d = [], c = [], p = [];
    try {
      if ([u, d] = await Vs(e), e?.externalData && o.mountExternalData) {
        let I = [];
        for (let C of e.externalData) {
          let E = typeof C == "string" ? C : C.path, B = typeof C == "string" ? C : C.data;
          I.push(Mt(B).then((x) => {
            o.mountExternalData(E, x);
          }));
        }
        await Promise.all(I);
      }
      for (let I of e?.executionProviders ?? []) if ((typeof I == "string" ? I : I.name) === "webnn") {
        if (o.shouldTransferToMLTensor = false, typeof I != "string") {
          let E = I, B = E?.context, x = E?.gpuDevice, U = E?.deviceType, N = E?.powerPreference;
          B ? o.currentContext = B : x ? o.currentContext = await o.webnnCreateMLContext(x) : o.currentContext = await o.webnnCreateMLContext({ deviceType: U, powerPreference: N });
        } else o.currentContext = await o.webnnCreateMLContext();
        break;
      }
      i = await o._OrtCreateSession(r, n, u), o.webgpuOnCreateSession?.(i), i === 0 && me("Can't create a session."), o.jsepOnCreateSession?.(), o.currentContext && (o.webnnRegisterMLContext(i, o.currentContext), o.currentContext = void 0, o.shouldTransferToMLTensor = true);
      let [f, g] = Cb(i), b = !!e?.enableGraphCapture, y = [], $ = [], T = [], _ = [], w = [];
      for (let I = 0; I < f; I++) {
        let [C, E, B] = fp(i, I);
        C === 0 && me("Can't get an input name."), c.push(C);
        let x = o.UTF8ToString(C);
        y.push(x), T.push(E === 0 ? { name: x, isTensor: false } : { name: x, isTensor: true, type: rt(E), shape: B });
      }
      for (let I = 0; I < g; I++) {
        let [C, E, B] = fp(i, I + f);
        C === 0 && me("Can't get an output name."), p.push(C);
        let x = o.UTF8ToString(C);
        $.push(x), _.push(E === 0 ? { name: x, isTensor: false } : { name: x, isTensor: true, type: rt(E), shape: B });
        {
          if (b && e?.preferredOutputLocation === void 0) {
            w.push("gpu-buffer");
            continue;
          }
          let U = typeof e?.preferredOutputLocation == "string" ? e.preferredOutputLocation : e?.preferredOutputLocation?.[x] ?? "cpu", N = o.webnnIsGraphOutput;
          if (U === "cpu" && N && N(i, x)) {
            w.push("ml-tensor-cpu-output");
            continue;
          }
          if (U !== "cpu" && U !== "cpu-pinned" && U !== "gpu-buffer" && U !== "ml-tensor") throw new Error(`Not supported preferred output location: ${U}.`);
          if (b && U !== "gpu-buffer") throw new Error(`Not supported preferred output location: ${U}. Only 'gpu-buffer' location is supported when enableGraphCapture is true.`);
          w.push(U);
        }
      }
      let S = null;
      return w.some((I) => I === "gpu-buffer" || I === "ml-tensor" || I === "ml-tensor-cpu-output") && (s = o._OrtCreateBinding(i), s === 0 && me("Can't create IO binding."), S = { handle: s, outputPreferredLocations: w, outputPreferredLocationsEncoded: w.map((I) => I === "ml-tensor-cpu-output" ? "ml-tensor" : I).map((I) => mo(I)) }), Lt.set(i, [i, c, p, S, b, false]), [i, y, $, T, _];
    } catch (f) {
      throw c.forEach((g) => o._OrtFree(g)), p.forEach((g) => o._OrtFree(g)), s !== 0 && o._OrtReleaseBinding(s) !== 0 && me("Can't release IO binding."), i !== 0 && o._OrtReleaseSession(i) !== 0 && me("Can't release session."), f;
    } finally {
      o._free(r), u !== 0 && o._OrtReleaseSessionOptions(u) !== 0 && me("Can't release session options."), d.forEach((f) => o._free(f)), o.unmountExternalData?.();
    }
  }, Wr = (t) => {
    let e = pe(), r = Lt.get(t);
    if (!r) throw new Error(`cannot release session. invalid session id: ${t}`);
    let [n, o, i, u, s] = r;
    u && (s && e._OrtClearBoundOutputs(u.handle) !== 0 && me("Can't clear bound outputs."), e._OrtReleaseBinding(u.handle) !== 0 && me("Can't release IO binding.")), e.jsepOnReleaseSession?.(t), e.webnnOnReleaseSession?.(t), e.webgpuOnReleaseSession?.(t), o.forEach((d) => e._OrtFree(d)), i.forEach((d) => e._OrtFree(d)), e._OrtReleaseSession(n) !== 0 && me("Can't release session."), Lt.delete(t);
  }, Tn = /* @__PURE__ */ new Map(), Eb = 1, Yt = /* @__PURE__ */ new Map(), gp = (t) => {
    let e = pe(), r = e._malloc(t.byteLength);
    if (r === 0) throw new Error(`Can't create a LoRA adapter. failed to allocate a buffer of size ${t.byteLength}.`);
    try {
      e.HEAPU8.set(t, r);
      let n = e._OrtCreateLoraAdapter(r, t.byteLength);
      n === 0 && me("Can't create a LoRA adapter.");
      let o = Eb++;
      return Tn.set(o, n), o;
    } finally {
      e._free(r);
    }
  }, yp = (t) => {
    let e = pe(), r = Tn.get(t);
    if (r === void 0) throw new Error(`cannot release LoRA adapter. invalid adapter id: ${t}`);
    if (Yt.has(t)) throw new Error(`cannot release LoRA adapter. the adapter is used by a run in progress. adapter id: ${t}`);
    e._OrtReleaseLoraAdapter(r) !== 0 && me("Can't release LoRA adapter."), Tn.delete(t);
  }, hp = async (t, e, r, n, o, i, u = false) => {
    if (!t) {
      e.push(0);
      return;
    }
    let s = pe(), d = s.PTR_SIZE, c = t[0], p = t[1], f = t[3], g = f, b, y;
    if (c === "string" && (f === "gpu-buffer" || f === "ml-tensor")) throw new Error("String tensor is not supported on GPU.");
    if (u && f !== "gpu-buffer") throw new Error(`External buffer must be provided for input/output index ${i} when enableGraphCapture is true.`);
    if (f === "gpu-buffer") {
      let _ = t[2].gpuBuffer;
      y = It(Tt(c), p);
      {
        let w = s.jsepRegisterBuffer;
        if (!w) throw new Error('Tensor location "gpu-buffer" is not supported without using WebGPU.');
        b = w(n, i, _, y);
      }
    } else if (f === "ml-tensor") {
      let _ = t[2].mlTensor;
      y = It(Tt(c), p);
      let w = s.webnnRegisterMLTensor;
      if (!w) throw new Error('Tensor location "ml-tensor" is not supported without using WebNN.');
      b = w(n, _, Tt(c), p);
    } else {
      let _ = t[2];
      if (Array.isArray(_)) {
        y = d * _.length, b = s._malloc(y), r.push(b);
        for (let w = 0; w < _.length; w++) {
          if (typeof _[w] != "string") throw new TypeError(`tensor data at index ${w} is not a string`);
          s.setValue(b + w * d, Ge(_[w], r), "*");
        }
      } else {
        let w = s.webnnIsGraphInput, S = s.webnnIsGraphOutput;
        if (c !== "string" && w && S) {
          let I = s.UTF8ToString(o);
          if (w(n, I) || S(n, I)) {
            let C = Tt(c);
            y = It(C, p), g = "ml-tensor";
            let E = s.webnnCreateTemporaryTensor, B = s.webnnUploadTensor;
            if (!E || !B) throw new Error('Tensor location "ml-tensor" is not supported without using WebNN.');
            let x = await E(n, C, p);
            B(x, new Uint8Array(_.buffer, _.byteOffset, _.byteLength)), b = x;
          } else y = _.byteLength, b = s._malloc(y), r.push(b), s.HEAPU8.set(new Uint8Array(_.buffer, _.byteOffset, y), b);
        } else y = _.byteLength, b = s._malloc(y), r.push(b), s.HEAPU8.set(new Uint8Array(_.buffer, _.byteOffset, y), b);
      }
    }
    let $ = s.stackSave(), T = s.stackAlloc(4 * p.length);
    try {
      p.forEach((w, S) => s.setValue(T + S * d, w, d === 4 ? "i32" : "i64"));
      let _ = s._OrtCreateTensor(Tt(c), b, y, T, p.length, mo(g));
      _ === 0 && me(`Can't create tensor for input/output. session=${n}, index=${i}.`), e.push(_);
    } finally {
      s.stackRestore($);
    }
  }, Gr = async (t, e, r, n, o, i, u = []) => {
    let s = pe(), d = s.PTR_SIZE, c = Lt.get(t);
    if (!c) throw new Error(`cannot run inference. invalid session id: ${t}`);
    let p = c[0], f = c[1], g = c[2], b = c[3], y = c[4], $ = c[5], T = [];
    if (u.length > 0) {
      if (b) throw new Error("LoRA adapters are not supported for a session that uses IO binding, e.g. when an output is preferred to be on GPU, or when the WebNN execution provider produces an output.");
      for (let D of u) {
        let j = Tn.get(D);
        if (j === void 0) throw new Error(`cannot run inference. invalid LoRA adapter id: ${D}`);
        T.push(j);
      }
    }
    let _ = e.length, w = n.length, S = 0, I = [], C = [], E = [], B = [], x = [], U = s.stackSave(), N = s.stackAlloc(_ * d), F = s.stackAlloc(_ * d), Z = s.stackAlloc(w * d), ee = s.stackAlloc(w * d);
    try {
      for (let L of u) Yt.set(L, (Yt.get(L) ?? 0) + 1);
      [S, I] = Us(i, T), $t("wasm prepareInputOutputTensor");
      for (let L = 0; L < _; L++) await hp(r[L], C, B, t, f[e[L]], e[L], y);
      for (let L = 0; L < w; L++) await hp(o[L], E, B, t, g[n[L]], _ + n[L], y);
      xt("wasm prepareInputOutputTensor");
      for (let L = 0; L < _; L++) s.setValue(N + L * d, C[L], "*"), s.setValue(F + L * d, f[e[L]], "*");
      for (let L = 0; L < w; L++) s.setValue(Z + L * d, E[L], "*"), s.setValue(ee + L * d, g[n[L]], "*");
      if (b && !$) {
        let { handle: L, outputPreferredLocations: J, outputPreferredLocationsEncoded: le } = b;
        if (f.length !== _) throw new Error(`input count from feeds (${_}) is expected to be always equal to model's input count (${f.length}).`);
        $t("wasm bindInputsOutputs");
        for (let ne = 0; ne < _; ne++) {
          let be = e[ne];
          await s._OrtBindInput(L, f[be], C[ne]) !== 0 && me(`Can't bind input[${ne}] for session=${t}.`);
        }
        for (let ne = 0; ne < w; ne++) {
          let be = n[ne];
          o[ne]?.[3] ? (x.push(E[ne]), s._OrtBindOutput(L, g[be], E[ne], 0) !== 0 && me(`Can't bind pre-allocated output[${ne}] for session=${t}.`)) : s._OrtBindOutput(L, g[be], 0, le[be]) !== 0 && me(`Can't bind output[${ne}] to ${J[ne]} for session=${t}.`);
        }
        xt("wasm bindInputsOutputs"), Lt.set(t, [p, f, g, b, y, true]);
      }
      s.jsepOnRunStart?.(p), s.webnnOnRunStart?.(p);
      let D;
      b ? D = await s._OrtRunWithBinding(p, b.handle, w, Z, S) : D = await s._OrtRun(p, F, N, _, ee, w, Z, S), D !== 0 && me("failed to call OrtRun().");
      let j = [], Y = [];
      $t("wasm ProcessOutputTensor");
      for (let L = 0; L < w; L++) {
        let J = Number(s.getValue(Z + L * d, "*"));
        if (J === E[L] || x.includes(E[L])) {
          j.push(o[L]), J !== E[L] && s._OrtReleaseTensor(J) !== 0 && me("Can't release tensor.");
          continue;
        }
        let le = s.stackSave(), ne = s.stackAlloc(4 * d), be = false, fe, ue = 0;
        try {
          s._OrtGetTensorData(J, ne, ne + d, ne + 2 * d, ne + 3 * d) !== 0 && me(`Can't access output tensor data on index ${L}.`);
          let G = d === 4 ? "i32" : "i64", he = Number(s.getValue(ne, G));
          ue = s.getValue(ne + d, "*");
          let Ne = s.getValue(ne + d * 2, "*"), Ae = Number(s.getValue(ne + d * 3, G)), ke = [];
          for (let Pe = 0; Pe < Ae; Pe++) ke.push(Number(s.getValue(Ne + Pe * d, G)));
          s._OrtFree(Ne) !== 0 && me("Can't free memory for tensor dims.");
          let Ce = ke.reduce((Pe, xe) => Pe * xe, 1);
          fe = rt(he);
          let qe = b?.outputPreferredLocations[n[L]];
          if (fe === "string") {
            if (qe === "gpu-buffer" || qe === "ml-tensor") throw new Error("String tensor is not supported on GPU.");
            let Pe = [];
            for (let xe = 0; xe < Ce; xe++) {
              let ge = s.getValue(ue + xe * d, "*"), ht = s.getValue(ue + (xe + 1) * d, "*"), tr = xe === Ce - 1 ? void 0 : ht - ge;
              Pe.push(s.UTF8ToString(ge, tr));
            }
            j.push([fe, ke, Pe, "cpu"]);
          } else if (qe === "gpu-buffer" && Ce > 0) {
            let Pe = s.jsepGetBuffer;
            if (!Pe) throw new Error('preferredLocation "gpu-buffer" is not supported without using WebGPU.');
            let xe = Pe(ue), ge = It(he, Ce);
            if (ge === void 0 || !jr(fe)) throw new Error(`Unsupported data type: ${fe}`);
            be = true, j.push([fe, ke, { gpuBuffer: xe, download: s.jsepCreateDownloader(xe, ge, fe), dispose: () => {
              s._OrtReleaseTensor(J) !== 0 && me("Can't release tensor.");
            } }, "gpu-buffer"]);
          } else if (qe === "ml-tensor" && Ce > 0) {
            let Pe = s.webnnEnsureTensor, xe = s.webnnIsGraphInputOutputTypeSupported;
            if (!Pe || !xe) throw new Error('preferredLocation "ml-tensor" is not supported without using WebNN.');
            if (It(he, Ce) === void 0 || !Zr(fe)) throw new Error(`Unsupported data type: ${fe}`);
            if (!xe(t, fe, false)) throw new Error(`preferredLocation "ml-tensor" for ${fe} output is not supported by current WebNN Context.`);
            let ht = await Pe(t, ue, he, ke, false);
            be = true, j.push([fe, ke, { mlTensor: ht, download: s.webnnCreateMLTensorDownloader(ue, fe), dispose: () => {
              s.webnnReleaseTensorId(ue), s._OrtReleaseTensor(J);
            } }, "ml-tensor"]);
          } else if (qe === "ml-tensor-cpu-output" && Ce > 0) {
            let Pe = s.webnnCreateMLTensorDownloader(ue, fe)(), xe = j.length;
            be = true, Y.push((async () => {
              let ge = [xe, await Pe];
              return s.webnnReleaseTensorId(ue), s._OrtReleaseTensor(J), ge;
            })()), j.push([fe, ke, [], "cpu"]);
          } else {
            let Pe = Kt(fe), xe = new Pe(Ce);
            new Uint8Array(xe.buffer, xe.byteOffset, xe.byteLength).set(s.HEAPU8.subarray(ue, ue + xe.byteLength)), j.push([fe, ke, xe, "cpu"]);
          }
        } finally {
          s.stackRestore(le), fe === "string" && ue && s._free(ue), be || s._OrtReleaseTensor(J);
        }
      }
      b && !y && (s._OrtClearBoundOutputs(b.handle) !== 0 && me("Can't clear bound outputs."), Lt.set(t, [p, f, g, b, y, false]));
      for (let [L, J] of await Promise.all(Y)) j[L][2] = J;
      return xt("wasm ProcessOutputTensor"), j;
    } finally {
      s.webnnOnRunEnd?.(p), s.stackRestore(U), C.forEach((D) => s._OrtReleaseTensor(D)), E.forEach((D) => s._OrtReleaseTensor(D)), B.forEach((D) => s._free(D)), S !== 0 && s._OrtReleaseRunOptions(S), I.forEach((D) => s._free(D));
      for (let D of u) {
        let j = Yt.get(D) - 1;
        j === 0 ? Yt.delete(D) : Yt.set(D, j);
      }
    }
  }, Hr = (t) => {
    let e = pe(), r = Lt.get(t);
    if (!r) throw new Error("invalid session id");
    let n = r[0], o = e._OrtEndProfiling(n);
    o === 0 && me("Can't get an profile file name."), e._OrtFree(o);
  }, Fr = (t) => {
    let e = [];
    for (let r of t) {
      let n = r[2];
      !Array.isArray(n) && "buffer" in n && e.push(n.buffer);
    }
    return e;
  };
});
var ft;
var Fe;
var yr;
var An;
var Cn;
var In;
var Ko;
var jo;
var Xt;
var Jt;
var Pb;
var bp;
var _p;
var wp;
var vp;
var $p;
var xp;
var Sp;
var Tp;
var Ip;
var En = V(() => {
  "use strict";
  Ve();
  so();
  St();
  Rr();
  Qr();
  ft = () => !!ve.wasm.proxy && typeof document < "u", yr = false, An = false, Cn = false, jo = /* @__PURE__ */ new Map(), Xt = (t, e) => {
    let r = jo.get(t);
    r ? r.push(e) : jo.set(t, [e]);
  }, Jt = () => {
    if (yr || !An || Cn || !Fe) throw new Error("worker not ready");
  }, Pb = (t) => {
    switch (t.data.type) {
      case "init-wasm":
        yr = false, t.data.err ? (Cn = true, Ko[1](t.data.err)) : (An = true, Ko[0]()), In && (URL.revokeObjectURL(In), In = void 0);
        break;
      case "init-ep":
      case "copy-from":
      case "create":
      case "release":
      case "run":
      case "end-profiling": {
        let e = jo.get(t.data.type);
        t.data.err ? e.shift()[1](t.data.err) : e.shift()[0](t.data.out);
        break;
      }
      default:
    }
  }, bp = async () => {
    if (!An) {
      if (yr) throw new Error("multiple calls to 'initWasm()' detected.");
      if (Cn) throw new Error("previous call to 'initWasm()' failed.");
      if (yr = true, ft()) return new Promise((t, e) => {
        Fe?.terminate(), zs().then(([r, n]) => {
          try {
            Fe = n, Fe.onerror = (i) => e(i), Fe.onmessage = Pb, Ko = [t, e];
            let o = { type: "init-wasm", in: ve };
            !o.in.wasm.wasmPaths && (r || lo) && (o.in.wasm.wasmPaths = { wasm: new URL("ort-wasm-simd-threaded.jsep.wasm", import.meta.url).href }), Fe.postMessage(o), In = r;
          } catch (o) {
            e(o);
          }
        }, e);
      });
      try {
        await Ur(ve.wasm), await Nr(ve), An = true;
      } catch (t) {
        throw Cn = true, t;
      } finally {
        yr = false;
      }
    }
  }, _p = async (t) => {
    if (ft()) return Jt(), new Promise((e, r) => {
      Xt("init-ep", [e, r]);
      let n = { type: "init-ep", in: { epName: t, env: ve } };
      Fe.postMessage(n);
    });
    await Vr(ve, t);
  }, wp = async (t) => ft() ? (Jt(), new Promise((e, r) => {
    Xt("copy-from", [e, r]);
    let n = { type: "copy-from", in: { buffer: t } };
    Fe.postMessage(n, [t.buffer]);
  })) : dr(t), vp = async (t, e) => {
    if (ft()) {
      if (e?.preferredOutputLocation) throw new Error('session option "preferredOutputLocation" is not supported for proxy.');
      return Jt(), new Promise((r, n) => {
        Xt("create", [r, n]);
        let o = { type: "create", in: { model: t, options: { ...e } } }, i = [];
        t instanceof Uint8Array && i.push(t.buffer), Fe.postMessage(o, i);
      });
    } else return Lr(t, e);
  }, $p = async (t) => {
    if (ft()) return Jt(), new Promise((e, r) => {
      Xt("release", [e, r]);
      let n = { type: "release", in: t };
      Fe.postMessage(n);
    });
    Wr(t);
  }, xp = async (t) => {
    if (ft()) throw new Error("LoRA adapter is not supported for proxy.");
    let e = typeof t == "string" ? await Mt(t) : t;
    return gp(e);
  }, Sp = async (t) => {
    if (ft()) throw new Error("LoRA adapter is not supported for proxy.");
    yp(t);
  }, Tp = async (t, e, r, n, o, i, u) => {
    if (ft()) {
      if (u.length > 0) throw new Error("LoRA adapter is not supported for proxy.");
      if (r.some((s) => s[3] !== "cpu")) throw new Error("input tensor on GPU is not supported for proxy.");
      if (o.some((s) => s)) throw new Error("pre-allocated output tensor is not supported for proxy.");
      return Jt(), new Promise((s, d) => {
        Xt("run", [s, d]);
        let c = r, p = { type: "run", in: { sessionId: t, inputIndices: e, inputs: c, outputIndices: n, options: i } };
        Fe.postMessage(p, Fr(c));
      });
    } else return Gr(t, e, r, n, o, i, u);
  }, Ip = async (t) => {
    if (ft()) return Jt(), new Promise((e, r) => {
      Xt("end-profiling", [e, r]);
      let n = { type: "end-profiling", in: t };
      Fe.postMessage(n);
    });
    Hr(t);
  };
});
var er;
var Zo = V(() => {
  "use strict";
  Ve();
  En();
  er = class {
    async loadAdapter(e) {
      Re(), this.adapterId = await xp(e), Me();
    }
    async dispose() {
      return Sp(this.adapterId);
    }
  };
});
var Ap;
var Ob;
var kn;
var Cp = V(() => {
  "use strict";
  Ve();
  Zo();
  En();
  X();
  Mr();
  Qr();
  Ap = (t, e) => {
    switch (t.location) {
      case "cpu":
        return [t.type, t.dims, t.data, "cpu"];
      case "gpu-buffer":
        return [t.type, t.dims, { gpuBuffer: t.gpuBuffer }, "gpu-buffer"];
      case "ml-tensor":
        return [t.type, t.dims, { mlTensor: t.mlTensor }, "ml-tensor"];
      default:
        throw new Error(`invalid data location: ${t.location} for ${e()}`);
    }
  }, Ob = (t) => {
    switch (t[3]) {
      case "cpu":
        return new je(t[0], t[2], t[1]);
      case "gpu-buffer": {
        let e = t[0];
        if (!jr(e)) throw new Error(`not supported data type: ${e} for deserializing GPU tensor`);
        let { gpuBuffer: r, download: n, dispose: o } = t[2];
        return je.fromGpuBuffer(r, { dataType: e, dims: t[1], download: n, dispose: o });
      }
      case "ml-tensor": {
        let e = t[0];
        if (!Zr(e)) throw new Error(`not supported data type: ${e} for deserializing MLTensor tensor`);
        let { mlTensor: r, download: n, dispose: o } = t[2];
        return je.fromMLTensor(r, { dataType: e, dims: t[1], download: n, dispose: o });
      }
      default:
        throw new Error(`invalid data location: ${t[3]}`);
    }
  }, kn = class {
    async fetchModelAndCopyToWasmMemory(e) {
      return wp(await Mt(e));
    }
    async loadModel(e, r) {
      Re();
      let n;
      typeof e == "string" ? n = await this.fetchModelAndCopyToWasmMemory(e) : n = e, [this.sessionId, this.inputNames, this.outputNames, this.inputMetadata, this.outputMetadata] = await vp(n, r), Me();
    }
    async dispose() {
      return $p(this.sessionId);
    }
    async run(e, r, n, o = []) {
      Re();
      let i = o.map((y) => {
        if (!(y instanceof er)) throw new Error("LoRA adapter was not created by the WebAssembly backend.");
        return y.adapterId;
      }), u = [], s = [];
      Object.entries(e).forEach((y) => {
        let $ = y[0], T = y[1], _ = this.inputNames.indexOf($);
        if (_ === -1) throw new Error(`invalid input '${$}'`);
        u.push(T), s.push(_);
      });
      let d = [], c = [];
      Object.entries(r).forEach((y) => {
        let $ = y[0], T = y[1], _ = this.outputNames.indexOf($);
        if (_ === -1) throw new Error(`invalid output '${$}'`);
        d.push(T), c.push(_);
      });
      let p = u.map((y, $) => Ap(y, () => `input "${this.inputNames[s[$]]}"`)), f = d.map((y, $) => y ? Ap(y, () => `output "${this.outputNames[c[$]]}"`) : null), g = await Tp(this.sessionId, s, p, c, f, n, i), b = {};
      for (let y = 0; y < g.length; y++) b[this.outputNames[c[y]]] = d[y] ?? Ob(g[y]);
      return Me(), b;
    }
    startProfiling() {
    }
    endProfiling() {
      Ip(this.sessionId);
    }
  };
});
var Ep;
var kp = V(() => {
  "use strict";
  Ep = (t) => {
    if (t?.epContextDataRead) throw new Error('session option "epContextDataRead" is not supported by ONNX Runtime Web');
  };
});
var Op = {};
Ht(Op, { OnnxruntimeWebAssemblyBackend: () => Pn, initializeFlags: () => Pp, wasmBackend: () => Db });
var Pp;
var Pn;
var Db;
var Dp = V(() => {
  "use strict";
  Ve();
  Zo();
  En();
  Cp();
  kp();
  Pp = () => {
    (typeof ve.wasm.initTimeout != "number" || ve.wasm.initTimeout < 0) && (ve.wasm.initTimeout = 0);
    let t = ve.wasm.simd;
    if (typeof t != "boolean" && t !== void 0 && t !== "fixed" && t !== "relaxed" && (console.warn(`Property "env.wasm.simd" is set to unknown value "${t}". Reset it to \`false\` and ignore SIMD feature checking.`), ve.wasm.simd = false), typeof ve.wasm.proxy != "boolean" && (ve.wasm.proxy = false), typeof ve.wasm.trace != "boolean" && (ve.wasm.trace = false), typeof ve.wasm.numThreads != "number" || !Number.isInteger(ve.wasm.numThreads) || ve.wasm.numThreads <= 0) if (typeof self < "u" && !self.crossOriginIsolated) ve.wasm.numThreads = 1;
    else {
      let e = typeof navigator > "u" ? to("node:os").cpus().length : navigator.hardwareConcurrency;
      ve.wasm.numThreads = Math.min(4, Math.ceil((e || 1) / 2));
    }
  }, Pn = class {
    async init(e) {
      Pp(), await bp(), await _p(e);
    }
    async createInferenceSessionHandler(e, r) {
      Ep(r);
      let n = new kn();
      return await n.loadModel(e, r), n;
    }
    async createLoraAdapterHandler(e) {
      let r = new er();
      return await r.loadAdapter(e), r;
    }
  }, Db = new Pn();
});
Ve();
Ve();
Ve();
var $s = "1.31.1";
var hI = ao;
{
  let t = (Dp(), ar(Op)).wasmBackend;
  Dt("webgpu", t, 5), Dt("webnn", t, 5), Dt("cpu", t, 10), Dt("wasm", t, 10);
}
Object.defineProperty(ve.versions, "web", { value: $s, enumerable: true });

// node_modules/ppu-paddle-ocr/constants.js
var DEFAULT_DEBUGGING_OPTIONS = { verbose: false, debug: false, debugFolder: "out" };
var DEFAULT_DETECTION_OPTIONS = { mean: [0.485, 0.456, 0.406], stdDeviation: [0.229, 0.224, 0.225], maxSideLength: "auto", minimumAreaThreshold: 20, paddingVertical: 0.4, paddingHorizontal: 0.6 };
var DEFAULT_RECOGNITION_OPTIONS = { imageHeight: 48, strategy: "per-line", crossLineWidthFactor: 1, minimumConfidence: 0.5, charactersDictionary: [], maxCropSourceSideLength: 2e3, mainThreadYieldMs: 0, recBatchSize: 6, rotateVerticalCrops: true, spaceRecovery: false };
var DEFAULT_WEB_MAIN_THREAD_YIELD_MS = 10;
var DEFAULT_SESSION_OPTIONS = { executionProviders: ["cpu"], graphOptimizationLevel: "all", enableCpuMemArena: true, enableMemPattern: true, executionMode: "sequential", interOpNumThreads: 0, intraOpNumThreads: 0 };
var DEFAULT_PROCESSING_ENGINE = "opencv";
var DEFAULT_PROCESSING_OPTIONS = { engine: DEFAULT_PROCESSING_ENGINE };
var DEFAULT_TEXT_OPTIONS = { enabled: true };
var DEFAULT_PAGE_ORIENTATION_OPTIONS = { enabled: false };
var DEFAULT_UNWARPING_OPTIONS = { enabled: false, method: "uvdoc", skipLandscape: false };
var DEFAULT_DOCUMENT_OPTIONS = { enabled: false, orientation: true, deskew: true, textlineOrientation: true, tables: true, formulas: true, scripts: [] };
var DEFAULT_PADDLE_OPTIONS = { model: {}, detection: DEFAULT_DETECTION_OPTIONS, recognition: DEFAULT_RECOGNITION_OPTIONS, debugging: DEFAULT_DEBUGGING_OPTIONS, session: DEFAULT_SESSION_OPTIONS, processing: DEFAULT_PROCESSING_OPTIONS, text: DEFAULT_TEXT_OPTIONS, unwarping: DEFAULT_UNWARPING_OPTIONS, pageOrientation: DEFAULT_PAGE_ORIENTATION_OPTIONS, document: DEFAULT_DOCUMENT_OPTIONS };

// node_modules/ppu-paddle-ocr/utils.js
function deepMerge(target, ...sources) {
  if (!sources.length) return target;
  let source = sources.shift();
  if (isObject(source)) {
    for (let key in source) {
      if (Object.prototype.hasOwnProperty.call(source, key)) {
        if (key === "__proto__" || key === "constructor" || key === "prototype") {
          continue;
        }
        let sourceValue = source[key];
        let targetValue = target[key];
        if (isObject(sourceValue)) {
          if (!targetValue || !isObject(targetValue)) {
            target[key] = {};
          }
          deepMerge(target[key], sourceValue);
        } else if (sourceValue !== void 0) {
          target[key] = sourceValue;
        }
      }
    }
  }
  return deepMerge(target, ...sources);
}
function levenshteinDistance(a, b) {
  let m = a.length;
  let n = b.length;
  if (m === 0) return n;
  if (n === 0) return m;
  let prev = new Uint16Array(n + 1);
  let curr = new Uint16Array(n + 1);
  for (let j = 0; j <= n; j++) prev[j] = j;
  for (let i = 1; i <= m; i++) {
    curr[0] = i;
    for (let j = 1; j <= n; j++) {
      let cost = a[i - 1] === b[j - 1] ? 0 : 1;
      curr[j] = Math.min((curr[j - 1] ?? 0) + 1, (prev[j] ?? 0) + 1, (prev[j - 1] ?? 0) + cost);
    }
    let tmp = prev;
    prev = curr;
    curr = tmp;
  }
  return prev[n] ?? 0;
}
var MAX_RETRY_AFTER_MS = 6e4;
function parseRetryAfter(header, now) {
  if (!header) return null;
  let trimmed = header.trim();
  if (trimmed === "") return null;
  let seconds = Number(trimmed);
  if (Number.isFinite(seconds)) {
    return seconds <= 0 ? 0 : Math.min(seconds * 1e3, MAX_RETRY_AFTER_MS);
  }
  let at2 = Date.parse(trimmed);
  if (Number.isNaN(at2)) return null;
  return Math.min(Math.max(at2 - now, 0), MAX_RETRY_AFTER_MS);
}
function backoffMs(attempt) {
  let base = 500 * 2 ** attempt;
  return base + Math.random() * base;
}
async function fetchArrayBufferWithRetry(url, options = {}) {
  const { timeoutMs = 3e5, retries = 2, fallbackUrl = mirrorUrl(url) } = options;
  let lastError;
  for (let attempt = 0; attempt <= retries; attempt++) {
    let retryAfterMs = null;
    try {
      let response = await fetch(url, { signal: AbortSignal.timeout(timeoutMs), referrerPolicy: "no-referrer" });
      if (!response.ok) {
        retryAfterMs = parseRetryAfter(response.headers.get("retry-after"), Date.now());
        throw new Error(`HTTP ${response.status} ${response.statusText}`);
      }
      return await response.arrayBuffer();
    } catch (error) {
      lastError = error;
      if (attempt < retries) {
        await new Promise((resolve) => setTimeout(resolve, retryAfterMs ?? backoffMs(attempt)));
      }
    }
  }
  let primaryFailure = new Error(`Failed to fetch ${url} after ${retries + 1} attempt(s): ${String(lastError)}`);
  if (!fallbackUrl) throw primaryFailure;
  console.warn(`[ppu-paddle-ocr] ${primaryFailure.message}
  retrying on ${fallbackUrl}`);
  try {
    return await fetchArrayBufferWithRetry(fallbackUrl, { timeoutMs, retries, fallbackUrl: null });
  } catch (mirrorError) {
    throw new Error(`${primaryFailure.message}; mirror also failed: ${String(mirrorError)}`, { cause: primaryFailure });
  }
}
function parseDictionary(source) {
  let content = typeof source === "string" ? source : new TextDecoder("utf-8").decode(source);
  return content.split(/\r?\n/);
}
function isObject(item) {
  return item !== null && typeof item === "object" && !Array.isArray(item) && !(item instanceof Date) && !(item instanceof RegExp) && !(item instanceof ArrayBuffer) && !ArrayBuffer.isView(item);
}

// node_modules/ppu-paddle-ocr/core/detection/box-geometry.js
function resolveMaxSideLength(maxSideLength, longestSide) {
  if (maxSideLength !== "auto") return maxSideLength;
  return Math.min(1920, Math.max(960, Math.round(longestSide * 0.75 / 32) * 32));
}
function calculateResizeDimensions(originalWidth, originalHeight, maxSideLength) {
  let resizeW = originalWidth;
  let resizeH = originalHeight;
  let ratio = 1;
  if (Math.max(resizeH, resizeW) > maxSideLength) {
    ratio = maxSideLength / (resizeH > resizeW ? resizeH : resizeW);
    resizeW = Math.round(resizeW * ratio);
    resizeH = Math.round(resizeH * ratio);
  }
  return { width: resizeW, height: resizeH, ratio };
}
var VERTICAL_LINE_RATIO = 1.5;
var VERTICAL_PAGE_SHARE = 0.5;
var MIN_VERTICAL_LINES = 3;
function isTall(rect) {
  return rect.height >= VERTICAL_LINE_RATIO * rect.width;
}
function lineDirections(rects) {
  let area = (rect) => rect.width * rect.height;
  let total = rects.reduce((sum, rect) => sum + area(rect), 0);
  let tallRects = rects.filter(isTall);
  let tall = tallRects.reduce((sum, rect) => sum + area(rect), 0);
  let vertical = tallRects.length >= MIN_VERTICAL_LINES && total > 0 && tall / total > VERTICAL_PAGE_SHARE;
  return rects.map((rect) => vertical && isTall(rect) ? "vertical" : "horizontal");
}
function applyPaddingToRect(rect, maxWidth, maxHeight, paddingVertical, paddingHorizontal, direction = "horizontal") {
  let vertical = direction === "vertical";
  let textHeight = vertical ? rect.width : rect.height;
  let verticalPadding = Math.round(textHeight * (vertical ? paddingHorizontal : paddingVertical));
  let horizontalPadding = Math.round(textHeight * (vertical ? paddingVertical : paddingHorizontal));
  let x = rect.x - horizontalPadding;
  let y = rect.y - verticalPadding;
  x = Math.max(0, x);
  y = Math.max(0, y);
  let rightEdge = Math.min(maxWidth, rect.x + rect.width + horizontalPadding);
  let bottomEdge = Math.min(maxHeight, rect.y + rect.height + verticalPadding);
  let width = rightEdge - x;
  let height = bottomEdge - y;
  return { x, y, width, height };
}
function convertToOriginalCoordinates(rect, resizeRatio, originalWidth, originalHeight) {
  let scaledX = rect.x / resizeRatio;
  let scaledY = rect.y / resizeRatio;
  let scaledWidth = rect.width / resizeRatio;
  let scaledHeight = rect.height / resizeRatio;
  let x = Math.max(0, Math.round(scaledX));
  let y = Math.max(0, Math.round(scaledY));
  let width = Math.min(originalWidth - x, Math.round(scaledWidth));
  let height = Math.min(originalHeight - y, Math.round(scaledHeight));
  return { x, y, width, height };
}
function padAndMap(rects, width, height, paddingVertical, paddingHorizontal, toOriginal) {
  let directions = lineDirections(rects);
  return rects.map((rect, i) => toOriginal(applyPaddingToRect(rect, width, height, paddingVertical, paddingHorizontal, directions[i]))).filter((box) => box.width > 5 && box.height > 5);
}
function extractBoxesFromContours(contours, width, height, resizeRatio, originalWidth, originalHeight, minBoxArea, paddingVertical, paddingHorizontal) {
  let rects = [];
  contours.iterate((contour) => {
    try {
      let rect = contours.getRect(contour);
      if (rect.width * rect.height > minBoxArea) rects.push(rect);
    } finally {
      contour.delete();
    }
  });
  return padAndMap(rects, width, height, paddingVertical, paddingHorizontal, (padded) => convertToOriginalCoordinates(padded, resizeRatio, originalWidth, originalHeight));
}
function extractBoxesFromRegions(regions, width, height, resizeRatio, originalWidth, originalHeight, paddingVertical, paddingHorizontal) {
  let rects = regions.map(({ bbox }) => ({ x: bbox.x0, y: bbox.y0, width: bbox.x1 - bbox.x0, height: bbox.y1 - bbox.y0 }));
  let scale = 1 / resizeRatio;
  return padAndMap(rects, width, height, paddingVertical, paddingHorizontal, (padded) => {
    let x = Math.max(0, Math.round(padded.x * scale));
    let y = Math.max(0, Math.round(padded.y * scale));
    let x1 = Math.min(originalWidth, Math.round((padded.x + padded.width) * scale));
    let y1 = Math.min(originalHeight, Math.round((padded.y + padded.height) * scale));
    return { x, y, width: x1 - x, height: y1 - y };
  });
}

// node_modules/ppu-paddle-ocr/core/detection/image-tensor.js
var NUM_CHANNELS = 3;
function imageToTensor(canvas, width, height, mean, stdDeviation) {
  let ctx = canvas.getContext("2d");
  let imageData = ctx.getImageData(0, 0, width, height);
  let rgbaData = imageData.data;
  let channelSize = height * width;
  let tensor = new Float32Array(NUM_CHANNELS * channelSize);
  let meanR = mean[0] ?? 0.485;
  let meanG = mean[1] ?? 0.456;
  let meanB = mean[2] ?? 0.406;
  let stdR = stdDeviation[0] ?? 0.229;
  let stdG = stdDeviation[1] ?? 0.224;
  let stdB = stdDeviation[2] ?? 0.225;
  let scaleR = 1 / (255 * stdR);
  let scaleG = 1 / (255 * stdG);
  let scaleB = 1 / (255 * stdB);
  let shiftR = meanR / stdR;
  let shiftG = meanG / stdG;
  let shiftB = meanB / stdB;
  let gOffset = channelSize;
  let bOffset = channelSize * 2;
  for (let i = 0, rgbaIdx = 0; i < channelSize; i++, rgbaIdx += 4) {
    let r = rgbaData[rgbaIdx];
    let g = rgbaData[rgbaIdx + 1];
    let b = rgbaData[rgbaIdx + 2];
    tensor[i] = r * scaleR - shiftR;
    tensor[gOffset + i] = g * scaleG - shiftG;
    tensor[bOffset + i] = b * scaleB - shiftB;
  }
  return tensor;
}
function tensorToCanvas(tensor, width, height, createCanvas) {
  let canvas = createCanvas(width, height);
  let ctx = canvas.getContext("2d");
  let imageData = ctx.createImageData(width, height);
  let data = imageData.data;
  let totalPixels = width * height;
  for (let i = 0; i < totalPixels; i++) {
    let probability = tensor[i] || 0;
    let grayValue = Math.round(probability * 255);
    let pixelIdx = i * 4;
    data[pixelIdx] = grayValue;
    data[pixelIdx + 1] = grayValue;
    data[pixelIdx + 2] = grayValue;
    data[pixelIdx + 3] = 255;
  }
  ctx.putImageData(imageData, 0, 0);
  return canvas;
}

// node_modules/ppu-paddle-ocr/core/base-detection.service.js
var BaseDetectionService = class {
  options;
  debugging;
  session;
  platform;
  engine;
  lastDetectionCanvas = null;
  constructor(platform, session, options = {}, debugging = {}, engine = "opencv") {
    this.platform = platform;
    this.session = session;
    this.options = { ...DEFAULT_DETECTION_OPTIONS, ...options };
    this.debugging = { ...DEFAULT_DEBUGGING_OPTIONS, ...debugging };
    if (engine === "opencv" && !this.platform.imageProcessor) {
      this.engine = "canvas-native";
    } else {
      this.engine = engine;
    }
  }
  log(message) {
    if (this.debugging.verbose) {
      console.log(`[DetectionService] ${message}`);
    }
  }
  async run(image) {
    this.log("Starting text detection process");
    try {
      let canvasToProcess;
      if (this.platform.isCanvas(image)) {
        canvasToProcess = image;
      } else if (this.engine === "opencv" && this.platform.imageProcessor) {
        canvasToProcess = await this.platform.imageProcessor.prepareCanvas(image);
      } else {
        canvasToProcess = await this.platform.canvas.prepareCanvas(image);
      }
      let input = await this.preprocessDetection(canvasToProcess);
      let detection = await this.runInference(input.tensor, input.width, input.height);
      if (!detection) {
        console.error("Text detection failed (output tensor is null)");
        return [];
      }
      let detectedBoxes = this.postprocessDetection(detection, input);
      if (this.debugging.debug && this.debugging.debugFolder && this.lastDetectionCanvas) {
        try {
          await this.debugDetectionCanvas(this.lastDetectionCanvas, input.width, input.height);
          await this.debugDetectedBoxes(canvasToProcess, detectedBoxes);
        } catch (error) {
          this.log(`Debug dump failed: ${error instanceof Error ? error.message : String(error)}`);
        }
      }
      this.log(`Detected ${detectedBoxes.length} text boxes in image`);
      return detectedBoxes;
    } catch (error) {
      console.error("Error during text detection:", error instanceof Error ? error.message : String(error));
      return [];
    }
  }
  async preprocessDetection(canvas) {
    const { width: originalWidth, height: originalHeight } = canvas;
    let maxSideLength = resolveMaxSideLength(this.options.maxSideLength ?? "auto", Math.max(originalWidth, originalHeight));
    const { width: resizeW, height: resizeH, ratio: resizeRatio } = calculateResizeDimensions(originalWidth, originalHeight, maxSideLength);
    let width = Math.ceil(resizeW / 32) * 32;
    let height = Math.ceil(resizeH / 32) * 32;
    let paddedCanvas = this.platform.createCanvas(width, height);
    let paddedCtx = paddedCanvas.getContext("2d");
    paddedCtx.drawImage(canvas, 0, 0, originalWidth, originalHeight, 0, 0, resizeW, resizeH);
    let mean = this.options.mean ?? [0.485, 0.456, 0.406];
    let stdDeviation = this.options.stdDeviation ?? [0.229, 0.224, 0.225];
    let tensor = imageToTensor(paddedCanvas, width, height, mean, stdDeviation);
    this.log(`Detection preprocessed: original(${originalWidth}x${originalHeight}), model_input(${width}x${height}), resize_ratio: ${resizeRatio.toFixed(4)}, engine: ${this.engine}`);
    return { tensor, width, height, resizeRatio, originalWidth, originalHeight };
  }
  async runInference(tensor, width, height) {
    let inputTensor;
    try {
      this.log("Running detection inference...");
      inputTensor = new this.platform.ort.Tensor("float32", tensor, [1, 3, height, width]);
      let feeds = { x: inputTensor };
      let results = await this.session.run(feeds);
      let outputTensor = results[this.session.outputNames[0] || "sigmoid_0.tmp_0"];
      this.log("Detection inference complete!");
      if (!outputTensor) {
        console.error(`Output tensor ${this.session.outputNames[0]} not found in detection results`);
        return null;
      }
      return outputTensor.data;
    } catch (error) {
      console.error("Error during model inference:", error instanceof Error ? error.message : String(error));
      throw error;
    } finally {
      inputTensor?.dispose();
    }
  }
  postprocessDetection(detection, input, minBoxAreaOnPadded = this.options.minimumAreaThreshold ?? 50, paddingVertical = this.options.paddingVertical || 0.4, paddingHorizontal = this.options.paddingHorizontal || 0.6) {
    this.log("Post-processing detection results...");
    const { width, height, resizeRatio, originalWidth, originalHeight } = input;
    if (this.engine === "opencv" && this.platform.imageProcessor) {
      this.lastDetectionCanvas = this.debugging.debug && this.debugging.debugFolder ? tensorToCanvas(detection, width, height, this.platform.createCanvas.bind(this.platform)) : null;
      return this.postprocessWithOpenCV(detection, width, height, resizeRatio, originalWidth, originalHeight, minBoxAreaOnPadded, paddingVertical, paddingHorizontal);
    }
    let canvas = tensorToCanvas(detection, width, height, this.platform.createCanvas.bind(this.platform));
    this.lastDetectionCanvas = canvas;
    return this.postprocessWithCanvasNative(canvas, resizeRatio, originalWidth, originalHeight, minBoxAreaOnPadded, paddingVertical, paddingHorizontal);
  }
  postprocessWithOpenCV(detection, width, height, resizeRatio, originalWidth, originalHeight, minBoxAreaOnPadded, paddingVertical, paddingHorizontal) {
    let ip2 = this.platform.imageProcessor;
    let mat = new ip2.cv.Mat(height, width, ip2.cv.CV_8UC1);
    let matData = mat.data;
    let pixelCount = width * height;
    for (let i = 0; i < pixelCount; i++) {
      let probability = detection[i] || 0;
      matData[i] = Math.round(Math.min(Math.max(probability, 0), 1) * 255);
    }
    let processor = new ip2.ImageProcessor(mat);
    try {
      let contours = new ip2.Contours(processor.toMat(), { mode: ip2.cv.RETR_LIST, method: ip2.cv.CHAIN_APPROX_SIMPLE });
      try {
        let boxes = extractBoxesFromContours(contours, width, height, resizeRatio, originalWidth, originalHeight, minBoxAreaOnPadded, paddingVertical, paddingHorizontal);
        this.log(`Found ${boxes.length} potential text boxes (opencv)`);
        return boxes;
      } finally {
        contours.destroy();
      }
    } finally {
      processor.destroy();
    }
  }
  postprocessWithCanvasNative(canvas, resizeRatio, originalWidth, originalHeight, minBoxAreaOnPadded, paddingVertical, paddingHorizontal) {
    let processor = this.platform.canvas.createProcessor(canvas).grayscale().threshold({ thresh: 0 });
    let regions = processor.findRegions({ foreground: "light", minArea: minBoxAreaOnPadded, thresh: 0 });
    let boxes = extractBoxesFromRegions(regions, canvas.width, canvas.height, resizeRatio, originalWidth, originalHeight, paddingVertical, paddingHorizontal);
    this.log(`Found ${boxes.length} potential text boxes (canvas-native)`);
    return boxes;
  }
  async debugDetectionCanvas(canvas, _width, _height) {
    let dir = this.debugging.debugFolder ?? "";
    await this.platform.saveDebugImage(canvas, "detection-debug", dir);
    this.log(`Probability map visualized and saved to: ${dir}`);
  }
  async debugDetectedBoxes(image, boxes) {
    let source = this.platform.isCanvas(image) ? image : await this.platform.canvas.prepareCanvas(image);
    let canvas = this.platform.createCanvas(source.width, source.height);
    let ctx = canvas.getContext("2d");
    ctx.drawImage(source, 0, 0);
    for (let box of boxes) {
      const { x, y, width, height } = box;
      this.platform.canvas.getToolkit().drawLine({ ctx, x, y, width, height });
    }
    let dir = this.debugging.debugFolder ?? "";
    await this.platform.saveDebugImage(canvas, "boxes-debug", dir);
    this.log(`Boxes visualized and saved to: ${dir}`);
  }
};

// node_modules/ppu-paddle-ocr/core/batch.js
function toAbortError(signal) {
  return signal.reason instanceof Error ? signal.reason : new DOMException("The batch operation was aborted.", "AbortError");
}
function toAsyncIterator(inputs) {
  if (Symbol.asyncIterator in inputs) {
    return inputs[Symbol.asyncIterator]();
  }
  let sync = inputs[Symbol.iterator]();
  return { next: () => Promise.resolve(sync.next()), return: (value) => Promise.resolve(sync.return?.(value) ?? { done: true, value: void 0 }) };
}
async function runPool(inputs, options, task, onSettle) {
  const { settle, signal } = options;
  let concurrency = Math.max(1, Math.floor(options.concurrency));
  if (signal?.aborted) throw toAbortError(signal);
  let nextIndex = 0;
  let done = 0;
  let stopped = false;
  let failed = false;
  let failure;
  let array = Array.isArray(inputs) ? inputs : null;
  let iterator = array ? null : toAsyncIterator(inputs);
  let lock = Promise.resolve();
  let nextItem = async () => {
    let previous = lock;
    let release;
    lock = new Promise((resolve) => {
      release = resolve;
    });
    await previous;
    try {
      return await iterator.next();
    } finally {
      release();
    }
  };
  let onAbort = () => {
    stopped = true;
  };
  signal?.addEventListener("abort", onAbort, { once: true });
  let worker = async () => {
    while (!stopped) {
      let item;
      let index;
      if (array) {
        if (nextIndex >= array.length) return;
        index = nextIndex++;
        item = array[index];
      } else {
        let next = await nextItem();
        if (next.done || stopped) return;
        index = nextIndex++;
        item = next.value;
      }
      try {
        let value = await task(item, index);
        if (stopped) return;
        onSettle({ index, status: "fulfilled", value });
      } catch (reason) {
        if (settle) {
          onSettle({ index, status: "rejected", reason });
        } else {
          stopped = true;
          failed = true;
          failure = reason;
          return;
        }
      } finally {
        done++;
        options.onProgress?.(done, options.total);
      }
    }
  };
  try {
    await Promise.all(Array.from({ length: concurrency }, () => worker()));
  } finally {
    signal?.removeEventListener("abort", onAbort);
    await iterator?.return?.();
  }
  if (signal?.aborted) throw toAbortError(signal);
  if (failed) throw failure;
}
function createAsyncQueue() {
  let items = [];
  let wake = null;
  let closed = false;
  let failure = null;
  let notify = () => {
    let w = wake;
    wake = null;
    w?.();
  };
  return { push(item) {
    items.push(item);
    notify();
  }, close() {
    closed = true;
    notify();
  }, fail(error) {
    failure = { error };
    closed = true;
    notify();
  }, async *drain() {
    while (true) {
      while (items.length > 0) {
        yield items.shift();
      }
      if (failure) throw failure.error;
      if (closed) return;
      await new Promise((resolve) => {
        wake = resolve;
      });
    }
  } };
}
var DEFAULT_CPU_CONCURRENCY = 4;
function resolveConcurrency(value, providers) {
  if (typeof value === "number" && value > 0) return Math.floor(value);
  let usesAccelerator = (providers ?? []).some((provider) => {
    let name = (typeof provider === "string" ? provider : provider.name).toLowerCase();
    return name !== "cpu" && name !== "wasm";
  });
  return usesAccelerator ? 1 : DEFAULT_CPU_CONCURRENCY;
}
function poolOptions(inputs, options, providers) {
  return { concurrency: resolveConcurrency(options?.concurrency, providers), settle: options?.settle ?? false, signal: options?.signal, onProgress: options?.onProgress, total: Array.isArray(inputs) ? inputs.length : void 0 };
}
async function collectBatch(inputs, options, providers, task) {
  let collected = [];
  await runPool(inputs, poolOptions(inputs, options, providers), task, (result) => {
    collected[result.index] = result;
  });
  if (options?.settle) return collected;
  return collected.map((item) => item.status === "fulfilled" ? item.value : void 0);
}
async function* streamBatch(inputs, options, providers, task) {
  let queue = createAsyncQueue();
  let pump = (async () => {
    try {
      await runPool(inputs, poolOptions(inputs, options, providers), task, (result) => queue.push(result));
      queue.close();
    } catch (error) {
      queue.fail(error);
    }
  })();
  yield* queue.drain();
  await pump;
}

// node_modules/ppu-paddle-ocr/core/detection/crop-boxes.js
async function cropDetectedBoxes(platform, canvas, boxes, options) {
  let toolkit = platform.canvas.getToolkit();
  let crops = [];
  for (const [index, box] of boxes.entries()) {
    let cropCanvas = toolkit.crop({ bbox: { x0: box.x, y0: box.y, x1: box.x + box.width, y1: box.y + box.height }, canvas });
    if (options.saveCropsTo && platform.saveImage) {
      let filename = `crop_${String(index).padStart(3, "0")}.png`;
      await platform.saveImage(cropCanvas, [options.saveCropsTo, filename].join(platform.pathSeparator));
    }
    if (options.crop) {
      crops.push(await canvasToPngBuffer(cropCanvas));
    }
  }
  return crops;
}
async function canvasToPngBuffer(canvas) {
  let c = canvas;
  if (typeof c.toBuffer === "function") {
    let buffer = c.toBuffer("image/png");
    return buffer.buffer.slice(buffer.byteOffset, buffer.byteOffset + buffer.byteLength);
  }
  if (typeof c.convertToBlob === "function") {
    let blob = await c.convertToBlob({ type: "image/png" });
    return blob.arrayBuffer();
  }
  if (typeof c.toBlob === "function") {
    let toBlob = c.toBlob.bind(c);
    let blob = await new Promise((resolve, reject) => toBlob((b) => b ? resolve(b) : reject(new Error("Canvas toBlob() returned null")), "image/png"));
    return blob.arrayBuffer();
  }
  throw new Error("Canvas cannot be encoded to a PNG buffer on this platform");
}

// node_modules/ppu-paddle-ocr/core/recognition/custom-dictionary.js
async function loadCustomDictionary(platform, dictionary) {
  let bytes = typeof dictionary === "string" ? await platform.loadResource(dictionary, dictionary) : dictionary;
  let characters = parseDictionary(new TextDecoder("utf-8").decode(bytes));
  if (characters.length === 0) {
    throw new Error("Custom character dictionary is empty or could not be loaded.");
  }
  return characters;
}

// node_modules/ppu-paddle-ocr/core/recognition/line-grouping.js
function flattenResults(results) {
  if (results.length === 0) {
    return { text: "", results: [], confidence: 0 };
  }
  let text = results.map((r) => r.text).join(" ");
  let avgConfidence = results.reduce((sum, r) => sum + r.confidence, 0) / results.length;
  return { text, results, confidence: avgConfidence };
}
function groupResultsByLine(results) {
  if (results.length === 0) {
    return { text: "", lines: [], confidence: 0 };
  }
  let lines = [];
  let currentLine = [];
  let firstResult = results[0];
  if (!firstResult) return { text: "", lines: [], confidence: 0 };
  let currentY = firstResult.box.y;
  let avgHeight = firstResult.box.height;
  for (let result of results) {
    const { box } = result;
    if (Math.abs(box.y - currentY) < avgHeight / 2) {
      currentLine.push(result);
      avgHeight = (avgHeight * (currentLine.length - 1) + box.height) / currentLine.length;
    } else {
      currentLine.sort((a, b) => a.box.x - b.box.x);
      lines.push(currentLine);
      currentLine = [result];
      currentY = box.y;
      avgHeight = box.height;
    }
  }
  if (currentLine.length > 0) {
    currentLine.sort((a, b) => a.box.x - b.box.x);
    lines.push(currentLine);
  }
  let fullText = lines.map((line) => line.map((r) => r.text).join(" ")).join(`
`);
  let totalConfidence = lines.reduce((sum, line) => sum + line.reduce((s, r) => s + r.confidence, 0), 0);
  let totalItems = lines.reduce((sum, line) => sum + line.length, 0);
  return { text: fullText, lines, confidence: totalItems > 0 ? totalConfidence / totalItems : 0 };
}
function groupBoxesIntoLines(boxes) {
  if (boxes.length === 0) return [];
  let sorted = [...boxes].sort((a, b) => a.box.y - b.box.y || a.box.x - b.box.x);
  let lines = [];
  let firstSorted = sorted[0];
  if (!firstSorted) return [];
  let currentLine = [firstSorted];
  let currentLineHeightSum = firstSorted.box.height;
  let avgHeight = firstSorted.box.height;
  for (let i = 1; i < sorted.length; i++) {
    let current = sorted[i];
    let previous = sorted[i - 1];
    if (!current || !previous) continue;
    let verticalGap2 = Math.abs(current.box.y - previous.box.y);
    let threshold = avgHeight * 0.5;
    if (verticalGap2 <= threshold) {
      currentLine.push(current);
      currentLineHeightSum += current.box.height;
      avgHeight = currentLineHeightSum / currentLine.length;
    } else {
      currentLine.sort((a, b) => a.box.x - b.box.x);
      lines.push(currentLine);
      currentLine = [current];
      currentLineHeightSum = current.box.height;
      avgHeight = current.box.height;
    }
  }
  if (currentLine.length > 0) {
    currentLine.sort((a, b) => a.box.x - b.box.x);
    lines.push(currentLine);
  }
  return lines;
}
var MAX_BOX_STRETCH = 4;
var MAX_MERGED_WIDTH = 16384;
function mergeLineCrop(sourceCanvas, lineBoxes, createCanvas, canvasOps) {
  let minX = Math.min(...lineBoxes.map((b) => b.box.x));
  let minY = Math.min(...lineBoxes.map((b) => b.box.y));
  let maxRight = Math.max(...lineBoxes.map((b) => b.box.x + b.box.width));
  let maxBottom = Math.max(...lineBoxes.map((b) => b.box.y + b.box.height));
  let mergedBox = { x: minX, y: minY, width: maxRight - minX, height: maxBottom - minY };
  let commonHeight = maxBottom - minY;
  let gap = Math.max(1, Math.round(commonHeight * 0.4));
  let widths = lineBoxes.map(({ box }) => Math.max(1, Math.round(box.width * Math.min(commonHeight / box.height, MAX_BOX_STRETCH))));
  let totalWidth = widths.reduce((sum, w) => sum + w, 0) + gap * (lineBoxes.length - 1);
  if (totalWidth > MAX_MERGED_WIDTH) {
    let shrink = MAX_MERGED_WIDTH / totalWidth;
    widths = widths.map((w) => Math.max(1, Math.round(w * shrink)));
    gap = Math.max(1, Math.floor(gap * shrink));
  }
  let commonWidth = widths.reduce((sum, w) => sum + w, 0) + gap * (lineBoxes.length - 1);
  let mergedCanvas = createCanvas(commonWidth, commonHeight);
  let ctx = mergedCanvas.getContext("2d");
  ctx.fillStyle = "white";
  ctx.fillRect(0, 0, commonWidth, commonHeight);
  let offsetX = 0;
  let cropWidths = [];
  for (let i = 0; i < lineBoxes.length; i++) {
    let entry = lineBoxes[i];
    let stretchedWidth = widths[i];
    if (!entry || stretchedWidth === void 0) continue;
    const { box } = entry;
    let cropped = canvasOps.getToolkit().crop({ bbox: { x0: box.x, y0: box.y, x1: box.x + box.width, y1: box.y + box.height }, canvas: sourceCanvas });
    ctx.drawImage(cropped, 0, 0, box.width, box.height, offsetX, 0, stretchedWidth, commonHeight);
    let trailingGap = i < lineBoxes.length - 1 ? gap : 0;
    cropWidths.push(stretchedWidth + trailingGap);
    offsetX += stretchedWidth + trailingGap;
  }
  return { mergedCanvas, mergedBox, cropWidths };
}
function splitTextByPositions(text, positions, segmentWidths) {
  let chars = [...text];
  if (positions.length !== chars.length || segmentWidths.length === 0) {
    return splitBatchTextByWidths(text, segmentWidths);
  }
  let totalWidth = segmentWidths.reduce((a, b) => a + b, 0);
  let result = segmentWidths.map(() => "");
  let seg = 0;
  let segEnd = (segmentWidths[0] ?? 0) / totalWidth;
  for (let i = 0; i < chars.length; i++) {
    let pos = positions[i] ?? 0;
    while (pos >= segEnd && seg < segmentWidths.length - 1) {
      seg++;
      segEnd += (segmentWidths[seg] ?? 0) / totalWidth;
    }
    result[seg] += chars[i] ?? "";
  }
  return result;
}
var CUT_SNAP_RANGE = 4;
function splitBatchTextByWidths(text, cropWidths) {
  if (cropWidths.length === 1) {
    return [text];
  }
  let totalWidth = cropWidths.reduce((a, b) => a + b, 0);
  let chars = [...text];
  let charWidth = chars.length > 0 ? totalWidth / chars.length : 0;
  let result = [];
  let charIdx = 0;
  for (let i = 0; i < cropWidths.length; i++) {
    if (i === cropWidths.length - 1) {
      result.push(chars.slice(charIdx).join(""));
      break;
    }
    let ideal = Math.min(charIdx + Math.round((cropWidths[i] ?? 0) / charWidth), chars.length);
    let cut = ideal;
    let skipSpace = false;
    for (let d = 0; d <= CUT_SNAP_RANGE && !skipSpace; d++) {
      for (let cand of [ideal - d, ideal + d]) {
        let ch2 = chars[cand];
        if (cand > charIdx && cand < chars.length && ch2 !== void 0 && /\s/.test(ch2)) {
          cut = cand;
          skipSpace = true;
          break;
        }
      }
    }
    result.push(chars.slice(charIdx, cut).join(""));
    charIdx = skipSpace ? cut + 1 : cut;
  }
  return result;
}
function packIntoBatches(items, widthOf, targetWidth, separatorGap) {
  let sorted = [...items].sort((a, b) => widthOf(b) - widthOf(a));
  let batches = [];
  let widths = [];
  for (let item of sorted) {
    let placed = false;
    for (let b = 0; b < batches.length; b++) {
      let batch = batches[b];
      let width = widths[b];
      if (batch === void 0 || width === void 0) continue;
      let gap = separatorGap * batch.length;
      if (width + gap + widthOf(item) <= targetWidth) {
        batch.push(item);
        widths[b] = width + widthOf(item);
        placed = true;
        break;
      }
    }
    if (!placed) {
      batches.push([item]);
      widths.push(widthOf(item));
    }
  }
  return batches;
}

// node_modules/ppu-paddle-ocr/core/image-cache.js
var ImageCache = class {
  cache = /* @__PURE__ */ new Map();
  maxSize;
  constructor(maxSize = 10) {
    this.maxSize = maxSize;
  }
  get(key) {
    let value = this.cache.get(key);
    if (value !== void 0) {
      this.cache.delete(key);
      this.cache.set(key, value);
      return value;
    }
    return;
  }
  set(key, value) {
    if (this.cache.has(key)) {
      this.cache.delete(key);
    } else if (this.cache.size >= this.maxSize) {
      let firstKey = this.cache.keys().next().value;
      if (firstKey !== void 0) {
        this.cache.delete(firstKey);
      }
    }
    this.cache.set(key, value);
  }
  clear() {
    this.cache.clear();
  }
  static generateKey(imageBuffer) {
    let view = new Uint8Array(imageBuffer);
    if (view.length === 0) return "0_0";
    let samples = Math.min(view.length, MAX_KEY_SAMPLES);
    let last = view.length - 1;
    let hash = 0;
    for (let k2 = 0; k2 < samples; k2++) {
      let index = samples === 1 ? 0 : Math.round(k2 * last / (samples - 1));
      hash = (hash << 5) - hash + (view[index] ?? 0);
      hash = hash & hash;
    }
    return `${hash}_${view.length}`;
  }
};
var MAX_KEY_SAMPLES = 4096;
var identities = /* @__PURE__ */ new WeakMap();
var nextIdentity = 1;
function cacheIdentity(value) {
  if (!value) return "none";
  let identity = identities.get(value);
  if (identity === void 0) {
    identity = nextIdentity++;
    identities.set(value, identity);
  }
  return String(identity);
}
var globalImageCache = new ImageCache();
function bypassesCache(options) {
  return Boolean(options?.noCache || options?.dictionary || options?.strategy !== void 0 || options?.minimumConfidence !== void 0 || options?.spaceRecovery !== void 0 || options?.rotateVerticalCrops !== void 0 || options?.recBatchSize !== void 0);
}

// node_modules/ppu-paddle-ocr/core/image-source.js
var IMAGE_SOURCE_ERROR = "Invalid image string format. Must be an HTTP URL, an absolute path, ArrayBuffer, or Canvas";
async function loadImageString(platform, image) {
  if (!image.startsWith("http") && !image.startsWith("/")) {
    throw new Error(IMAGE_SOURCE_ERROR);
  }
  return platform.loadResource(image, image);
}
async function readImageBytes(platform, image) {
  if (typeof image === "string") return loadImageString(platform, image);
  if (image instanceof ArrayBuffer) return image;
  if (typeof image.toBuffer === "function") {
    let canvasWithBuffer = image;
    let buffer = canvasWithBuffer.toBuffer("image/png");
    return buffer.buffer.slice(buffer.byteOffset, buffer.byteOffset + buffer.byteLength);
  }
  let canvasWithCtx = image;
  let ctx = canvasWithCtx.getContext("2d", { willReadFrequently: true });
  let imageData = ctx.getImageData(0, 0, canvasWithCtx.width, canvasWithCtx.height);
  let data = imageData.data;
  return data.buffer.slice(data.byteOffset, data.byteOffset + data.byteLength);
}
async function toCanvas(platform, image) {
  if (typeof image === "string") {
    return platform.canvas.prepareCanvas(await loadImageString(platform, image));
  }
  if (image instanceof ArrayBuffer) return platform.canvas.prepareCanvas(image);
  return image;
}

// node_modules/ppu-paddle-ocr/core/session-factory.js
function sessionOptionsFor(settings, role) {
  return { ...settings.session, ...settings.sessions?.[role] };
}
function configuredProviders(settings) {
  let own = Object.values(settings.sessions ?? {}).flatMap((options) => options?.executionProviders ?? []);
  return [...settings.session?.executionProviders ?? [], ...own];
}
function afterFallback(settings, role, providers) {
  let own = settings.sessions?.[role];
  if (own?.executionProviders) {
    let sessions = { ...settings.sessions, [role]: { ...own, executionProviders: providers } };
    return { ...settings, sessions };
  }
  return { ...settings, session: { ...settings.session, executionProviders: providers } };
}
var ALWAYS_AVAILABLE_FALLBACKS = /* @__PURE__ */ new Set(["cpu", "wasm"]);
function providerName(provider) {
  return typeof provider === "string" ? provider : provider.name;
}
async function createSessionWithFallback(ort, modelData, sessionOpts, logger, onFallback) {
  const { onSessionFallback, ...opts } = sessionOpts ?? {};
  try {
    return await ort.InferenceSession.create(modelData, opts);
  } catch (err) {
    let providers = opts.executionProviders ?? [];
    let names = providers.map(providerName);
    let alreadySafe = names.every((n) => ALWAYS_AVAILABLE_FALLBACKS.has(n));
    if (alreadySafe || names.length === 0) {
      throw err;
    }
    let fallback = names.find((n) => ALWAYS_AVAILABLE_FALLBACKS.has(n));
    let fallbackName = fallback ?? (names.includes("wasm") ? "wasm" : "cpu");
    let msg = err instanceof Error ? err.message : String(err);
    logger(`executionProviders=${JSON.stringify(names)} failed (${msg}); falling back to ["${fallbackName}"].`);
    let fallbackOpts = { ...opts, executionProviders: [fallbackName] };
    onFallback?.({ ...fallbackOpts, onSessionFallback });
    let session = await ort.InferenceSession.create(modelData, fallbackOpts);
    onSessionFallback?.(err);
    return session;
  }
}

// node_modules/ppu-paddle-ocr/core/unwarping/arbdr-geometry.js
var ARBDR_VIEW = { width: 488, height: 712 };
var MARGIN = 0.03;
var EPS = 1e-8;
function viewTensor(rgba, source, at2) {
  const { width, height } = ARBDR_VIEW;
  let plane = width * height;
  let tensor = new Float32Array(3 * plane);
  let lastX = source.width - 1;
  let lastY = source.height - 1;
  for (let row = 0, out = 0; row < height; row++) {
    for (let column = 0; column < width; column++, out++) {
      const { x, y } = at2(column, row);
      let x0 = Math.floor(x);
      let y0 = Math.floor(y);
      let fx = x - x0;
      let fy2 = y - y0;
      let r = 0;
      let g = 0;
      let b = 0;
      for (let corner = 0; corner < 4; corner++) {
        let xi = x0 + (corner & 1);
        let yi = y0 + (corner >> 1);
        if (xi < 0 || yi < 0 || xi > lastX || yi > lastY) continue;
        let weight = (corner & 1 ? fx : 1 - fx) * (corner >> 1 ? fy2 : 1 - fy2);
        let p = (yi * source.width + xi) * 4;
        r += weight * rgba[p];
        g += weight * rgba[p + 1];
        b += weight * rgba[p + 2];
      }
      tensor[out] = r / 255;
      tensor[plane + out] = g / 255;
      tensor[2 * plane + out] = b / 255;
    }
  }
  return tensor;
}
function resizedView(rgba, source) {
  let sx = source.width / ARBDR_VIEW.width;
  let sy2 = source.height / ARBDR_VIEW.height;
  let clamp = (value, last) => Math.min(last, Math.max(0, value));
  return viewTensor(rgba, source, (column, row) => ({ x: clamp((column + 0.5) * sx - 0.5, source.width - 1), y: clamp((row + 0.5) * sy2 - 0.5, source.height - 1) }));
}
function gridView(rgba, source, grid2) {
  const { columns, rows, x, y } = grid2;
  const { width, height } = ARBDR_VIEW;
  return viewTensor(rgba, source, (column, row) => {
    let gu2 = column * (columns - 1) / (width - 1);
    let gv = row * (rows - 1) / (height - 1);
    let i = Math.min(columns - 2, Math.floor(gu2));
    let j = Math.min(rows - 2, Math.floor(gv));
    let fu2 = gu2 - i;
    let fv = gv - j;
    let a = j * columns + i;
    let c = a + columns;
    let lerp = (plane) => (plane[a] * (1 - fu2) + plane[a + 1] * fu2) * (1 - fv) + (plane[c] * (1 - fu2) + plane[c + 1] * fu2) * fv;
    return { x: lerp(x) * (source.width - 1), y: lerp(y) * (source.height - 1) };
  });
}
function solve3(m, b) {
  let rows = m.map((row, i) => [...row, b[i] ?? 0]);
  for (let c = 0; c < 3; c++) {
    let pivot = c;
    for (let r = c + 1; r < 3; r++) {
      if (Math.abs(rows[r][c]) > Math.abs(rows[pivot][c])) pivot = r;
    }
    [rows[c], rows[pivot]] = [rows[pivot], rows[c]];
    for (let r = 0; r < 3; r++) {
      if (r === c) continue;
      let factor = rows[r][c] / rows[c][c];
      for (let k2 = c; k2 < 4; k2++) rows[r][k2] -= factor * rows[c][k2];
    }
  }
  return rows.map((row, i) => row[3] / row[i]);
}
function affineFromGrid(grid2) {
  const { columns, rows } = grid2;
  let nodes = columns * rows;
  let gx = (n) => grid2.x[n] * 2 - 1;
  let gy2 = (n) => grid2.y[n] * 2 - 1;
  let inFrame = (n) => Math.abs(gx(n)) <= 1 && Math.abs(gy2(n)) <= 1;
  let inside = 0;
  for (let n = 0; n < nodes; n++) if (inFrame(n)) inside++;
  let xtx = [[EPS, 0, 0], [0, EPS, 0], [0, 0, EPS]];
  let xtyX = [0, 0, 0];
  let xtyY = [0, 0, 0];
  for (let j = 0, n = 0; j < rows; j++) {
    for (let i = 0; i < columns; i++, n++) {
      if (inside >= 3 && !inFrame(n)) continue;
      let row = [gx(n), gy2(n), 1];
      let target = [-1 + 2 * i / (columns - 1), -1 + 2 * j / (rows - 1)];
      for (let r = 0; r < 3; r++) {
        for (let c2 = 0; c2 < 3; c2++) xtx[r][c2] += row[r] * row[c2];
        xtyX[r] += row[r] * target[0];
        xtyY[r] += row[r] * target[1];
      }
    }
  }
  let ax = solve3(xtx, xtyX);
  let ay2 = solve3(xtx, xtyY);
  let minX = 1 / 0;
  let minY = 1 / 0;
  let maxX = -1 / 0;
  let maxY = -1 / 0;
  for (let n = 0; n < nodes; n++) {
    let px = ax[0] * gx(n) + ax[1] * gy2(n) + ax[2];
    let py = ay2[0] * gx(n) + ay2[1] * gy2(n) + ay2[2];
    minX = Math.min(minX, px);
    maxX = Math.max(maxX, px);
    minY = Math.min(minY, py);
    maxY = Math.max(maxY, py);
  }
  let scaleX = 2 / (maxX - minX + EPS);
  let scaleY = 2 / (maxY - minY + EPS);
  let a = scaleX * (1 - 2 * MARGIN) * ax[0];
  let b = scaleX * (1 - 2 * MARGIN) * ax[1];
  let c = scaleX * (1 - 2 * MARGIN) * ax[2] - scaleX * minX - 1;
  let d = scaleY * (1 - 2 * MARGIN) * ay2[0];
  let e = scaleY * (1 - 2 * MARGIN) * ay2[1];
  let f = scaleY * (1 - 2 * MARGIN) * ay2[2] - scaleY * minY - 1;
  let det = a * e - b * d;
  return [e / det, -b / det, (b * f - c * e) / det, -d / det, a / det, (c * d - a * f) / det];
}
function affineGrid(affine, columns = 2, rows = 2) {
  let x = new Float32Array(columns * rows);
  let y = new Float32Array(columns * rows);
  for (let j = 0, n = 0; j < rows; j++) {
    for (let i = 0; i < columns; i++, n++) {
      let u = -1 + 2 * i / (columns - 1);
      let v = -1 + 2 * j / (rows - 1);
      x[n] = (affine[0] * u + affine[1] * v + affine[2] + 1) / 2;
      y[n] = (affine[3] * u + affine[4] * v + affine[5] + 1) / 2;
    }
  }
  return { columns, rows, x, y };
}
function gridToPhoto(grid2, affine) {
  let x = new Float32Array(grid2.x.length);
  let y = new Float32Array(grid2.y.length);
  for (let n = 0; n < grid2.x.length; n++) {
    let u = grid2.x[n] * 2 - 1;
    let v = grid2.y[n] * 2 - 1;
    x[n] = (affine[0] * u + affine[1] * v + affine[2] + 1) / 2;
    y[n] = (affine[3] * u + affine[4] * v + affine[5] + 1) / 2;
  }
  return { columns: grid2.columns, rows: grid2.rows, x, y };
}
function reflect(index, size) {
  if (size <= 1) return 0;
  let period = 2 * (size - 1);
  let m = (index % period + period) % period;
  return m >= size ? period - m : m;
}
function composeReflected(cumulative, local) {
  const { columns, rows } = cumulative;
  let nodes = local.x.length;
  let x = new Float32Array(nodes);
  let y = new Float32Array(nodes);
  for (let n = 0; n < nodes; n++) {
    let px = local.x[n] * (columns - 1);
    let py = local.y[n] * (rows - 1);
    let x0 = Math.floor(px);
    let y0 = Math.floor(py);
    let wx = px - x0;
    let wy2 = py - y0;
    let left = reflect(x0, columns);
    let right3 = reflect(x0 + 1, columns);
    let top = reflect(y0, rows) * columns;
    let bottom2 = reflect(y0 + 1, rows) * columns;
    let blend = (plane) => plane[top + left] * (1 - wx) * (1 - wy2) + plane[top + right3] * wx * (1 - wy2) + plane[bottom2 + left] * (1 - wx) * wy2 + plane[bottom2 + right3] * wx * wy2;
    x[n] = blend(cumulative.x);
    y[n] = blend(cumulative.y);
  }
  return { columns: local.columns, rows: local.rows, x, y };
}
function isFiniteGrid(grid2) {
  return grid2.x.every(Number.isFinite) && grid2.y.every(Number.isFinite);
}

// node_modules/ppu-paddle-ocr/core/unwarping/grid.js
var OUT_OF_FRAME_SHARE_LIMIT = 0.2;
var FRAME_MARGIN = 0.02;
function gridFromTensor(data, dims) {
  const [batch, channels, rows, columns] = dims;
  if (dims.length !== 4 || batch !== 1 || channels !== 2 || rows === void 0 || columns === void 0 || rows < 2 || columns < 2) {
    throw new Error(`Unwarping model returned shape [${dims.join(", ")}], expected [1, 2, rows, columns]. The model must output the deformation grid, not a corrected image.`);
  }
  let nodes = rows * columns;
  let x = new Float32Array(nodes);
  let y = new Float32Array(nodes);
  for (let i = 0; i < nodes; i++) {
    x[i] = (data[i] + 1) / 2;
    y[i] = (data[nodes + i] + 1) / 2;
  }
  return { columns, rows, x, y };
}
function sampleGrid(grid2, u, v) {
  const { columns, rows, x, y } = grid2;
  let gu2 = u * (columns - 1);
  let gv = v * (rows - 1);
  let i0 = Math.min(columns - 2, Math.max(0, Math.floor(gu2)));
  let j0 = Math.min(rows - 2, Math.max(0, Math.floor(gv)));
  let fu2 = gu2 - i0;
  let fv = gv - j0;
  let a = j0 * columns + i0;
  let b = a + columns;
  let lerp2 = (plane) => (plane[a] * (1 - fu2) + plane[a + 1] * fu2) * (1 - fv) + (plane[b] * (1 - fu2) + plane[b + 1] * fu2) * fv;
  return { x: lerp2(x), y: lerp2(y) };
}
function measurePageSize(grid2, source) {
  const { columns, rows, x, y } = grid2;
  let scaleX = source.width - 1;
  let scaleY = source.height - 1;
  let rowLengths = new Float64Array(rows);
  for (let j = 0; j < rows; j++) {
    let length = 0;
    for (let i = 1; i < columns; i++) {
      let n = j * columns + i;
      length += Math.hypot((x[n] - x[n - 1]) * scaleX, (y[n] - y[n - 1]) * scaleY);
    }
    rowLengths[j] = length;
  }
  let columnLengths = new Float64Array(columns);
  for (let i = 0; i < columns; i++) {
    let length = 0;
    for (let j = 1; j < rows; j++) {
      let n = j * columns + i;
      length += Math.hypot((x[n] - x[n - columns]) * scaleX, (y[n] - y[n - columns]) * scaleY);
    }
    columnLengths[i] = length;
  }
  return { width: Math.max(1, Math.round(median(rowLengths)) + 1), height: Math.max(1, Math.round(median(columnLengths)) + 1) };
}
function gridDefect(grid2) {
  if (hasFoldedCell(grid2)) return "folded";
  if (outOfFrameShare(grid2) > OUT_OF_FRAME_SHARE_LIMIT) return "out-of-frame";
  return null;
}
function gridDistortion(grid2, source) {
  const { columns, rows, x, y } = grid2;
  let scaleX = source.width - 1;
  let scaleY = source.height - 1;
  let sumOfSquares = 0;
  let segments = 0;
  for (let j = 0; j < rows; j++) {
    for (let i = 0; i < columns; i++) {
      let n = j * columns + i;
      if (i > 0) {
        let turn = Math.atan2((y[n] - y[n - 1]) * scaleY, (x[n] - x[n - 1]) * scaleX);
        sumOfSquares += turn * turn;
        segments++;
      }
      if (j > 0) {
        let turn = Math.atan2((x[n] - x[n - columns]) * scaleX, (y[n] - y[n - columns]) * scaleY);
        sumOfSquares += turn * turn;
        segments++;
      }
    }
  }
  return Math.sqrt(sumOfSquares / segments) * 180 / Math.PI;
}
function composeGrids(first, second) {
  let nodes = second.x.length;
  let x = new Float32Array(nodes);
  let y = new Float32Array(nodes);
  for (let n = 0; n < nodes; n++) {
    let source = sampleGrid(first, second.x[n], second.y[n]);
    x[n] = source.x;
    y[n] = source.y;
  }
  return { columns: second.columns, rows: second.rows, x, y };
}
function hasFoldedCell(grid2) {
  const { columns, rows, x, y } = grid2;
  let turn = (origin, right3, down) => (x[right3] - x[origin]) * (y[down] - y[origin]) - (y[right3] - y[origin]) * (x[down] - x[origin]);
  for (let j = 0; j < rows - 1; j++) {
    for (let i = 0; i < columns - 1; i++) {
      let topLeft = j * columns + i;
      let topRight = topLeft + 1;
      let bottomLeft = topLeft + columns;
      let bottomRight = bottomLeft + 1;
      if (turn(topLeft, topRight, bottomLeft) <= 0 || turn(bottomRight, bottomLeft, topRight) <= 0) {
        return true;
      }
    }
  }
  return false;
}
function outOfFrameShare(grid2) {
  const { x, y } = grid2;
  let low = -FRAME_MARGIN;
  let high = 1 + FRAME_MARGIN;
  let outside = 0;
  for (let n = 0; n < x.length; n++) {
    if (x[n] < low || x[n] > high || y[n] < low || y[n] > high) outside++;
  }
  return outside / x.length;
}
function median(values) {
  let sorted = Float64Array.from(values).sort();
  let middle2 = sorted.length >> 1;
  return sorted.length % 2 === 1 ? sorted[middle2] : (sorted[middle2 - 1] + sorted[middle2]) / 2;
}

// node_modules/ppu-paddle-ocr/core/unwarping/options.js
function checkUnwarpingOptions({ flatLimitDegrees } = {}) {
  if (flatLimitDegrees === void 0) return;
  if (!Number.isFinite(flatLimitDegrees) || flatLimitDegrees < 0) {
    throw new Error(`unwarping.flatLimitDegrees must be a number of 0 or more, got ${flatLimitDegrees}.`);
  }
}

// node_modules/ppu-paddle-ocr/core/unwarping/remap.js
function paperColour(rgba, source, grid2) {
  let lastX = source.width - 1;
  let lastY = source.height - 1;
  let reds = [];
  let greens = [];
  let blues = [];
  for (let n = 0; n < grid2.x.length; n++) {
    let px = Math.round(grid2.x[n] * lastX);
    let py = Math.round(grid2.y[n] * lastY);
    if (px < 0 || py < 0 || px > lastX || py > lastY) continue;
    let p = (py * source.width + px) * 4;
    reds.push(rgba[p]);
    greens.push(rgba[p + 1]);
    blues.push(rgba[p + 2]);
  }
  if (reds.length === 0) return [255, 255, 255];
  let middle2 = (values) => values.sort((a, b) => a - b)[values.length >> 1];
  return [middle2(reds), middle2(greens), middle2(blues)];
}
function remapImage(rgba, source, grid2, target, fill) {
  const { columns, rows, x: gridX, y: gridY } = grid2;
  const { width: sourceWidth, height: sourceHeight } = source;
  const { width, height } = target;
  let out = new Uint8ClampedArray(width * height * 4);
  let out32 = new Uint32Array(out.buffer);
  out[0] = fill[0];
  out[1] = fill[1];
  out[2] = fill[2];
  out[3] = 255;
  let fill32 = out32[0];
  let scaleX = sourceWidth - 1;
  let scaleY = sourceHeight - 1;
  let stride = sourceWidth * 4;
  let rowX = new Float64Array(columns);
  let rowY = new Float64Array(columns);
  let cellStart = new Int32Array(columns);
  let columnStep = width > 1 ? (columns - 1) / (width - 1) : 0;
  for (let i = 1; i < columns; i++) {
    cellStart[i] = i === columns - 1 || columnStep === 0 ? width : Math.min(width, Math.ceil(i / columnStep - 1e-9));
  }
  let rowStep = height > 1 ? (rows - 1) / (height - 1) : 0;
  for (let ty2 = 0; ty2 < height; ty2++) {
    let gv = ty2 * rowStep;
    let j0 = Math.min(rows - 2, Math.floor(gv));
    let fv = gv - j0;
    let upper = j0 * columns;
    let lower = upper + columns;
    for (let i = 0; i < columns; i++) {
      rowX[i] = (gridX[upper + i] * (1 - fv) + gridX[lower + i] * fv) * scaleX;
      rowY[i] = (gridY[upper + i] * (1 - fv) + gridY[lower + i] * fv) * scaleY;
    }
    let rowOffset = ty2 * width;
    for (let i = 0; i < columns - 1; i++) {
      let from = cellStart[i];
      let to2 = cellStart[i + 1];
      if (from >= to2) continue;
      let stepX = (rowX[i + 1] - rowX[i]) * columnStep;
      let stepY = (rowY[i + 1] - rowY[i]) * columnStep;
      let lead = from * columnStep - i;
      let sx = rowX[i] + (rowX[i + 1] - rowX[i]) * lead;
      let sy2 = rowY[i] + (rowY[i + 1] - rowY[i]) * lead;
      for (let tx = from; tx < to2; tx++, sx += stepX, sy2 += stepY) {
        if (sx < 0 || sy2 < 0 || sx > scaleX || sy2 > scaleY) {
          out32[rowOffset + tx] = fill32;
          continue;
        }
        let x0 = sx | 0;
        let y0 = sy2 | 0;
        let fx = sx - x0;
        let fy2 = sy2 - y0;
        let p00 = y0 * stride + x0 * 4;
        let p01 = x0 < scaleX ? p00 + 4 : p00;
        let p10 = y0 < scaleY ? p00 + stride : p00;
        let p11 = x0 < scaleX ? p10 + 4 : p10;
        let w00 = (1 - fx) * (1 - fy2);
        let w01 = fx * (1 - fy2);
        let w10 = (1 - fx) * fy2;
        let w11 = fx * fy2;
        let o = (rowOffset + tx) * 4;
        out[o] = rgba[p00] * w00 + rgba[p01] * w01 + rgba[p10] * w10 + rgba[p11] * w11;
        out[o + 1] = rgba[p00 + 1] * w00 + rgba[p01 + 1] * w01 + rgba[p10 + 1] * w10 + rgba[p11 + 1] * w11;
        out[o + 2] = rgba[p00 + 2] * w00 + rgba[p01 + 2] * w01 + rgba[p10 + 2] * w10 + rgba[p11 + 2] * w11;
        out[o + 3] = 255;
      }
    }
  }
  return out;
}

// node_modules/ppu-paddle-ocr/core/unwarping/image-tensor.js
var UNWARP_INPUT_WIDTH = 488;
var UNWARP_INPUT_HEIGHT = 712;
var NUM_CHANNELS2 = 3;
function rgbaToUnwarpTensor(rgba, width, height) {
  let plane = UNWARP_INPUT_WIDTH * UNWARP_INPUT_HEIGHT;
  let tensor = new Float32Array(NUM_CHANNELS2 * plane);
  let stepX = UNWARP_INPUT_WIDTH > 1 ? (width - 1) / (UNWARP_INPUT_WIDTH - 1) : 0;
  let stepY = UNWARP_INPUT_HEIGHT > 1 ? (height - 1) / (UNWARP_INPUT_HEIGHT - 1) : 0;
  let lastX = width - 1;
  let lastY = height - 1;
  let greenOffset = plane;
  let redOffset = plane * 2;
  let scale = 1 / 255;
  for (let ty2 = 0, out = 0; ty2 < UNWARP_INPUT_HEIGHT; ty2++) {
    let sy2 = ty2 * stepY;
    let y0 = Math.min(lastY, Math.floor(sy2));
    let y1 = Math.min(lastY, y0 + 1);
    let fy2 = sy2 - y0;
    let row0 = y0 * width * 4;
    let row1 = y1 * width * 4;
    for (let tx = 0; tx < UNWARP_INPUT_WIDTH; tx++, out++) {
      let sx = tx * stepX;
      let x0 = Math.min(lastX, Math.floor(sx));
      let x1 = Math.min(lastX, x0 + 1);
      let fx = sx - x0;
      let w00 = (1 - fx) * (1 - fy2) * scale;
      let w01 = fx * (1 - fy2) * scale;
      let w10 = (1 - fx) * fy2 * scale;
      let w11 = fx * fy2 * scale;
      let p00 = row0 + x0 * 4;
      let p01 = row0 + x1 * 4;
      let p10 = row1 + x0 * 4;
      let p11 = row1 + x1 * 4;
      tensor[out] = rgba[p00 + 2] * w00 + rgba[p01 + 2] * w01 + rgba[p10 + 2] * w10 + rgba[p11 + 2] * w11;
      tensor[greenOffset + out] = rgba[p00 + 1] * w00 + rgba[p01 + 1] * w01 + rgba[p10 + 1] * w10 + rgba[p11 + 1] * w11;
      tensor[redOffset + out] = rgba[p00] * w00 + rgba[p01] * w01 + rgba[p10] * w10 + rgba[p11] * w11;
    }
  }
  return tensor;
}

// node_modules/ppu-paddle-ocr/core/unwarping/steps.js
function buildWorkCanvas(platform, canvas, maxSideLength) {
  if (maxSideLength === void 0) return canvas;
  const { width, height, ratio } = calculateResizeDimensions(canvas.width, canvas.height, maxSideLength);
  if (ratio === 1) return canvas;
  let resized = platform.createCanvas(width, height);
  resized.getContext("2d").drawImage(canvas, 0, 0, canvas.width, canvas.height, 0, 0, width, height);
  return resized;
}
function canvasOf(platform, pixels, size) {
  let canvas = platform.createCanvas(size.width, size.height);
  let ctx = canvas.getContext("2d");
  let imageData = ctx.createImageData(size.width, size.height);
  imageData.data.set(pixels);
  ctx.putImageData(imageData, 0, 0);
  return canvas;
}
async function predictGrid(platform, session, tensor) {
  let inputName = session.inputNames[0];
  let outputName = session.outputNames[0];
  if (inputName === void 0 || outputName === void 0) {
    throw new Error("Unwarping model declares no input or no output.");
  }
  let input = new platform.ort.Tensor("float32", tensor, [1, 3, UNWARP_INPUT_HEIGHT, UNWARP_INPUT_WIDTH]);
  try {
    let results = await session.run({ [inputName]: input });
    let output = results[outputName];
    if (!output || !(output.data instanceof Float32Array)) {
      throw new Error(`Unwarping model output "${outputName}" is missing or not float32.`);
    }
    let grid2 = gridFromTensor(output.data, output.dims);
    output.dispose();
    return grid2;
  } finally {
    input.dispose();
  }
}

// node_modules/ppu-paddle-ocr/core/unwarping/unwarping.service.js
var UnwarpMapping = class {
  grid;
  page;
  source;
  constructor(grid2, page, source) {
    this.grid = grid2;
    this.page = page;
    this.source = source;
  }
  pointToSource(x, y) {
    let u = this.page.width > 1 ? x / (this.page.width - 1) : 0;
    let v = this.page.height > 1 ? y / (this.page.height - 1) : 0;
    let fraction = sampleGrid(this.grid, u, v);
    return { x: fraction.x * (this.source.width - 1), y: fraction.y * (this.source.height - 1) };
  }
  itemsToSource(items) {
    return items.map((item) => ({ ...item, box: this.boxToSource(item.box) }));
  }
  boxToSource(box) {
    let left = Number.POSITIVE_INFINITY;
    let top = Number.POSITIVE_INFINITY;
    let right3 = Number.NEGATIVE_INFINITY;
    let bottom2 = Number.NEGATIVE_INFINITY;
    for (const [fx, fy2] of BOX_OUTLINE) {
      let point = this.pointToSource(box.x + box.width * fx, box.y + box.height * fy2);
      if (point.x < left) left = point.x;
      if (point.x > right3) right3 = point.x;
      if (point.y < top) top = point.y;
      if (point.y > bottom2) bottom2 = point.y;
    }
    let x = Math.max(0, Math.floor(left + SNAP_TOLERANCE));
    let y = Math.max(0, Math.floor(top + SNAP_TOLERANCE));
    return { x, y, width: Math.max(0, Math.min(this.source.width, Math.ceil(right3 - SNAP_TOLERANCE)) - x), height: Math.max(0, Math.min(this.source.height, Math.ceil(bottom2 - SNAP_TOLERANCE)) - y) };
  }
};
var UnwarpingService = class {
  platform;
  session;
  debugging;
  flatLimit;
  skipLandscape;
  constructor(platform, session, debugging = {}, options = {}) {
    this.platform = platform;
    this.session = session;
    this.debugging = { ...DEFAULT_DEBUGGING_OPTIONS, ...debugging };
    checkUnwarpingOptions(options);
    const { flatLimitDegrees = FLAT_DISTORTION_LIMIT, skipLandscape = false } = options;
    this.flatLimit = flatLimitDegrees;
    this.skipLandscape = skipLandscape;
  }
  log(message) {
    if (this.debugging.verbose) {
      console.log(`[UnwarpingService] ${message}`);
    }
  }
  async run(canvas, maxSideLength) {
    let source = { width: canvas.width, height: canvas.height };
    if (this.skipLandscape && source.width > source.height) {
      return this.skipped(canvas, "landscape", null);
    }
    let work = buildWorkCanvas(this.platform, canvas, maxSideLength);
    let workSize = { width: work.width, height: work.height };
    let rgba = work.getContext("2d").getImageData(0, 0, work.width, work.height).data;
    let first = await predictGrid(this.platform, this.session, rgbaToUnwarpTensor(rgba, workSize.width, workSize.height));
    let distortion = gridDistortion(first, workSize);
    let defect = gridDefect(first);
    if (defect) return this.skipped(canvas, defect, distortion);
    if (distortion < this.flatLimit) return this.skipped(canvas, "flat", distortion);
    let fill = paperColour(rgba, workSize, first);
    let preview = remapImage(rgba, workSize, first, MODEL_INPUT, fill);
    let second = await predictGrid(this.platform, this.session, rgbaToUnwarpTensor(preview, MODEL_INPUT.width, MODEL_INPUT.height));
    let remaining = gridDistortion(second, measurePageSize(first, workSize));
    this.log(`Distortion ${distortion.toFixed(2)} deg, ${remaining.toFixed(2)} deg after one step`);
    if (remaining > MIN_GAIN_RATIO * distortion) {
      return this.skipped(canvas, "no-gain", distortion);
    }
    let chained = composeGrids(first, second);
    let grid2 = gridDefect(chained) === null ? chained : first;
    let page = measurePageSize(grid2, workSize);
    let pixels = remapImage(rgba, workSize, grid2, page, fill);
    let flattened = canvasOf(this.platform, pixels, page);
    this.log(`Unwarped ${source.width}x${source.height} photo to ${page.width}x${page.height} page`);
    if (this.debugging.debug && this.debugging.debugFolder) {
      try {
        await this.platform.saveDebugImage(flattened, "unwarped-debug", this.debugging.debugFolder);
      } catch (error) {
        this.log(`Debug dump failed: ${error instanceof Error ? error.message : String(error)}`);
      }
    }
    return { status: "unwarped", canvas: flattened, mapping: new UnwarpMapping(grid2, page, source), distortion };
  }
  async release() {
    await this.session.release();
  }
  skipped(canvas, reason, distortion) {
    this.log(`Skipped: ${reason}`);
    return { status: "skipped", reason, canvas, distortion };
  }
};
var FLAT_DISTORTION_LIMIT = 1;
var MIN_GAIN_RATIO = 0.95;
var SNAP_TOLERANCE = 1e-3;
var MODEL_INPUT = { width: UNWARP_INPUT_WIDTH, height: UNWARP_INPUT_HEIGHT };
var BOX_OUTLINE = [[0, 0], [0.5, 0], [1, 0], [1, 0.5], [1, 1], [0.5, 1], [0, 1], [0, 0.5]];

// node_modules/ppu-paddle-ocr/core/unwarping/arbdr.service.js
var ArbdrUnwarpingService = class {
  platform;
  sessions;
  flatLimit;
  skipLandscape;
  constructor(platform, sessions, options = {}) {
    this.platform = platform;
    this.sessions = sessions;
    checkUnwarpingOptions(options);
    const { flatLimitDegrees = FLAT_BEND_LIMIT, skipLandscape = false } = options;
    this.flatLimit = flatLimitDegrees;
    this.skipLandscape = skipLandscape;
  }
  async run(canvas, maxSideLength) {
    let source = { width: canvas.width, height: canvas.height };
    if (this.skipLandscape && source.width > source.height) {
      return skipped(canvas, "landscape", null);
    }
    let work = buildWorkCanvas(this.platform, canvas, maxSideLength);
    let size = { width: work.width, height: work.height };
    let rgba = work.getContext("2d").getImageData(0, 0, size.width, size.height).data;
    const { lnet, cnet, fnet } = this.sessions;
    let affine = affineFromGrid(await predictGrid(this.platform, lnet, resizedView(rgba, size)));
    if (!affine.every(Number.isFinite)) return skipped(canvas, "out-of-frame", null);
    let bent = await predictGrid(this.platform, cnet, gridView(rgba, size, affineGrid(affine)));
    let bend = gridDistortion(bent, ARBDR_VIEW);
    if (!Number.isFinite(bend)) return skipped(canvas, "out-of-frame", null);
    if (bend < this.flatLimit) return skipped(canvas, "flat", bend);
    let coarse = gridToPhoto(bent, affine);
    let step = await predictGrid(this.platform, fnet, gridView(rgba, size, coarse));
    let grid2 = composeReflected(coarse, step);
    if (!isFiniteGrid(grid2)) return skipped(canvas, "out-of-frame", bend);
    let defect = gridDefect(grid2);
    if (defect) return skipped(canvas, defect, bend);
    let pixels = remapImage(rgba, size, grid2, size, paperColour(rgba, size, grid2));
    return { status: "unwarped", canvas: canvasOf(this.platform, pixels, size), mapping: new UnwarpMapping(grid2, size, source), distortion: bend };
  }
  async release() {
    const { lnet, cnet, fnet } = this.sessions;
    await Promise.all([lnet.release(), cnet.release(), fnet.release()]);
  }
};
var FLAT_BEND_LIMIT = 2;
function skipped(canvas, reason, distortion) {
  return { status: "skipped", reason, canvas, distortion };
}

// node_modules/ppu-paddle-ocr/core/unwarping/load.js
async function loadUnwarper(platform, options, loadFile, createSession) {
  const { unwarping = {}, model = {}, debugging } = options;
  let open = async (source, url) => createSession(new Uint8Array(await loadFile(source, url)), "unwarping");
  if (unwarping.method !== "arbdr") {
    let session = await open(model.unwarping, UNWARPING_MODEL_URL);
    return new UnwarpingService(platform, session, debugging, unwarping);
  }
  if (model.unwarping !== void 0) {
    throw new Error('model.unwarping is the UVDoc file. With unwarping.method "arbdr", set model.arbdrLnet, model.arbdrCnet and model.arbdrFnet.');
  }
  let opened = [];
  try {
    let lnet = await open(model.arbdrLnet, ARBDR_MODEL.lnet);
    opened.push(lnet);
    let cnet = await open(model.arbdrCnet, ARBDR_MODEL.cnet);
    opened.push(cnet);
    let fnet = await open(model.arbdrFnet, ARBDR_MODEL.fnet);
    opened.push(fnet);
    return new ArbdrUnwarpingService(platform, { lnet, cnet, fnet }, unwarping);
  } catch (error) {
    for (let session of opened) await session.release();
    throw error;
  }
}

// node_modules/ppu-paddle-ocr/core/text-options.js
function textEnabled(options) {
  return options.text?.enabled !== false;
}
function checkTextOptions(options) {
  if (options.document?.enabled && !textEnabled(options)) {
    throw new Error("The document pipeline reads text, so it cannot run with `text: { enabled: false }`.");
  }
}
function requireText(options) {
  if (!textEnabled(options)) {
    throw new Error("Text detection and recognition are off on this service. Construct it without `text: { enabled: false }`.");
  }
}

// node_modules/ppu-paddle-ocr/core/base-paddle-ocr.service.js
var BasePaddleOcrService = class {
  options = DEFAULT_PADDLE_OPTIONS;
  detectionSession = null;
  recognitionSession = null;
  detector = null;
  recognitor = null;
  unwarper = null;
  platform;
  constructor(platform, options) {
    this.platform = platform;
    this.options = deepMerge({}, DEFAULT_PADDLE_OPTIONS, options);
    this.options.session = this.options.session || DEFAULT_PADDLE_OPTIONS.session;
    checkUnwarpingOptions(this.options.unwarping);
    checkTextOptions(this.options);
  }
  textEnabled() {
    return textEnabled(this.options);
  }
  log(message) {
    if (this.options.debugging?.verbose) {
      console.log(`[PaddleOcrService:Base] ${message}`);
    }
  }
  openSession(ort, modelData, role, log) {
    return createSessionWithFallback(ort, modelData, sessionOptionsFor(this.options, role), log, (next) => {
      const { session, sessions } = afterFallback(this.options, role, next.executionProviders);
      this.options.session = session;
      this.options.sessions = sessions;
    });
  }
  isInitialized() {
    return (!this.textEnabled() || this.detectionSession !== null && this.recognitionSession !== null) && (!this.options.unwarping?.enabled || this.unwarper !== null);
  }
  async destroy() {
    await this.detectionSession?.release();
    await this.recognitionSession?.release();
    await this.unwarper?.release();
    this.detectionSession = null;
    this.recognitionSession = null;
    this.detector = null;
    this.recognitor = null;
    this.unwarper = null;
  }
  async initializeUnwarping(loadResource, createSession) {
    if (!this.options.unwarping?.enabled) return;
    this.unwarper = await loadUnwarper(this.platform, this.options, loadResource, createSession);
    this.log(`Unwarping model ${this.options.unwarping.method ?? "uvdoc"} loaded`);
  }
  async unwarp(image) {
    return this.requireUnwarper().run(await toCanvas(this.platform, image));
  }
  requireUnwarper() {
    if (!this.unwarper) {
      throw new Error("Unwarping is not available on this service. Construct it with `unwarping: { enabled: true }` and call initialize().");
    }
    return this.unwarper;
  }
  async runUnwarping(canvas, perCall) {
    if (!this.wantsUnwarping(perCall)) return null;
    return this.requireUnwarper().run(canvas, this.options.recognition?.maxCropSourceSideLength);
  }
  wantsUnwarping(perCall) {
    return perCall ?? this.options.unwarping?.enabled ?? false;
  }
  cacheKeyFor(imageBuffer, unwarp) {
    return [ImageCache.generateKey(imageBuffer), cacheIdentity(this.detectionSession), cacheIdentity(this.recognitionSession), cacheIdentity(this.options.recognition?.charactersDictionary), unwarp ? cacheIdentity(this.unwarper) : "plain"].join("|");
  }
  async recognize(image, options) {
    requireText(this.options);
    if (!this.detector || !this.recognitor) {
      await this.initSessions();
    }
    try {
      let imageBuffer = await readImageBytes(this.platform, image);
      let cacheKey = this.cacheKeyFor(imageBuffer, this.wantsUnwarping(options?.unwarp));
      if (!bypassesCache(options)) {
        let cacheResult = globalImageCache.get(cacheKey);
        if (cacheResult) {
          this.log("Using cached OCR result");
          return options?.flatten ? { text: cacheResult.text, results: cacheResult.lines.flat(), confidence: cacheResult.confidence } : cacheResult;
        }
      }
      let sourceCanvas = typeof image === "string" || image instanceof ArrayBuffer ? await this.platform.canvas.prepareCanvas(imageBuffer) : image;
      let unwarped = await this.runUnwarping(sourceCanvas, options?.unwarp);
      let canvas = unwarped ? unwarped.canvas : sourceCanvas;
      let boxes = await this.detector.run(canvas);
      if (boxes.length === 0) {
        return options?.flatten ? { text: "", results: [], confidence: 0 } : { text: "", lines: [], confidence: 0 };
      }
      let dict = options?.dictionary ? await loadCustomDictionary(this.platform, options.dictionary) : this.options.recognition?.charactersDictionary;
      let strategy = options?.strategy ?? this.options.recognition?.strategy ?? "per-line";
      let results = await this.recognitor.run(canvas, boxes, dict, strategy, options);
      let mapping = unwarped?.status === "unwarped" ? unwarped.mapping : null;
      let grouped = groupResultsByLine(results);
      let toSource = (items) => mapping ? mapping.itemsToSource(items) : items;
      let groupedResult = { ...grouped, lines: grouped.lines.map(toSource) };
      if (!bypassesCache(options)) {
        globalImageCache.set(cacheKey, groupedResult);
      }
      if (!options?.flatten) return groupedResult;
      let flattened = flattenResults(results);
      return { ...flattened, results: toSource(flattened.results) };
    } catch (e) {
      if (this.options.debugging?.verbose) {
        let err = e instanceof Error ? e : new Error(String(e));
        console.error("recognize: error", err.message, err.stack);
      }
      throw e;
    }
  }
  async recognizeBoxes(image, boxes) {
    requireText(this.options);
    if (!this.recognitor) await this.initSessions();
    let canvas = await toCanvas(this.platform, image);
    return this.recognitor.readBoxes(canvas, boxes, this.options.recognition?.charactersDictionary);
  }
  async detect(image, options) {
    requireText(this.options);
    if (!this.detector) {
      await this.initSessions();
    }
    const { crop, saveCropsTo, unwarp, ...tuning } = options ?? {};
    let detector = Object.keys(tuning).length > 0 ? new BaseDetectionService(this.platform, this.detectionSession, { ...this.options.detection, ...tuning }, this.options.debugging, this.options.processing?.engine ?? DEFAULT_PROCESSING_ENGINE) : initializedDetector(this.detector);
    let sourceCanvas = await toCanvas(this.platform, image);
    let unwarped = await this.runUnwarping(sourceCanvas, unwarp);
    let canvas = unwarped ? unwarped.canvas : sourceCanvas;
    let mapping = unwarped?.status === "unwarped" ? unwarped.mapping : null;
    let detected = (await detector.run(canvas)).filter((box) => box.width > 0 && box.height > 0);
    let boxes = mapping ? detected.map((box) => mapping.boxToSource(box)) : detected;
    if (!crop && !saveCropsTo) {
      return { boxes };
    }
    let crops = await cropDetectedBoxes(this.platform, canvas, detected, { crop, saveCropsTo });
    return crop ? { boxes, crops } : { boxes };
  }
  async batchRecognize(images, options) {
    return collectBatch(images, options, configuredProviders(this.options), (image) => this.recognize(image, options));
  }
  async *batchRecognizeStream(images, options) {
    yield* streamBatch(images, options, configuredProviders(this.options), (image) => this.recognize(image, options));
  }
};
function initializedDetector(detector) {
  return detector;
}

// node_modules/ppu-paddle-ocr/core/recognition/ctc.js
var BLANK_INDEX = 0;
var UNK_TOKEN = "<unk>";
var MIN_CROP_WIDTH = 8;
var GAP_QUANTA_CROSS_CLASS = 1.5;
var GAP_QUANTA_SAME_CLASS = 2.5;
function charClass(char) {
  if (/\p{L}/u.test(char)) return 0;
  if (/\p{N}/u.test(char)) return 1;
  return 2;
}
function injectGapSpaces(chars, positions) {
  if (chars.length < 4) return;
  let deltas = [];
  for (let i = 1; i < positions.length; i++) {
    deltas.push((positions[i] ?? 0) - (positions[i - 1] ?? 0));
  }
  let sorted = [...deltas].sort((a, b) => a - b);
  let median5 = sorted[Math.floor(sorted.length / 2)] ?? 0;
  if (median5 <= 0) return;
  let quantum = sorted.find((d) => d > 0) ?? 0;
  if (quantum <= 0) return;
  for (let i = chars.length - 1; i >= 1; i--) {
    let prev = positions[i - 1] ?? 0;
    let curr = positions[i] ?? 0;
    let k2 = charClass(chars[i] ?? "") === charClass(chars[i - 1] ?? "") ? GAP_QUANTA_SAME_CLASS : GAP_QUANTA_CROSS_CLASS;
    if (curr - prev > median5 + k2 * quantum && chars[i] !== " " && chars[i - 1] !== " " && chars[i] !== chars[i - 1]) {
      chars.splice(i, 0, " ");
      positions.splice(i, 0, (prev + curr) / 2);
    }
  }
}
var FULLWIDTH_OFFSET = 65248;
var CJK_PATTERN = /[\u2E80-\u9FFF\uAC00-\uD7AF\uF900-\uFAFF]/;
function refineDecodedChars(chars, positions) {
  for (let i = chars.length - 1; i >= 1; i--) {
    if (chars[i] === " " && chars[i - 1] === " ") {
      chars.splice(i, 1);
      positions.splice(i, 1);
    }
  }
  if (CJK_PATTERN.test(chars.join(""))) return;
  for (let i = 0; i < chars.length; i++) {
    let code = chars[i]?.codePointAt(0) ?? 0;
    if (code >= 65281 && code <= 65374) {
      chars[i] = String.fromCodePoint(code - FULLWIDTH_OFFSET);
    } else if (code === 12288) {
      chars[i] = " ";
    }
  }
}
function ctcGreedyDecode(logits, sequenceLength, numClasses, charDict, spaceRecovery = false) {
  let dictLen = charDict.length;
  let lastDictIndex = dictLen - 1;
  let emitted = [];
  let lastCharIndex = -1;
  let confidenceSum = 0;
  let confidenceCount = 0;
  let positions = [];
  for (let t = 0; t < sequenceLength; t++) {
    let base = t * numClasses;
    let maxProb = logits[base];
    let maxIndex = 0;
    for (let c = 1; c < numClasses; c++) {
      let prob = logits[base + c];
      if (prob > maxProb) {
        maxProb = prob;
        maxIndex = c;
      }
    }
    if (maxIndex === BLANK_INDEX || maxIndex === lastCharIndex) {
      lastCharIndex = maxIndex;
      continue;
    }
    if (maxIndex >= 0 && maxIndex < dictLen) {
      if (spaceRecovery && maxIndex !== lastDictIndex && (logits[base + lastDictIndex] ?? 0) > 1e-3 && emitted[emitted.length - 1] !== " ") {
        emitted.push(" ");
        positions.push((t + 0.5) / sequenceLength);
      }
      let char = charDict[maxIndex] ?? "";
      if (maxIndex === lastDictIndex) {
        if (char !== UNK_TOKEN) {
          emitted.push(" ");
          confidenceSum += maxProb;
          confidenceCount++;
          positions.push((t + 0.5) / sequenceLength);
        }
      } else {
        emitted.push(char);
        confidenceSum += maxProb;
        confidenceCount++;
        positions.push((t + 0.5) / sequenceLength);
      }
    }
    lastCharIndex = maxIndex;
  }
  injectGapSpaces(emitted, positions);
  refineDecodedChars(emitted, positions);
  let confidence = confidenceCount > 0 ? confidenceSum / confidenceCount : 0;
  return { text: emitted.join(""), confidence, positions };
}
function dropTrailingBlanks(entries) {
  let end = entries.length;
  while (end > 0 && entries[end - 1] === "") end--;
  return entries.slice(0, end);
}
function alignDictionaryToClasses(charactersDictionary, numClasses) {
  if (charactersDictionary.length === numClasses) return charactersDictionary;
  let entries = dropTrailingBlanks(charactersDictionary);
  if (entries.length === numClasses) return entries;
  let aligned = ["", ...entries[0] === "" ? entries.slice(1) : entries];
  if (aligned.length === numClasses - 1) aligned.push("");
  return aligned;
}
function decodeResults(outputTensor, charactersDictionary, numClassesFromShape, verbose = false, spaceRecovery = false) {
  let outputData = outputTensor.data;
  let outputShape = outputTensor.dims;
  let sequenceLength = outputShape[1];
  let numClasses = outputShape[2] ?? numClassesFromShape;
  if (!charactersDictionary) {
    return { text: "", confidence: 0, positions: [] };
  }
  let dict = alignDictionaryToClasses(charactersDictionary, numClasses);
  if (dict.length !== numClasses && verbose) {
    console.warn(`Warning: Model output classes (${numClasses}) does not match dictionary length (${charactersDictionary.length}).
 Consider using our model & dictionary catalogue at https://github.com/PT-Perkasa-Pilar-Utama/ppu-paddle-ocr-models.`);
  }
  return ctcGreedyDecode(outputData, sequenceLength, numClasses, dict, spaceRecovery);
}
function decodeLogitsRow(rowData, sequenceLength, numClasses, charactersDictionary, spaceRecovery = false) {
  let dict = alignDictionaryToClasses(charactersDictionary, numClasses);
  return ctcGreedyDecode(rowData, sequenceLength, numClasses, dict, spaceRecovery);
}

// node_modules/ppu-paddle-ocr/core/recognition/image-tensor.js
async function preprocessImage(cropCanvas, targetHeight, imageProcessor, createCanvasProcessor) {
  let originalWidth = cropCanvas.width;
  let originalHeight = cropCanvas.height;
  if (originalHeight === 0 || originalWidth === 0) {
    throw new Error(`Crop dimensions are zero: ${originalWidth}x${originalHeight}`);
  }
  let aspectRatio = originalWidth / originalHeight;
  let resizedWidth = Math.max(MIN_CROP_WIDTH, Math.round(targetHeight * aspectRatio));
  if (imageProcessor) {
    let imgProcessor = new imageProcessor.ImageProcessor(cropCanvas);
    try {
      imgProcessor.resize({ width: resizedWidth, height: targetHeight });
      let mat = imgProcessor.toMat();
      if (mat.isContinuous() && (mat.channels() === 4 || mat.channels() === 1)) {
        let imageTensor3 = createImageTensorFromMat(mat, resizedWidth, targetHeight);
        return { imageTensor: imageTensor3, tensorWidth: resizedWidth, tensorHeight: targetHeight };
      }
      let imageTensor2 = createImageTensorFromCanvas(imgProcessor.toCanvas(), resizedWidth, targetHeight);
      return { imageTensor: imageTensor2, tensorWidth: resizedWidth, tensorHeight: targetHeight };
    } finally {
      imgProcessor.destroy();
    }
  }
  let processor = createCanvasProcessor(cropCanvas).resize({ width: resizedWidth, height: targetHeight });
  let imageTensor = createImageTensor(processor, resizedWidth, targetHeight);
  return { imageTensor, tensorWidth: resizedWidth, tensorHeight: targetHeight };
}
function createImageTensor(processor, width, height) {
  let canvas = processor.toCanvas();
  return createImageTensorFromCanvas(canvas, width, height);
}
function createImageTensorFromCanvas(canvas, width, height) {
  let ctx = canvas.getContext("2d");
  let imageData = ctx.getImageData(0, 0, width, height);
  let pixelData = imageData.data;
  let channelSize = height * width;
  let imageTensor = new Float32Array(3 * channelSize);
  let INV_127_5 = 1 / 127.5;
  for (let i = 0, p = 0; i < channelSize; i++, p += 4) {
    imageTensor[i] = (pixelData[p] ?? 0) * INV_127_5 - 1;
  }
  imageTensor.copyWithin(channelSize, 0, channelSize);
  imageTensor.copyWithin(channelSize * 2, 0, channelSize);
  return imageTensor;
}
function createImageTensorFromMat(mat, width, height) {
  let channels = mat.channels();
  let data = mat.data;
  let channelSize = height * width;
  let imageTensor = new Float32Array(3 * channelSize);
  let INV_127_5 = 1 / 127.5;
  for (let i = 0, src = 0; i < channelSize; i++, src += channels) {
    imageTensor[i] = data[src] * INV_127_5 - 1;
  }
  imageTensor.copyWithin(channelSize, 0, channelSize);
  imageTensor.copyWithin(channelSize * 2, 0, channelSize);
  return imageTensor;
}

// node_modules/ppu-paddle-ocr/core/recognition/batched.js
async function recognizeCropsBatched(crops, ctx, charactersDictionary) {
  let targetHeight = ctx.options.imageHeight ?? 48;
  let batchSize = Math.max(1, ctx.options.recBatchSize ?? 6);
  let dict = charactersDictionary ?? ctx.options.charactersDictionary ?? [];
  let spaceRecovery = ctx.options.spaceRecovery ?? false;
  let imageProcessor = ctx.engine === "opencv" ? ctx.platform.imageProcessor : void 0;
  let prepped = await Promise.all(crops.map((crop) => preprocessImage(crop, targetHeight, imageProcessor, ctx.platform.canvas.createProcessor.bind(ctx.platform.canvas))));
  let order = prepped.map((_, i) => i).sort((a, b) => {
    let wa = prepped[a]?.tensorWidth ?? 0;
    let wb2 = prepped[b]?.tensorWidth ?? 0;
    return wa - wb2;
  });
  let results = Array.from({ length: crops.length });
  for (let start = 0; start < order.length; start += batchSize) {
    let chunk = order.slice(start, start + batchSize);
    let maxWidth = Math.max(...chunk.map((i) => prepped[i]?.tensorWidth ?? 1));
    let channelSize = targetHeight * maxWidth;
    let stacked = new Float32Array(chunk.length * 3 * channelSize);
    chunk.forEach((cropIndex, row) => {
      let p = prepped[cropIndex];
      if (!p) return;
      let rowBase = row * 3 * channelSize;
      for (let c = 0; c < 3; c++) {
        for (let y = 0; y < targetHeight; y++) {
          let src = (c * targetHeight + y) * p.tensorWidth;
          let dst = rowBase + (c * targetHeight + y) * maxWidth;
          stacked.set(p.imageTensor.subarray(src, src + p.tensorWidth), dst);
          let edge = p.imageTensor[src + p.tensorWidth - 1] ?? 0;
          stacked.fill(edge, dst + p.tensorWidth, dst + maxWidth);
        }
      }
    });
    let inputTensor;
    try {
      inputTensor = new ctx.platform.ort.Tensor("float32", stacked, [chunk.length, 3, targetHeight, maxWidth]);
      let output = await ctx.runInference(inputTensor);
      const [, seqLen, numClasses] = output.dims;
      let data = output.data;
      let rowSize = (seqLen ?? 0) * (numClasses ?? 0);
      chunk.forEach((cropIndex, row) => {
        let widthShare = (prepped[cropIndex]?.tensorWidth ?? maxWidth) / maxWidth;
        let validSeq = Math.max(1, Math.min(seqLen ?? 0, Math.ceil((seqLen ?? 0) * widthShare)));
        results[cropIndex] = decodeLogitsRow(data.subarray(row * rowSize, row * rowSize + validSeq * (numClasses ?? 0)), validSeq, numClasses ?? 0, dict, spaceRecovery);
      });
    } finally {
      inputTensor?.dispose();
    }
  }
  return results;
}
async function recognizeBestCrops(crops, ctx, charactersDictionary) {
  let readings = await recognizeCropsBatched(crops, ctx, charactersDictionary);
  let alternates = await ctx.alternateCrops?.(crops) ?? [];
  let offered = alternates.flatMap((crop, index) => crop ? [{ crop, index }] : []);
  if (offered.length === 0) return readings;
  let second = await recognizeCropsBatched(offered.map(({ crop }) => crop), ctx, charactersDictionary);
  for (const [i, { index }] of offered.entries()) {
    let reading = second[i];
    if (reading && reading.confidence > (readings[index]?.confidence ?? 0)) {
      readings[index] = reading;
    }
  }
  return readings;
}
function supportsDynamicBatch(session) {
  let meta = session.inputMetadata;
  let dim = meta?.[0]?.shape?.[0];
  return typeof dim !== "number" || dim < 0;
}

// node_modules/ppu-paddle-ocr/core/recognition/strategies.js
function rotateTallCropIfNeeded(crop, ctx) {
  if (!(ctx.options.rotateVerticalCrops ?? true)) return crop;
  if (crop.height / crop.width < VERTICAL_LINE_RATIO) return crop;
  let rotated = ctx.platform.createCanvas(crop.height, crop.width);
  let c = rotated.getContext("2d");
  c.translate(0, crop.width);
  c.rotate(-Math.PI / 2);
  c.drawImage(crop, 0, 0);
  return rotated;
}
function cropRegion(sourceCanvas, box, canvasOps) {
  return canvasOps.getToolkit().crop({ bbox: { x0: box.x, y0: box.y, x1: box.x + box.width, y1: box.y + box.height }, canvas: sourceCanvas });
}
async function recognizeText(cropCanvas, ctx, charactersDictionary) {
  let targetHeight = ctx.options.imageHeight ?? 48;
  let imageProcessor = ctx.engine === "opencv" ? ctx.platform.imageProcessor : void 0;
  const { imageTensor, tensorWidth, tensorHeight } = await preprocessImage(cropCanvas, targetHeight, imageProcessor, ctx.platform.canvas.createProcessor.bind(ctx.platform.canvas));
  let inputTensor;
  try {
    inputTensor = new ctx.platform.ort.Tensor("float32", imageTensor, [1, 3, tensorHeight, tensorWidth]);
    let result = await ctx.runInference(inputTensor);
    let dict = charactersDictionary ?? ctx.options.charactersDictionary ?? [];
    return decodeResults(result, dict, tensorWidth, ctx.debugging.verbose);
  } finally {
    inputTensor?.dispose();
  }
}
function sortByReadingOrder(results) {
  return [...results].sort((a, b) => {
    if (Math.abs(a.box.y - b.box.y) < (a.box.height + b.box.height) / 4) {
      return a.box.x - b.box.x;
    }
    return a.box.y - b.box.y;
  });
}
async function runPerBoxStrategy(sourceCanvas, validBoxes, ctx, processBox, charactersDictionary) {
  let cropsDebugPath = ctx.debugging.debugFolder ? `${ctx.debugging.debugFolder}${ctx.platform.pathSeparator}crops` : "";
  if (ctx.debugging.debug && cropsDebugPath) {
    let toolkit = ctx.platform.canvas.getToolkit();
    if ("clearOutput" in toolkit && typeof toolkit.clearOutput === "function") {
      toolkit.clearOutput(cropsDebugPath);
    }
  }
  if (!ctx.debugging.debug) {
    let crops = validBoxes.map(({ box }) => rotateTallCropIfNeeded(cropRegion(sourceCanvas, box, ctx.platform.canvas), ctx));
    let recognized = await recognizeBestCrops(crops, ctx, charactersDictionary);
    let results2 = validBoxes.map(({ box }, i) => ({ text: recognized[i]?.text ?? "", box, confidence: recognized[i]?.confidence ?? 0 }));
    return sortByReadingOrder(results2);
  }
  let results = [];
  for (const { box, index } of validBoxes) {
    let result = await processBox(sourceCanvas, box, index, validBoxes.length, cropsDebugPath, charactersDictionary);
    if (result !== null) {
      results.push(result);
    }
  }
  return sortByReadingOrder(results);
}
async function runLineStrategy(sourceCanvas, validBoxes, ctx, charactersDictionary) {
  let lines = groupBoxesIntoLines(validBoxes);
  let jobs = [];
  let crops = [];
  for (let lineBoxes of lines) {
    let first = lineBoxes[0];
    if (!first) continue;
    if (lineBoxes.length === 1) {
      crops.push(rotateTallCropIfNeeded(cropRegion(sourceCanvas, first.box, ctx.platform.canvas), ctx));
      jobs.push({ lineBoxes, cropWidths: null });
    } else {
      const { mergedCanvas, cropWidths } = mergeLineCrop(sourceCanvas, lineBoxes, ctx.platform.createCanvas.bind(ctx.platform), ctx.platform.canvas);
      crops.push(mergedCanvas);
      jobs.push({ lineBoxes, cropWidths });
    }
  }
  let recognized = await recognizeCropsBatched(crops, ctx, charactersDictionary);
  let results = [];
  jobs.forEach((job, i) => {
    let rec = recognized[i];
    if (!rec) return;
    if (job.cropWidths === null) {
      let first = job.lineBoxes[0];
      if (first) results.push({ text: rec.text, box: first.box, confidence: rec.confidence });
    } else {
      let pieces = splitTextByPositions(rec.text, rec.positions, job.cropWidths);
      for (let i2 = 0; i2 < job.lineBoxes.length; i2++) {
        let lb2 = job.lineBoxes[i2];
        if (!lb2) continue;
        results.push({ text: (pieces[i2] ?? "").trim(), box: lb2.box, confidence: rec.confidence });
      }
    }
  });
  return sortByReadingOrder(results);
}
async function runCrossLineStrategy(sourceCanvas, validBoxes, ctx, charactersDictionary) {
  let lines = groupBoxesIntoLines(validBoxes);
  let targetHeight = ctx.options.imageHeight ?? 48;
  let SEPARATOR_GAP = 20;
  let lineCrops = [];
  for (let lineBoxes of lines) {
    if (lineBoxes.length === 1) {
      let first = lineBoxes[0];
      if (!first) continue;
      let canvas = cropRegion(sourceCanvas, first.box, ctx.platform.canvas);
      lineCrops.push({ canvas, boxes: lineBoxes, cropWidths: [canvas.width] });
    } else {
      const { mergedCanvas, cropWidths } = mergeLineCrop(sourceCanvas, lineBoxes, ctx.platform.createCanvas.bind(ctx.platform), ctx.platform.canvas);
      lineCrops.push({ canvas: mergedCanvas, boxes: lineBoxes, cropWidths });
    }
  }
  let resized = lineCrops.map(({ canvas, boxes, cropWidths }, i) => {
    let ar2 = canvas.width / canvas.height;
    let resizedWidth = Math.max(MIN_CROP_WIDTH, Math.round(targetHeight * ar2));
    return { canvas, boxes, cropWidths, resizedWidth, originalHeight: canvas.height, index: i };
  });
  let maxWidth = Math.max(...resized.map((r) => r.resizedWidth));
  let widthFactor = ctx.options.crossLineWidthFactor ?? 1.5;
  let batchTargetWidth = Math.round(maxWidth * widthFactor);
  let batches = packIntoBatches(resized, (item) => item.resizedWidth, batchTargetWidth, SEPARATOR_GAP);
  let results = [];
  for (let batch of batches) {
    let batchSorted = [...batch].sort((a, b) => a.index - b.index);
    let maxOriginalHeight = Math.max(...batchSorted.map((item) => item.originalHeight));
    let stretchedWidths = batchSorted.map((item) => {
      if (item.originalHeight >= maxOriginalHeight) return item.resizedWidth;
      let heightScale = maxOriginalHeight / item.originalHeight;
      return Math.max(MIN_CROP_WIDTH, Math.round(item.resizedWidth * heightScale));
    });
    let totalCropWidth = stretchedWidths.reduce((sum, w) => sum + w, 0);
    let totalWidth = totalCropWidth + SEPARATOR_GAP * (batchSorted.length - 1);
    let batchCanvas = ctx.platform.createCanvas(totalWidth, targetHeight);
    let bctx = batchCanvas.getContext("2d");
    bctx.fillStyle = "white";
    bctx.fillRect(0, 0, totalWidth, targetHeight);
    let offsetX = 0;
    for (let i = 0; i < batchSorted.length; i++) {
      let item = batchSorted[i];
      let drawWidth = stretchedWidths[i];
      if (item === void 0 || drawWidth === void 0) continue;
      bctx.drawImage(item.canvas, 0, 0, item.canvas.width, item.canvas.height, offsetX, 0, drawWidth, targetHeight);
      offsetX += drawWidth;
      if (i < batchSorted.length - 1) offsetX += SEPARATOR_GAP;
    }
    const { text: batchText, confidence: batchConf, positions } = await recognizeText(batchCanvas, ctx, charactersDictionary);
    let flatSegments = [];
    let flatBoxes = [];
    for (let i = 0; i < batchSorted.length; i++) {
      let item = batchSorted[i];
      let drawWidth = stretchedWidths[i];
      if (!item || drawWidth === void 0) continue;
      let scale = drawWidth / item.canvas.width;
      for (let j = 0; j < item.boxes.length; j++) {
        let lb2 = item.boxes[j];
        if (!lb2) continue;
        let w = (item.cropWidths[j] ?? 0) * scale;
        if (j === item.boxes.length - 1 && i < batchSorted.length - 1) w += SEPARATOR_GAP;
        flatSegments.push(w);
        flatBoxes.push(lb2);
      }
    }
    let pieces = splitTextByPositions(batchText, positions, flatSegments);
    for (let k2 = 0; k2 < flatBoxes.length; k2++) {
      let lb2 = flatBoxes[k2];
      if (!lb2) continue;
      results.push({ text: (pieces[k2] ?? "").trim(), box: lb2.box, confidence: batchConf });
    }
  }
  return sortByReadingOrder(results);
}

// node_modules/ppu-paddle-ocr/core/base-recognition.service.js
var BaseRecognitionService = class {
  options;
  debugging;
  session;
  platform;
  engine;
  constructor(platform, session, options = {}, debugging = {}, engine = "opencv") {
    this.platform = platform;
    this.session = session;
    this.options = { ...DEFAULT_RECOGNITION_OPTIONS, ...options };
    this.debugging = { ...DEFAULT_DEBUGGING_OPTIONS, ...debugging };
    if (engine === "opencv" && !this.platform.imageProcessor) {
      this.engine = "canvas-native";
    } else {
      this.engine = engine;
    }
  }
  log(message) {
    if (this.debugging.verbose) {
      console.log(`[RecognitionService] ${message}`);
    }
  }
  async run(image, detection, charactersDictionary, strategy = "per-line", perCallOptions, hooks = {}) {
    this.log("Starting text recognition process");
    try {
      let sourceCanvasForCrop;
      if (this.platform.isCanvas(image)) {
        sourceCanvasForCrop = image;
      } else if (this.engine === "opencv" && this.platform.imageProcessor) {
        sourceCanvasForCrop = await this.platform.imageProcessor.prepareCanvas(image);
      } else {
        sourceCanvasForCrop = await this.platform.canvas.prepareCanvas(image);
      }
      let validBoxes = this.filterValidBoxes(detection);
      if (validBoxes.length === 0) {
        return [];
      }
      const { canvas: cropCanvas, ratio: cropRatio } = this.buildCropCanvas(sourceCanvasForCrop);
      let cropBoxes = cropRatio === 1 ? validBoxes : validBoxes.map((v) => ({ ...v, box: scaleBox(v.box, cropRatio) }));
      let ctx = { ...this.buildContext(perCallOptions), ...hooks };
      let results;
      switch (strategy) {
        case "cross-line":
          results = await runCrossLineStrategy(cropCanvas, cropBoxes, ctx, charactersDictionary);
          break;
        case "per-line":
          results = await runLineStrategy(cropCanvas, cropBoxes, ctx, charactersDictionary);
          break;
        case "per-box":
        default:
          results = await runPerBoxStrategy(cropCanvas, cropBoxes, ctx, (canvas, box, index, total, debugPath, dict) => this.processBox(canvas, box, index, total, debugPath, ctx, dict), charactersDictionary);
      }
      if (cropRatio !== 1) {
        results = results.map((r) => ({ ...r, box: scaleBox(r.box, 1 / cropRatio) }));
      }
      let minimumConfidence = perCallOptions?.minimumConfidence ?? this.options.minimumConfidence ?? DEFAULT_RECOGNITION_OPTIONS.minimumConfidence ?? DISABLED_CONFIDENCE_THRESHOLD;
      return dropNoise(results, minimumConfidence);
    } catch (error) {
      console.error("Error during text recognition:", error instanceof Error ? error.message : String(error));
      return [];
    }
  }
  async readBoxes(canvas, boxes, charactersDictionary) {
    for (let box of boxes) {
      if (![box.x, box.y, box.width, box.height].every(Number.isFinite)) {
        throw new Error(`A box to read is not finite numbers: ${JSON.stringify(box)}.`);
      }
    }
    let readable = boxes.flatMap((box, index) => box.width > 0 && box.height > 0 ? [{ box, index }] : []);
    let results = boxes.map((box) => ({ text: "", confidence: 0, box }));
    if (readable.length === 0) return results;
    const { canvas: cropCanvas, ratio } = this.buildCropCanvas(canvas);
    let ctx = this.buildContext();
    let crops = readable.map(({ box }) => rotateTallCropIfNeeded(cropRegion(cropCanvas, ratio === 1 ? box : scaleBox(box, ratio), this.platform.canvas), ctx));
    let read = await recognizeBestCrops(crops, ctx, charactersDictionary);
    readable.forEach(({ box, index }, i) => {
      results[index] = { text: read[i]?.text ?? "", confidence: read[i]?.confidence ?? 0, box };
    });
    return results;
  }
  buildContext(perCallOptions) {
    let options = { ...this.options, ...perCallOptions?.spaceRecovery !== void 0 ? { spaceRecovery: perCallOptions.spaceRecovery } : {}, ...perCallOptions?.rotateVerticalCrops !== void 0 ? { rotateVerticalCrops: perCallOptions.rotateVerticalCrops } : {}, ...perCallOptions?.recBatchSize !== void 0 ? { recBatchSize: perCallOptions.recBatchSize } : {} };
    return { platform: this.platform, options: supportsDynamicBatch(this.session) ? options : { ...options, recBatchSize: SEQUENTIAL_BATCH_SIZE }, debugging: this.debugging, engine: this.engine, runInference: (t) => this.runInference(t) };
  }
  filterValidBoxes(boxes) {
    return boxes.map((box, index) => ({ box, index })).filter(({ box, index }) => this.isValidBox(box, index));
  }
  buildCropCanvas(source) {
    const { width, height } = source;
    let maxCropSourceSideLength = this.options.maxCropSourceSideLength ?? 2e3;
    const { width: resizeW, height: resizeH, ratio } = calculateResizeDimensions(width, height, maxCropSourceSideLength);
    if (ratio === 1) {
      return { canvas: source, ratio: 1 };
    }
    let resized = this.platform.createCanvas(resizeW, resizeH);
    resized.getContext("2d").drawImage(source, 0, 0, width, height, 0, 0, resizeW, resizeH);
    return { canvas: resized, ratio };
  }
  async processBox(sourceCanvas, box, index, totalBoxes, debugPath, ctx, charactersDictionary) {
    let start = Date.now();
    try {
      let cropCanvas = rotateTallCropIfNeeded(cropRegion(sourceCanvas, box, this.platform.canvas), ctx);
      const [recognized] = await recognizeBestCrops([cropCanvas], ctx, charactersDictionary);
      let recognizedText = recognized?.text ?? "";
      let confidence = recognized?.confidence ?? 0;
      if (this.debugging.debug && debugPath) {
        await this.platform.saveDebugImage(cropCanvas, `crop_${String(index).padStart(3, "0")}.png`, debugPath);
        let processingTime = Date.now() - start;
        this.log(`Box ${index + 1}/${totalBoxes}: [x:${box.x}, y:${box.y}, w:${box.width}, h:${box.height}]
	 -> "${recognizedText}" (processed in ${processingTime}ms)
`);
      }
      return { text: recognizedText, box, confidence };
    } catch (e) {
      let err = e instanceof Error ? e : new Error(String(e));
      console.error(`Error processing box ${index + 1}: ${err.message}`, err.stack);
      return null;
    }
  }
  isValidBox(box, index) {
    if (box.width <= 0 || box.height <= 0) {
      console.warn(`Skipping invalid box ${index + 1}: w=${box.width}, h=${box.height}`);
      return false;
    }
    return true;
  }
  async runInference(inputTensor) {
    let yieldMs = this.options.mainThreadYieldMs ?? 0;
    if (yieldMs > 0) {
      await new Promise((resolve) => setTimeout(resolve, yieldMs));
    }
    let feeds = { x: inputTensor };
    let results = await this.session.run(feeds);
    let outputNodeName = Object.keys(results)[0];
    let outputTensor = outputNodeName ? results[outputNodeName] : void 0;
    if (!outputTensor) {
      throw new Error(`Recognition output tensor '${outputNodeName}' not found. Available keys: ${Object.keys(results)}`);
    }
    return outputTensor;
  }
};
var DISABLED_CONFIDENCE_THRESHOLD = 0;
var MAXIMUM_CONFIDENCE = 1;
var SEQUENTIAL_BATCH_SIZE = 1;
var SYMBOL_CONFIDENCE_OFFSET = 0.3;
var LETTER_OR_DIGIT = /[\p{L}\p{N}]/u;
function dropNoise(results, minimumConfidence) {
  if (minimumConfidence <= DISABLED_CONFIDENCE_THRESHOLD) return results;
  return results.filter((r) => {
    let bar = LETTER_OR_DIGIT.test(r.text) ? minimumConfidence : Math.min(MAXIMUM_CONFIDENCE, minimumConfidence + SYMBOL_CONFIDENCE_OFFSET);
    return r.confidence >= bar;
  });
}
function scaleBox(box, ratio) {
  return { x: Math.round(box.x * ratio), y: Math.round(box.y * ratio), width: Math.max(1, Math.round(box.width * ratio)), height: Math.max(1, Math.round(box.height * ratio)) };
}

// node_modules/ppu-paddle-ocr/core/document/image-tensor.js
var IMAGENET_MEAN = [0.485, 0.456, 0.406];
var IMAGENET_STD = [0.229, 0.224, 0.225];
function resizeRegion(platform, source, region, width, height) {
  let resized = platform.createCanvas(width, height);
  resized.getContext("2d").drawImage(source, region.x, region.y, region.width, region.height, 0, 0, width, height);
  return resized;
}
function writeCanvasToTensor(canvas, format, tensor, planeWidth, planeHeight, imageIndex = 0) {
  const { width, height } = canvas;
  let rgba = canvas.getContext("2d").getImageData(0, 0, width, height).data;
  let plane = planeWidth * planeHeight;
  let base = imageIndex * 3 * plane;
  for (let c = 0; c < 3; c++) {
    let channel = format.order === "rgb" ? c : 2 - c;
    let scale = 1 / (255 * format.std[c]);
    let offset = format.mean[c] / format.std[c];
    for (let y = 0; y < height; y++) {
      let out = base + c * plane + y * planeWidth;
      let at2 = y * width * 4 + channel;
      for (let x = 0; x < width; x++, out++, at2 += 4) {
        tensor[out] = rgba[at2] * scale - offset;
      }
    }
  }
}
function takeFloatOutput(results, name, model) {
  let tensor = name === void 0 ? void 0 : results[name];
  if (!tensor || !(tensor.data instanceof Float32Array)) {
    throw new Error(`${model} model output "${name}" is missing or not float32.`);
  }
  let output = { data: Float32Array.from(tensor.data), dims: [...tensor.dims] };
  tensor.dispose();
  return output;
}
async function runImageBatch(platform, session, tensor, dims, model) {
  let inputName = session.inputNames[0];
  if (inputName === void 0) throw new Error(`${model} model declares no input.`);
  let input = new platform.ort.Tensor("float32", tensor, dims);
  try {
    return await session.run({ [inputName]: input });
  } finally {
    input.dispose();
  }
}

// node_modules/ppu-paddle-ocr/core/orientation/rotate.js
var QUARTER_TURNS = [0, 90, 180, 270];
function addTurns(a, b) {
  return QUARTER_TURNS[(a + b) / 90 % 4];
}
function rotateCanvas(platform, canvas, turn) {
  if (turn === 0) return canvas;
  const { width, height } = canvas;
  let rotated = turn === 180 ? platform.createCanvas(width, height) : platform.createCanvas(height, width);
  let ctx = rotated.getContext("2d");
  if (turn === 90) ctx.translate(0, width);
  else if (turn === 180) ctx.translate(width, height);
  else ctx.translate(height, 0);
  ctx.rotate(-turn * Math.PI / 180);
  ctx.drawImage(canvas, 0, 0);
  return rotated;
}
function boxBeforeTurn(box, turn, source) {
  switch (turn) {
    case 0:
      return box;
    case 90:
      return { x: source.width - (box.y + box.height), y: box.x, width: box.height, height: box.width };
    case 180:
      return { x: source.width - (box.x + box.width), y: source.height - (box.y + box.height), width: box.width, height: box.height };
    case 270:
      return { x: box.y, y: source.height - (box.x + box.width), width: box.height, height: box.width };
  }
}

// node_modules/ppu-paddle-ocr/core/orientation/orientation.service.js
var PageOrientationService = class {
  platform;
  session;
  constructor(platform, session) {
    this.platform = platform;
    this.session = session;
  }
  async classify(canvas) {
    let side = Math.min(canvas.width, canvas.height) * PAGE_INPUT / PAGE_SHORT_SIDE;
    let middle2 = { x: (canvas.width - side) / 2, y: (canvas.height - side) / 2, width: side, height: side };
    let input = resizeRegion(this.platform, canvas, middle2, PAGE_INPUT, PAGE_INPUT);
    let tensor = new Float32Array(3 * PAGE_INPUT * PAGE_INPUT);
    writeCanvasToTensor(input, FORMAT, tensor, PAGE_INPUT, PAGE_INPUT);
    let results = await runImageBatch(this.platform, this.session, tensor, [1, 3, PAGE_INPUT, PAGE_INPUT], "Page orientation");
    let scores = takeFloatOutput(results, this.session.outputNames[0], "Page orientation").data;
    if (scores.length !== QUARTER_TURNS.length) {
      throw new Error(`Page orientation model returned ${scores.length} scores, expected 4.`);
    }
    let best = 0;
    for (let i = 1; i < scores.length; i++) if (scores[i] > scores[best]) best = i;
    return { turn: QUARTER_TURNS[best], score: scores[best] };
  }
};
var TextlineOrientationService = class {
  platform;
  session;
  constructor(platform, session) {
    this.platform = platform;
    this.session = session;
  }
  async alternates(crops) {
    let result = [];
    for (let start = 0; start < crops.length; start += LINE_BATCH) {
      let batch = crops.slice(start, start + LINE_BATCH);
      let scores = await this.scoreBatch(batch);
      batch.forEach((crop, i) => {
        let suspect = scores[i * 2 + UPSIDE_DOWN] >= SUSPECT_SCORE;
        result.push(suspect ? rotateCanvas(this.platform, crop, 180) : null);
      });
    }
    return result;
  }
  async scoreBatch(crops) {
    let tensor = new Float32Array(crops.length * 3 * LINE_WIDTH * LINE_HEIGHT);
    crops.forEach((crop, i) => {
      let whole = { x: 0, y: 0, width: crop.width, height: crop.height };
      let input = resizeRegion(this.platform, crop, whole, LINE_WIDTH, LINE_HEIGHT);
      writeCanvasToTensor(input, FORMAT, tensor, LINE_WIDTH, LINE_HEIGHT, i);
    });
    let results = await runImageBatch(this.platform, this.session, tensor, [crops.length, 3, LINE_HEIGHT, LINE_WIDTH], "Text line orientation");
    let scores = takeFloatOutput(results, this.session.outputNames[0], "Text line orientation").data;
    if (scores.length !== crops.length * 2) {
      throw new Error(`Text line orientation model returned ${scores.length} scores for ${crops.length} lines.`);
    }
    return scores;
  }
};
var FORMAT = { order: "rgb", mean: IMAGENET_MEAN, std: IMAGENET_STD };
var PAGE_SHORT_SIDE = 256;
var PAGE_INPUT = 224;
var LINE_WIDTH = 160;
var LINE_HEIGHT = 80;
var LINE_BATCH = 16;
var UPSIDE_DOWN = 1;
var SUSPECT_SCORE = 0.5;

// node_modules/ppu-paddle-ocr/core/document/doubtful-character.js
var MIN_CONFIDENCE = 0.9;
var MIN_AGREEING = 2;
var MAX_LENGTH = 3;
var SPACES = /\s+/gu;
var DASHES = /[\u00AD\u207B\u2010-\u2015\u2212]/gu;
var SINGLE_QUOTES = /[`\u00B4\u02B9\u2018\u2019\u2032]/gu;
var DOUBLE_QUOTES = /[\u201C\u201D\u2033]/gu;
var DOTS = /[\u2022\u2219\u22C5]/gu;
var ONE_SYMBOL = /^[\p{Sm}\p{So}]$/u;
var LOOKALIKES = /* @__PURE__ */ new Map([["|", "1!/"], ["\u2223", "1"], ["+", "\u2020\u2021"], ["<", "(\u2039\u27E8\u3008"], [">", ")\u203A\u27E9\u3009"], ["~", "-\u2013\u2014"], ["=", "-\u2013\u2014"], ["\xB0", "0"], ["\u25CB", "0"], ["\u25EF", "0"], ["\u25A1", "0"], ["\u25CF", ".\xB7\u2022"], ["\u2203", "3"], ["\u221E", "8"]]);
function comparable(text) {
  return text.normalize("NFKC").replace(DASHES, "-").replace(SINGLE_QUOTES, "'").replace(DOUBLE_QUOTES, '"').replace(DOTS, "\xB7").replace(SPACES, "");
}
function readCharacter(example, reading) {
  if (reading.confidence < MIN_CONFIDENCE) return null;
  let text = comparable(reading.text);
  let before = comparable(example.before);
  let after = comparable(example.after);
  if (!text.startsWith(before) || !text.endsWith(after)) return null;
  let length = text.length - before.length - after.length;
  return length >= 1 && length <= MAX_LENGTH ? text.slice(before.length, before.length + length) : null;
}
function findReplacement(character, readings) {
  let counts = /* @__PURE__ */ new Map();
  let usable = 0;
  for (let example of character.examples) {
    let reading = readings.get(example);
    let text = reading ? readCharacter(example, reading) : null;
    if (text === null) continue;
    usable++;
    counts.set(text, (counts.get(text) ?? 0) + 1);
  }
  for (const [text, count] of counts) {
    if (count < MIN_AGREEING || count <= usable / 2) continue;
    let isLookalike = LOOKALIKES.get(text)?.includes(character.text) ?? false;
    return ONE_SYMBOL.test(text) && text !== comparable(character.text) && !isLookalike ? text : null;
  }
  return null;
}
function replaceCharacters(known, replacements) {
  let changes = /* @__PURE__ */ new Map();
  for (const [{ text: from, uses }, to2] of replacements) {
    for (const { word, index } of uses) {
      changes.set(word, [...changes.get(word) ?? [], { index, from, to: to2 }]);
    }
  }
  return known.map((word) => {
    let { text } = word;
    for (const { index, from, to: to2 } of (changes.get(word) ?? []).sort((a, b) => b.index - a.index)) {
      text = text.slice(0, index) + to2 + text.slice(index + from.length);
    }
    return text === word.text ? word : { ...word, text };
  });
}

// node_modules/ppu-paddle-ocr/core/document/geometry.js
function intersectionArea(a, b) {
  let width = Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x);
  let height = Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y);
  return width > 0 && height > 0 ? width * height : 0;
}
function shareInside(inner, outer) {
  let area = inner.width * inner.height;
  return area > 0 ? intersectionArea(inner, outer) / area : 0;
}
function intersectionOverUnion(a, b) {
  let shared = intersectionArea(a, b);
  return shared === 0 ? 0 : shared / (a.width * a.height + b.width * b.height - shared);
}
function holdsCentre(outer, inner) {
  let x = inner.x + inner.width / 2;
  let y = inner.y + inner.height / 2;
  return x >= outer.x && x <= outer.x + outer.width && y >= outer.y && y <= outer.y + outer.height;
}
function unionBox(boxes) {
  let x = Math.min(...boxes.map((b) => b.x));
  let y = Math.min(...boxes.map((b) => b.y));
  return { x, y, width: Math.max(...boxes.map((b) => b.x + b.width)) - x, height: Math.max(...boxes.map((b) => b.y + b.height)) - y };
}
function clipBox(box, image) {
  let x = Math.max(0, Math.floor(box.x));
  let y = Math.max(0, Math.floor(box.y));
  let width = Math.min(image.width, Math.ceil(box.x + box.width)) - x;
  let height = Math.min(image.height, Math.ceil(box.y + box.height)) - y;
  return width > 0 && height > 0 ? { x, y, width, height } : null;
}

// node_modules/ppu-paddle-ocr/core/document/incomplete-word.js
var MIN_CONFIDENCE2 = 0.9;
var MAX_PER_GLYPH = 3;
var MIN_AGREEING2 = 2;
var SPACES2 = /\s+/gu;
var ENDS_WITH_DIGIT = /\p{N}$/u;
var STARTS_WITH_DIGIT = /^\p{N}/u;
var LETTERS = /^\p{L}+$/u;
var SYMBOLS = /^[^\p{L}\p{N}]+$/u;
function fits({ before, after }, gap) {
  let besideDigit = ENDS_WITH_DIGIT.test(before) || STARTS_WITH_DIGIT.test(after);
  return (besideDigit ? SYMBOLS : LETTERS).test(gap);
}
function readGap(word, reading) {
  const { before, after, missing } = word;
  let text = reading.text.replace(SPACES2, "");
  if (reading.confidence < MIN_CONFIDENCE2) return null;
  if (!text.startsWith(before) || !text.endsWith(after)) return null;
  let length = text.length - before.length - after.length;
  if (length < 1 || length > missing * MAX_PER_GLYPH) return null;
  let gap = text.slice(before.length, before.length + length);
  return fits(word, gap) ? { text: gap, confidence: reading.confidence } : null;
}
function judge(fills) {
  if (fills.length === 1) return { kind: "single" };
  for (const { text } of fills) {
    let same = fills.filter((fill) => fill.text === text);
    if (same.length >= MIN_AGREEING2 && same.length > fills.length / 2) {
      let confidence = Math.min(...same.map((fill) => fill.confidence));
      return { kind: "agreed", fill: { text, confidence } };
    }
  }
  return { kind: "disputed" };
}
function fillGaps(readings) {
  let own = /* @__PURE__ */ new Map();
  let byGlyph = /* @__PURE__ */ new Map();
  for (const [word, reading] of readings) {
    let fill = reading && readGap(word, reading);
    if (!fill) continue;
    own.set(word, fill);
    if (word.glyph !== null) byGlyph.set(word.glyph, [...byGlyph.get(word.glyph) ?? [], fill]);
  }
  let verdicts = new Map([...byGlyph].map(([glyph, fills]) => [glyph, judge(fills)]));
  let filled = /* @__PURE__ */ new Map();
  for (let word of readings.keys()) {
    let verdict = word.glyph === null ? void 0 : verdicts.get(word.glyph);
    if (verdict?.kind === "disputed") continue;
    let fill = verdict?.kind === "agreed" ? verdict.fill : own.get(word);
    if (!fill || !fits(word, fill.text)) continue;
    let text = word.before + fill.text + word.after;
    filled.set(word, { text, box: word.box, confidence: fill.confidence });
  }
  return filled;
}

// node_modules/ppu-paddle-ocr/core/document/correct-text.js
var SAME_WORD_IOU = 0.5;
var SAME_EXAMPLE_IOU = 0.9;
async function readItems(items, minOverlap, read) {
  if (items.length === 0) return /* @__PURE__ */ new Map();
  let readings = await read(items.map((item) => item.box));
  return new Map(items.map((item) => [item, readings.find((reading) => intersectionOverUnion(reading.box, item.box) > minOverlap)]));
}
async function correctKnownText(known, { incompleteWords = [], doubtfulCharacters = [] }, read) {
  let filled = fillGaps(await readItems(incompleteWords, SAME_WORD_IOU, read));
  let replaced = new Set([...filled.keys()].flatMap((word) => word.pieces));
  let examples = doubtfulCharacters.flatMap((character) => character.examples);
  let readings = await readItems(examples, SAME_EXAMPLE_IOU, read);
  let symbols = /* @__PURE__ */ new Map();
  for (let character of doubtfulCharacters) {
    let symbol = findReplacement(character, readings);
    if (symbol !== null) symbols.set(character, symbol);
  }
  let kept = known.filter((word) => !replaced.has(word));
  return [...replaceCharacters(kept, symbols), ...filled.values()];
}

// node_modules/ppu-paddle-ocr/core/document/known-text.js
var MAX_LINES = 8;
var MIN_CHARACTERS = 6;
var MIN_CONFIDENCE3 = 0.9;
var MIN_READABLE = 0.9;
var MIN_SIMILARITY = 0.5;
var SAME_LINE_IOU = 0.5;
var LETTER_MARK_OR_DIGIT = /[\p{L}\p{M}\p{N}]/u;
function comparable2(text) {
  return [...text.normalize("NFKC").toLowerCase()].filter((c) => LETTER_MARK_OR_DIGIT.test(c));
}
function median2(values) {
  let sorted = [...values].sort((a, b) => a - b);
  let middle2 = sorted.length >> 1;
  return sorted.length % 2 === 1 ? sorted[middle2] : (sorted[middle2 - 1] + sorted[middle2]) / 2;
}
function linesToCheck(detected, known, dictionary) {
  let readable = new Set(dictionary.flatMap(comparable2));
  let lines = [];
  for (let box of [...detected].sort((a, b) => a.y - b.y)) {
    let words = known.filter((word) => holdsCentre(box, word.box)).sort((a, b) => a.box.x - b.box.x);
    let characters = comparable2(words.map((word) => word.text).join(""));
    let share = characters.filter((c) => readable.has(c)).length / characters.length;
    if (characters.length >= MIN_CHARACTERS && share >= MIN_READABLE) {
      lines.push({ box, characters });
    }
  }
  if (lines.length <= MAX_LINES) return lines;
  let step = (lines.length - 1) / (MAX_LINES - 1);
  return Array.from({ length: MAX_LINES }, (_, i) => lines[Math.round(i * step)]);
}
function knownTextMatches(lines, readings) {
  let similarities = [];
  for (const { box, characters } of lines) {
    let reading = readings.find((r) => intersectionOverUnion(r.box, box) > SAME_LINE_IOU);
    if (!reading || reading.confidence < MIN_CONFIDENCE3) continue;
    let read = comparable2(reading.text);
    let longest = Math.max(read.length, characters.length);
    let distance = levenshteinDistance(read.join(""), characters.join(""));
    similarities.push(1 - distance / longest);
  }
  return similarities.length === 0 || median2(similarities) >= MIN_SIMILARITY;
}

// node_modules/ppu-paddle-ocr/core/formula/formula.service.js
var FormulaService = class {
  platform;
  encoder;
  decoder;
  tokenizer;
  constructor(platform, encoder, decoder, tokenizer) {
    this.platform = platform;
    this.encoder = encoder;
    this.decoder = decoder;
    this.tokenizer = tokenizer;
  }
  async run(canvas, region) {
    let resized = resizeRegion(this.platform, canvas, region, INPUT_SIZE, INPUT_SIZE);
    let tensor = new Float32Array(3 * INPUT_SIZE * INPUT_SIZE);
    writeCanvasToTensor(resized, FORMAT2, tensor, INPUT_SIZE, INPUT_SIZE);
    let encoded = await runImageBatch(this.platform, this.encoder, tensor, [1, 3, INPUT_SIZE, INPUT_SIZE], "Formula encoder");
    let hiddenName = this.encoder.outputNames[0];
    let hidden = hiddenName === void 0 ? void 0 : encoded[hiddenName];
    if (!hidden) throw new Error("Formula encoder returned no output.");
    try {
      return await this.decode(hidden);
    } finally {
      hidden.dispose();
    }
  }
  async decode(hidden) {
    const { boundary } = this.tokenizer;
    let ids = [boundary];
    let cache = /* @__PURE__ */ new Map();
    let total = 0;
    try {
      while (ids.length <= MAX_TOKENS) {
        let step = await this.nextToken(ids, hidden, cache);
        cache = step.cache;
        if (step.id === boundary) {
          let tokens = ids.slice(1);
          return { latex: this.tokenizer.decode(tokens), confidence: tokens.length > 0 ? total / tokens.length : 0 };
        }
        ids.push(step.id);
        total += step.probability;
      }
      return { latex: "", confidence: 0 };
    } finally {
      for (let tensor of cache.values()) tensor.dispose();
    }
  }
  async nextToken(ids, hidden, cache) {
    const { decoder } = this;
    let fed = decoder.kind === "full" ? ids : ids.slice(-1);
    let input = new this.platform.ort.Tensor("int64", BigInt64Array.from(fed.map(BigInt)), [1, fed.length]);
    try {
      let withCache = decoder.kind === "cached" && cache.size > 0;
      let session;
      if (decoder.kind === "full") session = decoder.session;
      else session = withCache ? decoder.next : decoder.first;
      let results = await session.run(withCache ? { input_ids: input, ...Object.fromEntries(cache) } : { input_ids: input, encoder_hidden_states: hidden });
      let kept = /* @__PURE__ */ new Set();
      try {
        if (decoder.kind === "full") return { ...lastToken(results, session.outputNames[0]), cache };
        let next = new Map(cache);
        let replaced = [];
        for (const [name, value] of Object.entries(results)) {
          if (!PRESENT.test(name)) continue;
          let key = name.replace(PRESENT, PAST);
          let old = cache.get(key);
          if (old) replaced.push(old);
          next.set(key, value);
        }
        if (next.size === 0) throw new Error("Formula decoder returned no key and value cache.");
        let token = lastToken(results, session.outputNames[0]);
        for (let tensor of next.values()) kept.add(tensor);
        for (let tensor of replaced) tensor.dispose();
        return { ...token, cache: next };
      } finally {
        for (let tensor of Object.values(results)) if (!kept.has(tensor)) tensor.dispose();
      }
    } finally {
      input.dispose();
    }
  }
};
var INPUT_SIZE = 384;
var FORMAT2 = { order: "rgb", mean: [0.5, 0.5, 0.5], std: [0.5, 0.5, 0.5] };
var MAX_TOKENS = 256;
var PRESENT = /^present\./;
var PAST = "past_key_values.";
function pickToken(scores) {
  let id2 = 0;
  for (let i = 1; i < scores.length; i++) if (scores[i] > scores[id2]) id2 = i;
  let sum = 0;
  for (let score of scores) sum += Math.exp(score - scores[id2]);
  return { id: id2, probability: 1 / sum };
}
function lastToken(results, name) {
  const { data, dims } = takeFloatOutput(results, name, "Formula decoder");
  let classes = dims[2] ?? 0;
  if (classes === 0) throw new Error(`Formula decoder returned [${dims}].`);
  return pickToken(data.subarray(data.length - classes));
}

// node_modules/ppu-paddle-ocr/core/formula/tokenizer.js
var BOUNDARY_TOKEN = "</s>";
function byteAlphabet() {
  let alphabet = /* @__PURE__ */ new Map();
  let next = 256;
  for (let byte = 0; byte < 256; byte++) {
    let printable = byte >= 33 && byte <= 126 || byte >= 161 && byte <= 172 || byte >= 174 && byte <= 255;
    alphabet.set(String.fromCharCode(printable ? byte : next++), byte);
  }
  return alphabet;
}
function readVocabulary(json) {
  let ids = /* @__PURE__ */ new Map();
  if (typeof json !== "object" || json === null || !("model" in json)) return ids;
  const { model } = json;
  if (typeof model !== "object" || model === null || !("vocab" in model)) return ids;
  for (const [token, id2] of Object.entries(model.vocab ?? {})) {
    if (typeof id2 === "number") ids.set(id2, token);
  }
  return ids;
}
function readSpecialIds(json) {
  let ids = /* @__PURE__ */ new Set();
  if (typeof json !== "object" || json === null || !("added_tokens" in json)) return ids;
  if (!Array.isArray(json.added_tokens)) return ids;
  for (let token of json.added_tokens) {
    if (typeof token?.id === "number") ids.add(token.id);
  }
  return ids;
}
function parseFormulaTokenizer(source) {
  let json = JSON.parse(new TextDecoder().decode(source));
  let vocabulary = readVocabulary(json);
  let special = readSpecialIds(json);
  let boundary = [...vocabulary].find(([, token]) => token === BOUNDARY_TOKEN)?.[0];
  if (boundary === void 0) {
    throw new Error(`Formula tokenizer has no "${BOUNDARY_TOKEN}" token.`);
  }
  let alphabet = byteAlphabet();
  return { boundary, decode: (ids) => {
    let bytes = [];
    for (let id2 of ids) {
      if (special.has(id2)) continue;
      let token = vocabulary.get(id2);
      if (token === void 0) throw new Error(`Formula tokenizer has no token ${id2}.`);
      for (let character of token) {
        let byte = alphabet.get(character);
        if (byte === void 0) {
          throw new Error(`Formula token ${id2} is not byte-level BPE text.`);
        }
        bytes.push(byte);
      }
    }
    return new TextDecoder().decode(Uint8Array.from(bytes)).trim();
  } };
}

// node_modules/ppu-paddle-ocr/core/document/paddle-detector.js
var FORMAT3 = { order: "rgb", mean: [0, 0, 0], std: [1, 1, 1] };
function takeNumberOutput(results, name, model) {
  let tensor = results[name];
  const { data } = tensor ?? {};
  if (!tensor || !(data instanceof Float32Array || data instanceof Int32Array || data instanceof BigInt64Array)) {
    throw new Error(`${model} model output "${name}" is missing or not a number tensor.`);
  }
  let output = { data: data.slice(), dims: [...tensor.dims] };
  tensor.dispose();
  return output;
}
async function runPaddleDetector(platform, session, canvas, region, size, model, others = []) {
  let resized = resizeRegion(platform, canvas, region, size, size);
  let pixels = new Float32Array(3 * size * size);
  writeCanvasToTensor(resized, FORMAT3, pixels, size, size);
  const { Tensor } = platform.ort;
  let feeds = { image: new Tensor("float32", pixels, [1, 3, size, size]), im_shape: new Tensor("float32", Float32Array.of(size, size), [1, 2]), scale_factor: new Tensor("float32", Float32Array.of(size / region.height, size / region.width), [1, 2]) };
  try {
    let rows = session.outputNames[0];
    if (rows === void 0) throw new Error(`${model} model declares no output.`);
    let names = others.map((at2) => {
      let name = session.outputNames[at2];
      if (name === void 0) throw new Error(`${model} model has no output ${at2}.`);
      return name;
    });
    let results = await session.run(feeds, [rows, ...names]);
    return { rows: takeFloatOutput(results, rows, model), others: names.map((name) => takeNumberOutput(results, name, model)) };
  } finally {
    for (let tensor of Object.values(feeds)) tensor.dispose();
  }
}

// node_modules/ppu-paddle-ocr/core/layout/reading-order.js
function findCycle(count, edges) {
  let next = Array.from({ length: count }, () => []);
  for (const { from, to: to2 } of edges) next[from].push(to2);
  let visited = Array.from({ length: count }, () => false);
  let onPath = Array.from({ length: count }, () => false);
  let search = (vertex, path) => {
    visited[vertex] = true;
    onPath[vertex] = true;
    path.push(vertex);
    for (let neighbour of next[vertex]) {
      if (!visited[neighbour]) {
        let cycle = search(neighbour, path);
        if (cycle) return cycle;
      } else if (onPath[neighbour]) {
        return path.slice(path.indexOf(neighbour));
      }
    }
    path.pop();
    onPath[vertex] = false;
    return null;
  };
  for (let node = 0; node < count; node++) {
    if (visited[node]) continue;
    let cycle = search(node, []);
    if (cycle) return cycle;
  }
  return null;
}
function removeCycles(count, given) {
  let edges = [...given];
  for (let cycle = findCycle(count, edges); cycle; cycle = findCycle(count, edges)) {
    let weakest = null;
    for (const [i, from] of cycle.entries()) {
      let to2 = cycle[(i + 1) % cycle.length];
      let edge = edges.find((candidate) => candidate.from === from && candidate.to === to2);
      if (edge && (weakest === null || edge.confidence < weakest.confidence)) weakest = edge;
    }
    if (weakest === null) break;
    edges = edges.filter((edge) => edge !== weakest);
  }
  return edges;
}
function topologicalSort(count, edges, scores) {
  let inDegree = Array.from({ length: count }, () => 0);
  let next = Array.from({ length: count }, () => []);
  for (const { from, to: to2 } of edges) {
    next[from].push(to2);
    inDegree[to2]++;
  }
  let candidates = [...Array(count).keys()].filter((node) => inDegree[node] === 0);
  let order = [];
  while (candidates.length > 0) {
    let best = candidates[0];
    if (candidates.length > 1) {
      let bestScore = -1;
      for (let node of candidates) {
        let score = 0;
        for (let other of candidates) if (other !== node) score += scores(node, other);
        if (score > bestScore || score === bestScore && node < best) {
          bestScore = score;
          best = node;
        }
      }
    }
    candidates.splice(candidates.indexOf(best), 1);
    order.push(best);
    for (let neighbour of next[best]) {
      inDegree[neighbour]--;
      if (inDegree[neighbour] === 0) candidates.push(neighbour);
    }
  }
  return order;
}
function connectedComponents(count, edges) {
  let parent = [...Array(count).keys()];
  let find = (node) => {
    let root = node;
    while (parent[root] !== root) {
      parent[root] = parent[parent[root]];
      root = parent[root];
    }
    return root;
  };
  for (const { from, to: to2 } of edges) {
    const [a, b] = [find(from), find(to2)];
    if (a !== b) parent[a] = b;
  }
  let groups = /* @__PURE__ */ new Map();
  for (let node = 0; node < count; node++) {
    let root = find(node);
    groups.set(root, [...groups.get(root) ?? [], node]);
  }
  return [...groups.values()];
}
function sigmoid(logit) {
  let e = Math.exp(-Math.abs(logit));
  return logit >= 0 ? 1 / (1 + e) : e / (1 + e);
}
function orderElements(count, roor, relative) {
  let candidates = [];
  for (let i = 0; i < count; i++) {
    for (let j = 0; j < count; j++) {
      let confidence = roor(i, j);
      if (i !== j && confidence > 0) candidates.push({ from: i, to: j, confidence });
    }
  }
  let edges = removeCycles(count, candidates);
  let components = connectedComponents(count, edges);
  let scores = (i, j) => i === j ? 0 : sigmoid(relative(i, j));
  let votes = [...Array(count).keys()].map((j) => {
    let sum = 0;
    for (let i = 0; i < count; i++) sum += scores(i, j);
    return sum;
  });
  let sequences = components.map((component) => {
    if (component.length === 1) return component;
    let nodes = [...component].sort((a, b) => a - b);
    let local = new Map(nodes.map((node, i) => [node, i]));
    let localEdges = edges.flatMap(({ from, to: to2 }) => {
      const [a, b] = [local.get(from), local.get(to2)];
      return a === void 0 || b === void 0 ? [] : [{ from: a, to: b }];
    });
    let sorted = topologicalSort(nodes.length, localEdges, (a, b) => scores(nodes[a], nodes[b]));
    return sorted.map((i) => nodes[i]);
  });
  let mean = (component) => component.reduce((sum, node) => sum + votes[node], 0) / component.length;
  let byVotes = components.map((component, i) => ({ vote: mean(component), i })).sort((a, b) => a.vote - b.vote || a.i - b.i);
  let ranks = Array.from({ length: count }, () => 0);
  let rank = 0;
  for (const { i } of byVotes) for (let node of sequences[i]) ranks[node] = rank++;
  return ranks;
}
function readingOrder(queries, relative, roor) {
  if (queries.length <= 1) return queries.map(() => 0);
  let unique = [...new Set(queries)].sort((a, b) => a - b);
  let at2 = (matrix) => (i, j) => matrix.data[unique[i] * matrix.size + unique[j]];
  let ranks = orderElements(unique.length, at2(roor), at2(relative));
  return queries.map((query) => ranks[unique.indexOf(query)]);
}

// node_modules/ppu-paddle-ocr/core/layout/layout.service.js
var LayoutService = class {
  platform;
  session;
  constructor(platform, session) {
    this.platform = platform;
    this.session = session;
  }
  async run(canvas) {
    const { width, height } = canvas;
    let whole = { x: 0, y: 0, width, height };
    let quads = this.session.outputNames.length >= 6;
    const { rows, others } = await runPaddleDetector(this.platform, this.session, canvas, whole, INPUT_SIZE2, "Layout", quads ? QUAD_ORDER_OUTPUTS : []);
    const [queries, relative, roor] = others;
    let output = queries && relative && roor ? { kind: "quads", rows, queries: Array.from(queries.data, Number), relative: relationMatrix(relative), roor: relationMatrix(roor) } : { kind: "ranked", rows };
    return decodeLayout(output, { width, height });
  }
};
var LAYOUT_LABELS = ["abstract", "algorithm", "aside_text", "chart", "content", "display_formula", "doc_title", "figure_title", "footer", "footer_image", "footnote", "formula_number", "header", "header_image", "image", "inline_formula", "number", "paragraph_title", "reference", "reference_content", "seal", "table", "text", "vertical_text", "vision_footnote"];
var INPUT_SIZE2 = 800;
var MIN_SCORE = 0.5;
var CONTAINED_SHARE = 0.6;
var DUPLICATE_IOU = 0.8;
var RANKED_COLUMNS = 7;
var QUAD_COLUMNS = 10;
var QUAD_ORDER_OUTPUTS = [2, 3, 4];
function readRow(row, points) {
  let xs2 = [];
  let ys2 = [];
  for (let p = 0; p < points; p++) {
    xs2.push(row[2 + 2 * p]);
    ys2.push(row[3 + 2 * p]);
  }
  let x = Math.min(...xs2);
  let y = Math.min(...ys2);
  let box = { x, y, width: Math.max(...xs2) - x, height: Math.max(...ys2) - y };
  return { id: row[0], score: row[1], box };
}
function decodeLayout(output, image) {
  const { rows } = output;
  const [count = 0, columns = 0] = rows.dims;
  let wanted = output.kind === "ranked" ? RANKED_COLUMNS : QUAD_COLUMNS;
  let fits2 = output.kind === "ranked" ? columns === wanted || columns === wanted + 1 : columns === wanted;
  if (rows.dims.length !== 2 || !fits2) {
    throw new Error(`Layout model returned [${rows.dims}], expected [regions, ${wanted}]. Use PP-DocLayoutV2, V3 or V4.`);
  }
  let kept = [];
  for (let at2 = 0; at2 < count; at2++) {
    let row = rows.data.subarray(at2 * columns, at2 * columns + columns);
    const { id: id2, score, box } = readRow(row, output.kind === "ranked" ? 2 : 4);
    if (score < MIN_SCORE) continue;
    let label = LAYOUT_LABELS[Math.round(id2)];
    if (label === void 0) throw new Error(`Layout model returned unknown class ${id2}.`);
    let clipped = clipBox(box, image);
    if (clipped) kept.push({ region: { label, box: clipped, score }, at: at2 });
  }
  let ranks = output.kind === "ranked" ? kept.map(({ at: at2 }) => rows.data[at2 * columns + 6]) : readingOrder(kept.map(({ at: at2 }) => output.queries[at2]), output.relative, output.roor);
  let ranked = kept.map(({ region }, i) => ({ region, rank: ranks[i] }));
  ranked.sort((a, b) => a.rank - b.rank);
  return dropDuplicates(ranked.map((entry) => entry.region));
}
function relationMatrix(output) {
  let size = output.dims.at(-1) ?? 0;
  if (!(output.data instanceof Float32Array) || output.dims.at(-2) !== size) {
    throw new Error(`Layout model returned an order matrix of [${output.dims}], expected [1, n, n].`);
  }
  return { data: output.data, size };
}
function dropDuplicates(regions) {
  let dropped = /* @__PURE__ */ new Set();
  for (const [i, a] of regions.entries()) {
    for (let b of regions.slice(i + 1)) {
      if (dropped.has(a)) break;
      if (dropped.has(b)) continue;
      const [small, large] = a.box.width * a.box.height < b.box.width * b.box.height ? [a, b] : [b, a];
      if (a.label === b.label && shareInside(small.box, large.box) > CONTAINED_SHARE) {
        dropped.add(small);
      } else if (intersectionOverUnion(a.box, b.box) > DUPLICATE_IOU) {
        dropped.add(a.score < b.score ? a : b);
      }
    }
  }
  return regions.filter((region) => !dropped.has(region));
}

// node_modules/ppu-paddle-ocr/core/table/accurate-table.service.js
var AccurateTableService = class {
  structure;
  detector;
  fallback;
  constructor(structure, detector, fallback) {
    this.structure = structure;
    this.detector = detector;
    this.fallback = fallback;
  }
  async run(canvas, region) {
    let structure = await this.structure.run(canvas, region);
    let boxes = await this.detector.run(canvas, region);
    return combineCells(structure, boxes) ?? this.fallback.run(canvas, region);
  }
};
function middle(box) {
  return box.y + box.height / 2;
}
function boxRows(boxes) {
  let rows = [];
  let previous;
  for (let box of [...boxes].sort((a, b) => middle(a) - middle(b))) {
    let sameRow = previous !== void 0 && middle(box) - middle(previous) < Math.min(box.height, previous.height) / 2;
    if (sameRow) rows.at(-1)?.push(box);
    else rows.push([box]);
    previous = box;
  }
  return rows.map((row) => row.sort((a, b) => a.x - b.x));
}
function cellRows(cells) {
  let rows = /* @__PURE__ */ new Map();
  for (let cell of cells) rows.set(cell.row, [...rows.get(cell.row) ?? [], cell]);
  return [...rows.entries()].sort(([a], [b]) => a - b).map(([, row]) => row.sort((a, b) => a.column - b.column));
}
function combineCells(structure, boxes) {
  let rows = boxRows(boxes);
  let slots = cellRows(structure.cells);
  let agree = slots.length > 0 && slots.length === rows.length && slots.every((row, i) => row.length === rows[i].length);
  if (!agree) return null;
  return { ...structure, cells: slots.flatMap((row, i) => row.map((cell, j) => ({ ...cell, box: rows[i][j] }))) };
}

// node_modules/ppu-paddle-ocr/core/table/cell-detector.js
var TableCellDetector = class {
  platform;
  session;
  constructor(platform, session) {
    this.platform = platform;
    this.session = session;
  }
  async run(canvas, region) {
    const { rows } = await runPaddleDetector(this.platform, this.session, canvas, region, INPUT_SIZE3, "Table cell");
    return decodeCellBoxes(rows).map((box) => ({ ...box, x: box.x + region.x, y: box.y + region.y }));
  }
};
var INPUT_SIZE3 = 640;
var COLUMNS = 6;
var MIN_SCORE2 = 0.3;
var MAX_OVERLAP = 0.3;
function decodeCellBoxes(output) {
  const [rows = 0, columns = 0] = output.dims;
  if (output.dims.length !== 2 || columns !== COLUMNS) {
    throw new Error(`Table cell model returned [${output.dims}], expected [cells, ${COLUMNS}]. Use an RT-DETR-L table_cell_det model.`);
  }
  let found = [];
  for (let at2 = 0; at2 < rows * columns; at2 += columns) {
    const [, score, x1, y1, x2, y2] = output.data.subarray(at2, at2 + columns);
    if (score < MIN_SCORE2) continue;
    found.push({ score, box: { x: x1, y: y1, width: x2 - x1, height: y2 - y1 } });
  }
  let kept = [];
  for (const { box } of found.sort((a, b) => b.score - a.score)) {
    if (kept.every((other) => intersectionOverUnion(other, box) <= MAX_OVERLAP)) kept.push(box);
  }
  return kept;
}

// node_modules/ppu-paddle-ocr/core/table/structure.js
var spans = (name) => Array.from({ length: 19 }, (_, i) => ` ${name}="${i + 2}"`);
var START = 0;
var TOKENS = ["sos", "<thead>", "</thead>", "<tbody>", "</tbody>", "<tr>", "</tr>", "<td", ">", "</td>", ...spans("colspan"), ...spans("rowspan"), "<td></td>", "eos"];
var END = TOKENS.length - 1;
var SPAN_TOKEN = /^ (colspan|rowspan)="(\d+)"$/;
function placeCells(tokens) {
  let taken = /* @__PURE__ */ new Set();
  return tokens.map((cell) => {
    let column = 0;
    while (taken.has(`${cell.row}:${column}`)) column++;
    for (let r = 0; r < cell.rowSpan; r++) {
      for (let c = 0; c < cell.columnSpan; c++) taken.add(`${cell.row + r}:${column + c}`);
    }
    return { ...cell, column };
  });
}
function decodeTableStructure(corners, scores, longSide) {
  const [, steps = 0, classes = 0] = scores.dims;
  if (classes !== TOKENS.length || corners.dims[1] !== steps || corners.dims[2] !== 8) {
    throw new Error(`Table model returned [${corners.dims}] and [${scores.dims}], expected [1, steps, 8] and [1, steps, ${TOKENS.length}].`);
  }
  let cells = [];
  let open = null;
  let row = -1;
  let header = false;
  let total = 0;
  let count = 0;
  for (let step = 0; step < steps; step++) {
    let at2 = step * classes;
    let best = 0;
    for (let i = 1; i < classes; i++) {
      if (scores.data[at2 + i] > scores.data[at2 + best]) best = i;
    }
    if (step > 0 && best === END) break;
    if (best === START || best === END) continue;
    total += scores.data[at2 + best];
    count++;
    let token = TOKENS[best];
    if (token === "<thead>") header = true;
    else if (token === "</thead>") header = false;
    else if (token === "<tr>") row++;
    else if (token === "<td></td>" || token === "<td") {
      let polygon = corners.data.subarray(step * 8, step * 8 + 8);
      let cell = { row: Math.max(0, row), rowSpan: 1, columnSpan: 1, header, box: polygonBox(polygon, longSide) };
      cells.push(cell);
      open = token === "<td" ? cell : null;
    } else {
      let span = open && SPAN_TOKEN.exec(token);
      if (open && span) open[span[1] === "colspan" ? "columnSpan" : "rowSpan"] = Number(span[2]);
    }
  }
  return { cells: placeCells(cells), score: count > 0 ? total / count : 0 };
}
function polygonBox(polygon, scale) {
  let xs2 = [polygon[0], polygon[2], polygon[4], polygon[6]];
  let ys2 = [polygon[1], polygon[3], polygon[5], polygon[7]];
  let x = Math.min(...xs2) * scale;
  let y = Math.min(...ys2) * scale;
  return { x, y, width: Math.max(...xs2) * scale - x, height: Math.max(...ys2) * scale - y };
}

// node_modules/ppu-paddle-ocr/core/table/table.service.js
var TableService = class {
  platform;
  session;
  inputSize;
  constructor(platform, session, inputSize) {
    this.platform = platform;
    this.session = session;
    this.inputSize = inputSize;
  }
  async run(canvas, region) {
    const { inputSize } = this;
    let longSide = Math.max(region.width, region.height);
    let scale = inputSize / longSide;
    let width = Math.max(1, Math.round(region.width * scale));
    let height = Math.max(1, Math.round(region.height * scale));
    let resized = resizeRegion(this.platform, canvas, region, width, height);
    let tensor = new Float32Array(3 * inputSize * inputSize);
    writeCanvasToTensor(resized, FORMAT4, tensor, inputSize, inputSize);
    let results = await runImageBatch(this.platform, this.session, tensor, [1, 3, inputSize, inputSize], "Table");
    const [cornersName, scoresName] = this.session.outputNames;
    let structure = decodeTableStructure(takeFloatOutput(results, cornersName, "Table"), takeFloatOutput(results, scoresName, "Table"), longSide);
    return { ...structure, cells: structure.cells.map((cell) => ({ ...cell, box: { ...cell.box, x: cell.box.x + region.x, y: cell.box.y + region.y } })) };
  }
};
var SLANET_SIZE = 488;
var SLANEXT_SIZE = 512;
var FORMAT4 = { order: "bgr", mean: IMAGENET_MEAN, std: IMAGENET_STD };

// node_modules/ppu-paddle-ocr/core/recognition/nrtr.js
var NrtrRecognitionService = class {
  platform;
  encoder;
  step;
  characters;
  constructor(platform, encoder, step, characters) {
    this.platform = platform;
    this.encoder = encoder;
    this.step = step;
    this.characters = characters;
  }
  async run(canvas, boxes) {
    let results = [];
    for (let box of boxes) {
      if (box.width < 1 || box.height < 1) continue;
      let memory = await this.encode(canvas, box);
      try {
        let reading = await decodeNrtr((tokens) => this.next(memory, tokens), this.characters);
        results.push({ ...reading, box });
      } finally {
        memory.dispose();
      }
    }
    return results;
  }
  async encode(canvas, box) {
    let scaled = Math.max(1, Math.round(box.width * HEIGHT / box.height));
    let width = Math.ceil(scaled / WIDTH_STEP) * WIDTH_STEP;
    let crop = this.platform.createCanvas(width, HEIGHT);
    let ctx = crop.getContext("2d");
    ctx.fillStyle = "#ffffff";
    ctx.fillRect(0, 0, width, HEIGHT);
    ctx.drawImage(canvas, box.x, box.y, box.width, box.height, 0, 0, scaled, HEIGHT);
    let rgba = ctx.getImageData(0, 0, width, HEIGHT).data;
    let plane = width * HEIGHT;
    let pixels = new Float32Array(3 * plane);
    for (let i = 0; i < plane; i++) {
      for (let c = 0; c < 3; c++) pixels[c * plane + i] = rgba[i * 4 + (2 - c)] / 127.5 - 1;
    }
    let input = new this.platform.ort.Tensor("float32", pixels, [1, 3, HEIGHT, width]);
    try {
      const [name] = this.encoder.outputNames;
      let output = name === void 0 ? void 0 : (await this.encoder.run({ image: input }))[name];
      if (!output) throw new Error("The NRTR encoder returned no output.");
      return output;
    } finally {
      input.dispose();
    }
  }
  async next(memory, tokens) {
    let sequence = BigInt64Array.from(tokens.map((token) => BigInt(token)));
    let input = new this.platform.ort.Tensor("int64", sequence, [1, tokens.length]);
    try {
      const [name] = this.step.outputNames;
      let output = name === void 0 ? void 0 : (await this.step.run({ memory, dec_seq: input }))[name];
      if (!output || !(output.data instanceof Float32Array)) {
        throw new Error("The NRTR step returned no float32 output.");
      }
      let width = output.dims.at(-1) ?? 0;
      let last = Float32Array.from(output.data.subarray(output.data.length - width));
      output.dispose();
      return last;
    } finally {
      input.dispose();
    }
  }
};
var HEIGHT = 48;
var WIDTH_STEP = 16;
var MAX_TOKENS2 = 100;
var START2 = 2;
var END2 = 3;
var FIRST_CHARACTER = 4;
async function decodeNrtr(next, characters) {
  let tokens = [START2];
  let text = "";
  let total = 0;
  for (let step = 0; step < MAX_TOKENS2; step++) {
    let probabilities = await next(tokens);
    let best = 0;
    for (let k2 = 1; k2 < probabilities.length; k2++) {
      if (probabilities[k2] > probabilities[best]) best = k2;
    }
    if (best === END2) break;
    tokens.push(best);
    total += probabilities[best];
    let index = best - FIRST_CHARACTER;
    if (index >= 0 && index < characters.length) text += characters[index];
    else if (index === characters.length) text += " ";
  }
  let chosen = tokens.length - 1;
  return { text, confidence: chosen > 0 ? total / chosen : 0 };
}

// node_modules/ppu-paddle-ocr/core/orientation/skew.js
var MEASURE_SIDE = 1e3;
var MAX_TILT = 45;
var COARSE_STEP = 1;
var FINE_STEPS = [0.2, 0.05];
var EDGE_CONTRAST = 40;
var MIN_EDGES = 200;
function findEdges(rgba, { width, height }) {
  let x = [];
  let y = [];
  for (let row = 0; row + 1 < height; row++) {
    for (let column = 0; column < width; column++) {
      let at2 = (row * width + column) * 4 + 1;
      if (Math.abs(rgba[at2] - rgba[at2 + width * 4]) > EDGE_CONTRAST) {
        x.push(column - width / 2);
        y.push(row - height / 2);
      }
    }
  }
  return { x: Float32Array.from(x), y: Float32Array.from(y) };
}
function rowSharpness(edges, degrees, rows) {
  let radians = degrees * Math.PI / 180;
  let sin = Math.sin(radians);
  let cos = Math.cos(radians);
  let middle2 = rows.length / 2;
  rows.fill(0);
  for (let i = 0; i < edges.x.length; i++) {
    rows[Math.floor(middle2 - edges.x[i] * sin + edges.y[i] * cos)]++;
  }
  let sum = 0;
  for (let count of rows) sum += count * count;
  return sum;
}
function measureSkew(platform, canvas) {
  let scale = Math.min(1, MEASURE_SIDE / Math.max(canvas.width, canvas.height));
  let size = { width: Math.max(1, Math.round(canvas.width * scale)), height: Math.max(1, Math.round(canvas.height * scale)) };
  let copy = platform.createCanvas(size.width, size.height);
  let ctx = copy.getContext("2d");
  ctx.drawImage(canvas, 0, 0, canvas.width, canvas.height, 0, 0, size.width, size.height);
  let edges = findEdges(ctx.getImageData(0, 0, size.width, size.height).data, size);
  if (edges.x.length < MIN_EDGES) return { degrees: 0, gain: 1 };
  let rows = new Float64Array(Math.ceil(Math.hypot(size.width, size.height)) + 2);
  let level = rowSharpness(edges, 0, rows);
  let best = 0;
  let bestSharpness = level;
  let search = (from, to2, step) => {
    for (let angle = from; angle <= to2; angle += step) {
      let sharpness = rowSharpness(edges, angle, rows);
      if (sharpness > bestSharpness) [best, bestSharpness] = [angle, sharpness];
    }
  };
  search(-MAX_TILT, MAX_TILT, COARSE_STEP);
  let range = COARSE_STEP;
  for (let step of FINE_STEPS) {
    search(best - range, best + range, step);
    range = step;
  }
  return { degrees: best, gain: bestSharpness / level };
}
function straighten(platform, canvas, degrees, background) {
  let radians = degrees * Math.PI / 180;
  let sin = Math.sin(radians);
  let cos = Math.cos(radians);
  let source = { width: canvas.width, height: canvas.height };
  let width = Math.ceil(source.width * cos + source.height * Math.abs(sin));
  let height = Math.ceil(source.width * Math.abs(sin) + source.height * cos);
  let turned = platform.createCanvas(width, height);
  let ctx = turned.getContext("2d");
  ctx.fillStyle = background;
  ctx.fillRect(0, 0, width, height);
  ctx.translate(width / 2, height / 2);
  ctx.rotate(-radians);
  ctx.drawImage(canvas, -source.width / 2, -source.height / 2);
  let toSource = (x, y) => {
    let dx = x - width / 2;
    let dy2 = y - height / 2;
    return { x: dx * cos - dy2 * sin + source.width / 2, y: dx * sin + dy2 * cos + source.height / 2, width: 0, height: 0 };
  };
  return { canvas: turned, boxToSource: (box) => {
    let outline = unionBox([toSource(box.x, box.y), toSource(box.x + box.width, box.y), toSource(box.x, box.y + box.height), toSource(box.x + box.width, box.y + box.height)]);
    return clipBox(outline, source) ?? { x: 0, y: 0, width: 0, height: 0 };
  } };
}

// node_modules/ppu-paddle-ocr/core/document/code.js
function median3(values) {
  return [...values].sort((a, b) => a - b)[values.length >> 1] ?? 0;
}
function codeText(lines) {
  let widths = lines.flat().flatMap(({ text, box }) => text.length > 0 ? [box.width / text.length] : []);
  let characterWidth = median3(widths);
  let starts = lines.map((line) => Math.min(...line.map((item) => item.box.x)));
  let left = Math.min(...starts);
  return lines.map((line, i) => {
    let indent = characterWidth > 0 ? Math.round((starts[i] - left) / characterWidth) : 0;
    return " ".repeat(indent) + line.map((item) => item.text).join(" ");
  }).join(`
`);
}

// node_modules/ppu-paddle-ocr/core/document/headings.js
var SECTION_NUMBER = /^(\d{1,2}(?:\.\d{1,2}){0,4})[.)]?(?:\s+\p{L}|\p{Lu}\p{Ll})/u;
var SAME_SIZE = 1.15;
var TITLE_SIZE = 1.25;
var LEVELS = [1, 2, 3, 4, 5, 6];
function toLevel(level) {
  return LEVELS[Math.min(level, LEVELS.length) - 1];
}
function numberedLevel(heading) {
  let number = SECTION_NUMBER.exec(heading.text)?.[1];
  return number === void 0 ? null : toLevel(number.split(".").length + 1);
}
function findTitle(headings) {
  if (headings.some((heading) => heading.label === "doc_title")) return null;
  const [first, ...others] = headings;
  if (!first || others.length === 0 || numberedLevel(first) !== null) return null;
  let tallest = Math.max(...others.map((heading) => heading.textHeight));
  return first.textHeight >= tallest * TITLE_SIZE ? first : null;
}
function headingLevels(headings) {
  let levels = /* @__PURE__ */ new Map();
  let title = findTitle(headings);
  let unnumbered = [];
  for (let heading of headings) {
    let level = heading === title || heading.label === "doc_title" ? 1 : numberedLevel(heading);
    if (level === null) unnumbered.push(heading);
    else levels.set(heading, level);
  }
  let numbered = [...levels].filter(([, level]) => level > 1);
  let size = Number.POSITIVE_INFINITY;
  let rank = 1;
  for (let heading of [...unnumbered].sort((a, b) => b.textHeight - a.textHeight)) {
    if (size > heading.textHeight * SAME_SIZE) {
      rank++;
      size = heading.textHeight;
    }
    let sameSize = numbered.find(([other]) => {
      let ratio = other.textHeight / heading.textHeight;
      return ratio < SAME_SIZE && ratio > 1 / SAME_SIZE;
    });
    levels.set(heading, sameSize ? sameSize[1] : toLevel(rank));
  }
  return levels;
}
function withHeadingLevels(blocks) {
  let levels = headingLevels(blocks.filter((block) => block.type === "heading"));
  return blocks.map((block) => block.type === "heading" ? { ...block, level: levels.get(block) ?? block.level } : block);
}

// node_modules/ppu-paddle-ocr/core/document/markdown.js
var FURNITURE = /* @__PURE__ */ new Set(["header", "header_image", "footer", "footer_image", "number"]);
var KEEP_LINES = /* @__PURE__ */ new Set(["content", "algorithm", "reference", "unassigned"]);
var HTML_SPECIAL = /[&<>]/g;
var MARKDOWN_SPECIAL = /[\\`*_$<]/g;
var LINE_START = /^(#{1,6}\s|>)/;
var BULLET = /^[\u2022\u25CF\u25AA\u25E6]\s*/;
var LIST_ITEM = /^(?:- |\d{1,3}[.)] )/;
var BACKTICKS = /`+/g;
var WRAPPED_WORD = /\p{L}-$/u;
var LOWERCASE_START = /^\p{Ll}/u;
var UNSPACED_END = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Thai}]$/u;
var UNSPACED_START = /^[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Thai}]/u;
function escapeHtml(text) {
  return text.replace(HTML_SPECIAL, (c) => `&${{ "&": "amp", "<": "lt" }[c] ?? "gt"};`);
}
function tableHtml(cells) {
  let rows = /* @__PURE__ */ new Map();
  for (let cell of cells) rows.set(cell.row, [...rows.get(cell.row) ?? [], cell]);
  let html = [...rows.values()].map((row) => {
    let columns = row.map((cell) => {
      let tag = cell.header ? "th" : "td";
      let rowSpan = cell.rowSpan > 1 ? ` rowspan="${cell.rowSpan}"` : "";
      let columnSpan = cell.columnSpan > 1 ? ` colspan="${cell.columnSpan}"` : "";
      let text = escapeHtml(cell.text).replaceAll(`
`, "<br>");
      return `<${tag}${rowSpan}${columnSpan}>${text}</${tag}>`;
    });
    return `<tr>${columns.join("")}</tr>`;
  });
  return `<table>${html.join("")}</table>`;
}
function lineMarkdown(line) {
  let text = line.map((item) => item.kind === "formula" ? `$${item.text}$` : item.text.replace(MARKDOWN_SPECIAL, (c) => `\\${c}`)).join(" ");
  return text.replace(BULLET, "- ").replace(LINE_START, (marker) => `\\${marker}`);
}
function joinWrapped(lines) {
  return lines.reduce((text, line) => {
    if (text === "") return line;
    if (LIST_ITEM.test(line)) return `${text}
${line}`;
    if (WRAPPED_WORD.test(text) && LOWERCASE_START.test(line)) return text.slice(0, -1) + line;
    if (UNSPACED_END.test(text) && UNSPACED_START.test(line)) return text + line;
    return `${text} ${line}`;
  }, "");
}
function fenced(code) {
  let runs = code.match(BACKTICKS) ?? [];
  let fence = "`".repeat(Math.max(3, ...runs.map((run) => run.length + 1)));
  return `${fence}
${code}
${fence}`;
}
function blockMarkdown(block) {
  switch (block.type) {
    case "table":
      return block.html;
    case "formula":
      return `$$
${block.latex}
$$`;
    case "heading":
      return `${"#".repeat(block.level)} ${block.lines.map(lineMarkdown).join(" ")}`;
    case "code":
      return fenced(block.code);
    case "text":
    case "figure": {
      let lines = block.lines.map(lineMarkdown);
      return KEEP_LINES.has(block.label) ? lines.join(`  
`) : joinWrapped(lines);
    }
  }
}
function blocksToMarkdown(blocks, includeFurniture = false) {
  return blocks.filter((block) => includeFurniture || !FURNITURE.has(block.label)).map(blockMarkdown).filter((text) => text !== "").join(`

`);
}

// node_modules/ppu-paddle-ocr/core/document/phrases.js
var MAX_GAP = 0.3;
var MAX_OVERLAP2 = 0.5;
var SAME_LINE = 0.6;
function follows(previous, next) {
  let height = Math.min(previous.height, next.height);
  let shared = Math.min(previous.y + previous.height, next.y + next.height) - Math.max(previous.y, next.y);
  let gap = next.x - (previous.x + previous.width);
  return shared >= SAME_LINE * height && gap <= MAX_GAP * height && gap >= -MAX_OVERLAP2 * height;
}
function toPhrases(items) {
  let phrases = [];
  for (let item of [...items].sort((a, b) => a.box.x - b.box.x)) {
    let phrase = phrases.find(({ box }) => follows(box, item.box));
    if (phrase) {
      phrase.items.push(item);
      phrase.box = unionBox([phrase.box, item.box]);
    } else {
      phrases.push({ box: item.box, items: [item] });
    }
  }
  return phrases;
}

// node_modules/ppu-paddle-ocr/core/document/plain-formula.js
var COMMANDS = /* @__PURE__ */ new Map([["\\pm", " \xB1 "], ["\\times", " \xD7 "], ["\\leq", " \u2264 "], ["\\le", " \u2264 "], ["\\geq", " \u2265 "], ["\\ge", " \u2265 "], ["\\lt", " < "], ["\\gt", " > "], ["\\%", "%"]]);
var SPACING = /* @__PURE__ */ new Set(["\\,", "\\;", "\\:", "\\ ", "\\quad", "~"]);
var TOKEN = /\\[A-Za-z]+|\\.|\S/gu;
var NUMBER_PART = /^[\d.,%()/+-]$/;
var COMPARISON = /^[<>=]$/;
var LETTER = /^[A-Za-z]$/;
var DIGIT = /\d/;
var SPACES3 = / {2,}/g;
var NUMBER = /\d[\d.,]*\d|\d/gu;
var LETTER_THEN_COMPARISON = /^[A-Za-z] [<>=\u2264\u2265] /;
function plainFormula(latex) {
  let text = "";
  let hasLetter = false;
  for (let token of latex.match(TOKEN) ?? []) {
    let command = COMMANDS.get(token);
    if (command !== void 0) {
      text += command;
    } else if (COMPARISON.test(token)) {
      text += ` ${token} `;
    } else if (NUMBER_PART.test(token)) {
      text += token;
    } else if (LETTER.test(token) && text === "") {
      text = token;
      hasLetter = true;
    } else if (SPACING.has(token)) {
      text += " ";
    } else {
      return null;
    }
  }
  let plain = text.replace(SPACES3, " ").trim();
  if (!DIGIT.test(plain)) return null;
  return !hasLetter || LETTER_THEN_COMPARISON.test(plain) ? plain : null;
}
function contradictsKnownText(latex, known) {
  let plain = plainFormula(latex);
  if (plain === null || known.length === 0) return false;
  let numbers = new Set(known.flatMap((text) => text.match(NUMBER) ?? []));
  return (plain.match(NUMBER) ?? []).some((number) => !numbers.has(number));
}

// node_modules/ppu-paddle-ocr/core/document/rtl.js
var RTL_LETTER = /[\p{Script=Arabic}\p{Script=Hebrew}\p{Script=Syriac}\p{Script=Thaana}\p{Script=Nko}]/u;
var LETTER2 = /\p{L}/u;
var LTR_RUN = /(?:(?![\p{Script=Arabic}\p{Script=Hebrew}\p{Script=Syriac}\p{Script=Thaana}\p{Script=Nko}])\p{L}|\p{N})(?:(?:(?![\p{Script=Arabic}\p{Script=Hebrew}\p{Script=Syriac}\p{Script=Thaana}\p{Script=Nko}])[\p{L}\p{M}]|\p{N}|[.,:/_@&+'-](?=\p{N}|[A-Za-z]))*)/gu;
var CLUSTER = /\P{M}\p{M}*/gu;
var MIRRORED = new Map(["()", "[]", "{}", "<>", "\xAB\xBB"].flatMap(([open, close]) => [[open, close], [close, open]]));
function isRightToLeft(text) {
  let rtl = 0;
  let letters = 0;
  for (let character of text) {
    if (!LETTER2.test(character)) continue;
    letters++;
    if (RTL_LETTER.test(character)) rtl++;
  }
  return rtl * 2 > letters;
}
function reverse(text) {
  return (text.match(CLUSTER) ?? []).reverse().join("");
}
function toReadingOrder(text) {
  if (!isRightToLeft(text)) return text;
  let reversed = reverse(text).replace(LTR_RUN, reverse);
  return Array.from(reversed, (character) => MIRRORED.get(character) ?? character).join("");
}
function orderLine(pieces) {
  if (!isRightToLeft(pieces.map((piece) => piece.text).join(" "))) return [...pieces];
  let ordered = [];
  let run = [];
  for (let piece of [...pieces].reverse()) {
    if (RTL_LETTER.test(piece.text)) {
      ordered.push(...run, piece);
      run = [];
    } else {
      run.unshift(piece);
    }
  }
  return [...ordered, ...run];
}

// node_modules/ppu-paddle-ocr/core/document/assemble.js
var MIN_SHARE = 0.5;
function byPosition(a, b) {
  return a.box.y - b.box.y || a.box.x - b.box.x;
}
var NO_ITEMS = /* @__PURE__ */ new Set();
function toLines(items, vertical = NO_ITEMS) {
  let across = items.filter((item) => !vertical.has(item));
  let byResult = new Map(across.map((item) => [item, item]));
  let lines = groupResultsByLine([...across].sort(byPosition)).lines.map((line) => orderLine(line.flatMap((result) => byResult.get(result) ?? [])));
  let columns = items.filter((item) => vertical.has(item)).sort((a, b) => right(b.box) - right(a.box));
  return [...lines, ...columns.map((column) => [column])];
}
function right(box) {
  return box.x + box.width;
}
function verticalItems(items) {
  let directions = lineDirections(items.map((item) => item.box));
  return new Set(items.filter((_, i) => directions[i] === "vertical"));
}
function linesText(lines) {
  return lines.map((line) => line.map((item) => item.text).join(" ")).join(`
`);
}
function centreDistance(a, b) {
  return Math.hypot(a.x + a.width / 2 - (b.x + b.width / 2), a.y + a.height / 2 - (b.y + b.height / 2));
}
function cellText(items) {
  let shown = items.map((item) => item.kind === "formula" ? { ...item, text: plainFormula(item.text) ?? `$${item.text}$` } : item);
  return linesText(toLines(shown));
}
function fillCells(slots, items) {
  let contents = new Map(slots.map((slot) => [slot, []]));
  for (let phrase of toPhrases(items)) {
    let best;
    let bestOverlap = 0;
    for (let slot of slots) {
      let overlap = intersectionOverUnion(phrase.box, slot.box);
      if (overlap > bestOverlap) [best, bestOverlap] = [slot, overlap];
    }
    if (!best) {
      let nearest = Number.POSITIVE_INFINITY;
      for (let slot of slots) {
        let distance = centreDistance(phrase.box, slot.box);
        if (distance < nearest) [best, nearest] = [slot, distance];
      }
    }
    if (best) contents.get(best)?.push(...phrase.items);
  }
  return slots.map((slot) => ({ ...slot, text: cellText(contents.get(slot) ?? []) }));
}
function assignItems(regions, items) {
  let held = new Map(regions.map((region) => [region, []]));
  let loose = [];
  for (let item of items) {
    let best;
    let bestShare = 0;
    for (let region of regions) {
      let share = shareInside(item.box, region.box);
      if (share > bestShare) [best, bestShare] = [region, share];
    }
    if (best && bestShare >= MIN_SHARE) held.get(best)?.push(item);
    else loose.push(item);
  }
  return { held, loose };
}
function buildBlock(region, items, readings, vertical) {
  const { label, box } = region;
  let formula = readings.formulas.get(region);
  if (formula && formula.text !== "") {
    const { text: text2, confidence } = formula;
    return { type: "formula", label, box, text: text2, latex: text2, confidence };
  }
  let lines = toLines(items, vertical);
  let text = linesText(lines);
  let table = readings.tables.get(region);
  if (table && table.cells.length > 0) {
    let cells = fillCells(table.cells, items);
    return { type: "table", label, box, text, cells, html: tableHtml(cells), confidence: table.score };
  }
  if (label === "image" || label === "chart" || label === "seal") {
    return { type: "figure", label, box, text, lines };
  }
  if (lines.length === 0) return null;
  if (label === "doc_title" || label === "paragraph_title") {
    let textHeight = box.height / lines.length;
    let level = label === "doc_title" ? 1 : 2;
    return { type: "heading", label, box, text, level, textHeight, lines };
  }
  if (label === "algorithm" && items.every((item) => item.kind === "text")) {
    return { type: "code", label, box, text, code: codeText(lines), lines };
  }
  return { type: "text", label, box, text, lines };
}
function sameColumn(a, b) {
  return Math.min(a.x + a.width, b.x + b.width) > Math.max(a.x, b.x);
}
function looseIndex(line, blocks) {
  let middle2 = line.y + line.height / 2;
  let above = blocks.findLastIndex(({ box }) => sameColumn(box, line) && box.y + box.height / 2 <= middle2);
  if (above >= 0) return above + 1;
  let column = blocks.findIndex(({ box }) => sameColumn(box, line));
  return column >= 0 ? column : blocks.length;
}
function looseColumnIndex(line, blocks) {
  let left = blocks.findIndex(({ box }) => right(box) <= line.x && Math.min(box.y + box.height, line.y + line.height) > Math.max(box.y, line.y));
  return left >= 0 ? left : blocks.length;
}
function assembleBlocks(regions, items, readings) {
  let containers = regions.filter((region) => region.label !== "inline_formula");
  const { held, loose } = assignItems(containers, items);
  let vertical = verticalItems(items);
  let blocks = containers.flatMap((region) => buildBlock(region, held.get(region) ?? [], readings, vertical) ?? []);
  let looseAt = /* @__PURE__ */ new Map();
  for (let line of toLines(loose, vertical)) {
    let box = unionBox(line.map((item) => item.box));
    let index = vertical.has(line[0]) ? looseColumnIndex(box, blocks) : looseIndex(box, blocks);
    looseAt.set(index, [...looseAt.get(index) ?? [], ...line]);
  }
  let ordered = [];
  for (let index = 0; index <= blocks.length; index++) {
    let extra = looseAt.get(index);
    if (extra) {
      let lines = toLines(extra, vertical);
      let box = unionBox(extra.map((item) => item.box));
      ordered.push({ type: "text", label: "unassigned", box, text: linesText(lines), lines });
    }
    let block = blocks[index];
    if (block) ordered.push(block);
  }
  return withHeadingLevels(ordered);
}
function moveBlock(block, move) {
  let box = move(block.box);
  switch (block.type) {
    case "text":
    case "heading":
    case "code":
    case "figure":
      return { ...block, box, lines: block.lines.map((line) => line.map((item) => ({ ...item, box: move(item.box) }))) };
    case "table":
      return { ...block, box, cells: block.cells.map((cell) => ({ ...cell, box: move(cell.box) })) };
    case "formula":
      return { ...block, box };
  }
}

// node_modules/ppu-paddle-ocr/core/document/furniture.js
var PAGE_NUMBER = /^[^\p{L}\p{N}]*(?:page\s*)?\d{1,4}(?:\s*(?:\/|of)\s*\d{1,4})?[^\p{L}\p{N}]*$/iu;
var NUMBER_BAND = 0.08;
var NUMBER_GAP = 1;
function edgeOf(box, height, band) {
  if (box.y + box.height <= height * band) return "header";
  return box.y >= height * (1 - band) ? "footer" : null;
}
function verticalGap(a, b) {
  return Math.max(a.y - (b.y + b.height), b.y - (a.y + a.height));
}
function labelPageNumbers(blocks, page) {
  return blocks.map((block) => {
    let missed = block.label === "unassigned" || block.label === "text";
    if (block.type !== "text" || !missed || !PAGE_NUMBER.test(block.text)) return block;
    const { box } = block;
    let alone = blocks.every((other) => other === block || verticalGap(box, other.box) >= box.height * NUMBER_GAP);
    return alone && edgeOf(box, page.height, NUMBER_BAND) ? { ...block, label: "number" } : block;
  });
}

// node_modules/ppu-paddle-ocr/core/document/text-table.js
var ROW_LABELS = /* @__PURE__ */ new Set(["text", "content"]);
var MIN_SHARE2 = 0.5;
var COLUMN_GAP = 2;
var GAP_AT_COLUMN = 0.5;
var SAME_COLUMN = 0.6;
var MAX_LINE_GAP = 2.5;
var MIN_LINES = 4;
var MIN_FULL_SHARE = 0.5;
var TWO_SIZED = 1.5;
function median4(values) {
  let sorted = [...values].sort((a, b) => a - b);
  return sorted[sorted.length >> 1] ?? 0;
}
function right2(box) {
  return box.x + box.width;
}
function bottom(box) {
  return box.y + box.height;
}
function split(items, height, columns) {
  let parts = [];
  for (let item of [...items].sort((a, b) => a.box.x - b.box.x)) {
    let part = parts.at(-1);
    let last = part?.at(-1);
    let gap = last ? item.box.x - right2(last.box) : Number.POSITIVE_INFINITY;
    let atColumn = columns.some((x) => Math.abs(x - item.box.x) <= SAME_COLUMN * height);
    let joins = gap <= COLUMN_GAP * height && !(atColumn && gap >= GAP_AT_COLUMN * height);
    if (part && joins) part.push(item);
    else parts.push([item]);
  }
  return parts;
}
function candidateLines(regions, items) {
  let lines = [];
  for (let region of regions) {
    if (!ROW_LABELS.has(region.label)) continue;
    let held = items.filter((item) => shareInside(item.box, region.box) >= MIN_SHARE2);
    for (let line of toLines(held)) {
      let height = median4(line.map((item) => item.box.height));
      let box = unionBox(line.map((item) => item.box));
      lines.push({ items: line, box, height, parts: split(line, height, []) });
    }
  }
  return lines.sort((a, b) => a.box.y - b.box.y);
}
function columnsOf(line, columns) {
  let parts = split(line.items, line.height, columns);
  let found = [];
  for (let part of parts) {
    let start = part[0].box.x;
    let end = Math.max(...part.map((item) => right2(item.box)));
    let column = columns.findIndex((x) => Math.abs(x - start) <= SAME_COLUMN * line.height);
    let crosses = columns.some((x) => x > start + SAME_COLUMN * line.height && x < end);
    if (column < 0 || crosses) return null;
    found.push(column);
  }
  return found;
}
function rowsOf({ lines }) {
  let steps = lines.slice(1).map(({ line }, i) => line.box.y - lines[i].line.box.y);
  let smallest = Math.min(...steps);
  let twoSized = steps.length > 0 && Math.max(...steps) >= TWO_SIZED * smallest;
  let rows = [];
  lines.forEach(({ columns }, i) => {
    let row = rows.at(-1);
    let joins = twoSized ? steps[i - 1] < TWO_SIZED * smallest : !columns.includes(0);
    if (row && joins) row[1] = i;
    else rows.push([i, i]);
  });
  return rows;
}
function grid(run) {
  let full = run.lines.filter(({ columns }) => columns.length > 1).length;
  let share = full / run.lines.length;
  if (run.lines.length < MIN_LINES || full < MIN_LINES - 1 || share < MIN_FULL_SHARE) return null;
  let rows = rowsOf(run);
  let boxes = run.lines.map(({ line }) => line.box);
  let all = unionBox(boxes);
  let tops = rows.map(([first]) => boxes[first].y);
  let cells = [];
  rows.forEach((_, row) => {
    let y = tops[row];
    let rowEnd = tops[row + 1] ?? bottom(all);
    run.starts.forEach((x, column) => {
      let columnEnd = run.starts[column + 1] ?? right2(all);
      let box = { x, y, width: columnEnd - x, height: rowEnd - y };
      cells.push({ row, column, rowSpan: 1, columnSpan: 1, header: false, box });
    });
  });
  return { region: { label: "table", box: all, score: share }, structure: { cells, score: share }, items: run.lines.flatMap(({ line }) => line.items) };
}
function findTextTables(regions, items) {
  let found = [];
  let run = null;
  let finish = () => {
    let table = run && grid(run);
    if (table) found.push(table);
    run = null;
  };
  for (let line of candidateLines(regions, items)) {
    if (run) {
      let last = run.lines.at(-1)?.line ?? line;
      let left = run.starts[0] - SAME_COLUMN * line.height;
      let end = right2(unionBox(run.lines.map((entry) => entry.line.box)));
      if (right2(line.box) < left || line.box.x > end) continue;
      let step = line.box.y - last.box.y;
      let near = step <= MAX_LINE_GAP * Math.max(line.height, last.height);
      let columns = near ? columnsOf(line, run.starts) : null;
      if (columns) {
        run.lines.push({ line, columns });
        continue;
      }
      finish();
    }
    if (line.parts.length > 1) {
      run = { lines: [{ line, columns: line.parts.map((_, i) => i) }], starts: line.parts.map((part) => part[0].box.x) };
    }
  }
  finish();
  return found;
}
function withTextTables(regions, tables) {
  let before = /* @__PURE__ */ new Map();
  for (let table of tables) {
    let first = regions.find((region) => table.items.some((item) => shareInside(item.box, region.box) >= MIN_SHARE2));
    if (first) before.set(first, [...before.get(first) ?? [], table.region]);
  }
  return regions.flatMap((region) => [...before.get(region) ?? [], region]);
}

// node_modules/ppu-paddle-ocr/core/document/script-choice.js
var SAME_TEXT_IOU = 0.5;
var LETTER_MARK_OR_DIGIT2 = /[\p{L}\p{M}\p{N}]/gu;
var HEBREW_LETTER = /[\u05D0-\u05EA]/u;
var MIN_HEBREW_CONFIDENCE = 0.9;
function trustedHebrew(readings) {
  return readings.filter(({ text, confidence }) => confidence >= MIN_HEBREW_CONFIDENCE && HEBREW_LETTER.test(text));
}
function contentLength(text) {
  return text.match(LETTER_MARK_OR_DIGIT2)?.length ?? 0;
}
function bestReading(readings) {
  let longest = Math.max(...readings.map((reading) => contentLength(reading.text)));
  if (longest === 0) return readings.reduce((a, b) => b.confidence > a.confidence ? b : a);
  let score = ({ text, confidence }) => confidence * Math.sqrt(contentLength(text) / longest);
  return readings.reduce((best, reading) => score(reading) > score(best) ? reading : best);
}
async function readWithScripts(canvas, items, readers, hooks) {
  if (items.length === 0) return [];
  let boxes = items.map((item) => item.box);
  let others = [];
  for (let reader of readers) others.push(...await reader.read(canvas, boxes, hooks));
  return items.map((item) => {
    let same = others.filter((other) => intersectionOverUnion(other.box, item.box) > SAME_TEXT_IOU);
    return { ...bestReading([item, ...same]), box: item.box };
  });
}

// node_modules/ppu-paddle-ocr/core/document/pipeline.js
var DocumentPipeline = class {
  platform;
  stages;
  constructor(platform, stages) {
    this.platform = platform;
    this.stages = stages;
  }
  async run(image, source, options = {}) {
    let tables = pickStage(this.stages.tables, "tables", options);
    let formulas = pickStage(this.stages.formulas, "formulas", options);
    let page = await this.makeUpright(image, source, options);
    let sameFrame = page.canvas === image;
    let regions = await this.stages.layout.run(page.canvas);
    let formulaReadings = /* @__PURE__ */ new Map();
    let inline = [];
    if (formulas) {
      for (let region of regions) {
        if (region.label !== "display_formula" && region.label !== "inline_formula") continue;
        if (options.readFormula?.({ region, regions, sameFrame }) === false) continue;
        const { latex, confidence } = await formulas.run(page.canvas, region.box);
        if (latex === "" || contradictsKnownText(latex, knownTextIn(source, region.box))) continue;
        let reading = { text: latex, confidence, box: region.box };
        formulaReadings.set(region, reading);
        if (region.label === "inline_formula") inline.push({ ...reading, kind: "formula" });
      }
    }
    let formulaBoxes = [...formulaReadings.keys()].map((region) => region.box);
    let text = await this.readText({ canvas: page.canvas, sameFrame, regions, formulasRead: formulaBoxes }, source, options);
    let tableReadings = /* @__PURE__ */ new Map();
    if (tables) {
      for (let region of regions) {
        if (region.label === "table") {
          tableReadings.set(region, await tables.run(page.canvas, region.box));
        }
      }
    }
    let items = [...text.map((item) => ({ ...item, kind: "text" })), ...inline];
    let textTables = tables ? findTextTables(regions, items) : [];
    for (let table of textTables) tableReadings.set(table.region, table.structure);
    let assembled = assembleBlocks(withTextTables(regions, textTables), items, { tables: tableReadings, formulas: formulaReadings });
    let blocks = labelPageNumbers(assembled, page.canvas);
    return { markdown: blocksToMarkdown(blocks, options.includeFurniture), text: blocks.map((block) => block.text).join(`
`), blocks: blocks.map((block) => moveBlock(block, page.toSource)), rotation: page.turn, skew: page.skew };
  }
  async makeUpright(image, source, options) {
    if (source.known) return { canvas: image, turn: 0, skew: 0, toSource: (box) => box };
    let orientation = pickStage(this.stages.orientation, "orientation", options);
    let page = { canvas: image, turn: 0, skew: 0, toSource: (box) => box };
    page = await this.turnUpright(page, orientation, source);
    if (options.deskew ?? this.stages.deskew) {
      const { degrees, gain } = measureSkew(this.platform, page.canvas);
      if (Math.abs(degrees) >= MIN_SKEW && gain >= MIN_SKEW_GAIN) {
        const { toSource: toSource2 } = page;
        let straight = straighten(this.platform, page.canvas, degrees, "#ffffff");
        page = { ...page, canvas: straight.canvas, skew: degrees, toSource: (box) => toSource2(straight.boxToSource(box)) };
        if (Math.abs(degrees) >= RECHECK_SKEW) {
          page = await this.turnUpright(page, orientation, source);
        }
      }
    }
    let unwarped = await source.unwarp(page.canvas);
    if (unwarped?.status !== "unwarped") return page;
    const { toSource } = page;
    return { ...page, canvas: unwarped.canvas, toSource: (box) => toSource(unwarped.mapping.boxToSource(box)) };
  }
  async turnUpright(page, orientation, source) {
    let found = await orientation?.classify(page.canvas);
    if (!found || found.turn === 0 || found.score < MIN_TURN_SCORE) return page;
    const { turn } = found;
    let canvas = rotateCanvas(this.platform, page.canvas, turn);
    if (turn === 180) {
      let asIs = await readableText(source, page.canvas);
      if (await readableText(source, canvas) <= asIs) return page;
    }
    let size = { width: page.canvas.width, height: page.canvas.height };
    return { ...page, canvas, turn: addTurns(page.turn, turn), toSource: (box) => page.toSource(boxBeforeTurn(box, turn, size)) };
  }
  async readText(page, source, options) {
    const { formulasRead } = page;
    let known = (source.known ?? []).filter((item) => !formulasRead.some((box) => isInFormula(item, box)));
    let canvas = this.hideBoxes(page.canvas, formulasRead);
    let found = options.textLines ? await options.textLines({ ...page, canvas }) : (await source.detect(canvas)).map((box) => ({ box }));
    if (options.textLines) checkLines(found);
    let lines = found.filter((line) => !isKnown(line.box, known) && !formulasRead.some((box) => isInFormula(line, box)));
    let given = lines.filter((line) => line.text !== void 0);
    let boxes = lines.filter((line) => line.text === void 0).map((line) => line.box);
    let orientation = pickStage(this.stages.textlineOrientation, "textlineOrientation", options);
    let hooks = orientation ? { alternateCrops: (crops) => orientation.alternates(crops) } : {};
    let read = boxes.length > 0 ? await source.read(canvas, boxes, hooks) : [];
    return [...known, ...given, ...read];
  }
  hideBoxes(canvas, boxes) {
    if (boxes.length === 0) return canvas;
    let copy = this.platform.createCanvas(canvas.width, canvas.height);
    let ctx = copy.getContext("2d");
    ctx.drawImage(canvas, 0, 0);
    ctx.fillStyle = "#ffffff";
    for (let box of boxes) ctx.fillRect(box.x, box.y, box.width, box.height);
    return copy;
  }
};
var MIN_TURN_SCORE = 0.6;
var MIN_SKEW = 1;
var MIN_SKEW_GAIN = 1.1;
var RECHECK_SKEW = 15;
var FORMULA_TEXT_SHARE = 0.5;
function pickStage(stage, name, options) {
  let wanted = options[name] ?? stage !== null;
  if (wanted && stage === null) {
    throw new Error(`The "${name}" stage is not loaded. Construct the service without \`document: { ${name}: false }\`.`);
  }
  return wanted ? stage : null;
}
function isInFormula(item, box) {
  return shareInside(item.box, box) >= FORMULA_TEXT_SHARE;
}
async function readableText(source, canvas) {
  let read = await source.read(canvas, await source.detect(canvas), {});
  return read.reduce((sum, { text, confidence }) => sum + confidence * contentLength(text), 0);
}
function isKnown(box, known) {
  return known.some((item) => holdsCentre(box, item.box) || holdsCentre(item.box, box));
}
function checkLines(lines) {
  for (let line of lines) {
    const { box } = line;
    if (![box.x, box.y, box.width, box.height].every(Number.isFinite)) {
      throw new Error(`textLines returned a line whose box is not finite: ${JSON.stringify(box)}.`);
    }
    if (line.text !== void 0 && !Number.isFinite(line.confidence)) {
      throw new Error(`textLines returned the line "${line.text}" without a confidence.`);
    }
  }
}
function knownTextIn(source, box) {
  return (source.known ?? []).filter((item) => isInFormula(item, box)).map((item) => item.text);
}

// node_modules/ppu-paddle-ocr/core/document/load.js
function parseCharacters(source) {
  let lines = parseDictionary(source);
  while (lines.at(-1) === "") lines.pop();
  return lines;
}
async function loadDocument(platform, options, loadFile, createSession) {
  const { document: document2 = {}, model = {} } = options;
  let sessions = [];
  let release = async () => {
    for (let session of sessions.splice(0)) await session.release();
  };
  let open = async (role, source, defaultUrl) => {
    let session = await createSession(new Uint8Array(await loadFile(source, defaultUrl)), role);
    sessions.push(session);
    return session;
  };
  try {
    let layout = new LayoutService(platform, await open("layout", model.layout, LAYOUT_MODEL_URL));
    let orientation = document2.orientation === false ? null : new PageOrientationService(platform, await open("orientation", model.orientation, PAGE_ORIENTATION_MODEL_URL));
    let textlineOrientation = document2.textlineOrientation === false ? null : new TextlineOrientationService(platform, await open("textlineOrientation", model.textlineOrientation, TEXTLINE_ORIENTATION_MODEL_URL));
    let tables = null;
    if (document2.tables !== false) {
      let table = await open("table", model.table, TABLE_MODEL_URL);
      tables = new TableService(platform, table, SLANET_SIZE);
    }
    if (tables && document2.tables === "accurate") {
      const { structure, cells } = ACCURATE_TABLE_MODEL;
      let slanext = await open("accurateTable", model.accurateTable, structure);
      let detector = await open("tableCells", model.tableCells, cells);
      tables = new AccurateTableService(new TableService(platform, slanext, SLANEXT_SIZE), new TableCellDetector(platform, detector), tables);
    }
    let formulas = null;
    if (document2.formulas !== false) {
      let encoder = await open("formulaEncoder", model.formulaEncoder, FORMULA_MODEL.encoder);
      let decoder = await open("formulaDecoder", model.formulaDecoder, FORMULA_MODEL.decoder);
      let cached = model.formulaDecoderWithPast !== void 0 || model.formulaDecoder === void 0;
      formulas = new FormulaService(platform, encoder, cached ? { kind: "cached", first: decoder, next: await open("formulaDecoder", model.formulaDecoderWithPast, FORMULA_MODEL.decoderWithPast) } : { kind: "full", session: decoder }, parseFormulaTokenizer(await loadFile(model.formulaTokenizer, FORMULA_MODEL.tokenizer)));
    }
    let scripts = [];
    for (let script of document2.scripts ?? []) {
      if (script === "hebrew") {
        const { encoder, step, characters } = HEBREW_MODEL;
        let reader = new NrtrRecognitionService(platform, await open("recognition", void 0, encoder), await open("recognition", void 0, step), parseCharacters(await loadFile(void 0, characters)));
        scripts.push({ read: async (canvas, boxes) => trustedHebrew(await reader.run(canvas, boxes)) });
        continue;
      }
      const { recognition, charactersDictionary } = MODEL_PRESETS[script];
      let dictionary = parseDictionary(await loadFile(void 0, charactersDictionary));
      let recognizer = new BaseRecognitionService(platform, await open("recognition", void 0, recognition), { ...options.recognition, recBatchSize: 1 }, options.debugging, options.processing?.engine);
      scripts.push({ read: async (canvas, boxes, hooks) => {
        let read = await recognizer.run(canvas, [...boxes], dictionary, "per-box", { minimumConfidence: 0 }, hooks);
        return read.map((item) => ({ ...item, text: toReadingOrder(item.text) }));
      } });
    }
    let deskew = document2.deskew ?? true;
    let stages = { layout, orientation, textlineOrientation, tables, formulas, deskew };
    return { pipeline: new DocumentPipeline(platform, stages), orientation, scripts, release };
  } catch (error) {
    await release();
    throw error;
  }
}

// node_modules/ppu-paddle-ocr/core/document/base-document-ocr.service.js
var BaseDocumentOcrService = class extends BasePaddleOcrService {
  document = null;
  pageOrientation = null;
  isInitialized() {
    return super.isInitialized() && (!this.options.document?.enabled || this.document !== null) && (!this.needsOwnClassifier() || this.pageOrientation !== null);
  }
  async destroy() {
    await super.destroy();
    await this.document?.release();
    this.document = null;
    await this.pageOrientation?.session.release();
    this.pageOrientation = null;
  }
  needsOwnClassifier() {
    const { pageOrientation, document: document2 } = this.options;
    if (!pageOrientation?.enabled) return false;
    return !(document2?.enabled && document2.orientation !== false);
  }
  async initializePageOrientation(loadResource, createSession) {
    if (!this.needsOwnClassifier() || this.pageOrientation) return;
    let bytes = await loadResource(this.options.model?.orientation, PAGE_ORIENTATION_MODEL_URL);
    let session = await createSession(new Uint8Array(bytes), "orientation");
    this.pageOrientation = { service: new PageOrientationService(this.platform, session), session };
    this.log("Page orientation model loaded");
  }
  async orient(image) {
    let classifier = this.pageOrientation?.service ?? this.document?.orientation;
    if (!classifier) {
      throw new Error("Page orientation is not available on this service. Construct it with `pageOrientation: { enabled: true }` and call initialize().");
    }
    const { turn, score } = await classifier.classify(await toCanvas(this.platform, image));
    return { rotation: turn, confidence: score };
  }
  async initializeDocument(loadResource, createSession) {
    if (!this.options.document?.enabled) return;
    await this.document?.release();
    this.document = await loadDocument(this.platform, this.options, loadResource, createSession);
    this.log("Document models loaded successfully");
  }
  requireDocument() {
    if (!this.document) {
      throw new Error("The document pipeline is not available on this service. Construct it with `document: { enabled: true }` and call initialize().");
    }
    return this.document;
  }
  async recognizeDocument(image, options) {
    this.requireDocument();
    return this.runDocument(await toCanvas(this.platform, image), null, options);
  }
  async recognizeDocumentPage(page, options) {
    this.requireDocument();
    let canvas = this.platform.createCanvas(page.width, page.height);
    let ctx = canvas.getContext("2d");
    let imageData = ctx.createImageData(page.width, page.height);
    imageData.data.set(page.data);
    ctx.putImageData(imageData, 0, 0);
    let given = page.knownText ?? null;
    let known = given && await this.isOnPage(canvas, given) ? await this.correctText(canvas, given, page) : null;
    let result = await this.runDocument(canvas, known, options);
    return { ...result, textSource: known ? "known" : "ocr" };
  }
  async isOnPage(canvas, known) {
    const { detector, recognitor } = this.requireReaders();
    let dictionary = this.options.recognition?.charactersDictionary ?? [];
    let lines = linesToCheck(await detector.run(canvas), known, dictionary);
    if (lines.length === 0) return true;
    let readings = await recognitor.run(canvas, lines.map((line) => line.box), dictionary, "per-box");
    let matches = knownTextMatches(lines, readings);
    if (!matches) this.log("The known text does not match the page; reading the page instead");
    return matches;
  }
  correctText(canvas, known, doubts) {
    const { recognitor } = this.requireReaders();
    let dictionary = this.options.recognition?.charactersDictionary;
    return correctKnownText(known, doubts, (boxes) => recognitor.run(canvas, boxes, dictionary, "per-box"));
  }
  requireReaders() {
    const { detector, recognitor } = this;
    if (!detector || !recognitor) {
      throw new Error("The service is not initialized. Call initialize() first.");
    }
    return { detector, recognitor };
  }
  async runDocument(canvas, known, options) {
    return this.requireDocument().pipeline.run(canvas, { known, unwarp: (page) => this.runUnwarping(page, options?.unwarp), detect: (page) => this.requireReaders().detector.run(page), read: (page, boxes, hooks) => this.readDocumentText(page, boxes, hooks) }, options);
  }
  async readDocumentText(canvas, boxes, hooks) {
    const { scripts } = this.requireDocument();
    const { recognition } = this.options;
    const { recognitor } = this.requireReaders();
    let lines = [...boxes];
    let dictionary = recognition?.charactersDictionary;
    let inOrder = (read) => read.map((item) => ({ ...item, text: toReadingOrder(item.text) }));
    if (scripts.length === 0) {
      return inOrder(await recognitor.run(canvas, lines, dictionary, "per-box", void 0, hooks));
    }
    let first = await recognitor.run(canvas, lines, dictionary, "per-box", { minimumConfidence: 0 }, hooks);
    let best = await readWithScripts(canvas, inOrder(first), scripts, hooks);
    return dropNoise(best, recognition?.minimumConfidence ?? DEFAULT_RECOGNITION_OPTIONS.minimumConfidence ?? 0);
  }
  async batchRecognizeDocument(images, options) {
    return collectBatch(images, options, configuredProviders(this.options), (image) => this.recognizeDocument(image, options));
  }
  async *batchRecognizeDocumentStream(images, options) {
    yield* streamBatch(images, options, configuredProviders(this.options), (image) => this.recognizeDocument(image, options));
  }
};

// node_modules/ppu-ocv/canvas-factory.js
var _platform = null;
function setPlatform(platform) {
  _platform = platform;
}
function getPlatform() {
  if (!_platform) {
    throw new Error('No canvas platform registered. Import "ppu-ocv" (Node), "ppu-ocv/web" (browser), "ppu-ocv/canvas" (Node canvas-only), "ppu-ocv/canvas-web" (browser canvas-only), or "ppu-ocv/canvas-mobile" (React Native / Skia) to auto-register.');
  }
  return _platform;
}
function isCanvasLike(value) {
  return typeof value === "object" && value !== null && typeof value.getContext === "function" && typeof value.width === "number" && typeof value.height === "number";
}

// node_modules/ppu-ocv/platform/web.js
var webPlatform = { createCanvas(width, height) {
  if (typeof OffscreenCanvas !== "undefined") {
    return new OffscreenCanvas(width, height);
  }
  if (typeof document !== "undefined") {
    let c = document.createElement("canvas");
    c.width = width;
    c.height = height;
    return c;
  }
  throw new Error("No canvas implementation available in this environment.");
}, async loadImage(source) {
  let blob;
  if (source instanceof ArrayBuffer) {
    blob = new Blob([source]);
  } else if (typeof source === "string") {
    let res = await fetch(source);
    blob = await res.blob();
  } else {
    throw new Error("loadImage: unsupported source type");
  }
  let bitmap = await createImageBitmap(blob);
  let canvas = webPlatform.createCanvas(bitmap.width, bitmap.height);
  let ctx = canvas.getContext("2d");
  ctx.drawImage(bitmap, 0, 0);
  bitmap.close();
  return canvas;
}, isCanvas(value) {
  if (typeof HTMLCanvasElement !== "undefined" && value instanceof HTMLCanvasElement) {
    return true;
  }
  if (typeof OffscreenCanvas !== "undefined" && value instanceof OffscreenCanvas) {
    return true;
  }
  return false;
} };

// node_modules/ppu-ocv/canvas-toolkit.base.js
var CanvasToolkitBase = class _CanvasToolkitBase {
  static _baseInstance = null;
  step = 0;
  constructor() {
  }
  static getInstance() {
    if (!_CanvasToolkitBase._baseInstance) {
      _CanvasToolkitBase._baseInstance = new _CanvasToolkitBase();
    }
    return _CanvasToolkitBase._baseInstance;
  }
  crop(options) {
    const { bbox, canvas } = options;
    let croppedCanvas = getPlatform().createCanvas(bbox.x1 - bbox.x0, bbox.y1 - bbox.y0);
    let croppedCtx = croppedCanvas.getContext("2d");
    croppedCtx.drawImage(canvas, bbox.x0, bbox.y0, bbox.x1 - bbox.x0, bbox.y1 - bbox.y0, 0, 0, croppedCanvas.width, croppedCanvas.height);
    return croppedCanvas;
  }
  isDirty(options) {
    const { canvas, threshold = 127.5, majorColorThreshold = 0.97 } = options;
    let whiteCount = 0;
    let blackCount = 0;
    let borderlessCanvas = this.crop({ bbox: { x0: canvas.width * 0.1, y0: canvas.height * 0.1, x1: canvas.width * 0.9, y1: canvas.height * 0.9 }, canvas });
    let ctx = borderlessCanvas.getContext("2d");
    let colorData = ctx.getImageData(0, 0, borderlessCanvas.width, borderlessCanvas.height).data;
    for (let i = 0; i < colorData.length; i += 4) {
      let red = colorData[i];
      let green = colorData[i + 1];
      let blue = colorData[i + 2];
      if (red >= threshold && green >= threshold && blue >= threshold) {
        whiteCount++;
      } else {
        blackCount++;
      }
    }
    let majorColorRatio = Math.max(whiteCount, blackCount) / (blackCount + whiteCount);
    return majorColorRatio < majorColorThreshold;
  }
  drawLine(options) {
    const { ctx, x, y, width, height, lineWidth = 2, color = "blue" } = options;
    ctx.beginPath();
    ctx.strokeStyle = color;
    ctx.lineWidth = lineWidth;
    ctx.strokeRect(x, y, width, height);
    ctx.closePath();
  }
  drawContour(options) {
    const { ctx, contour, strokeStyle = "red", lineWidth = 2 } = options;
    let pts = contour.data32S;
    if (pts.length < 4) return;
    ctx.strokeStyle = strokeStyle;
    ctx.lineWidth = lineWidth;
    ctx.beginPath();
    ctx.moveTo(pts[0] ?? 0, pts[1] ?? 0);
    for (let i = 2; i < pts.length; i += 2) {
      ctx.lineTo(pts[i] ?? 0, pts[i + 1] ?? 0);
    }
    ctx.closePath();
    ctx.stroke();
  }
};

// node_modules/ppu-ocv/canvas-io.js
async function bufferToCanvas(file) {
  if (isCanvasLike(file)) return file;
  return getPlatform().loadImage(file);
}
async function canvasToBuffer(canvas) {
  if (canvas instanceof ArrayBuffer) return canvas;
  if (typeof canvas.toBuffer === "function") {
    let buffer = canvas.toBuffer("image/png");
    let arrayBuffer = new ArrayBuffer(buffer.byteLength);
    new Uint8Array(arrayBuffer).set(new Uint8Array(buffer));
    return arrayBuffer;
  }
  let toBlob = canvas.toBlob;
  if (typeof toBlob === "function") {
    let blob = await new Promise((resolve, reject) => {
      toBlob.call(canvas, (b) => b ? resolve(b) : reject(new Error("toBlob returned null")), "image/png");
    });
    return blob.arrayBuffer();
  }
  if (typeof canvas.convertToBlob === "function") {
    let blob = await canvas.convertToBlob({ type: "image/png" });
    return blob.arrayBuffer();
  }
  if (typeof canvas.toDataURL === "function") {
    let dataURL = canvas.toDataURL("image/png");
    let base64Data = dataURL.replace(/^data:image\/png;base64,/, "");
    let binaryString = atob(base64Data);
    let arrayBuffer = new ArrayBuffer(binaryString.length);
    let bytes = new Uint8Array(arrayBuffer);
    for (let i = 0; i < binaryString.length; i++) {
      bytes[i] = binaryString.charCodeAt(i);
    }
    return arrayBuffer;
  }
  let ctx = canvas.getContext("2d");
  let imageData = ctx.getImageData(0, 0, canvas.width, canvas.height);
  let canvasBuffer = new ArrayBuffer(imageData.data.byteLength);
  new Uint8Array(canvasBuffer).set(new Uint8Array(imageData.data.buffer, imageData.data.byteOffset, imageData.data.byteLength));
  return canvasBuffer;
}

// node_modules/ppu-ocv/canvas-regions.js
function detectRegions(data, width, height, options = {}) {
  const { foreground = "light", thresh = 127, minArea = 1, maxArea = 1 / 0, padding, scale = 1 } = options;
  let visited = new Uint8Array(width * height);
  let regions = [];
  let neighbours = [[-1, -1], [0, -1], [1, -1], [-1, 0], [1, 0], [-1, 1], [0, 1], [1, 1]];
  let isForeground = (pixelIdx) => {
    let r = data[pixelIdx] ?? 0;
    return foreground === "light" ? r > thresh : r <= thresh;
  };
  for (let startY = 0; startY < height; startY++) {
    for (let startX = 0; startX < width; startX++) {
      let startFlat = startY * width + startX;
      if (visited[startFlat]) continue;
      visited[startFlat] = 1;
      if (!isForeground(startFlat * 4)) continue;
      let stack = [startFlat];
      let minX = startX, maxX = startX;
      let minY = startY, maxY = startY;
      let area = 0;
      while (stack.length > 0) {
        let flat = stack.pop();
        if (flat === void 0) break;
        area++;
        let x = flat % width;
        let y = (flat - x) / width;
        if (x < minX) minX = x;
        else if (x > maxX) maxX = x;
        if (y < minY) minY = y;
        else if (y > maxY) maxY = y;
        for (const [dx, dy2] of neighbours) {
          let nx = x + dx;
          let ny2 = y + dy2;
          if (nx < 0 || nx >= width || ny2 < 0 || ny2 >= height) continue;
          let nFlat = ny2 * width + nx;
          if (visited[nFlat]) continue;
          visited[nFlat] = 1;
          if (isForeground(nFlat * 4)) stack.push(nFlat);
        }
      }
      if (area >= minArea && area <= maxArea) {
        let x0 = minX;
        let y0 = minY;
        let x1 = maxX + 1;
        let y1 = maxY + 1;
        if (padding) {
          let bboxH = y1 - y0;
          let vPad = Math.round(bboxH * (padding.vertical ?? 0));
          let hPad = Math.round(bboxH * (padding.horizontal ?? 0));
          x0 = Math.max(0, x0 - hPad);
          y0 = Math.max(0, y0 - vPad);
          x1 = Math.min(width, x1 + hPad);
          y1 = Math.min(height, y1 + vPad);
        }
        if (scale !== 1) {
          x0 = Math.max(0, Math.round(x0 * scale));
          y0 = Math.max(0, Math.round(y0 * scale));
          x1 = Math.round(x1 * scale);
          y1 = Math.round(y1 * scale);
        }
        regions.push({ bbox: { x0, y0, x1, y1 }, area });
      }
    }
  }
  return regions;
}

// node_modules/ppu-ocv/canvas-processor.js
var CanvasProcessor = class {
  _canvas;
  constructor(source) {
    this._canvas = source;
  }
  get width() {
    return this._canvas.width;
  }
  get height() {
    return this._canvas.height;
  }
  resize(options) {
    const { width, height } = options;
    let dst = getPlatform().createCanvas(width, height);
    dst.getContext("2d").drawImage(this._canvas, 0, 0, width, height);
    this._canvas = dst;
    return this;
  }
  grayscale() {
    const { width, height } = this._canvas;
    let imageData = this._canvas.getContext("2d").getImageData(0, 0, width, height);
    let d = imageData.data;
    for (let i = 0; i < d.length; i += 4) {
      let luma = Math.round(0.299 * (d[i] ?? 0) + 0.587 * (d[i + 1] ?? 0) + 0.114 * (d[i + 2] ?? 0));
      d[i] = luma;
      d[i + 1] = luma;
      d[i + 2] = luma;
    }
    let dst = getPlatform().createCanvas(width, height);
    dst.getContext("2d").putImageData(imageData, 0, 0);
    this._canvas = dst;
    return this;
  }
  convert(options = {}) {
    const { alpha = 1, beta = 0 } = options;
    if (alpha === 1 && beta === 0) return this;
    const { width, height } = this._canvas;
    let imageData = this._canvas.getContext("2d").getImageData(0, 0, width, height);
    let d = imageData.data;
    for (let i = 0; i < d.length; i += 4) {
      d[i] = Math.round((d[i] ?? 0) * alpha + beta);
      d[i + 1] = Math.round((d[i + 1] ?? 0) * alpha + beta);
      d[i + 2] = Math.round((d[i + 2] ?? 0) * alpha + beta);
    }
    let dst = getPlatform().createCanvas(width, height);
    dst.getContext("2d").putImageData(imageData, 0, 0);
    this._canvas = dst;
    return this;
  }
  invert() {
    const { width, height } = this._canvas;
    let imageData = this._canvas.getContext("2d").getImageData(0, 0, width, height);
    let d = imageData.data;
    for (let i = 0; i < d.length; i += 4) {
      d[i] = 255 - (d[i] ?? 0);
      d[i + 1] = 255 - (d[i + 1] ?? 0);
      d[i + 2] = 255 - (d[i + 2] ?? 0);
    }
    let dst = getPlatform().createCanvas(width, height);
    dst.getContext("2d").putImageData(imageData, 0, 0);
    this._canvas = dst;
    return this;
  }
  threshold(options = {}) {
    const { thresh = 127, maxValue = 255 } = options;
    const { width, height } = this._canvas;
    let imageData = this._canvas.getContext("2d").getImageData(0, 0, width, height);
    let d = imageData.data;
    for (let i = 0; i < d.length; i += 4) {
      let luma = d[i] === d[i + 1] && d[i + 1] === d[i + 2] ? d[i] ?? 0 : Math.round(0.299 * (d[i] ?? 0) + 0.587 * (d[i + 1] ?? 0) + 0.114 * (d[i + 2] ?? 0));
      let val = luma > thresh ? maxValue : 0;
      d[i] = val;
      d[i + 1] = val;
      d[i + 2] = val;
    }
    let dst = getPlatform().createCanvas(width, height);
    dst.getContext("2d").putImageData(imageData, 0, 0);
    this._canvas = dst;
    return this;
  }
  border(options = {}) {
    const { size = 10, color = "white" } = options;
    const { width, height } = this._canvas;
    let dst = getPlatform().createCanvas(width + size * 2, height + size * 2);
    let ctx = dst.getContext("2d");
    ctx.fillStyle = color;
    ctx.fillRect(0, 0, dst.width, dst.height);
    ctx.drawImage(this._canvas, size, size);
    this._canvas = dst;
    return this;
  }
  rotate(options) {
    const { angle, cx = this._canvas.width / 2, cy: cy2 = this._canvas.height / 2 } = options;
    if (angle === 0) return this;
    const { width, height } = this._canvas;
    let dst = getPlatform().createCanvas(width, height);
    let ctx = dst.getContext("2d");
    ctx.save();
    ctx.translate(cx, cy2);
    ctx.rotate(-angle * Math.PI / 180);
    ctx.drawImage(this._canvas, -cx, -cy2);
    ctx.restore();
    this._canvas = dst;
    return this;
  }
  findRegions(options = {}) {
    const { width, height } = this._canvas;
    let data = this._canvas.getContext("2d").getImageData(0, 0, width, height).data;
    return detectRegions(data, width, height, options);
  }
  toCanvas() {
    return this._canvas;
  }
  static async prepareCanvas(file) {
    return bufferToCanvas(file);
  }
  static async prepareBuffer(canvas) {
    return canvasToBuffer(canvas);
  }
};

// node_modules/ppu-ocv/index.canvas-web.js
setPlatform(webPlatform);

// node_modules/ppu-paddle-ocr/web/platform.web.js
var WebPlatformProvider = class {
  pathSeparator = "/";
  ort = ort_bundle_min_exports;
  createCanvas(width, height) {
    let canvas = getPlatform().createCanvas(width, height);
    let getContext = canvas.getContext.bind(canvas);
    getContext("2d", { willReadFrequently: true });
    return canvas;
  }
  isCanvas(image) {
    return !!image && typeof image.getContext === "function";
  }
  async loadResource(source, defaultUrl) {
    if (source instanceof ArrayBuffer) {
      return source;
    }
    let sourceToLoad = typeof source === "string" ? source : defaultUrl;
    let response = await fetch(sourceToLoad, { referrerPolicy: "no-referrer" });
    if (!response.ok) {
      throw new Error(`Failed to fetch resource from ${sourceToLoad}`);
    }
    return response.arrayBuffer();
  }
  async saveDebugImage(_canvas, _filename, _outputDir) {
    return Promise.resolve();
  }
  canvas = { prepareCanvas: (image) => CanvasProcessor.prepareCanvas(image), createProcessor: (canvas) => new CanvasProcessor(canvas), getToolkit: () => CanvasToolkitBase.getInstance() };
};
function defaultWasmPaths() {
  let version = ve.versions.web ?? ve.versions.common;
  return `https://cdn.jsdelivr.net/npm/onnxruntime-web@${version}/dist/`;
}
function isWebWorker() {
  return typeof globalThis.WorkerGlobalScope === "function";
}
function applyDefaultWasmPaths() {
  let inBrowser = typeof window !== "undefined" || isWebWorker();
  if (!inBrowser || ve.wasm.wasmPaths) return;
  ve.wasm.wasmPaths = defaultWasmPaths();
}
applyDefaultWasmPaths();
async function isWebGpuAvailable() {
  if (typeof navigator === "undefined") return false;
  let nav = navigator;
  if (!nav.gpu || typeof nav.gpu.requestAdapter !== "function") return false;
  try {
    let adapter = await nav.gpu.requestAdapter();
    return adapter !== null && adapter !== void 0;
  } catch {
    return false;
  }
}
async function getDefaultWebExecutionProviders() {
  if (await isWebGpuAvailable()) {
    return ["webgpu", "wasm"];
  }
  return ["wasm"];
}

// node_modules/ppu-paddle-ocr/web/detection.service.web.js
var DetectionService = class extends BaseDetectionService {
  constructor(session, options = {}, debugging = {}) {
    super(new WebPlatformProvider(), session, options, debugging, "canvas-native");
  }
};

// node_modules/ppu-paddle-ocr/web/recognition.service.web.js
function withMainThreadYieldDefault(options, onMainThread = typeof window !== "undefined" && !isWebWorker()) {
  if (!onMainThread) return options;
  return { mainThreadYieldMs: DEFAULT_WEB_MAIN_THREAD_YIELD_MS, ...options };
}
var RecognitionService = class extends BaseRecognitionService {
  constructor(session, options = {}, debugging = {}) {
    super(new WebPlatformProvider(), session, withMainThreadYieldDefault(options), debugging, "canvas-native");
  }
};

// node_modules/ppu-paddle-ocr/web/paddle-ocr.service.web.js
var DEFAULT_WEB_SESSION_OPTIONS = { graphOptimizationLevel: "all" };
var PaddleOcrService = class extends BaseDocumentOcrService {
  constructor(options) {
    super(new WebPlatformProvider(), options);
    if (this.options.session === void 0 || Object.keys(this.options.session).length === 0) {
      this.options.session = DEFAULT_WEB_SESSION_OPTIONS;
    }
  }
  async initSessions() {
    throw new Error("Initialization is handled proactively in PaddleOcrService. Call initialize() instead.");
  }
  async _loadResource(source, defaultUrl) {
    if (source instanceof ArrayBuffer) {
      this.log("Loading resource from ArrayBuffer");
      return source;
    }
    let sourceUrl = typeof source === "string" ? source : defaultUrl;
    this.log(`Fetching resource from URL: ${sourceUrl}`);
    return fetchArrayBufferWithRetry(sourceUrl);
  }
  async _resolveSessionExecutionProviders() {
    let current = this.options.session ?? {};
    if (current.executionProviders && current.executionProviders.length > 0) {
      this.log(`Using user-provided executionProviders: ${JSON.stringify(current.executionProviders)}`);
      return;
    }
    let providers = await getDefaultWebExecutionProviders();
    this.options.session = { ...current, executionProviders: providers };
    this.log(`Resolved executionProviders: ${JSON.stringify(providers)}`);
  }
  _createSession(modelData, role) {
    return this.openSession(ort_bundle_min_exports, modelData, role, (msg) => console.warn(`[PaddleOcrService] ${msg}`));
  }
  async initialize() {
    try {
      this.log("Initializing PaddleOcrService (Web)...");
      await this._resolveSessionExecutionProviders();
      await Promise.all([this.textEnabled() ? this.initializeText() : Promise.resolve(), this.initializeUnwarping((source, defaultUrl) => this._loadResource(source, defaultUrl), (modelData, role) => this._createSession(modelData, role)), this.initializeDocument((source, defaultUrl) => this._loadResource(source, defaultUrl), (modelData, role) => this._createSession(modelData, role)), this.initializePageOrientation((source, defaultUrl) => this._loadResource(source, defaultUrl), (modelData, role) => this._createSession(modelData, role))]);
    } catch (error) {
      console.error("Failed to initialize PaddleOcrService Web:", error);
      throw error;
    }
  }
  async initializeText() {
    const [detModelBuffer, recModelBuffer, dictBuffer] = await Promise.all([this._loadResource(this.options.model?.detection, DEFAULT_MODEL_URLS.detection), this._loadResource(this.options.model?.recognition, DEFAULT_MODEL_URLS.recognition), this._loadResource(this.options.model?.charactersDictionary, DEFAULT_MODEL_URLS.charactersDictionary)]);
    const [detectionSession, recognitionSession] = await Promise.all([this._createSession(new Uint8Array(detModelBuffer), "detection"), this._createSession(new Uint8Array(recModelBuffer), "recognition")]);
    this.detectionSession = detectionSession;
    this.recognitionSession = recognitionSession;
    if (this.options.model) this.options.model.detection = detModelBuffer;
    if (this.options.model) this.options.model.recognition = recModelBuffer;
    this.log(`Detection ONNX model loaded successfully
	input: ${detectionSession.inputNames}
	output: ${detectionSession.outputNames}`);
    this.log(`Recognition ONNX model loaded successfully
	input: ${recognitionSession.inputNames}
	output: ${recognitionSession.outputNames}`);
    let charactersDictionary = parseDictionary(dictBuffer);
    if (charactersDictionary.length === 0) {
      throw new Error("Character dictionary is empty or could not be loaded.");
    }
    if (this.options.model) this.options.model.charactersDictionary = dictBuffer;
    if (this.options.recognition) this.options.recognition.charactersDictionary = charactersDictionary;
    this.log(`Character dictionary loaded with ${charactersDictionary.length} entries.`);
    this.detector = new DetectionService(detectionSession, this.options.detection, this.options.debugging);
    this.recognitor = new RecognitionService(recognitionSession, this.options.recognition, this.options.debugging);
    if (this.options.model) this.options.model.detection = void 0;
    if (this.options.model) this.options.model.recognition = void 0;
  }
  async changeDetectionModel(model) {
    this.log("Changing detection model...");
    let modelBuffer = await this._loadResource(model, DEFAULT_MODEL_URLS.detection);
    await this.detectionSession?.release();
    this.detectionSession = await this._createSession(new Uint8Array(modelBuffer), "detection");
    this.detector = new DetectionService(this.detectionSession, this.options.detection, this.options.debugging);
    if (this.options.model) this.options.model.detection = modelBuffer;
    this.log("Detection model changed successfully.");
  }
  async changeRecognitionModel(model) {
    this.log("Changing recognition model...");
    let modelBuffer = await this._loadResource(model, DEFAULT_MODEL_URLS.recognition);
    await this.recognitionSession?.release();
    this.recognitionSession = await this._createSession(new Uint8Array(modelBuffer), "recognition");
    this.recognitor = new RecognitionService(this.recognitionSession, this.options.recognition, this.options.debugging);
    if (this.options.model) this.options.model.recognition = modelBuffer;
    this.log("Recognition model changed successfully.");
  }
  async changeTextDictionary(dictionary) {
    this.log("Changing text dictionary...");
    let dictBuffer = await this._loadResource(dictionary, DEFAULT_MODEL_URLS.charactersDictionary);
    let charactersDictionary = parseDictionary(dictBuffer);
    if (charactersDictionary.length === 0) {
      throw new Error("Character dictionary is empty or could not be loaded.");
    }
    if (this.options.model) this.options.model.charactersDictionary = dictBuffer;
    if (this.options.recognition) this.options.recognition.charactersDictionary = charactersDictionary;
    this.log(`Character dictionary changed successfully with ${charactersDictionary.length} entries.`);
  }
  async recognize(image, options) {
    return super.recognize(image, options);
  }
};

// entry.js
window.PPU = { PaddleOcrService, V5_CYRILLIC_MOBILE_MODEL, V5_EN_MOBILE_MODEL, isWebGpuAvailable, getDefaultWebExecutionProviders, ort: ort_bundle_min_exports };
/*! Bundled license information:

onnxruntime-web/dist/ort.bundle.min.mjs:
  (*!
   * ONNX Runtime Web v1.31.1
   * Copyright (c) Microsoft Corporation. All rights reserved.
   * Licensed under the MIT License.
   *)

onnxruntime-web/dist/ort.bundle.min.mjs:
  (**
   * @license
   * Copyright 2021 Google LLC. All Rights Reserved.
   * Licensed under the Apache License, Version 2.0 (the "License");
   * you may not use this file except in compliance with the License.
   * You may obtain a copy of the License at
   *
   * http://www.apache.org/licenses/LICENSE-2.0
   *
   * Unless required by applicable law or agreed to in writing, software
   * distributed under the License is distributed on an "AS IS" BASIS,
   * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   * See the License for the specific language governing permissions and
   * limitations under the License.
   * =============================================================================
   *)
  (**
   * @license
   * Copyright 2020 Google LLC. All Rights Reserved.
   * Licensed under the Apache License, Version 2.0 (the "License");
   * you may not use this file except in compliance with the License.
   * You may obtain a copy of the License at
   *
   * http://www.apache.org/licenses/LICENSE-2.0
   *
   * Unless required by applicable law or agreed to in writing, software
   * distributed under the License is distributed on an "AS IS" BASIS,
   * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   * See the License for the specific language governing permissions and
   * limitations under the License.
   * =============================================================================
   *)
  (**
   * @license
   * Copyright 2019 Google LLC. All Rights Reserved.
   * Licensed under the Apache License, Version 2.0 (the "License");
   * you may not use this file except in compliance with the License.
   * You may obtain a copy of the License at
   *
   * http://www.apache.org/licenses/LICENSE-2.0
   *
   * Unless required by applicable law or agreed to in writing, software
   * distributed under the License is distributed on an "AS IS" BASIS,
   * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   * See the License for the specific language governing permissions and
   * limitations under the License.
   * =============================================================================
   *)
*/
