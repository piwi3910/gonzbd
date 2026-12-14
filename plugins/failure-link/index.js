/* global gonzbd */
/* exported onEvent */
// failure-link: when a job fails, find the page of the indexer the release came from and
// keep the address, so the job's details can offer a link to it.
//
// Where the indexer comes from, in this order:
//   1. a meta tag of the NZB that names it (the tags listed in the settings, "indexer" by default);
//   2. the host the NZB was fetched from, when the job was added by address.
// Each is looked up in the address templates of the settings ("host = template"). With no
// template for it, the home page of a host is used, unless the settings say not to.
//
// The addresses are kept in the plugin's storage under "links", newest last, at most MAX_LINKS.

let MAX_LINKS = 150;

function norm(host) {
  return String(host || "")
    .trim()
    .toLowerCase()
    .replace(/^www\./, "")
    .replace(/:\d+$/, "");
}

// parseTemplates reads "host = https://…{name}…" entries; the others are returned in bad.
function parseTemplates(list) {
  let out = [];
  let bad = [];
  (list || []).forEach(function (line) {
    let m = /^\s*([A-Za-z0-9.*-]+(?::\d+)?)\s*=\s*(https?:\/\/\S+)\s*$/.exec(
      String(line),
    );
    if (m) out.push({ host: norm(m[1]), template: m[2] });
    else bad.push(String(line));
  });
  return { templates: out, bad: bad };
}

// expand fills the placeholders of a template: {name} is the release name, {host} the
// host, {meta.key} the first value of a meta tag of the NZB. Each is escaped for an address.
function expand(template, job, host) {
  return template.replace(/\{([A-Za-z0-9._-]+)\}/g, function (_, key) {
    if (key === "name") return encodeURIComponent(job.name || "");
    if (key === "host") return encodeURIComponent(host || "");
    if (key.indexOf("meta.") === 0) {
      let v = (job.meta || {})[key.slice(5).toLowerCase()];
      return encodeURIComponent((v && v[0]) || "");
    }
    return "";
  });
}

function looksLikeHost(s) {
  return /^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+(:\d+)?$/.test(s);
}

// resolve returns { url, label } for the job, or null when no indexer is known.
function resolve(job, settings) {
  let keys =
    settings.meta_keys && settings.meta_keys.length
      ? settings.meta_keys
      : ["indexer"];
  let candidates = [];
  keys.forEach(function (k) {
    let v = (job.meta || {})[String(k).toLowerCase()];
    if (v && v[0]) candidates.push({ label: v[0], key: norm(v[0]) });
  });
  if (job.source_host)
    candidates.push({ label: job.source_host, key: norm(job.source_host) });
  if (candidates.length === 0) return null;

  let parsed = parseTemplates(settings.templates);
  parsed.bad.forEach(function (line) {
    console.warn("ignored template, it is not 'host = https://…': " + line);
  });
  for (let i = 0; i < candidates.length; i++) {
    let c = candidates[i];
    for (let j = 0; j < parsed.templates.length; j++) {
      if (parsed.templates[j].host === c.key) {
        return {
          url: expand(parsed.templates[j].template, job, c.label),
          label: c.label,
        };
      }
    }
  }
  if (settings.fallback_home !== false) {
    for (let k = 0; k < candidates.length; k++) {
      if (looksLikeHost(candidates[k].label)) {
        return {
          url: "https://" + candidates[k].label + "/",
          label: candidates[k].label,
        };
      }
    }
  }
  return { url: "", label: candidates[0].label };
}

function remember(id, link) {
  let all = [];
  try {
    all = JSON.parse(gonzbd.kv.get("links") || "[]");
  } catch {
    all = [];
  }
  all = all.filter(function (l) {
    return l.id !== id;
  });
  all.push({ id: id, url: link.url, label: link.label });
  if (all.length > MAX_LINKS) all = all.slice(all.length - MAX_LINKS);
  gonzbd.kv.set("links", JSON.stringify(all));
}

function onEvent(event) {
  if (event.type !== "job.failed" || !event.job || !event.job.id) return;
  let id = event.job.id;
  let job = gonzbd.job.get(id, true);
  let link = resolve(job, gonzbd.settings.get() || {}) || {
    url: "",
    label: "",
  };
  remember(id, link);
  console.info(
    link.url
      ? "job " + id + ": indexer page " + link.url
      : "job " + id + ": no indexer page known",
  );
}
