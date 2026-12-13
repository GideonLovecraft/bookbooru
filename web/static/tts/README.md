# TinyVoca English

Vendored browser build of [tiny-voca](https://github.com/n4ze3m/tiny-voca)
by Muhammed Nazeem, Apache-2.0.

- `tiny-voca.js`, `text.js`, `dizione/` — the project's plain-JavaScript
  browser implementation.
- `tiny-voca-js.gguf` — `gguf/tiny-voca-js.gguf` from
  [n4ze3m/tiny-voca](https://huggingface.co/n4ze3m/tiny-voca), 8 MB.
- `LICENSE` — Apache-2.0.

The reader loads the model only when read-aloud starts. Audio is generated
locally; nothing is sent to a server. English only, two voices (F2/M2).
