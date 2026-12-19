(function () {
  var root = document.querySelector('.ranobe-history');
  if (!root) return;
  var msg = document.getElementById('ranobe-history-msg');
  var csrf = root.getAttribute('data-csrf') || '';
  var buttons = root.querySelectorAll('[data-history-delete]');
  var redownloads = root.querySelectorAll('[data-redownload-ranobe]');
  var clearAll = document.getElementById('ranobe-history-clear');

  function setMsg(text, kind) {
    if (msg) msg.textContent = '';
    if (!text) return;
    if (window.showActionFlash) {
      var html = window.escapeHTML ? escapeHTML(text) : text;
      showActionFlash(html, kind === 'error' ? 'err' : kind === 'warn' ? 'warn' : 'ok');
    }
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

  buttons.forEach(function (button) {
    button.addEventListener('click', function () {
      showConfirm('Delete this entry from RanobeLIB download history? The book stays.', async function () {
        try {
          await post('/downloads/history/delete', {
            source: button.getAttribute('data-source'),
            key: button.getAttribute('data-key')
          });
          window.location.reload();
        } catch (error) {
          setMsg(error.message, 'error');
        }
      });
    });
  });

  redownloads.forEach(function (button) {
    button.addEventListener('click', function () {
      showConfirm('Download this RanobeLIB volume again and replace its library file? New chapters will be fetched.', async function () {
        button.disabled = true;
        setMsg('Starting RanobeLIB redownload…', 'busy');
        try {
          await post('/downloads/ranobelib/history/redownload', { key: button.getAttribute('data-key') });
          window.location.href = '/downloads/queue';
        } catch (error) {
          button.disabled = false;
          setMsg(error.message, 'error');
        }
      });
    });
  });

  if (clearAll) {
    clearAll.addEventListener('click', function () {
      showConfirm('Delete all RanobeLIB download history? The books stay.', async function () {
        try {
          await post('/downloads/history/clear', { source: 'ranobelib' });
          window.location.reload();
        } catch (error) {
          setMsg(error.message, 'error');
        }
      });
    });
  }
})();
