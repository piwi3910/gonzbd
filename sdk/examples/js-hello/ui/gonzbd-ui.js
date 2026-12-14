// gonzbd-ui.js: the other end of gonzbd's postMessage bridge, for a plugin's page or panel.
//
// A page runs in a sandboxed frame (no origin, no cookies, no access to gonzbd's own page and no network of
// its own), so everything it can do goes through the bridge. Copy this file into your ui folder: a page may
// only load scripts from its own folder.
//
//   gonzbdUI.ready().then(function (info) { ... })   hello: capabilities, theme, locale, context
//   gonzbdUI.call("storage.get", { key: "seen" })    a call of the bridge, resolves with its result
//   gonzbdUI.on("theme", function (theme) { ... })   the theme or the language changed
//
// Methods: jobs.get, jobs.change, storage.get|set|delete|list, http.fetch, log (each needs its capability),
// and info, theme.get, locale.get, resize ({height}, panels only) and navigate ({path}) for everyone.
(function () {
  "use strict";
  var next = 0;
  var waiting = {};
  var handlers = {};

  function post(msg) {
    // The page has no origin to name as the target: the parent is the window that framed it.
    parent.postMessage(Object.assign({ gonzbd: 1 }, msg), "*");
  }

  window.addEventListener("message", function (ev) {
    var m = ev.data;
    if (ev.source !== parent || !m || m.gonzbd !== 1) return;
    if (m.event) {
      (handlers[m.event] || []).forEach(function (f) {
        f(m.data);
      });
      return;
    }
    var w = waiting[m.id];
    if (!w) return;
    delete waiting[m.id];
    if (m.error) {
      var e = new Error(m.error.message);
      e.code = m.error.code;
      w.reject(e);
    } else {
      w.resolve(m.result);
    }
  });

  /** Sets the colours of gonzbd on this document as --gz-<name> variables and data-theme. */
  function applyTheme(t) {
    var root = document.documentElement;
    root.dataset.theme = t.theme;
    Object.keys(t.tokens || {}).forEach(function (k) {
      root.style.setProperty("--gz-" + k, t.tokens[k]);
    });
  }

  var api = {
    call: function (method, params) {
      return new Promise(function (resolve, reject) {
        var id = "c" + ++next;
        waiting[id] = { resolve: resolve, reject: reject };
        post({ id: id, method: method, params: params || {} });
      });
    },
    on: function (event, fn) {
      (handlers[event] = handlers[event] || []).push(fn);
    },
    ready: function () {
      return api.call("hello").then(function (info) {
        applyTheme(info);
        api.on("theme", applyTheme);
        return info;
      });
    },
    applyTheme: applyTheme,
  };
  window.gonzbdUI = api;
})();
