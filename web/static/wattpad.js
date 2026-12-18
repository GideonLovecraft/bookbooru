(function () {
  "use strict";
  var pageRoot = document.getElementById("wattpad-page");
  var flash = document.getElementById("wattpad-flash");
  var results = document.getElementById("wattpad-results");
  if (!pageRoot || !flash || !results) return;
  var csrf = pageRoot.getAttribute("data-csrf") || "";
  var selected = {};
  var current = null;

  function setFlash(text, kind) {
    flash.textContent = text || "";
    flash.className = "wattpad-flash" + (kind ? " " + kind : "");
  }

  async function post(url, params) {
    var response = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
      body: params.toString()
    });
    var data = {};
    try { data = await response.json(); } catch (e) {}
    if (!response.ok || !data.ok) throw new Error(data.error || "Request failed.");
    return data;
  }

  function countLabel() {
    document.getElementById("wattpad-count").textContent = Object.keys(selected).length + " selected";
  }

  function render(page) {
    current = page;
    selected = {};
    results.textContent = "";
    document.getElementById("wattpad-controls").hidden = !(page && page.works && page.works.length);
    document.getElementById("wattpad-next").disabled = !page || !page.next_url;
    countLabel();
    if (!page || !page.works || !page.works.length) {
      var empty = document.createElement("p");
      empty.className = "wattpad-hint";
      empty.textContent = "No Wattpad results found.";
      results.appendChild(empty);
      return;
    }
    page.works.forEach(function (w) {
      var row = document.createElement("div");
      row.className = "wattpad-work";
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.addEventListener("change", function () {
        if (cb.checked) selected[String(w.id)] = w;
        else delete selected[String(w.id)];
        countLabel();
      });
      var main = document.createElement("div");
      main.className = "wattpad-work-main";
      var h = document.createElement("h3");
      var a = document.createElement("a");
      a.href = w.url;
      a.target = "_blank";
      a.rel = "noopener";
      a.textContent = w.title || ("Wattpad story " + w.id);
      h.appendChild(a);
      main.appendChild(h);
      var bits = [];
      if (w.author) bits.push("by " + w.author);
      if (w.status === "complete") bits.push("Complete");
      if (w.mature) bits.push("Mature");
      if (w.length) bits.push(w.length.toLocaleString() + " chars");
      var parts = w.numParts || (w.parts ? w.parts.length : 0);
      if (parts) bits.push(parts + " parts");
      if (w.readCount) bits.push(w.readCount.toLocaleString() + " reads");
      if (w.voteCount) bits.push(w.voteCount.toLocaleString() + " votes");
      if (w.language) bits.push(w.language);
      var meta = document.createElement("div");
      meta.className = "wattpad-work-meta";
      meta.textContent = bits.join(" · ");
      main.appendChild(meta);
      var tags = document.createElement("div");
      tags.className = "wattpad-work-tags";
      [].concat(w.categories || [], w.tags || []).forEach(function (name) {
        var tag = document.createElement("span");
        tag.className = "wattpad-tag";
        tag.textContent = name;
        tags.appendChild(tag);
      });
      main.appendChild(tags);
      row.appendChild(cb);
      row.appendChild(main);
      results.appendChild(row);
    });
  }

  async function load(raw) {
    if (!raw) { setFlash("Enter a Wattpad query or URL.", "error"); return; }
    var button = document.getElementById("wattpad-load");
    button.disabled = true;
    setFlash("Loading Wattpad…", "");
    try {
      var body = new URLSearchParams();
      body.set("url", raw);
      var data = await post("/downloads/wattpad/search", body);
      document.getElementById("wattpad-url").value = raw;
      render(data.page);
      setFlash("Loaded Wattpad results.", "ok");
    } catch (error) {
      setFlash(error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  document.getElementById("wattpad-load").addEventListener("click", function () {
    load(document.getElementById("wattpad-url").value.trim());
  });
  document.getElementById("wattpad-next").addEventListener("click", function () {
    if (current && current.next_url) load(current.next_url);
  });
  document.getElementById("wattpad-all").addEventListener("change", function () {
    var on = this.checked;
    results.querySelectorAll("input[type=checkbox]").forEach(function (cb) {
      cb.checked = on;
      cb.dispatchEvent(new Event("change"));
    });
  });
  document.getElementById("wattpad-queue").addEventListener("click", async function () {
    var works = Object.keys(selected).map(function (k) { return selected[k]; });
    if (!works.length) { setFlash("Select at least one Wattpad story.", "error"); return; }
    var body = new URLSearchParams();
    works.forEach(function (w) {
      body.append("id", String(w.id));
      body.append("title", w.title || "");
    });
    var button = document.getElementById("wattpad-queue");
    button.disabled = true;
    try {
      var data = await post("/downloads/wattpad/queue", body);
      setFlash("Queued " + data.queued + " Wattpad stor" + (data.queued === 1 ? "y" : "ies") + ". Open Download queue to track it.", "ok");
    } catch (error) {
      setFlash(error.message, "error");
    } finally {
      button.disabled = false;
    }
  });
})();
