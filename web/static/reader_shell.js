(function () {
  "use strict";
  var header = document.querySelector(".reader-header");
  var footer = document.querySelector(".reader-navbar");
  if (!header || !footer) return;
  var hideTimer = null;

  function show() {
    header.classList.add("visible");
    footer.classList.add("visible");
    if (hideTimer) clearTimeout(hideTimer);
    hideTimer = setTimeout(hide, 2600);
  }

  function hide() {
    if (header.matches(":hover") || footer.matches(":hover")) {
      show();
      return;
    }
    header.classList.remove("visible");
    footer.classList.remove("visible");
  }

  document.addEventListener("mousemove", function (e) {
    if (e.clientY < 70 || e.clientY > window.innerHeight - 80) show();
  });
  document.addEventListener("touchstart", function (e) {
    var y = e.touches && e.touches[0] ? e.touches[0].clientY : 0;
    if (y < 80 || y > window.innerHeight - 90) show();
  }, { passive: true });
  header.addEventListener("mouseenter", show);
  footer.addEventListener("mouseenter", show);
  header.addEventListener("focusin", show);
  footer.addEventListener("focusin", show);
  window.addEventListener("keydown", function (e) {
    if (e.key === "Escape") hide();
  });

  show();
})();
