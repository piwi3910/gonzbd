/* global gonzbdUI */
// The panel of the tagging plugin in the details of a job. The service answered with the job's tags when
// the job was added and gonzbd kept them in the plugin's storage under "tags.<job id>"; the panel reads them.

let TEXT = {
  en: {
    none: "This job has no tags: no rule matched it, or it was added before this plugin was switched on.",
  },
  nl: {
    none: "Deze job heeft geen tags: geen regel paste erop, of hij is toegevoegd voordat deze plug-in aanstond.",
  },
};

function pick(locale) {
  return TEXT[String(locale || "en").slice(0, 2)] || TEXT.en;
}

// show draws the tags, or says there are none.
function show(root, t, tags) {
  root.textContent = "";
  if (tags.length === 0) {
    let p = document.createElement("p");
    p.className = "muted";
    p.textContent = t.none;
    root.appendChild(p);
    return;
  }
  let ul = document.createElement("ul");
  tags.forEach(function (tag) {
    let li = document.createElement("li");
    li.textContent = tag;
    ul.appendChild(li);
  });
  root.appendChild(ul);
}

gonzbdUI
  .ready()
  .then(function (info) {
    let id = info.context && info.context.job;
    if (!id) throw new Error("this panel needs a job");
    return gonzbdUI
      .call("storage.get", { key: "tags." + id })
      .then(function (r) {
        let tags = [];
        if (r && r.found) {
          try {
            let parsed = JSON.parse(r.value);
            if (Array.isArray(parsed)) tags = parsed.map(String);
          } catch {
            tags = [];
          }
        }
        let render = function (locale) {
          show(document.getElementById("root"), pick(locale), tags);
          return gonzbdUI.call("resize", {
            height: document.documentElement.scrollHeight,
          });
        };
        gonzbdUI.on("locale", function (d) {
          render(d && d.locale);
        });
        return render(info.locale);
      });
  })
  .catch(function (e) {
    document.getElementById("root").textContent = e.message;
  });
