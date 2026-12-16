(function () {
  var button = document.getElementById('book-redownload');
  var msg = document.getElementById('book-redownload-msg');
  if (!button) return;

  button.addEventListener('click', async function () {
    if (!window.confirm('Download a fresh copy from the source and replace this file? New chapters and any changes will be fetched.')) return;
    button.disabled = true;
    if (msg) msg.textContent = 'Starting redownload…';
    try {
      var response = await fetch('/books/' + encodeURIComponent(button.getAttribute('data-file-id')) + '/redownload', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/x-www-form-urlencoded',
          'X-CSRF-Token': button.getAttribute('data-csrf') || ''
        },
        body: ''
      });
      var data = {};
      try { data = await response.json(); } catch (error) { data = {}; }
      if (!response.ok || !data.ok) throw new Error(data.error || 'Could not start redownload.');
      window.location.href = '/downloads/queue';
    } catch (error) {
      button.disabled = false;
      if (msg) msg.textContent = error.message;
    }
  });
})();
