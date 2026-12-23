(function () {
  var t = document.querySelector('.note-toggle'), f = document.getElementById('post-note');
  if (!t || !f) return;
  t.addEventListener('click', function () {
    var open = f.hidden;
    f.hidden = !open;
    t.setAttribute('aria-expanded', open);
    if (open) f.querySelector('textarea').focus();
  });
})();
