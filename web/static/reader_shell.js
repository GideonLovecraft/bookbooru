(function () {
  "use strict";
  // Reader controls stay visible; no auto-hide.
  var header = document.querySelector(".reader-header");
  var footer = document.querySelector(".reader-navbar");
  if (header) header.classList.add("visible");
  if (footer) footer.classList.add("visible");

  function toggleFullscreen() {
    if (document.fullscreenElement) {
      document.exitFullscreen().catch(function () {});
    } else {
      document.documentElement.requestFullscreen().catch(function () {});
    }
  }
  var fullscreenBtn = document.getElementById("fullscreen-btn");
  if (fullscreenBtn) fullscreenBtn.addEventListener("click", toggleFullscreen);
  document.addEventListener("keydown", function (e) {
    var tag = e.target && e.target.tagName;
    if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
    if (e.key === "f" || e.key === "F") {
      e.preventDefault();
      toggleFullscreen();
    }
  });
})();
