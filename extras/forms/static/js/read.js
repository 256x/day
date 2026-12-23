// The "read" button. Its data-endpoint is the read-counter Worker.
document.addEventListener('click', function (e) {
  var btn = e.target.closest('.read-btn');
  if (!btn) return;
  btn.disabled = true;
  fetch(btn.dataset.endpoint + '/read?slug=' + encodeURIComponent(btn.dataset.slug), { method: 'POST' })
    .then(function (r) {
      if (!r.ok) throw new Error(r.status);
      btn.textContent = 'thanks';
    })
    .catch(function () { btn.disabled = false; });
});
