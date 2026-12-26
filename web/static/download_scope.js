(function () {
  "use strict";
  window.downloadScopeFields = function () {
    function value(name) {
      var el = document.querySelector('[name="' + name + '"]');
      return el ? String(el.value || "").trim() : "";
    }
    return {
      chapter_start: value("chapter_start"),
      chapter_end: value("chapter_end"),
      split_every: value("split_every")
    };
  };
})();
