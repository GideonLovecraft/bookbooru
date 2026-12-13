# Model lifecycle policy

Bookbooru loads OCR and TTS models lazily and **pins them for the lifetime of the reader page**.
There is no idle timeout. A model is not unloaded just because a drawer closes or a job finishes.

## Rules

1. **Lazy load.** A model is loaded only when OCR or read-aloud is actually started.
2. **One active OCR recognition model.** OCR has one loaded language model at a time.
   Switching OCR language (English ↔ Russian ↔ both) destroys the previous service and
   creates the new one, because the recognition model is different.
3. **One active TTS model per reader.** Kokoro English and Kokoro-ru may both exist only
   while switching; the inactive one must be released when the user switches models.
   Loading another TTS model is an explicit action, not background eviction.
4. **No unload on panel close.** Closing OCR or Read aloud keeps the compiled models alive.
   Reopening the panel reuses them.
5. **Unload points:**
   - leaving the reader page (navigate, reload, close tab) — the browser destroys the JS
     context and all ONNX/WebGPU sessions;
   - switching OCR language;
   - switching TTS model, which releases the previous model;
   - WebGPU/GPU context loss (driver reset, memory pressure);
   - failed initialization.
6. **HTTP cache is separate.** Voice/model files remain in the browser cache after the page
   closes, but compiled ONNX sessions do not. Reopening the reader may re-fetch from cache
   and recompile.
7. **Failure behaviour.** If the preferred WebGPU path fails, OCR text recognition falls
   back to WASM. The PP-DocLayout model always runs on WASM because its `MaxPool`
   (`ceil_mode`) kernel is not implemented in ONNX Runtime WebGPU.

## GPU policy

- OCR text detection/recognition: WebGPU when available.
- OCR document layout (PP-DocLayout): WASM; required for correct paragraph/reading order.
- Kokoro TTS: fp32 WebGPU.

On an RTX 3070 this keeps text OCR and TTS on the GPU while the layout model stays on CPU.
No CPU fallback is used for TTS.

## Why this policy

Model loading is the expensive part of OCR/TTS startup. Evicting on drawer close would make
every reopen pay the load/compile cost again. Keeping models pinned uses GPU memory but is
bounded to one OCR and one TTS model per reader session.
