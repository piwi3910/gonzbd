/* global gonzbdUI */
// The panel of js-hello in the job page: the context tells which job it is about, jobs.get (capability
// "job.read") reads it, and resize makes the frame as tall as the text.

gonzbdUI
  .ready()
  .then(function (info) {
    var id = info.context && info.context.job;
    if (!id) throw new Error("this panel needs a job");
    return gonzbdUI.call("jobs.get", { id: id });
  })
  .then(function (job) {
    document.getElementById("line").textContent = job.name;
    document.getElementById("state").textContent =
      job.category + " · " + job.state;
    return gonzbdUI.call("resize", {
      height: document.documentElement.scrollHeight,
    });
  })
  .catch(function (e) {
    document.getElementById("line").textContent = e.message;
  });
