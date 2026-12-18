(function () {
  "use strict";
  var root = document.querySelector(".ffn-history");
  var msg = document.getElementById("ffn-history-msg");
  if (!root) return;
  var csrf = root.getAttribute("data-csrf") || "";
  root.addEventListener("click", function (event) {
    var button = event.target.closest("[data-ffn-history-redownload]");
    if (!button) return;
    showConfirm("Fetch a fresh copy from FFN and replace this file? New chapters and any changes will be fetched.", async function () {
      button.disabled = true;
      if (msg) msg.textContent = "Starting FFN redownload…";
      try {
        var fileId = encodeURIComponent(button.getAttribute("data-ffn-history-redownload"));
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
        if (msg) msg.textContent = error.message;
      }
    });
  });
})();
