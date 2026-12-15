(function () {
  'use strict';
  var page = document.getElementById('download-page');
  if (!page) return;
  var csrf = page.getAttribute('data-csrf') || '';
  var state = { novel: null, url: '', polling: false };

  var bookmark = $('dl-bookmarklet');
  if (bookmark) {
    var destination = JSON.stringify(location.origin + '/downloads#auth=');
    bookmark.href = "javascript:(function(){try{var a=JSON.parse(localStorage.getItem('auth')||'null');var t=a&&a.token;if(!t||!t.access_token){alert('RanobeLIB login not found. Sign in on RanobeLIB first.');return;}var p={access_token:t.access_token,refresh_token:t.refresh_token||''};location.href=" + destination + "+encodeURIComponent(btoa(JSON.stringify(p)));}catch(e){alert('Could not read RanobeLIB login: '+e);}})()";
  }

  function $(id) { return document.getElementById(id); }
  function setFlash(el, text, cls) {
    if (!el) return;
    el.textContent = text || '';
    el.className = cls || 'dl-hint';
  }
  async function post(url, params) {
    var body = new URLSearchParams();
    if (params) {
      Object.keys(params).forEach(function (k) {
        var v = params[k];
        if (Array.isArray(v)) v.forEach(function (x) { body.append(k, x); });
        else body.append(k, v);
      });
    }
    var res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded', 'X-CSRF-Token': csrf },
      body: body.toString()
    });
    var data = {};
    try { data = await res.json(); } catch (e) { data = {}; }
    if (!res.ok || !data.ok) throw new Error(data.error || ('request failed (' + res.status + ')'));
    return data;
  }

  // The RanobeLIB bookmarklet returns here with the browser's stored token
  // in the URL fragment, which never reaches the server log.
  async function consumeAuthFragment() {
    var m = location.hash.match(/^#auth=(.+)$/);
    if (!m) return;
    history.replaceState(null, '', location.pathname + location.search);
    try {
      var payload = JSON.parse(atob(decodeURIComponent(m[1])));
      var r = await post('/downloads/auth/complete', {
        value: payload.access_token || '',
        refresh: payload.refresh_token || '',
        kind: 'token'
      });
      setFlash($('dl-auth-flash'), 'Signed in as ' + r.user + '.', 'dl-ok');
      setTimeout(function () { window.location.reload(); }, 400);
    } catch (e) {
      setFlash($('dl-auth-flash'), e.message || 'Could not save the login.', 'dl-error');
    }
  }
  consumeAuthFragment();

  $('dl-auth-complete').addEventListener('click', async function () {
    var value = $('dl-auth-value').value.trim();
    if (!value) { setFlash($('dl-auth-flash'), 'Paste the callback URL or token first.', 'dl-error'); return; }
    try {
      var r = await post('/downloads/auth/complete', { value: value, kind: $('dl-auth-kind').value });
      setFlash($('dl-auth-flash'), 'Signed in as ' + r.user + '.', 'dl-ok');
      setTimeout(function () { window.location.reload(); }, 400);
    } catch (e) { setFlash($('dl-auth-flash'), e.message, 'dl-error'); }
  });
  var winMsg = $('dl-auth-window-msg');
  function pollAuthWindow() {
    fetch('/downloads/auth/window/status').then(function (r) { return r.json(); }).then(function (st) {
      if (st.error) { setFlash(winMsg, st.error, 'dl-error'); return; }
      if (st.user && !st.running) {
        setFlash(winMsg, 'Signed in as ' + st.user + '.', 'dl-ok');
        setTimeout(function () { window.location.reload(); }, 400);
        return;
      }
      if (st.running) {
        setFlash(winMsg, 'Waiting for sign-in in the small browser window…', 'dl-hint');
        setTimeout(pollAuthWindow, 1000);
      }
    }).catch(function () { setTimeout(pollAuthWindow, 1500); });
  }
  var windowLogin = $('dl-auth-window');
  if (windowLogin) {
    windowLogin.addEventListener('click', async function () {
      setFlash(winMsg, 'Opening small browser window…', 'dl-hint');
      windowLogin.disabled = true;
      try {
        await post('/downloads/auth/window/start', {});
        pollAuthWindow();
      } catch (e) {
        setFlash(winMsg, e.message, 'dl-error');
        windowLogin.disabled = false;
      }
    });
  }
  $('dl-auth-logout').addEventListener('click', async function () {
    try { await post('/downloads/auth/logout', {}); window.location.reload(); }
    catch (e) { setFlash($('dl-auth-flash'), e.message, 'dl-error'); }
  });

  function renderNovel(r) {
    state.novel = r.novel;
    state.slug = r.novel.slug;
    $('dl-novel').hidden = false;
    $('dl-title').textContent = r.novel.title;
    $('dl-author').textContent = r.novel.author ? 'by ' + r.novel.author : '';
    $('dl-source').textContent = r.novel.status || r.novel.year || '';
    $('dl-summary').textContent = r.novel.summary || '';
    var cover = $('dl-cover');
    if (r.novel.cover_url) { cover.src = r.novel.cover_url; cover.hidden = false; }
    else { cover.removeAttribute('src'); cover.hidden = true; }
    var tags = $('dl-tags');
    tags.textContent = '';
    (r.novel.tags || []).forEach(function (name) {
      var s = document.createElement('span'); s.className = 'dl-tag'; s.textContent = name; tags.appendChild(s);
    });

    var sel = $('dl-branch');
    sel.textContent = '';
    (r.branches || []).forEach(function (b) {
      var o = document.createElement('option');
      o.value = String(b.id);
      o.textContent = b.teams + ' (' + b.count + ' chapters)';
      sel.appendChild(o);
    });
    var root = $('dl-chapters');
    root.textContent = '';
    var groups = {}, order = [];
    (r.chapters || []).forEach(function (ch) {
      var vol = ch.volume || '1';
      if (!groups[vol]) { groups[vol] = []; order.push(vol); }
      groups[vol].push(ch);
    });
    order.forEach(function (vol) {
      var details = document.createElement('details');
      details.className = 'dl-volume';
      details.open = order.length <= 3;
      var summary = document.createElement('summary');
      var volBox = document.createElement('input');
      volBox.type = 'checkbox'; volBox.checked = true; volBox.className = 'dl-vol-check';
      volBox.addEventListener('click', function (e) { e.stopPropagation(); });
      volBox.addEventListener('change', function () {
        details.querySelectorAll('.dl-chapter input').forEach(function (c) { c.checked = volBox.checked; });
        updateCount();
      });
      summary.appendChild(volBox);
      summary.appendChild(document.createTextNode(' Volume ' + vol + ' (' + groups[vol].length + ')'));
      details.appendChild(summary);
      groups[vol].forEach(function (ch) {
        var row = document.createElement('label');
        row.className = 'dl-chapter';
        var cb = document.createElement('input');
        cb.type = 'checkbox'; cb.checked = true;
        cb.dataset.key = vol + '|' + ch.number;
        cb.addEventListener('change', updateCount);
        var name = document.createElement('span');
        name.textContent = ch.number + ' · ' + (ch.name || '');
        row.appendChild(cb); row.appendChild(name);
        details.appendChild(row);
      });
      root.appendChild(details);
    });
    $('dl-selected-count').textContent = (r.chapters || []).length + ' chapters selected';
    $('dl-select-all').checked = true;
  }

  function updateCount() {
    var n = document.querySelectorAll('#dl-chapters input[data-key]:checked').length;
    $('dl-selected-count').textContent = n + ' chapters selected';
    document.querySelectorAll('.dl-vol-check').forEach(function (v) {
      var box = v.closest('details');
      var kids = box.querySelectorAll('input[data-key]');
      var on = box.querySelectorAll('input[data-key]:checked').length;
      v.checked = on === kids.length;
      v.indeterminate = on > 0 && on < kids.length;
    });
  }
  $('dl-select-all').addEventListener('change', function () {
    var all = this.checked;
    document.querySelectorAll('#dl-chapters input[data-key]').forEach(function (c) { c.checked = all; });
    document.querySelectorAll('.dl-vol-check').forEach(function (c) { c.checked = all; c.indeterminate = false; });
    updateCount();
  });

  $('dl-load').addEventListener('click', async function () {
    var url = $('dl-url').value.trim();
    if (!url) { setFlash($('dl-flash'), 'Paste a RanobeLIB book URL.', 'dl-error'); return; }
    setFlash($('dl-flash'), 'Loading novel…', 'dl-hint');
    $('dl-load').disabled = true;
    try {
      var r = await post('/downloads/novel', { url: url });
      state.url = url;
      renderNovel(r);
      setFlash($('dl-flash'), 'Novel loaded.', 'dl-ok');
    } catch (e) { setFlash($('dl-flash'), e.message, 'dl-error'); }
    finally { $('dl-load').disabled = false; }
  });

  $('dl-start').addEventListener('click', async function () {
    if (!state.slug) return;
    var selected = Array.prototype.map.call(
      document.querySelectorAll('#dl-chapters input[data-key]:checked'), function (c) { return c.dataset.key; });
    if (!selected.length) { setFlash($('dl-flash'), 'Select at least one chapter.', 'dl-error'); return; }
    var params = { url: state.slug, branch_id: $('dl-branch').value || '0', chapters: selected };
    $('dl-start').disabled = true;
    try {
      await post('/downloads/start', params);
      $('dl-job').hidden = false;
      $('dl-job-error').textContent = '';
      $('dl-job-summary').textContent = '';
      startPolling();
    } catch (e) {
      $('dl-start').disabled = false;
      setFlash($('dl-flash'), e.message, 'dl-error');
    }
  });
  $('dl-cancel').addEventListener('click', async function () {
    try { await post('/downloads/cancel', {}); } catch (e) {}
  });

  function applyStatus(st) {
    if (!st || !st.running && !st.summary && !st.error && !st.message) return;
    $('dl-job').hidden = false;
    $('dl-job-msg').textContent = st.message || '';
    $('dl-job-summary').textContent = st.summary || '';
    $('dl-job-error').textContent = st.error || '';
    var pct = st.total > 0 ? Math.min(100, Math.round(st.processed * 100 / st.total)) : 0;
    $('dl-job-bar').style.width = pct + '%';
  }
  async function pollOnce() {
    var res = await fetch('/downloads/status');
    var st = await res.json();
    applyStatus(st);
    if (st && st.running) {
      setTimeout(poll, 900);
      return;
    }
    state.polling = false;
    $('dl-start').disabled = false;
    $('dl-cancel').disabled = !(st && st.running);
  }
  function poll() { pollOnce().catch(function () { state.polling = false; setTimeout(poll, 2000); }); }
  function startPolling() { state.polling = true; $('dl-cancel').disabled = false; poll(); }

  poll();
})();
