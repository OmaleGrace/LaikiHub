// Waits on the "check your email" page. When the emailed link is opened (on this phone or any
// other device), the number is saved on the account and this page moves on by itself.
(function () {
  var box = document.getElementById("em-verify");
  if (!box) return;
  var phone = box.dataset.phone;
  var statusEl = document.getElementById("em-status");
  var stopAt = Date.now() + 30 * 60 * 1000;
  var timer = null;

  function check() {
    if (Date.now() > stopAt) { clearInterval(timer); statusEl.textContent = "This link has expired. Tap “Send the email again”."; return; }
    fetch("/account/phone/status?phone=" + encodeURIComponent(phone), { credentials: "same-origin", cache: "no-store" })
      .then(function (r) { return r.ok ? r.json() : null; })
      .then(function (body) {
        if (body && body.confirmed) {
          clearInterval(timer);
          statusEl.textContent = "Number confirmed. Taking you back…";
          setTimeout(function () { window.location.href = "/account?updated=true"; }, 1200);
        }
      })
      .catch(function () {});
  }

  timer = setInterval(check, 3000);
  document.addEventListener("visibilitychange", function () { if (!document.hidden) check(); });
})();
