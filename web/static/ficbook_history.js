(function () {
  "use strict";
  var root = document.querySelector(".ficbook-history");
  if (!root) return;
  var csrf = root.getAttribute("data-csrf") || "";
  function setMsg(text, kind) {
    if (window.showActionFlash) showActionFlash(escapeHTML(text || ""), kind === "error" ? "err" : "ok");
  }
  root.addEventListener("click", function (event) {
    var button = event.target.closest("[data-ficbook-history-redownload]");
    if (!button) return;
    showConfirm("Fetch a fresh copy from Ficbook and replace this file? New chapters and any changes will be fetched.", async function () {
      button.disabled = true;
      setMsg("Starting Ficbook redownload…", "ok");
      try {
        var fileId = encodeURIComponent(button.getAttribute("data-ficbook-history-redownload"));
        var response = await fetch("/books/" + fileId + "/redownload", {
          method: "POST",
          headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
          body: ""
        });
        var data = {};
        try { data = await response.json(); } catch (error) {}
        if (!response.ok || !data.ok) throw new Error(data.error || "Could not start redownload.");
        window.location.href = "/downloads/queue";
      } catch (error) {
        button.disabled = false;
        setMsg(error.message, "error");
      }
    });
  });
})();
