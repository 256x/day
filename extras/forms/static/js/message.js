// Sends every message form on the page without leaving it.
document.addEventListener('submit', function (e) {
  var form = e.target;
  if (!form.classList.contains('message-form')) return;
  e.preventDefault();
  var button = form.querySelector('button');
  button.disabled = true;
  button.textContent = 'sending...';
  fetch(form.action, { method: 'POST', body: new URLSearchParams(new FormData(form)) })
    .then(function (r) {
      if (!r.ok) throw new Error(r.status);
      form.reset();
      button.textContent = 'sent';
    })
    .catch(function () {
      button.disabled = false;
      button.textContent = 'failed, try again';
    });
});
