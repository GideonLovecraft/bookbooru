# PaddleOCR / PPU browser bundle

`ppu.js` bundles `ppu-paddle-ocr/web` (MIT) and `onnxruntime-web`.

- Engine: https://github.com/PT-Perkasa-Pilar-Utama/ppu-paddle-ocr
- Models: PP-OCRv5 Cyrillic/Latin mobile (Apache-2.0)
- Runtime: ONNX Runtime Web, WebGPU preferred with WASM fallback.

The OCR models are downloaded on first use and cached by the browser.

Document layout: PP-DocLayout, run on WASM because its MaxPool kernel is not implemented in WebGPU; text detection/recognition stay on WebGPU.
