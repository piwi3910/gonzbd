// gonzbd-ui.js: the other end of gonzbd's bridge, for a plugin's page or panel.
//
// A page runs in a sandboxed frame (no origin, no cookies, no access to gonzbd's own page and no network of
// its own), so everything it can do goes through the bridge. Copy this file into your ui folder: a page may
// only load scripts from its own folder.
//
// The bridge speaks over a MessageChannel. When the page has loaded, gonzbd posts one message
// { gonzbd: "gonzbd:init" } to the window with a port; every request and answer goes over that port. A page
// that gonzbd did not load itself (the frame was navigated away) never gets a port, and a request posted to
// the parent window is never answered. Calls made before the port arrives wait for it.
//
//   gonzbdUI.ready().then(function (info) { ... })   hello: capabilities, theme, locale, context
//   gonzbdUI.call("storage.get", { key: "seen" })    a call of the bridge, resolves with its result
//   gonzbdUI.on("theme", function (theme) { ... })   the theme or the language changed
//
// Methods: jobs.get, jobs.change, storage.get|set|delete|list, http.fetch, log (each needs its capability),
// and info, theme.get, locale.get, resize ({height}, panels only), navigate ({path}) and open ({url}, an
// http or https address in a new tab, from a click) for everyone.
(function () {
  "use strict";
  var next = 0;
  var waiting = {};
  var handlers = {};
  var port = null;
  var queued = [];

  function post(msg) {
    var m = Object.assign({ gonzbd: 1 }, msg);
    if (port) port.postMessage(m);
    else queued.push(m);
  }

  function onPortMessage(ev) {
    var m = ev.data;
    if (!m || m.gonzbd !== 1) return;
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
  }

  window.addEventListener("message", function (ev) {
    var m = ev.data;
    // Only the first init, only from the window that framed this page.
    if (
      port ||
      ev.source !== parent ||
      !m ||
      m.gonzbd !== "gonzbd:init" ||
      !ev.ports ||
      !ev.ports[0]
    )
      return;
    port = ev.ports[0];
    port.onmessage = onPortMessage;
    queued.splice(0).forEach(function (q) {
      port.postMessage(q);
    });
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
