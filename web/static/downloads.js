(function () {
  'use strict';
  var page = document.getElementById('download-page');
  if (!page) return;
  var jobPage = !!document.getElementById('dl-job');
  var csrf = page.getAttribute('data-csrf') || '';
  var state = {
    novel: null, url: '', slug: '', payload: null, polling: false,
    ao3: { page: null, pages: [], rootURL: '', url: '', selected: {}, format: 'auto', waitTimer: null, progressRetry: null, job: null, jobTimer: null, jobContext: null }
  };
  var STORAGE = 'bookbooru.downloads.v1';
  var AO3_STORAGE = 'bookbooru.ao3.v1';

  function $(id) { return document.getElementById(id); }
  function setFlash(el, text, cls) {
    if (el) {
      el.textContent = '';
      el.className = 'dl-hint';
    }
    if (!text) return;
    if (window.showActionFlash) {
      var kind = cls === 'dl-error' ? 'err' : cls === 'dl-ok' ? 'ok' : 'ok';
      var html = window.escapeHTML ? escapeHTML(text) : text;
      window.showActionFlash(html, kind);
      return;
    }
    if (!el) return;
    el.className = cls || 'dl-hint';
    el.textContent = text;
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
    if (!res.ok || !data.ok) {
      var err = new Error(data.error || ('request failed (' + res.status + ')'));
      err.retryAfter = Number(data.retry_after) || 0;
      throw err;
    }
    return data;
  }

  function ao3Save() {
    var base = {
      page: state.ao3.page, url: state.ao3.url, rootURL: state.ao3.rootURL,
      selected: state.ao3.selected, format: $('ao3-format').value || 'auto'
    };
    try {
      localStorage.setItem(AO3_STORAGE, JSON.stringify(Object.assign({ pages: state.ao3.pages }, base)));
    } catch (e) {
      try {
        localStorage.setItem(AO3_STORAGE, JSON.stringify(base));
      } catch (fallback) { /* selection just won't survive reload */ }
    }
  }

  function ao3UpdateCount() {
    var selected = Object.keys(state.ao3.selected).length;
    $('ao3-count').textContent = selected + ' selected (across loaded pages)';
    var cards = Array.prototype.slice.call(document.querySelectorAll('#ao3-results input[data-ao3-id]'));
    $('ao3-all').checked = cards.length > 0 && cards.every(function (c) { return c.checked; });
  }

  function ao3RememberPage(page) {
    if (!page) return;
    var pages = state.ao3.pages;
    for (var i = 0; i < pages.length; i++) {
      if ((page.page && String(pages[i].page) === String(page.page)) ||
          (!page.page && page.url && pages[i].url === page.url)) {
        pages[i] = page;
        return;
      }
    }
    pages.push(page);
    pages.sort(function (a, b) { return (Number(a.page) || 0) - (Number(b.page) || 0); });
  }

  function ao3HasPage(page) {
    if (!page) return true;
    return !!(ao3FindLoadedURL(page.url) || (page.page && ao3FindPage(page.page)));
  }

  function ao3MergePages(pages) {
    (pages || []).forEach(function (page) { if (page) ao3RememberPage(page); });
    ao3RenderPagesBar();
    ao3Save();
  }

  function ao3FindLoadedURL(url) {
    if (!url) return null;
    for (var i = 0; i < state.ao3.pages.length; i++) {
      if (state.ao3.pages[i].url === url) return state.ao3.pages[i];
    }
    return null;
  }

  function ao3LoadedWorkCount() {
    var seen = {}, count = 0;
    state.ao3.pages.forEach(function (p) {
      (p.works || []).forEach(function (w) {
        var key = String(w.id);
        if (!seen[key]) { seen[key] = true; count++; }
      });
    });
    return count;
  }

  function ao3UpdateSummary() {
    var page = state.ao3.page;
    if (!page) return;
    var totalPages = ao3TotalPages(page);
    var text = 'Found ' + page.total + ' work' + (page.total === 1 ? '' : 's') +
      (totalPages > 1 ? ' · ' + totalPages + ' pages' : '') +
      ' · page ' + page.page + ' of ' + totalPages;
    if (page.works && page.works.length) text += ' · showing ' + page.works.length;
    text += ' · ' + state.ao3.pages.length + ' of ' + totalPages + ' pages loaded (' + ao3LoadedWorkCount() + ' works)';
    $('ao3-summary').textContent = text;
  }

  function ao3TotalPages(page) {
    var p = Number(page && page.page) || 1;
    var total = Number(page && page.total) || 0;
    var pages = total > 0 ? Math.ceil(total / 20) : 0;
    if (page && page.next_url && pages <= p) pages = p + 1;
    if (pages < p) pages = p;
    if (pages < state.ao3.pages.length) pages = state.ao3.pages.length;
    return Math.max(1, pages);
  }

  function ao3PageURL(n) {
    var raw = state.ao3.rootURL || (state.ao3.page && state.ao3.page.url) || state.ao3.url;
    if (!raw) return '';
    try {
      var u = new URL(raw, window.location.origin);
      if (u.protocol !== 'http:' && u.protocol !== 'https:') return '';
      u.searchParams.set('page', String(n));
      return u.toString();
    } catch (e) {
      return '';
    }
  }

  function ao3SetProgress(text, kind, pct, retry, running) {
    var box = $('ao3-progress');
    if (!box) return;
    if (!text) {
      box.hidden = true;
      state.ao3.progressRetry = null;
      var hiddenCancel = $('ao3-progress-cancel');
      if (hiddenCancel) { hiddenCancel.hidden = true; hiddenCancel.disabled = false; hiddenCancel.textContent = 'Cancel'; }
      return;
    }
    box.hidden = false;
    var textEl = $('ao3-progress-text');
    if (textEl) {
      textEl.textContent = text;
      textEl.className = 'dl-hint' + (kind === 'error' ? ' dl-error' : kind === 'ok' ? ' dl-ok' : '');
    }
    var bar = $('ao3-progress-bar');
    if (bar) bar.style.width = (pct == null ? 0 : Math.max(0, Math.min(100, Number(pct) || 0))) + '%';
    var progress = box.querySelector('.dl-progress');
    if (progress) progress.hidden = pct == null;
    state.ao3.progressRetry = typeof retry === 'function' ? retry : null;
    var retryButton = $('ao3-progress-retry');
    if (retryButton) retryButton.hidden = !state.ao3.progressRetry;
    var cancelButton = $('ao3-progress-cancel');
    if (cancelButton) {
      cancelButton.hidden = !running;
      if (!running) { cancelButton.disabled = false; cancelButton.textContent = 'Cancel'; }
    }
  }

  function ao3FindPage(n) {
    for (var i = 0; i < state.ao3.pages.length; i++) {
      if (String(state.ao3.pages[i].page) === String(n)) return state.ao3.pages[i];
    }
    return null;
  }

  function ao3StopJobTimer() {
    if (state.ao3.jobTimer) {
      clearTimeout(state.ao3.jobTimer);
      state.ao3.jobTimer = null;
    }
  }

  function ao3RenderJob(job) {
    if (!job) return;
    var total = Number(job.total_pages) || 0;
    var current = Number(job.current_page) || 0;
    var loaded = Number(job.pages_loaded) || 0;
    var text;
    if (job.phase === 'cancelling') {
      ao3SetProgress('Cancelling AO3 page load…', '', 0, null, true);
      var cancelNow = $('ao3-progress-cancel');
      if (cancelNow) { cancelNow.disabled = true; cancelNow.textContent = 'Cancelling…'; }
      return;
    }
    if (job.mode === 'all') {
      var shown = current > 0 ? current : loaded + 1;
      text = 'Loading page ' + shown + (total > 0 ? ' of ' + total : '') + '…';
    } else {
      text = current > 0 ? 'Loading page ' + current + (total > 0 ? ' of ' + total : '') + '…' : 'Loading AO3…';
    }
    if (job.message) text += ' ' + job.message;
    var pct = job.mode === 'all' && total > 0 ? Math.round(100 * Math.min(loaded, total) / total) : 0;
    ao3SetProgress(text, '', pct, null, true);
    var cancel = $('ao3-progress-cancel');
    if (cancel) { cancel.disabled = false; cancel.textContent = 'Cancel'; }
  }

  async function ao3PollJob(id) {
    if (!state.ao3.job || state.ao3.job.id !== id) return;
    var data;
    try {
      var response = await fetch('/downloads/ao3/pages/status', { cache: 'no-store' });
      data = await response.json();
      if (!response.ok || !data.ok) throw new Error(data.error || 'Could not read AO3 page status.');
    } catch (e) {
      if (!state.ao3.job || state.ao3.job.id !== id) return;
      setFlash($('ao3-flash'), 'Lost contact with the AO3 page request status; it keeps running on the server. Retrying status…', 'dl-hint');
      ao3SetProgress('AO3 page request is still running on the server; retrying status…', '', null, null, true);
      state.ao3.jobTimer = setTimeout(function () { ao3PollJob(id); }, 1500);
      return;
    }
    if (!state.ao3.job || state.ao3.job.id !== id) return;
    var job = data.job;
    if (!job) {
      ao3StopJobTimer();
      state.ao3.job = null;
      ao3SetProgress('');
      return;
    }
    if (job.id !== id) {
      ao3AdoptJob(job);
      return;
    }
    state.ao3.job = job;
    if (job.running) {
      ao3RenderJob(job);
      state.ao3.jobTimer = setTimeout(function () { ao3PollJob(id); }, 600);
    } else {
      ao3FinishJob(job);
    }
  }

  async function ao3FetchJobResult(job) {
    for (var attempt = 0; attempt < 4; attempt++) {
      try {
        var response = await fetch('/downloads/ao3/pages/result', { cache: 'no-store' });
        var data = await response.json();
        if (data.ok && data.job && data.job.id === job.id) return data;
        if (data.ok && !data.job) return { ok: true, job: null, pages: [] };
      } catch (e) { /* retry the local result read */ }
      await new Promise(function (resolve) { setTimeout(resolve, 500); });
    }
    return { ok: false, job: job, pages: [] };
  }

  async function ao3FinishJob(job) {
    ao3StopJobTimer();
    var context = state.ao3.jobContext || null;
    state.ao3.jobContext = null;
    state.ao3.job = job;
    var result = await ao3FetchJobResult(job);
    var pages = result.pages || [];
    if (!result.ok || (Number(job.pages_loaded) > 0 && !pages.length)) {
      ao3WaitStop();
      ao3SetProgress('Could not read the finished AO3 page result from the server. Retry to load it again.', 'error', null, function () {
        ao3StartJob({
          url: job.url, mode: job.mode, page: job.current_page || '',
          total_pages: job.total_pages || '', include_series: job.include_series ? '1' : ''
        }).catch(function (error) { setFlash($('ao3-flash'), error.message, 'dl-error'); });
      });
      setFlash($('ao3-flash'), 'Could not read the finished AO3 page result.', 'dl-error');
      return;
    }
    var missing = pages.some(function (page) { return !ao3HasPage(page); });
    if (pages.length) ao3MergePages(pages);
    var page = job.mode === 'page' && pages.length ? pages[0] : null;
    if (page && (missing || !state.ao3.page ||
        (state.ao3.page && String(state.ao3.page.page) === String(page.page)))) {
      if (context && context.resetSelection) state.ao3.rootURL = page.url || job.url;
      if (!state.ao3.rootURL) state.ao3.rootURL = page.url || job.url;
      ao3Render(page);
    } else if (job.mode === 'all' && !state.ao3.page && pages.length) {
      ao3Render(pages[0]);
    }
    if (context && context.initial && state.ao3.page) {
      $('ao3-url').value = context.url || job.url;
    }
    ao3RenderPagesBar();
    ao3Save();
    ao3WaitStop();
    if (job.phase === 'done' && !context && !missing) {
      ao3SetProgress('');
      state.ao3.job = null;
      return;
    }
    if (job.phase === 'done') {
      if (job.mode === 'all') {
        var allTotal = job.total_pages || (state.ao3.page ? ao3TotalPages(state.ao3.page) : state.ao3.pages.length);
        ao3SetProgress('Loaded ' + state.ao3.pages.length + ' of ' + allTotal + ' pages (' + ao3LoadedWorkCount() + ' works).', 'ok', 100);
        setFlash($('ao3-flash'), 'Loaded ' + state.ao3.pages.length + ' AO3 page' +
          (state.ao3.pages.length === 1 ? '' : 's') + ' (' + ao3LoadedWorkCount() +
          ' works). Click a page button to inspect it. Nothing was queued.', 'dl-ok');
      } else if (page) {
        var totalPages = ao3TotalPages(page);
        var pct = totalPages > 0 ? Math.round(100 * Math.min(state.ao3.pages.length, totalPages) / totalPages) : 100;
        ao3SetProgress('Loaded page ' + page.page + ' of ' + totalPages + ' — showing ' + (page.works || []).length + ' works.', 'ok', pct);
        setFlash($('ao3-flash'), 'Loaded ' + (page.works || []).length + ' AO3 works.', 'dl-ok');
      } else {
        ao3SetProgress('AO3 page loaded.', 'ok', 100);
      }
    } else if (job.phase === 'cancelled') {
      ao3SetProgress('AO3 page load cancelled. Loaded pages are kept.', 'ok', null);
      setFlash($('ao3-flash'), 'AO3 page load cancelled.', 'dl-ok');
    } else if (job.phase === 'failed') {
      ao3SetProgress('Could not load AO3: ' + (job.error || 'unknown error'), 'error', null, function () {
        ao3StartJob({
          url: job.url, mode: job.mode, page: job.current_page || '',
          total_pages: job.total_pages || '', include_series: job.include_series ? '1' : ''
        }).catch(function (error) { setFlash($('ao3-flash'), error.message, 'dl-error'); });
      });
      setFlash($('ao3-flash'), job.error || 'Could not load AO3.', 'dl-error');
    } else {
      ao3SetProgress('AO3 page loaded.', 'ok', 100);
    }
    state.ao3.job = null;
    ao3Save();
  }

  function ao3AdoptJob(job) {
    if (!job) return;
    ao3StopJobTimer();
    state.ao3.job = job;
    if (job.running) {
      ao3WaitStart();
      ao3RenderJob(job);
      state.ao3.jobTimer = setTimeout(function () { ao3PollJob(job.id); }, 350);
    } else {
      ao3FinishJob(job);
    }
  }

  async function ao3StartJob(params) {
    var data = await post('/downloads/ao3/pages/start', params);
    if (!data.job) throw new Error('No AO3 page request was started.');
    if (data.existing) {
      if (data.job.url !== params.url || data.job.mode !== (params.mode || 'page')) {
        state.ao3.jobContext = null;
      }
      setFlash($('ao3-flash'), 'AO3 is already loading a page. Showing that request; cancel it to start another.', 'dl-hint');
    }
    ao3AdoptJob(data.job);
    return data.job;
  }

  async function ao3OpenPage(n, button) {
    var loaded = ao3FindPage(n);
    if (loaded) { ao3ShowPage(loaded); return; }
    var url = ao3PageURL(n);
    if (!url) { ao3SetProgress('Could not build the URL for page ' + n + '.', 'error'); return; }
    if (state.ao3.job && state.ao3.job.running) {
      setFlash($('ao3-flash'), 'AO3 is already loading a page. Cancel it before loading another page.', 'dl-hint');
      ao3AdoptJob(state.ao3.job);
      return;
    }
    var total = ao3TotalPages(state.ao3.page);
    state.ao3.jobContext = { initial: false, resetSelection: false, url: url };
    ao3SetProgress('Loading page ' + n + ' of ' + total + '…', '', 0, null, true);
    ao3WaitStart();
    try {
      await ao3StartJob({ url: url, mode: 'page', page: n, total_pages: total, include_series: '' });
    } catch (e) {
      state.ao3.jobContext = null;
      ao3WaitStop();
      ao3SetProgress('Could not start loading page ' + n + ': ' + e.message, 'error', null, function () { ao3OpenPage(n); });
    }
  }

  function ao3RenderPagesBar() {
    var bar = $('ao3-pages');
    if (!bar) return;
    bar.textContent = '';
    if (!state.ao3.pages.length) {
      bar.hidden = true;
      ao3UpdateSummary();
      return;
    }
    bar.hidden = false;
    var totalPages = ao3TotalPages(state.ao3.page);
    for (var n = 1; n <= totalPages; n++) {
      var loaded = ao3FindPage(n);
      var button = document.createElement('button');
      button.type = 'button';
      var current = state.ao3.page && String(state.ao3.page.page) === String(n);
      button.className = 'ao3-page-btn' + (current ? ' active' : '') + (loaded ? '' : ' unloaded');
      if (current) button.setAttribute('aria-current', 'page');
      button.textContent = 'Page ' + n + (loaded && loaded.works && loaded.works.length ? ' · ' + loaded.works.length : '');
      button.title = loaded ? 'Show this loaded result page' + (loaded.url ? ' — ' + loaded.url : '') : 'Load page ' + n;
      (function (pageNumber, pageButton) {
        pageButton.addEventListener('click', function () {
          if (ao3FindPage(pageNumber)) ao3ShowPage(ao3FindPage(pageNumber));
          else ao3OpenPage(pageNumber, pageButton);
        });
      })(n, button);
      bar.appendChild(button);
    }
    ao3UpdateSummary();
  }

  function ao3ShowPage(page) {
    if (!page) return;
    if (state.ao3.page && String(state.ao3.page.page) === String(page.page)) return;
    ao3Render(page);
  }

  function ao3Navigate(url) {
    if (!url) return;
    var cached = ao3FindLoadedURL(url);
    if (cached) ao3Render(cached);
    else ao3Load(url, false);
  }

  function ao3WaitStop() {
    if (state.ao3.waitTimer) {
      clearInterval(state.ao3.waitTimer);
      state.ao3.waitTimer = null;
    }
    var el = $('ao3-wait');
    if (el) el.textContent = '';
  }

  function ao3WaitPoll() {
    fetch('/downloads/ao3/tags/status', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (st) {
      var el = $('ao3-wait');
      if (!el || !state.ao3.waitTimer) return;
      if (!st.wait_until) {
        el.textContent = '';
        return;
      }
      var wait = Math.max(0, Math.ceil((st.wait_until - Date.now()) / 1000));
      el.textContent = wait > 0
        ? 'Waiting ' + wait + 's — ' + (st.wait_reason || 'AO3 request spacing')
        : '';
    }).catch(function () {});
  }

  function ao3WaitStart() {
    if (!state.ao3.waitTimer) state.ao3.waitTimer = setInterval(ao3WaitPoll, 500);
    ao3WaitPoll();
  }

  function ao3Render(page) {
    ao3RememberPage(page);
    state.ao3.page = page;
    state.ao3.url = page.url || state.ao3.url;
    if (!state.ao3.rootURL && page.url) state.ao3.rootURL = page.url;
    $('ao3-controls').hidden = false;
    ao3RenderPagesBar();
    $('ao3-prev').disabled = !page.prev_url;
    $('ao3-next').disabled = !page.next_url;
    var root = $('ao3-results');
    root.textContent = '';
    if (!page.works || !page.works.length) {
      var empty = document.createElement('div');
      empty.className = 'dl-hint';
      empty.textContent = 'No works found for this AO3 URL.';
      root.appendChild(empty);
      ao3UpdateCount();
      ao3Save();
      return;
    }
    page.works.forEach(function (w) {
      var row = document.createElement('div');
      row.className = 'ao3-work';
      var cb = document.createElement('input');
      cb.type = 'checkbox';
      cb.dataset.ao3Id = String(w.id);
      cb.checked = !!state.ao3.selected[String(w.id)];
      cb.addEventListener('change', function () {
        if (cb.checked) state.ao3.selected[String(w.id)] = { id: w.id, url: w.url, title: w.title, chapters: w.chapters || '' };
        else delete state.ao3.selected[String(w.id)];
        ao3UpdateCount();
        ao3Save();
      });
      var main = document.createElement('div');
      main.className = 'ao3-work-main';
      var heading = document.createElement('h3');
      var link = document.createElement('a');
      link.href = w.url;
      link.target = '_blank';
      link.rel = 'noopener';
      link.textContent = w.title;
      heading.appendChild(link);
      main.appendChild(heading);
      var meta = document.createElement('div');
      meta.className = 'ao3-work-meta';
      var bits = [];
      if (w.authors && w.authors.length) bits.push('by ' + w.authors.join(', '));
      if (w.rating) bits.push(w.rating);
      bits.push(w.complete ? 'Complete' : 'In progress');
      if (w.words) bits.push(w.words.toLocaleString() + ' words');
      if (w.chapters) bits.push(w.chapters + ' chapters');
      if (w.comments) bits.push(w.comments.toLocaleString() + ' comments');
      if (w.kudos) bits.push(w.kudos.toLocaleString() + ' kudos');
      if (w.bookmarks) bits.push(w.bookmarks.toLocaleString() + ' bookmarks');
      if (w.hits) bits.push(w.hits.toLocaleString() + ' hits');
      if (w.series && w.series.length) bits.push('series: ' + w.series.map(function (s) { return s.title; }).join(', '));
      if (w.updated) bits.push(w.updated);
      meta.textContent = bits.join(' · ');
      main.appendChild(meta);
      var tags = document.createElement('div');
      tags.className = 'ao3-work-tags';
      var seen = {};
      var all = [].concat(w.fandoms || [], w.warnings || [], w.categories || [],
        w.relationships || [], w.characters || [], w.tags || []);
      all.forEach(function (name) {
        var key = String(name).toLowerCase();
        if (!name || seen[key]) return;
        seen[key] = true;
        var s = document.createElement('span');
        s.className = 'ao3-work-tag';
        s.textContent = name;
        tags.appendChild(s);
      });
      main.appendChild(tags);
      if (w.summary) {
        var summary = document.createElement('div');
        summary.className = 'ao3-work-summary';
        summary.textContent = w.summary;
        main.appendChild(summary);
      }
      row.appendChild(cb);
      row.appendChild(main);
      root.appendChild(row);
    });
    ao3UpdateCount();
    ao3Save();
  }

  async function ao3Load(url, resetSelection) {
    if (!url) { setFlash($('ao3-flash'), 'Paste an AO3 URL.', 'dl-error'); return; }
    if (state.ao3.job && state.ao3.job.running) {
      setFlash($('ao3-flash'), 'AO3 is already loading a page. Cancel it before starting another load.', 'dl-hint');
      ao3AdoptJob(state.ao3.job);
      return;
    }
    if (resetSelection) {
      state.ao3.selected = {};
      state.ao3.page = null;
      state.ao3.pages = [];
      state.ao3.rootURL = '';
      state.ao3.url = url;
      if ($('ao3-pages')) {
        $('ao3-pages').textContent = '';
        $('ao3-pages').hidden = true;
      }
      if ($('ao3-summary')) $('ao3-summary').textContent = '';
      if ($('ao3-results')) $('ao3-results').textContent = '';
      if ($('ao3-controls')) $('ao3-controls').hidden = true;
      ao3SetProgress('');
      ao3Save();
    }
    state.ao3.jobContext = { initial: true, resetSelection: !!resetSelection, url: url };
    setFlash($('ao3-flash'), 'Loading AO3…', 'dl-hint');
    ao3SetProgress('Loading AO3…', '', null, null, true);
    $('ao3-load').disabled = true;
    ao3WaitStart();
    try {
      await ao3StartJob({
        url: url,
        mode: 'page',
        include_series: $('ao3-include-series') && $('ao3-include-series').checked ? '1' : ''
      });
      if (resetSelection) $('ao3-url').value = url;
    } catch (e) {
      state.ao3.jobContext = null;
      setFlash($('ao3-flash'), e.message, 'dl-error');
      ao3SetProgress('Could not start the AO3 load: ' + e.message, 'error', null, function () {
        ao3Load(url, resetSelection);
      });
      ao3WaitStop();
    } finally {
      $('ao3-load').disabled = false;
    }
  }

  var ao3ProgressRetry = $('ao3-progress-retry');
  if (ao3ProgressRetry) {
    ao3ProgressRetry.addEventListener('click', function () {
      var retry = state.ao3.progressRetry;
      if (!retry) return;
      ao3ProgressRetry.disabled = true;
      ao3SetProgress('Retrying…', '', null);
      try { retry(); } finally {
        setTimeout(function () { ao3ProgressRetry.disabled = false; }, 400);
      }
    });
  }
  var ao3ProgressCancel = $('ao3-progress-cancel');
  if (ao3ProgressCancel) {
    ao3ProgressCancel.addEventListener('click', async function () {
      ao3ProgressCancel.disabled = true;
      ao3ProgressCancel.textContent = 'Cancelling…';
      try {
        var r = await post('/downloads/ao3/pages/cancel', {});
        if (r.job) {
          state.ao3.job = r.job;
          ao3RenderJob(r.job);
        } else {
          ao3ProgressCancel.disabled = false;
          ao3ProgressCancel.textContent = 'Cancel';
        }
      } catch (e) {
        ao3ProgressCancel.disabled = false;
        ao3ProgressCancel.textContent = 'Cancel';
        setFlash($('ao3-flash'), e.message, 'dl-error');
      }
    });
  }

  if ($('ao3-load')) {
  $('ao3-load').addEventListener('click', function () {
    ao3Load($('ao3-url').value.trim(), true);
  });
  $('ao3-queue-all-url').addEventListener('click', async function () {
    var url = $('ao3-url').value.trim();
    if (!url) { setFlash($('ao3-flash'), 'Paste an AO3 URL.', 'dl-error'); return; }
    var params = { source: 'ao3', url: url, format: $('ao3-format').value || 'auto' };
    Object.assign(params, window.downloadScopeFields ? window.downloadScopeFields() : {});
    if ($('ao3-include-series') && $('ao3-include-series').checked) params.include_series = '1';
    this.disabled = true;
    try {
      await post('/downloads/queue-all', params);
      setFlash($('ao3-flash'), 'Downloading every AO3 result page in the background. Works will appear in Download → Queue.', 'dl-ok');
      ao3SetProgress('Background scan started for the whole AO3 URL. Watch Background scans for live pages and queued works.', 'ok');
    } catch (e) {
      setFlash($('ao3-flash'), e.message, 'dl-error');
      ao3SetProgress(e.message, 'error');
    }
    finally { this.disabled = false; }
  });
  $('ao3-prev').addEventListener('click', function () {
    if (state.ao3.page && state.ao3.page.prev_url) ao3Navigate(state.ao3.page.prev_url);
  });
  $('ao3-next').addEventListener('click', function () {
    if (state.ao3.page && state.ao3.page.next_url) ao3Navigate(state.ao3.page.next_url);
  });
  $('ao3-format').addEventListener('change', ao3Save);
  $('ao3-all').addEventListener('change', function () {
    var all = this.checked;
    document.querySelectorAll('#ao3-results input[data-ao3-id]').forEach(function (cb) {
      cb.checked = all;
      cb.dispatchEvent(new Event('change'));
    });
  });
  $('ao3-queue').addEventListener('click', async function () {
    var works = Object.keys(state.ao3.selected).map(function (k) { return state.ao3.selected[k]; });
    if (!works.length) { setFlash($('ao3-flash'), 'Select at least one AO3 work.', 'dl-error'); return; }
    var params = { format: $('ao3-format').value, id: [], url: [], title: [], chapters: [],
      batch_url: state.ao3.rootURL || state.ao3.url || '' };
    Object.assign(params, window.downloadScopeFields ? window.downloadScopeFields() : {});
    works.forEach(function (w) {
      params.id.push(String(w.id));
      params.url.push(w.url || '');
      params.title.push(w.title || '');
      params.chapters.push(w.chapters || '');
    });
    $('ao3-queue').disabled = true;
    try {
      var r = await post('/downloads/ao3/queue', params);
      setFlash($('ao3-flash'), 'Queued ' + r.queued + ' AO3 work' + (r.queued === 1 ? '' : 's') +
        (r.skipped ? '; skipped ' + r.skipped + ' already present/queued' : '') +
        '. Use Download → Queue to see failures and retry them.', 'dl-ok');
      ao3SetProgress('Queued ' + r.queued + ' AO3 work' + (r.queued === 1 ? '' : 's') +
        (r.skipped ? '; skipped ' + r.skipped + ' already present/queued' : '') + '.', 'ok', 100);
      startPolling();
    } catch (e) {
      setFlash($('ao3-flash'), e.message, 'dl-error');
      ao3SetProgress('Could not queue the selected AO3 works: ' + e.message, 'error', null, function () {
        $('ao3-queue').click();
      });
    } finally {
      $('ao3-queue').disabled = false;
    }
  });
  async function ao3QueueAllPages() {
    if (!state.ao3.page) { setFlash($('ao3-flash'), 'Load an AO3 page first.', 'dl-error'); return; }
    var button = $('ao3-queue-all');
    button.disabled = true;
    var url = state.ao3.rootURL || state.ao3.page.url || state.ao3.url;
    try {
      var params = { source: 'ao3', url: url, format: $('ao3-format').value || 'auto' };
      Object.assign(params, window.downloadScopeFields ? window.downloadScopeFields() : {});
      if ($('ao3-include-series') && $('ao3-include-series').checked) params.include_series = '1';
      await post('/downloads/queue-all', params);
      setFlash($('ao3-flash'), 'Background scan started for every AO3 result page. Watch Background scans for live pages and queued works.', 'dl-ok');
      ao3SetProgress('Background scan started for every AO3 result page. Watch Background scans for live pages and queued works.', 'ok');
    } catch (e) {
      setFlash($('ao3-flash'), e.message, 'dl-error');
      ao3SetProgress('Could not start the AO3 background scan: ' + e.message, 'error', null, function () {
        ao3QueueAllPages();
      });
    } finally {
      button.disabled = false;
    }
  }
  if ($('ao3-queue-all')) {
    $('ao3-queue-all').addEventListener('click', function () {
      if (!state.ao3.page) { setFlash($('ao3-flash'), 'Load an AO3 page first.', 'dl-error'); return; }
      showConfirm('Queue every result in this AO3 search (' + state.ao3.page.total +
        ' works)? This starts a background scan that loads every result page and queues all works.', ao3QueueAllPages);
    });
  }
  async function ao3LoadAllPages() {
    if (!state.ao3.page) { setFlash($('ao3-flash'), 'Load an AO3 page first.', 'dl-error'); return; }
    if (state.ao3.job && state.ao3.job.running) {
      setFlash($('ao3-flash'), 'AO3 is already loading a page. Cancel it before loading all pages.', 'dl-hint');
      ao3AdoptJob(state.ao3.job);
      return;
    }
    var url = state.ao3.rootURL || state.ao3.page.url || state.ao3.url;
    var total = ao3TotalPages(state.ao3.page);
    state.ao3.jobContext = { initial: false, resetSelection: false, url: url, all: true };
    ao3SetProgress('Loading AO3 pages… 0 of ' + total, '', 0, null, true);
    ao3WaitStart();
    try {
      await ao3StartJob({ url: url, mode: 'all', page: 1, total_pages: total, include_series: '' });
    } catch (e) {
      state.ao3.jobContext = null;
      ao3WaitStop();
      ao3SetProgress('Could not start loading AO3 pages: ' + e.message, 'error', null, function () { ao3LoadAllPages(); });
      setFlash($('ao3-flash'), e.message, 'dl-error');
    }
  }
  if ($('ao3-load-all')) {
    $('ao3-load-all').addEventListener('click', function () {
      if (!state.ao3.page) { setFlash($('ao3-flash'), 'Load an AO3 page first.', 'dl-error'); return; }
      showConfirm('Load every AO3 search page? This makes one AO3 request per page and does not queue any downloads.', ao3LoadAllPages);
    });
  }
  var ao3AuthMsg = $('ao3-auth-window-msg');
  function setAO3AuthBusy(busy) {
    ['ao3-auth-window', 'ao3-auth-login'].forEach(function (id) {
      var b = $(id);
      if (b) b.disabled = busy;
    });
  }
  function pollAO3Auth() {
    fetch('/downloads/ao3/auth/window/status').then(function (r) { return r.json(); }).then(function (st) {
      if (st.error) {
        if (st.connected && /browser window closed/i.test(st.error)) {
          setFlash(ao3AuthMsg, 'AO3 browser window closed; your saved session is still active.', 'dl-hint');
          setAO3AuthBusy(false);
          return;
        }
        setFlash(ao3AuthMsg, st.error, 'dl-error');
        setAO3AuthBusy(false);
        return;
      }
      if (st.connected && !st.running) {
        setFlash(ao3AuthMsg, st.session_user ? ('Connected as ' + st.session_user + '.') : 'AO3 browser session saved.', 'dl-ok');
        setTimeout(function () { window.location.reload(); }, 400);
        return;
      }
      if (st.running) {
        setFlash(ao3AuthMsg, 'Waiting for AO3 to load in the small browser window…', 'dl-hint');
        setTimeout(pollAO3Auth, 1000);
      }
    }).catch(function () { setTimeout(pollAO3Auth, 1500); });
  }
  async function startAO3Auth(mode) {
    setFlash(ao3AuthMsg, mode === 'login' ? 'Opening AO3 sign-in window…' : 'Opening AO3 browser window…', 'dl-hint');
    setAO3AuthBusy(true);
    try {
      await post('/downloads/ao3/auth/window/start', { mode: mode });
      pollAO3Auth();
    } catch (e) {
      setFlash(ao3AuthMsg, e.message, 'dl-error');
      setAO3AuthBusy(false);
    }
  }
  if ($('ao3-auth-window')) $('ao3-auth-window').addEventListener('click', function () { startAO3Auth('guest'); });
  if ($('ao3-auth-login')) $('ao3-auth-login').addEventListener('click', function () { startAO3Auth('login'); });
  if ($('ao3-auth-clear')) {
    $('ao3-auth-clear').addEventListener('click', async function () {
      try { await post('/downloads/ao3/auth/clear', {}); window.location.reload(); }
      catch (e) { setFlash(ao3AuthMsg, e.message, 'dl-error'); }
    });
  }
  var ao3TagsTimer = null;
  function pollAO3Tags() {
    fetch('/downloads/ao3/tags/status').then(function (r) { return r.json(); }).then(function (st) {
      var status = $('ao3-tags-status'), msg = $('ao3-tags-msg');
      var start = $('ao3-tags-start'), cancel = $('ao3-tags-cancel');
      if (!status || !start) return;
      if (st.running) {
        start.disabled = true;
        if (cancel) cancel.hidden = false;
        start.textContent = 'Syncing AO3 tags…';
        var counts = st.total > 0 ? (' (' + (st.processed || 0) + '/' + st.total + ')') : '';
        status.textContent = (st.message || 'AO3 tag sync running…') + counts;
        if (st.wait_until) {
          var wait = Math.max(0, Math.ceil((st.wait_until - Date.now()) / 1000));
          if (wait > 0) status.textContent += ' · next AO3 request in ' + wait + 's';
        }
        setFlash(msg, st.hour_limit
          ? ('AO3 requests this hour: ' + (st.hour_requests || 0) + ' / ' + st.hour_limit + '.')
          : 'Sequential AO3 requests; waits through rate limits.', 'dl-hint');
        ao3TagsTimer = setTimeout(pollAO3Tags, 1500);
        return;
      }
      start.disabled = false;
      if (cancel) cancel.hidden = !st.resumable;
      start.textContent = st.resumable ? 'Resume AO3 tag sync' : 'Fetch AO3 aliases + parents';
      if (st.resumable) {
        status.textContent = 'Paused; no AO3 requests are being made.';
        var cached = st.cached_pages ? (' (' + st.cached_pages + ' pages cached)') : '';
        setFlash(msg, 'Press Resume AO3 tag sync to continue from the cache.' + cached, 'dl-hint');
        ao3TagsTimer = setTimeout(pollAO3Tags, 2000);
        return;
      }
      if (st.error) setFlash(msg, st.error, 'dl-error');
      else if (st.summary) setFlash(msg, st.summary, 'dl-ok');
      else setFlash(msg, '', 'dl-hint');
      status.textContent = st.summary ? 'Finished.' : 'Not started.';
    }).catch(function () { ao3TagsTimer = setTimeout(pollAO3Tags, 2000); });
  }
  if ($('ao3-tags-start')) {
    $('ao3-tags-start').addEventListener('click', async function () {
      this.disabled = true;
      setFlash($('ao3-tags-msg'), 'Starting AO3 tag sync…', 'dl-hint');
      try {
        await post('/downloads/ao3/tags/start', {});
        pollAO3Tags();
      } catch (e) {
        this.disabled = false;
        setFlash($('ao3-tags-msg'), e.message, 'dl-error');
      }
    });
    $('ao3-tags-cancel').addEventListener('click', async function () {
      setFlash($('ao3-tags-msg'), 'Cancelling AO3 tag sync…', 'dl-hint');
      try { await post('/downloads/ao3/tags/cancel', {}); pollAO3Tags(); }
      catch (e) { setFlash($('ao3-tags-msg'), e.message, 'dl-error'); }
    });
    pollAO3Tags();
  }
  }

  function ao3Restore() {
    if (!$('ao3-results')) return;
    var raw;
    try { raw = localStorage.getItem(AO3_STORAGE); } catch (e) { return; }
    if (!raw) return;
    try {
      var s = JSON.parse(raw);
      if (!s || !s.page || !s.page.works) return;
      state.ao3.pages = Array.isArray(s.pages) ? s.pages : [s.page];
      state.ao3.rootURL = s.rootURL || (state.ao3.pages[0] && state.ao3.pages[0].url) || s.page.url || s.url || '';
      state.ao3.url = s.url || s.page.url || '';
      state.ao3.selected = s.selected || {};
      $('ao3-url').value = s.url || s.page.url || '';
      if (s.format) $('ao3-format').value = s.format;
      ao3Render(s.page);
    } catch (e) { /* ignore stale AO3 state */ }
  }

  var bookmark = $('dl-bookmarklet');
  if (bookmark) {
    var destination = JSON.stringify(location.origin + '/downloads/ranobelib#auth=');
    bookmark.href = "javascript:(function(){function n(s){var d=document.createElement('div');d.textContent=s;d.style.cssText='position:fixed;right:16px;bottom:16px;z-index:2147483647;padding:8px 14px;border:1px solid #cc0000;background:#202020;color:#fff;font:13px sans-serif';document.body.appendChild(d);setTimeout(function(){d.remove()},6000);}try{var a=JSON.parse(localStorage.getItem('auth')||'null');var t=a&&a.token;if(!t||!t.access_token){n('RanobeLIB login not found. Sign in on RanobeLIB first.');return;}var p={access_token:t.access_token,refresh_token:t.refresh_token||''};location.href=" + destination + "+encodeURIComponent(btoa(JSON.stringify(p)));}catch(e){n('Could not read RanobeLIB login: '+e);}})()";
  }

  // The RanobeLIB bookmarklet returns here with the browser's stored token
  // in the URL fragment, which never reaches the server log.
  async function consumeAuthFragment() {
    if (!$('dl-auth-complete')) return;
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

  if ($('dl-auth-complete')) $('dl-auth-complete').addEventListener('click', async function () {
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
  if ($('dl-auth-logout')) $('dl-auth-logout').addEventListener('click', async function () {
    try { await post('/downloads/auth/logout', {}); window.location.reload(); }
    catch (e) { setFlash($('dl-auth-flash'), e.message, 'dl-error'); }
  });

  function selectedKeys() {
    return Array.prototype.map.call(
      document.querySelectorAll('#dl-chapters input[data-key]:checked'),
      function (c) { return c.dataset.key; });
  }

  function saveSelection() {
    if (!state.payload) return;
    try {
      localStorage.setItem(STORAGE, JSON.stringify({
        url: state.url,
        payload: state.payload,
        branch: $('dl-branch').value || '',
        selected: selectedKeys()
      }));
    } catch (e) { /* storage full or disabled: selection just won't survive reload */ }
  }

  function renderNovel(r) {
    state.novel = r.novel;
    state.slug = r.novel.slug;
    state.payload = r;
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
        saveSelection();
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
        cb.addEventListener('change', function () { updateCount(); saveSelection(); });
        var name = document.createElement('span');
        var label = (ch.name || '').trim();
        if (ch.number) {
          if (!label || label.indexOf(ch.number) !== 0) label = ch.number + ' · ' + label;
        }
        name.textContent = label || 'Chapter';
        row.appendChild(cb); row.appendChild(name);
        details.appendChild(row);
      });
      root.appendChild(details);
    });
    $('dl-selected-count').textContent = (r.chapters || []).length + ' chapters selected';
    $('dl-select-all').checked = true;
  }

  function updateCount() {
    var all = document.querySelectorAll('#dl-chapters input[data-key]');
    var n = document.querySelectorAll('#dl-chapters input[data-key]:checked').length;
    $('dl-selected-count').textContent = n + ' chapters selected';
    $('dl-select-all').checked = all.length > 0 && n === all.length;
    document.querySelectorAll('.dl-vol-check').forEach(function (v) {
      var box = v.closest('details');
      var kids = box.querySelectorAll('input[data-key]');
      var on = box.querySelectorAll('input[data-key]:checked').length;
      v.checked = on === kids.length;
      v.indeterminate = on > 0 && on < kids.length;
    });
  }
  if ($('dl-select-all')) $('dl-select-all').addEventListener('change', function () {
    var all = this.checked;
    document.querySelectorAll('#dl-chapters input[data-key]').forEach(function (c) { c.checked = all; });
    document.querySelectorAll('.dl-vol-check').forEach(function (c) { c.checked = all; c.indeterminate = false; });
    updateCount();
    saveSelection();
  });
  if ($('dl-branch')) $('dl-branch').addEventListener('change', saveSelection);

  function restoreSelection() {
    if (!$('dl-branch')) return;
    var raw;
    try { raw = localStorage.getItem(STORAGE); } catch (e) { return; }
    if (!raw) return;
    try {
      var s = JSON.parse(raw);
      if (!s || !s.payload || !s.payload.novel || !s.payload.novel.slug) return;
      state.url = s.url || '';
      if (state.url) $('dl-url').value = state.url;
      renderNovel(s.payload);
      if (s.branch) {
        $('dl-branch').value = s.branch;
        if ($('dl-branch').value !== s.branch) $('dl-branch').selectedIndex = 0;
      }
      if (Array.isArray(s.selected)) {
        var want = {};
        s.selected.forEach(function (k) { want[k] = true; });
        document.querySelectorAll('#dl-chapters input[data-key]').forEach(function (cb) {
          cb.checked = !!want[cb.dataset.key];
        });
      }
      updateCount();
    } catch (e) { /* ignore stale local state */ }
  }

  if ($('dl-load')) $('dl-load').addEventListener('click', async function () {
    var url = $('dl-url').value.trim();
    if (!url) { setFlash($('dl-flash'), 'Paste a RanobeLIB book URL.', 'dl-error'); return; }
    setFlash($('dl-flash'), 'Loading novel…', 'dl-hint');
    $('dl-load').disabled = true;
    try {
      var r = await post('/downloads/novel', { url: url });
      state.url = url;
      renderNovel(r);
      saveSelection();
      setFlash($('dl-flash'), 'Novel loaded.', 'dl-ok');
    } catch (e) { setFlash($('dl-flash'), e.message, 'dl-error'); }
    finally { $('dl-load').disabled = false; }
  });

  if ($('dl-start')) $('dl-start').addEventListener('click', async function () {
    if (!state.slug) return;
    var selected = selectedKeys();
    if (!selected.length) { setFlash($('dl-flash'), 'Select at least one chapter.', 'dl-error'); return; }
    var params = {
      url: state.slug,
      title: state.novel ? state.novel.title : '',
      branch_id: $('dl-branch').value || '0',
      chapters: selected
    };
    Object.assign(params, window.downloadScopeFields ? window.downloadScopeFields() : {});
    $('dl-start').disabled = true;
    try {
      var r = await post('/downloads/start', params);
      setFlash($('dl-flash'), r.queued ? ('Queued as #' + r.position + '.') : 'Download started.', 'dl-ok');
      if ($('dl-job-error')) $('dl-job-error').textContent = '';
      startPolling();
    } catch (e) {
      setFlash($('dl-flash'), e.message, 'dl-error');
    } finally {
      $('dl-start').disabled = false;
    }
  });
  if ($('dl-cancel')) $('dl-cancel').addEventListener('click', async function () {
    var btn = $('dl-cancel');
    var msg = $('dl-job-msg');
    if (btn) btn.disabled = true;
    setFlash(msg, 'Cancelling…', 'dl-hint');
    try { await post('/downloads/cancel', {}); }
    catch (e) { if (btn) btn.disabled = false; setFlash(msg, e.message, 'dl-error'); }
    startPolling();
  });
  if ($('dl-queue-clear')) $('dl-queue-clear').addEventListener('click', async function () {
    try { await post('/downloads/queue/clear', {}); setFlash($('dl-queue-msg'), 'Queue cleared.', 'dl-ok'); poll(); }
    catch (e) { setFlash($('dl-queue-msg'), e.message, 'dl-error'); }
  });
  if ($('dl-retry-all')) $('dl-retry-all').addEventListener('click', async function () {
    var button = this;
    button.disabled = true;
    setFlash($('dl-failures-msg'), 'Requeueing failed downloads…', 'dl-hint');
    try {
      var r = await post('/downloads/failures/retry-all', {});
      var message = 'Requeued ' + (r.queued || 0) + ' failed work' + (r.queued === 1 ? '' : 's') + '.';
      if (r.failed_to_queue) message += ' Could not queue ' + r.failed_to_queue + '.';
      setFlash($('dl-failures-msg'), message, 'dl-ok');
      startPolling();
    } catch (e) {
      setFlash($('dl-failures-msg'), e.message, 'dl-error');
    } finally {
      button.disabled = false;
    }
  });
  if ($('dl-clear-failures')) $('dl-clear-failures').addEventListener('click', function () {
    showConfirm('Clear the saved failed-download list? The works stay untouched.', async function () {
      try {
        await post('/downloads/failures/clear', {});
        setFlash($('dl-failures-msg'), 'Failed list cleared.', 'dl-ok');
        poll();
      } catch (e) {
        setFlash($('dl-failures-msg'), e.message, 'dl-error');
      }
    });
  });

  function downloadTitle(item) {
    var title = item && item.title ? String(item.title) : '';
    if ((!title || /^Untitled AO3 work$/i.test(title)) && item) {
      if (item.source === 'ao3') title = item.slug ? 'AO3 work ' + item.slug : 'AO3 work';
      else title = item.slug || 'Untitled download';
    }
    return title;
  }

  function downloadSourceLabel(source) {
    if (source === 'ao3') return 'AO3';
    if (source === 'ranobelib') return 'RanobeLIB';
    if (source === 'ffn') return 'FFN';
    if (source === 'wattpad') return 'Wattpad';
    if (source === 'ficbook') return 'Ficbook';
    if (source === 'fanficfare') return 'FanFicFare';
    return source ? String(source) : '';
  }

  function downloadMeta(item) {
    if (!item) return '';
    var bits = [];
    var source = downloadSourceLabel(item.source);
    if (source) bits.push(source);
    if (item.format) bits.push(String(item.format).toUpperCase());
    if (item.chapters > 0) bits.push(item.chapters + ' chapters');
    if (item.force) bits.push('redownload');
    return bits.join(' · ');
  }

  function renderQueue(items) {
    if (!jobPage) return;
    var section = $('dl-queue');
    var list = $('dl-queue-list');
    var count = $('dl-queue-count');
    if (count) count.textContent = items && items.length ? '(' + items.length + ')' : '';
    if (!items || !items.length) {
      section.hidden = true;
      list.textContent = '';
      return;
    }
    section.hidden = false;
    list.textContent = '';
    items.forEach(function (q, i) {
      var row = document.createElement('div');
      row.className = 'dl-queue-row';
      var main = document.createElement('div');
      main.className = 'dl-queue-main';
      var title = document.createElement('strong');
      title.className = 'dl-work-title';
      title.textContent = downloadTitle(q);
      var meta = document.createElement('span');
      meta.className = 'dl-work-meta';
      meta.textContent = downloadMeta(q);
      main.appendChild(title);
      main.appendChild(meta);
      row.appendChild(main);
      if (q.id) {
        var cancel = document.createElement('button');
        cancel.type = 'button';
        cancel.className = 'btn-secondary';
        cancel.textContent = 'Cancel';
        cancel.title = 'Remove this queued download';
        cancel.addEventListener('click', async function () {
          cancel.disabled = true;
          try {
            var r = await post('/downloads/queue/remove', { id: String(q.id) });
            setFlash($('dl-queue-msg'), r.removed ? 'Removed from queue.' : 'Already removed.', r.removed ? 'dl-ok' : 'dl-hint');
            poll();
          } catch (e) {
            cancel.disabled = false;
            setFlash($('dl-queue-msg'), e.message, 'dl-error');
          }
        });
        row.appendChild(cancel);
      }
      list.appendChild(row);
    });
  }

  function renderFailures(items) {
    if (!jobPage) return;
    var section = $('dl-failures');
    var list = $('dl-failures-list');
    var count = $('dl-failures-count');
    if (!section || !list) return;
    if (!items || !items.length) {
      section.hidden = true;
      list.textContent = '';
      return;
    }
    section.hidden = false;
    if (count) count.textContent = '(' + items.length + ')';
    list.textContent = '';
    items.forEach(function (f) {
      var row = document.createElement('div');
      row.className = 'dl-queue-row';
      var main = document.createElement('div');
      main.className = 'dl-queue-main';
      var title;
      if (f.url) {
        title = document.createElement('a');
        title.href = f.url;
        title.target = '_blank';
        title.rel = 'noopener';
        title.className = 'dl-work-title';
      } else {
        title = document.createElement('strong');
        title.className = 'dl-work-title';
      }
      title.textContent = f.title || f.slug || f.key || 'Failed download';
      var meta = document.createElement('span');
      meta.className = 'dl-work-meta';
      var bits = [];
      var source = downloadSourceLabel(f.source);
      if (source) bits.push(source);
      if (f.format) bits.push(String(f.format).toUpperCase());
      if (f.attempts) bits.push(f.attempts + ' attempt' + (f.attempts === 1 ? '' : 's'));
      if (f.failed_at) {
        var failedAt = new Date(f.failed_at);
        if (!isNaN(failedAt.getTime())) bits.push('failed ' + failedAt.toLocaleString());
      }
      meta.textContent = bits.join(' · ');
      var error = document.createElement('div');
      error.className = 'dl-error';
      error.textContent = f.error || 'download failed';
      main.appendChild(title);
      main.appendChild(meta);
      main.appendChild(error);
      row.appendChild(main);
      var actions = document.createElement('div');
      actions.className = 'dl-row';
      var retry = document.createElement('button');
      retry.type = 'button';
      retry.className = 'btn-secondary';
      retry.textContent = 'Retry';
      retry.addEventListener('click', async function () {
        retry.disabled = true;
        setFlash($('dl-failures-msg'), 'Retrying…', 'dl-hint');
        try {
          await post('/downloads/failures/retry', { key: f.key });
          setFlash($('dl-failures-msg'), 'Retry queued.', 'dl-ok');
          startPolling();
        } catch (e) {
          retry.disabled = false;
          setFlash($('dl-failures-msg'), e.message, 'dl-error');
        }
      });
      var remove = document.createElement('button');
      remove.type = 'button';
      remove.className = 'btn-secondary';
      remove.textContent = 'Remove';
      remove.title = 'Remove this saved failure without downloading';
      remove.addEventListener('click', async function () {
        remove.disabled = true;
        try {
          await post('/downloads/failures/remove', { key: f.key });
          setFlash($('dl-failures-msg'), 'Removed failed entry.', 'dl-ok');
          poll();
        } catch (e) {
          remove.disabled = false;
          setFlash($('dl-failures-msg'), e.message, 'dl-error');
        }
      });
      actions.appendChild(retry);
      actions.appendChild(remove);
      row.appendChild(actions);
      list.appendChild(row);
    });
  }

  function applyStatus(st) {
    if (!st || !jobPage) return;
    var hasJob = st.running || st.message || st.summary || st.error || st.total > 0;
    if (hasJob) {
      $('dl-job').hidden = false;
      var heading = 'Downloading';
      if (!st.running) {
        if (st.error) heading = 'Download failed';
        else if (st.summary && /cancel/i.test(st.summary)) heading = 'Download cancelled';
        else if (st.summary) heading = 'Completed';
        else heading = 'Download';
      }
      $('dl-job-title').textContent = heading;
      var work = $('dl-job-work');
      if (work) {
        work.textContent = '';
        if (st.current) {
          var workTitle = document.createElement('strong');
          workTitle.className = 'dl-work-title';
          workTitle.textContent = downloadTitle(st.current);
          var workMeta = document.createElement('span');
          workMeta.className = 'dl-work-meta';
          workMeta.textContent = downloadMeta(st.current);
          work.appendChild(workTitle);
          work.appendChild(workMeta);
        }
      }
      $('dl-job-msg').textContent = st.message || '';
      $('dl-job-summary').textContent = st.summary || '';
      $('dl-job-error').textContent = st.error || '';
      $('dl-job-count').textContent = st.total > 0 ? ((st.processed || 0) + ' / ' + st.total + ' chapters') : '';
      var pct = st.total > 0 ? Math.min(100, Math.round(st.processed * 100 / st.total)) : 0;
      $('dl-job-bar').style.width = pct + '%';
      var wait = 0;
      if (st.running && st.wait_until) wait = Math.max(0, Math.ceil((st.wait_until - Date.now()) / 1000));
      $('dl-job-wait').textContent = wait > 0
        ? 'Waiting ' + wait + 's — ' + (st.wait_reason || st.wait_kind || 'request budget')
        : '';
      $('dl-cancel').disabled = !st.running;
    } else {
      $('dl-cancel').disabled = true;
    }
    if (st.last) {
      $('dl-last').hidden = false;
      if ($('dl-last-meta')) $('dl-last-meta').textContent = downloadMeta(st.last);
      var label = st.last.status || '';
      if (label === 'completed') label = 'Completed';
      else if (label === 'failed') label = 'Failed';
      else if (label === 'cancelled') label = 'Cancelled';
      var lastTitle = downloadTitle(st.last);
      $('dl-last-status').textContent = label + (lastTitle ? ': ' + lastTitle : '');
      $('dl-last-status').className = st.last.status === 'failed' ? 'dl-error' : 'dl-ok';
      var detail = '';
      if (st.last.total > 0) detail = (st.last.processed || 0) + ' / ' + st.last.total + ' chapters — ';
      detail += st.last.error || st.last.summary || '';
      $('dl-last-detail').textContent = detail;
    } else {
      $('dl-last').hidden = true;
    }
    renderQueue(st.queue || []);
    renderFailures(st.failures || []);
    if ($('dl-empty')) $('dl-empty').hidden = hasJob || !!(st.queue && st.queue.length) || !!st.last ||
      !!(st.failures && st.failures.length);
  }

  async function pollOnce() {
    if (!jobPage) {
      state.polling = false;
      return;
    }
    var res = await fetch('/downloads/status');
    var st = await res.json();
    applyStatus(st);
    if (st && (st.running || (st.queue && st.queue.length))) {
      state.polling = true;
      setTimeout(poll, 900);
      return;
    }
    state.polling = false;
  }
  function poll() { pollOnce().catch(function () { state.polling = false; setTimeout(poll, 2000); }); }
  function startPolling() { state.polling = true; poll(); }

  ao3Restore();
  ao3AttachJob();
  restoreSelection();
  poll();

  async function ao3AttachJob() {
    try {
      var response = await fetch('/downloads/ao3/pages/status', { cache: 'no-store' });
      var data = await response.json();
      if (data && data.ok && data.job) ao3AdoptJob(data.job);
    } catch (e) { /* the normal listing controls stay usable */ }
  }
})();
