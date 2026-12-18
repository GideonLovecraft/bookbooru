(function () {
  "use strict";
  var flash = document.getElementById("ffn-flash");
  var results = document.getElementById("ffn-results");
  if (!flash || !results) return;
  var csrf = document.getElementById("ffn-page").getAttribute("data-csrf") || "";
  var state = { page: null, selected: {} };
  var authMessage = document.getElementById("ffn-auth-msg");
  var authStatus = document.getElementById("ffn-auth-status");
  var authTimer = null;

  function setFlash(text, kind) {
    flash.textContent = text || "";
    flash.className = "ffn-flash" + (kind ? " " + kind : "");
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

  function showAuth(text, kind) {
    if (!authMessage) return;
    authMessage.textContent = text || "";
    authMessage.className = "ffn-flash" + (kind ? " " + kind : "");
  }

  function pollFFNAuth() {
    fetch("/downloads/ffn/auth/window/status", { cache: "no-store" }).then(function (r) { return r.json(); }).then(function (st) {
      if (st.error) { showAuth(st.error, "error"); return; }
      if (st.connected) {
        showAuth("FFN browser session saved.", "ok");
        if (authStatus) authStatus.textContent = "Connected" + (st.session_user ? " as " + st.session_user : "") + ".";
        authTimer = setTimeout(pollFFNAuth, 2500);
        return;
      }
      if (st.running) {
        showAuth("Waiting for FanFiction.net to load in its browser window…", "");
        authTimer = setTimeout(pollFFNAuth, 1000);
      } else if (st.connected === false && st.running === false && authStatus) {
        authStatus.textContent = "Not connected. Connect FFN browser to start a session.";
      }
    }).catch(function () { authTimer = setTimeout(pollFFNAuth, 1500); });
  }

  var connect = document.getElementById("ffn-connect");
  if (connect) connect.addEventListener("click", async function () {
    connect.disabled = true;
    showAuth("Opening FFN browser window…", "");
    if (authTimer) { clearTimeout(authTimer); authTimer = null; }
    try {
      await post("/downloads/ffn/auth/window/start", new URLSearchParams());
      pollFFNAuth();
    } catch (error) {
      showAuth(error.message, "error");
      connect.disabled = false;
    }
  });
  var clear = document.getElementById("ffn-clear");
  if (clear) clear.addEventListener("click", async function () {
    try {
      await post("/downloads/ffn/auth/clear", new URLSearchParams());
      window.location.reload();
    } catch (error) {
      showAuth(error.message, "error");
    }
  });

  function bitsFor(w) {
    var bits = [];
    if (w.author) bits.push("by " + w.author);
    if (w.rating) bits.push(w.rating);
    if (w.status === "complete") bits.push("Complete");
    if (w.words) bits.push(w.words.toLocaleString() + " words");
    if (w.chapter_count) bits.push(w.chapter_count + " chapters");
    if (w.reviews) bits.push(w.reviews.toLocaleString() + " reviews");
    if (w.favs) bits.push(w.favs.toLocaleString() + " favs");
    if (w.updated) bits.push("updated " + w.updated);
    return bits.join(" · ");
  }

  function render(page) {
    state.page = page;
    state.selected = {};
    results.textContent = "";
    document.getElementById("ffn-controls").hidden = !(page && page.works && page.works.length);
    document.getElementById("ffn-prev").disabled = !page || !page.prev_url;
    document.getElementById("ffn-next").disabled = !page || !page.next_url;
    document.getElementById("ffn-count").textContent = "0 selected";
    if (!page || !page.works || !page.works.length) {
      var empty = document.createElement("p");
      empty.className = "ffn-hint";
      empty.textContent = "No FFN results found.";
      results.appendChild(empty);
      return;
    }
    page.works.forEach(function (w) {
      var row = document.createElement("div");
      row.className = "ffn-work";
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.addEventListener("change", function () {
        if (cb.checked) state.selected[String(w.id)] = w;
        else delete state.selected[String(w.id)];
        document.getElementById("ffn-count").textContent = Object.keys(state.selected).length + " selected";
      });
      var main = document.createElement("div");
      main.className = "ffn-work-main";
      var h = document.createElement("h3");
      var a = document.createElement("a");
      a.href = w.url;
      a.target = "_blank";
      a.rel = "noopener";
      a.textContent = w.title || ("FFN story " + w.id);
      h.appendChild(a);
      main.appendChild(h);
      var meta = document.createElement("div");
      meta.className = "ffn-work-meta";
      meta.textContent = bitsFor(w);
      main.appendChild(meta);
      var tags = document.createElement("div");
      tags.className = "ffn-work-tags";
      [].concat(w.fandoms || [], w.genres || [], w.characters || [], w.relationships || []).forEach(function (name) {
        var tag = document.createElement("span");
        tag.className = "ffn-tag";
        tag.textContent = name;
        tags.appendChild(tag);
      });
      main.appendChild(tags);
      row.appendChild(cb);
      row.appendChild(main);
      results.appendChild(row);
    });
  }

  async function load(url) {
    if (!url) { setFlash("Paste an FFN URL.", "error"); return; }
    var button = document.getElementById("ffn-load");
    button.disabled = true;
    setFlash("Loading FFN…", "");
    try {
      var body = new URLSearchParams();
      body.set("url", url);
      var data = await post("/downloads/ffn/search", body);
      document.getElementById("ffn-url").value = url;
      render(data.page);
      setFlash("Loaded FFN results.", "ok");
    } catch (error) {
      setFlash(error.message, "error");
    } finally {
      button.disabled = false;
    }
  }

  document.getElementById("ffn-load").addEventListener("click", function () {
    load(document.getElementById("ffn-url").value.trim());
  });
  document.getElementById("ffn-prev").addEventListener("click", function () {
    if (state.page && state.page.prev_url) load(state.page.prev_url);
  });
  document.getElementById("ffn-next").addEventListener("click", function () {
    if (state.page && state.page.next_url) load(state.page.next_url);
  });
  document.getElementById("ffn-all").addEventListener("change", function () {
    var on = this.checked;
    results.querySelectorAll("input[type=checkbox]").forEach(function (cb) {
      cb.checked = on;
      cb.dispatchEvent(new Event("change"));
    });
  });
  document.getElementById("ffn-queue").addEventListener("click", async function () {
    var works = Object.keys(state.selected).map(function (k) { return state.selected[k]; });
    if (!works.length) { setFlash("Select at least one FFN story.", "error"); return; }
    var body = new URLSearchParams();
    body.set("format", "epub");
    works.forEach(function (w) {
      body.append("id", String(w.id));
      body.append("url", w.url || "");
      body.append("title", w.title || "");
      body.append("chapters", String(w.chapter_count || ""));
    });
    var button = document.getElementById("ffn-queue");
    button.disabled = true;
    try {
      var data = await post("/downloads/ffn/queue", body);
      setFlash("Queued " + data.queued + " FFN stor" + (data.queued === 1 ? "y" : "ies") + ". Open Download queue to track it.", "ok");
    } catch (error) {
      setFlash(error.message, "error");
    } finally {
      button.disabled = false;
    }
  });
  if (window.location.hash) {
    document.getElementById("ffn-url").value = decodeURIComponent(window.location.hash.slice(1));
  }
})();
