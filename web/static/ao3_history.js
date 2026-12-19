(function () {
  var root = document.querySelector('.ao3-history');
  if (!root) return;
  var msg = document.getElementById('ao3-history-msg');
  var waitEl = document.getElementById('ao3-history-wait');
  var usageEl = document.getElementById('ao3-history-usage');
  var syncAll = document.getElementById('ao3-history-sync-all');
  var forceAll = document.getElementById('ao3-history-force-all');
  var resume = document.getElementById('ao3-history-resume');
  var cancel = document.getElementById('ao3-history-cancel');
  var clearAll = document.getElementById('ao3-history-clear');
  var page = root.getAttribute('data-page') || '1';
  var csrf = root.getAttribute('data-csrf') || '';
  var jobSeen = false;
  var progressBusy = false;
  var pollTimer = null;
  var reloading = false;
  var lastProcessed = 0;
  var lastTagToast = '';

  var lastMsgShown = "";
  function setMsg(text, kind) {
    if (!msg) return;
    msg.textContent = text || '';
    msg.className = 'download-history-msg ao3h-msg' + (kind ? ' ' + kind : '');
    var key = (text || '') + '|' + (kind || '');
    if (!text || key === lastMsgShown) return;
    lastMsgShown = key;
    flash(text, kind === 'error' ? 'err' : kind === 'warn' ? 'warn' : 'ok');
  }

  function flash(text, kind) {
    if (!text || typeof window.showActionFlash !== 'function') return;
    var holder = document.createElement('div');
    holder.textContent = text;
    window.showActionFlash(holder.innerHTML, kind || 'ok');
  }

  function setButtons(disabled) {
    root.querySelectorAll('[data-retry-work], [data-force-work], [data-history-delete], [data-redownload-ao3], [data-update-ao3], #ao3-history-sync-all, #ao3-history-force-all, #ao3-history-clear').forEach(function (button) {
      button.disabled = disabled;
    });
  }

  function post(url, params) {
    var body = new URLSearchParams();
    Object.keys(params || {}).forEach(function (key) { body.set(key, params[key]); });
    return fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded', 'X-CSRF-Token': csrf },
      body: body.toString()
    }).then(async function (response) {
      var data = {};
      try { data = await response.json(); } catch (error) { data = {}; }
      if (!response.ok || !data.ok) throw new Error(data.error || 'Request failed.');
      return data;
    });
  }

  function status() {
    return fetch('/downloads/ao3/tags/status').then(function (response) {
      if (!response.ok) throw new Error('Could not read the tag job status.');
      return response.json();
    });
  }

  function secondsLeft(until) {
    return Math.max(0, Math.ceil((until - Date.now()) / 1000));
  }

  function renderWait(st) {
    var running = st.running || st.resumable;
    if (resume) {
      resume.hidden = !(st.resumable && !st.running);
      if (!resume.hidden) resume.disabled = false;
    }
    var wait = '';
    if (running && st.wait_until) {
      var kind = st.wait_kind ? ' (' + st.wait_kind + ')' : '';
      wait = 'Next AO3 request in ' + secondsLeft(st.wait_until) + 's' + kind + '.';
    }
    if (waitEl) waitEl.textContent = wait;
    if (usageEl) {
      usageEl.textContent = st.hour_limit ? ('AO3 requests this hour: ' + (st.hour_requests || 0) + ' / ' + st.hour_limit) : '';
    }
  }

  function replaceTags(container, tags, kind) {
    if (!container) return;
    container.textContent = '';
    (tags || []).forEach(function (tag) {
      var el = document.createElement('span');
      el.className = 'ao3h-tag' + (kind ? ' ' + kind : '');
      el.textContent = tag;
      container.appendChild(el);
    });
  }

  function replaceReasons(container, reasons) {
    if (!container) return;
    container.textContent = '';
    Object.keys(reasons || {}).forEach(function (tag) {
      var li = document.createElement('li');
      var name = document.createElement('strong');
      name.textContent = tag;
      li.appendChild(name);
      li.appendChild(document.createTextNode(' — ' + reasons[tag]));
      container.appendChild(li);
    });
  }

  function refreshProgress() {
    if (progressBusy) return;
    progressBusy = true;
    fetch('/downloads/ao3/history/progress?page=' + encodeURIComponent(page))
      .then(function (response) { return response.ok ? response.json() : null; })
      .then(function (data) {
        if (!data || !data.rows) return;
        data.rows.forEach(function (row) {
          var card = root.querySelector('[data-ao3-work="' + row.work_id + '"]');
          if (!card) return;
          var syncedCount = card.querySelector('[data-synced-count]');
          var cachedCount = card.querySelector('[data-cached-count]');
          var fetchCount = card.querySelector('[data-fetch-count]');
          var skippedCount = card.querySelector('[data-skipped-count]');
          var syncedSummary = card.querySelector('[data-synced-summary]');
          var cachedSummary = card.querySelector('[data-cached-summary]');
          var fetchSummary = card.querySelector('[data-fetch-summary]');
          var bar = card.querySelector('[data-synced-bar]');
          if (syncedCount) syncedCount.textContent = String(row.synced || 0);
          if (cachedCount) cachedCount.textContent = String(row.pending_cached || 0);
          if (fetchCount) fetchCount.textContent = String(row.pending_fetch || 0);
          if (skippedCount) skippedCount.textContent = String(row.skipped || 0);
          if (syncedSummary) syncedSummary.textContent = String((row.synced_tags || []).length);
          if (cachedSummary) cachedSummary.textContent = String((row.pending_cached_tags || []).length);
          if (fetchSummary) fetchSummary.textContent = String((row.pending_fetch_tags || []).length);
          if (bar) {
            var total = row.total || 0;
            bar.style.width = total > 0 ? Math.round((row.synced || 0) * 100 / total) + '%' : '0%';
          }
          replaceTags(card.querySelector('[data-synced-tags]'), row.synced_tags, 'synced');
          replaceTags(card.querySelector('[data-cached-tags]'), row.pending_cached_tags, 'pending-cached');
          replaceTags(card.querySelector('[data-fetch-tags]'), row.pending_fetch_tags, 'pending-fetch');
          replaceTags(card.querySelector('[data-skipped-tags]'), row.skipped_tags, 'skipped');
          replaceTags(card.querySelector('[data-failed-tags]'), row.failed_tags, 'failed');
          replaceReasons(card.querySelector('[data-cached-reasons]'), row.pending_cached_reasons);
        });
      })
      .catch(function () {})
      .finally(function () { progressBusy = false; });
  }

  function nextPoll(reloadWhenDone) {
    if (reloading) return;
    clearTimeout(pollTimer);
    pollTimer = setTimeout(function () { check(reloadWhenDone); }, 1500);
  }

  async function check(reloadWhenDone) {
    var st;
    refreshProgress();
    try {
      st = await status();
    } catch (error) {
      setButtons(false);
      setMsg(error.message, 'error');
      nextPoll(reloadWhenDone);
      return;
    }
    var running = st.running || st.resumable;
    if (syncAll) syncAll.disabled = running;
    if (clearAll) clearAll.disabled = running;
    if (cancel) cancel.hidden = !running;
    renderWait(st);
    if (running) {
      if (!jobSeen) {
        lastProcessed = 0;
        lastTagToast = '';
      }
      jobSeen = true;
      setButtons(true);
      var processed = Number(st.processed) || 0;
      var tagName = '';
      if (st.message && st.message.indexOf('Reading AO3 tag ') === 0) {
        tagName = st.message.slice('Reading AO3 tag '.length).trim();
        if (tagName === 'pages…') tagName = '';
      }
      if (tagName && tagName !== lastTagToast) {
        lastTagToast = tagName;
        if (processed - lastProcessed > 1) {
          flash('Processed ' + (processed - lastProcessed) + ' AO3 tags; latest: ' + tagName, 'ok');
        } else {
          flash('Tag processed: ' + tagName, 'ok');
        }
      }
      lastProcessed = processed;
      var text = st.message || (st.resumable ? 'AO3 tag sync is waiting to resume.' : 'AO3 tag download is running…');
      if (st.total > 0) text += ' (' + (st.processed || 0) + '/' + st.total + ')';
      setMsg(text, 'busy');
      nextPoll(true);
      return;
    }
    setButtons(false);
    if (reloadWhenDone && jobSeen) {
      if (st.error) {
        setMsg(st.error, 'error');
        jobSeen = false;
        nextPoll(false);
        return;
      }
      if (st.summary) {
        setMsg(st.summary, 'ok');
        flash(st.summary, 'ok');
      }
      reloading = true;
      clearTimeout(pollTimer);
      setTimeout(function () { window.location.reload(); }, 2000);
      return;
    }
    if (st.error) setMsg(st.error, 'error');
    else if (st.summary && (!msg || !msg.textContent)) setMsg(st.summary, 'ok');
    nextPoll(reloadWhenDone);
  }

  async function start(url, body, button) {
    setButtons(true);
    setMsg('Starting AO3 tag download…', 'busy');
    try {
      await post(url, body || {});
      jobSeen = true;
      lastProcessed = 0;
      lastTagToast = '';
      reloading = false;
      setMsg('AO3 tag download started…', 'busy');
      check(true);
    } catch (error) {
      if (button) button.disabled = false;
      setButtons(false);
      setMsg(error.message, 'error');
    }
  }

  root.querySelectorAll('[data-retry-work]').forEach(function (button) {
    button.addEventListener('click', function () {
      start('/downloads/ao3/history/retry', { work_id: button.getAttribute('data-retry-work') }, button);
    });
  });
  root.querySelectorAll('[data-force-work]').forEach(function (button) {
    button.addEventListener('click', function () {
      showConfirm('Force refresh every AO3 tag page for this work? This ignores the cache and re-fetches all work tags and their parent pages.', function () {
        start('/downloads/ao3/history/retry', {
          work_id: button.getAttribute('data-force-work'),
          force: '1'
        }, button);
      });
    });
  });
  root.querySelectorAll('[data-redownload-ao3]').forEach(function (button) {
    button.addEventListener('click', function () {
      showConfirm('Download this AO3 work again and replace its library file? New chapters and tags will be fetched.', async function () {
        setButtons(true);
        setMsg('Starting AO3 redownload…', 'busy');
        try {
          await post('/downloads/ao3/history/redownload', {
            work_id: button.getAttribute('data-work-id'),
            format: button.getAttribute('data-format') || ''
          });
          window.location.href = '/downloads/queue';
        } catch (error) {
          setButtons(false);
          setMsg(error.message, 'error');
        }
      });
    });
  });
  root.querySelectorAll('[data-update-ao3]').forEach(function (button) {
    button.addEventListener('click', async function () {
      setButtons(true);
      setMsg('Checking AO3 for new chapters…', 'busy');
      try {
        var r = await post('/downloads/ao3/history/update', { work_id: button.getAttribute('data-work-id') });
        if (r.queued) {
          window.location.href = '/downloads/queue';
          return;
        }
        setMsg(r.message || 'Already up to date.', 'ok');
      } catch (error) {
        setMsg(error.message, 'error');
      } finally {
        setButtons(false);
      }
    });
  });
  if (syncAll) {
    syncAll.addEventListener('click', function () {
      start('/downloads/ao3/tags/start', {}, syncAll);
    });
  }
  if (forceAll) {
    forceAll.addEventListener('click', function () {
      showConfirm('Force refresh all AO3 tags? This ignores the cache and re-fetches every used tag and parent page, making many AO3 requests.', function () {
        start('/downloads/ao3/tags/start', { force: '1' }, forceAll);
      });
    });
  }
  if (resume) {
    resume.addEventListener('click', function () {
      resume.disabled = true;
      start('/downloads/ao3/tags/resume', {}, resume);
    });
  }
  if (cancel) {
    cancel.addEventListener('click', async function () {
      try {
        await post('/downloads/ao3/tags/cancel', {});
        setMsg('Cancelling AO3 tag sync…', 'busy');
        check(true);
      } catch (error) {
        setMsg(error.message, 'error');
      }
    });
  }
  if (clearAll) {
    clearAll.addEventListener('click', function () {
      showConfirm('Delete all AO3 download history? The downloaded books and tags stay.', async function () {
        try {
          setButtons(true);
          await post('/downloads/history/clear', { source: 'ao3' });
          window.location.reload();
        } catch (error) {
          setButtons(false);
          setMsg(error.message, 'error');
        }
      });
    });
  }
  root.querySelectorAll('[data-history-delete]').forEach(function (button) {
    button.addEventListener('click', function () {
      showConfirm('Delete this entry from AO3 download history? The book and tags stay.', async function () {
        try {
          setButtons(true);
          await post('/downloads/history/delete', {
            source: button.getAttribute('data-source'),
            key: button.getAttribute('data-key')
          });
          window.location.reload();
        } catch (error) {
          setButtons(false);
          setMsg(error.message, 'error');
        }
      });
    });
  });

  check(false);
})();
