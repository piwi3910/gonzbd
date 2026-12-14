/* global gonzbdUI */
// The panel of failure-link in the details of a job. It reads the job's state (job.read) and the address
// the plugin kept when the job failed (storage, kv), and asks the interface to open it (open).

let TEXT = {
  en: {
    notFailed: "Only a failed job has a link to its indexer.",
    noRecord:
      "No link was made for this job: it failed before this plugin was switched on.",
    noIndexer:
      "The indexer of this release is not known. Set the NZB tags that name it, or list its address, in the settings of this plugin.",
    open: "Open the page of {indexer}",
    from: "Indexer: {indexer}",
  },
  nl: {
    notFailed: "Alleen een mislukte job heeft een link naar zijn indexer.",
    noRecord:
      "Voor deze job is geen link gemaakt: hij mislukte voordat deze plug-in aanstond.",
    noIndexer:
      "De indexer van deze release is niet bekend. Stel in de instellingen van deze plug-in de NZB-tags in die hem noemen, of geef zijn adres op.",
    open: "Open de pagina van {indexer}",
    from: "Indexer: {indexer}",
  },
};

function pick(locale) {
  return TEXT[String(locale || "en").slice(0, 2)] || TEXT.en;
}

function fill(s, indexer) {
  return s.replace("{indexer}", indexer);
}

function line(className, text) {
  let p = document.createElement("p");
  p.className = className;
  p.textContent = text;
  return p;
}

// show draws the panel for a job: what the plugin kept for it, or why there is nothing.
function show(root, t, job, links) {
  root.textContent = "";
  if (job.state !== "failed") {
    root.appendChild(line("muted", t.notFailed));
    return;
  }
  let rec = null;
  links.forEach(function (l) {
    if (l.id === job.id) rec = l;
  });
  if (!rec) {
    root.appendChild(line("muted", t.noRecord));
    return;
  }
  if (!rec.url) {
    root.appendChild(line("muted", t.noIndexer));
    if (rec.label) root.appendChild(line("url", fill(t.from, rec.label)));
    return;
  }
  let b = document.createElement("button");
  b.type = "button";
  b.textContent = fill(t.open, rec.label || new URL(rec.url).hostname);
  b.addEventListener("click", function () {
    gonzbdUI.call("open", { url: rec.url }).catch(function () {
      /* an older gonzbd has no open: the address below can be copied */
    });
  });
  root.appendChild(b);
  root.appendChild(line("url", rec.url));
}

gonzbdUI
  .ready()
  .then(function (info) {
    let id = info.context && info.context.job;
    if (!id) throw new Error("this panel needs a job");
    let t = pick(info.locale);
    return Promise.all([
      gonzbdUI.call("jobs.get", { id: id }),
      gonzbdUI.call("storage.get", { key: "links" }),
    ]).then(function (r) {
      let links = [];
      if (r[1] && r[1].found) {
        try {
          links = JSON.parse(r[1].value);
        } catch {
          links = [];
        }
      }
      let render = function (tt) {
        show(document.getElementById("root"), tt, r[0], links);
        return gonzbdUI.call("resize", {
          height: document.documentElement.scrollHeight,
        });
      };
      gonzbdUI.on("locale", function (d) {
        render(pick(d && d.locale));
      });
      return render(t);
    });
  })
  .catch(function (e) {
    document.getElementById("root").textContent = e.message;
  });
