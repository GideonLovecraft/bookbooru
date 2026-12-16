(function () {
  var root = document.querySelector('.ao3-history');
  if (!root) return;
  var msg = document.getElementById('ao3-history-msg');
  var buttons = Array.prototype.slice.call(root.querySelectorAll('[data-retry-work]'));
  var csrf = root.getAttribute('data-csrf') || '';

  function setButtons(disabled) {
    buttons.forEach(function (button) { button.disabled = disabled; });
  }

  function setMsg(text, kind) {
    if (!msg) return;
    msg.textContent = text || '';
    msg.className = 'ao3h-msg' + (kind ? ' ' + kind : '');
  }

  async function jobStatus() {
    var response = await fetch('/downloads/ao3/tags/status');
    if (!response.ok) throw new Error('Could not read the tag job status.');
    return await response.json();
  }

  async function check(reloadWhenDone) {
    var st;
    try {
      st = await jobStatus();
    } catch (error) {
      setButtons(false);
      setMsg(error.message, 'error');
      return;
    }
    if (st.running || st.resumable) {
      setButtons(true);
      var text = st.message || (st.resumable ? 'AO3 tag sync is waiting to resume.' : 'AO3 tag download is running…');
      if (st.total > 0) text += ' (' + (st.processed || 0) + '/' + st.total + ')';
      setMsg(text, 'busy');
      setTimeout(function () { check(true); }, 1500);
      return;
    }
    setButtons(false);
    if (reloadWhenDone) {
      if (st.error) {
        setMsg(st.error, 'error');
        return;
      }
      window.location.reload();
      return;
    }
    if (st.error) setMsg(st.error, 'error');
    else if (st.summary && msg && !msg.textContent) setMsg(st.summary, 'ok');
  }

  async function retry(workID, button) {
    setButtons(true);
    setMsg('Starting AO3 tag download…', 'busy');
    var body = new URLSearchParams();
    body.set('work_id', String(workID));
    try {
      var response = await fetch('/downloads/ao3/history/retry', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/x-www-form-urlencoded',
          'X-CSRF-Token': csrf
        },
        body: body.toString()
      });
      var data = {};
      try { data = await response.json(); } catch (error) { data = {}; }
      if (!response.ok || !data.ok) {
        throw new Error(data.error || 'Could not start the AO3 tag download.');
      }
      setMsg('AO3 tag download started…', 'busy');
      check(true);
    } catch (error) {
      if (button) button.disabled = false;
      setButtons(false);
      setMsg(error.message, 'error');
    }
  }

  buttons.forEach(function (button) {
    button.addEventListener('click', function () {
      retry(button.getAttribute('data-retry-work'), button);
    });
  });

  check(false);
})();
