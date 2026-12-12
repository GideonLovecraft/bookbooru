import { makeFB2 } from "./vendor/foliate/fb2.js";

const cfg = window.BOOKBOORU_READER;
const root = document.getElementById("book-content");

if (cfg && cfg.type === "fb2" && root) {
  fetch(cfg.file)
    .then(function (response) { return response.blob(); })
    .then(makeFB2)
    .then(function (book) {
      book.sections.forEach(function (section, index) {
        const doc = section.createDocument();
        const wrap = document.createElement("section");
        wrap.className = "epub-chapter";
        wrap.id = "fb2-section-" + index;
        Array.from(doc.body.childNodes).forEach(function (node) {
          wrap.appendChild(document.importNode(node, true));
        });
        root.appendChild(wrap);
      });
      if (window.BookReaderScroll) window.BookReaderScroll();
    })
    .catch(function () {
      root.textContent = "This FB2 could not be rendered.";
    });
}
