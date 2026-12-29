(function () {
  "use strict";
  var pageRoot = document.getElementById("ficbook-page");
  var flash = document.getElementById("ficbook-flash");
  var results = document.getElementById("ficbook-results");
  if (!pageRoot || !flash || !results) return;
  var csrf = pageRoot.getAttribute("data-csrf") || "";
  var selected = {};
  var current = null;
  var authMessage = document.getElementById("ficbook-auth-msg");
  var authStatus = document.getElementById("ficbook-auth-status");

  function setFlash(el, text, kind) {
    if (el) el.textContent = "";
    if (!text) return;
    if (window.showActionFlash) {
      var html = window.escapeHTML ? escapeHTML(text) : text;
      showActionFlash(html, kind === "error" ? "err" : kind === "warn" ? "warn" : "ok");
      return;
    }
    if (!el) return;
    el.textContent = text;
    el.className = "ficbook-flash" + (kind ? " " + kind : "");
  }
  async function post(url, body) {
    var response = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded", "X-CSRF-Token": csrf },
      body: body.toString()
    });
    var data = {};
    try { data = await response.json(); } catch (e) {}
    if (!response.ok || !data.ok) throw new Error(data.error || "Request failed.");
    return data;
  }
  function pollAuth() {
    fetch("/downloads/ficbook/auth/window/status", { cache: "no-store" }).then(function (r) { return r.json(); }).then(function (st) {
      if (st.error) {
        if (st.connected && /browser window closed/i.test(st.error)) {
          setFlash(authMessage, "Ficbook browser window closed; your saved session is still active.", "");
          return;
        }
        setFlash(authMessage, st.error, "error");
        return;
      }
      if (st.connected && !st.running) {
        setFlash(authMessage, "Ficbook browser session saved.", "ok");
        if (authStatus) {
          authStatus.textContent = "Connected" + (st.session_user ? " as " + st.session_user : "") + ".";
          authStatus.classList.add("dl-ok");
        }
        return;
      }
      if (st.running) {
        setFlash(authMessage, "Sign in to Ficbook in the small browser window…", "");
        setTimeout(pollAuth, 1000);
      }
    }).catch(function () { setTimeout(pollAuth, 1500); });
  }
  var connect = document.getElementById("ficbook-connect");
  if (connect) connect.addEventListener("click", async function () {
    connect.disabled = true;
    setFlash(authMessage, "Opening Ficbook login…", "");
    try {
      await post("/downloads/ficbook/auth/window/start", new URLSearchParams());
      pollAuth();
    } catch (error) {
      setFlash(authMessage, error.message, "error");
      connect.disabled = false;
    }
  });
  var clear = document.getElementById("ficbook-clear");
  if (clear) clear.addEventListener("click", async function () {
    try {
      await post("/downloads/ficbook/auth/clear", new URLSearchParams());
      window.location.reload();
    } catch (error) { setFlash(authMessage, error.message, "error"); }
  });

  function countLabel() {
    document.getElementById("ficbook-count").textContent = Object.keys(selected).length + " selected";
  }
  function syncSelectAll() {
    var all = document.getElementById("ficbook-all");
    var boxes = results.querySelectorAll("input[type=checkbox]");
    var checked = 0;
    boxes.forEach(function (cb) { if (cb.checked) checked++; });
    all.checked = boxes.length > 0 && checked === boxes.length;
    all.indeterminate = checked > 0 && checked < boxes.length;
  }
  function render(page) {
    current = page;
    results.textContent = "";
    document.getElementById("ficbook-controls").hidden = !(page && page.works && page.works.length);
    document.getElementById("ficbook-next").disabled = !page || !page.next_url;
    countLabel();
    if (!page || !page.works || !page.works.length) {
      var empty = document.createElement("p");
      empty.className = "ficbook-hint";
      empty.textContent = "No Ficbook results found.";
      results.appendChild(empty);
      syncSelectAll();
      return;
    }
    page.works.forEach(function (w) {
      var row = document.createElement("div");
      row.className = "ficbook-work";
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = !!selected[String(w.id)];
      cb.addEventListener("change", function () {
        if (cb.checked) selected[String(w.id)] = w;
        else delete selected[String(w.id)];
        countLabel();
        syncSelectAll();
      });
      var main = document.createElement("div");
      main.className = "ficbook-work-main";
      var h = document.createElement("h3");
      var a = document.createElement("a");
      a.href = w.url;
      a.target = "_blank";
      a.rel = "noopener";
      a.textContent = w.title || ("Ficbook work " + w.id);
      h.appendChild(a);
      main.appendChild(h);
      var bits = [];
      if (w.author) bits.push("by " + w.author);
      if (w.rating) bits.push(w.rating);
      if (w.status === "complete") bits.push("Закончен");
      if (w.words) bits.push(w.words.toLocaleString() + " words");
      if (w.chapter_count) bits.push(w.chapter_count + " chapters");
      if (w.fandoms && w.fandoms.length) bits.push(w.fandoms.join(", "));
      var meta = document.createElement("div");
      meta.className = "ficbook-work-meta";
      meta.textContent = bits.join(" · ");
      main.appendChild(meta);
      row.appendChild(cb);
      row.appendChild(main);
      results.appendChild(row);
    });
    syncSelectAll();
  }
  async function load(raw, keepSelection) {
    if (!raw) { setFlash(flash, "Paste a Ficbook URL.", "error"); return; }
    var button = document.getElementById("ficbook-load");
    button.disabled = true;
    setFlash(flash, "Loading Ficbook…", "");
    try {
      var body = new URLSearchParams();
      body.set("url", raw);
      var data = await post("/downloads/ficbook/search", body);
      document.getElementById("ficbook-url").value = raw;
      if (!keepSelection) selected = {};
      render(data.page);
      setFlash(flash, "Loaded Ficbook results.", "ok");
    } catch (error) { setFlash(flash, error.message, "error"); }
    finally { button.disabled = false; }
  }
  async function downloadAllFromURL() {
    var raw = document.getElementById("ficbook-url").value.trim();
    if (!raw) { setFlash(flash, "Paste a Ficbook URL.", "error"); return; }
    var button = document.getElementById("ficbook-download-all");
    button.disabled = true;
    var body = new URLSearchParams({ source: "ficbook", url: raw });
    var scope = window.downloadScopeFields ? window.downloadScopeFields() : {};
    Object.keys(scope).forEach(function (key) { body.set(key, scope[key]); });
    try {
      await post("/downloads/queue-all", body);
      setFlash(flash, "Downloading every Ficbook result page in the background. Works will appear in Download → Queue.", "ok");
    } catch (error) { setFlash(flash, error.message, "error"); }
    finally { button.disabled = false; }
  }
  document.getElementById("ficbook-load").addEventListener("click", function () {
    load(document.getElementById("ficbook-url").value.trim());
  });
  document.getElementById("ficbook-next").addEventListener("click", function () {
    if (current && current.next_url) load(current.next_url, true);
  });
  document.getElementById("ficbook-download-all").addEventListener("click", downloadAllFromURL);
  document.getElementById("ficbook-all").addEventListener("change", function () {
    var on = this.checked;
    results.querySelectorAll("input[type=checkbox]").forEach(function (cb) {
      cb.checked = on;
      cb.dispatchEvent(new Event("change"));
    });
  });
  document.getElementById("ficbook-queue").addEventListener("click", async function () {
    var works = Object.keys(selected).map(function (k) { return selected[k]; });
    if (!works.length) { setFlash(flash, "Select at least one Ficbook work.", "error"); return; }
    var body = new URLSearchParams();
    works.forEach(function (w) {
      body.append("id", String(w.id));
      body.append("title", w.title || "");
    });
    var scope = window.downloadScopeFields ? window.downloadScopeFields() : {};
    Object.keys(scope).forEach(function (key) { body.set(key, scope[key]); });
    var batchURL = (current && current.url) || document.getElementById("ficbook-url").value.trim();
    if (batchURL) body.set("batch_url", batchURL);
    var button = document.getElementById("ficbook-queue");
    button.disabled = true;
    try {
      var data = await post("/downloads/ficbook/queue", body);
      if (data.queued === 0) setFlash(flash, "Nothing new to queue — already downloaded or already queued.", "ok");
      else setFlash(flash, "Queued " + data.queued + " Ficbook work" + (data.queued === 1 ? "" : "s") + (data.skipped ? " (" + data.skipped + " skipped)" : "") + ". Open Download queue to track it.", "ok");
    } catch (error) { setFlash(flash, error.message, "error"); }
    finally { button.disabled = false; }
  });
})();
