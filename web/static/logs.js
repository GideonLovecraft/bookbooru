(function () {
  'use strict';
  var out = document.getElementById('log-output');
  if (!out) return;
  var status = document.getElementById('log-status');
  var follow = document.getElementById('log-follow');
  var offset = 0;
  var busy = false;

  function setStatus(text) {
    if (status) status.textContent = text || '';
  }

  function nearBottom() {
    return out.scrollTop + out.clientHeight >= out.scrollHeight - 32;
  }

  async function tick() {
    if (busy || document.hidden) return;
    busy = true;
    try {
      var res = await fetch('/logs/data?offset=' + encodeURIComponent(offset), { cache: 'no-store' });
      var data = await res.json();
      if (!data.ok) throw new Error(data.error || bbT('logs.readError'));
      var wasNearBottom = nearBottom();
      if (data.reset) out.textContent = data.text || '';
      else if (data.text) out.textContent += data.text;
      offset = data.next || offset;
      setStatus(data.note || (data.size ? bbT('logs.bytes', data.size) : ''));
      if ((follow && follow.checked) || wasNearBottom) out.scrollTop = out.scrollHeight;
    } catch (e) {
      setStatus(e.message || bbT('logs.unavailable'));
    } finally {
      busy = false;
    }
  }

  tick();
  setInterval(tick, 1500);
})();
