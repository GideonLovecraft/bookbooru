# Kokoro

- `kokoro.js` — browser bundle of [kokoro-js](https://github.com/hexgrad/kokoro/tree/main/kokoro.js),
  Apache-2.0. Bundled with esbuild from `kokoro-js` + `@huggingface/transformers`.
- Model — [onnx-community/Kokoro-82M-v1.0-ONNX](https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX),
  q8, Apache-2.0. Downloaded from Hugging Face on first use and cached by the browser.
- Voices are fetched from the same model repository and cached in `kokoro-voices`.

Kokoro is English-only in this UI. Audio is generated locally after the model
and voice are downloaded; no text leaves the browser.

`KOKORO-LICENSE` is the kokoro-js license text.
