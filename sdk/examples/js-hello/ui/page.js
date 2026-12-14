/* global gonzbdUI */
// The page of js-hello: reads the counter index.js keeps in the plugin's storage and can reset it.
// A page may only use what the plugin's manifest declares: "kv" gives it storage.get and storage.set, and a
// call for a capability the plugin did not declare is refused, here and again by the server.

function show() {
  return gonzbdUI.call("storage.get", { key: "seen" }).then(function (r) {
    document.getElementById("seen").textContent = r.found ? r.value : "0";
  });
}

gonzbdUI
  .ready()
  .then(function (info) {
    document.getElementById("where").textContent =
      "(" + info.locale + ", " + info.theme + " theme)";
    document.getElementById("reset").addEventListener("click", function () {
      gonzbdUI.call("storage.set", { key: "seen", value: "0" }).then(show);
    });
    return show();
  })
  .catch(function (e) {
    document.getElementById("seen").textContent = e.code + ": " + e.message;
  });
