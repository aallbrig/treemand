// Docs page outline: mark the entry for the section being read (scroll-spy)
// in both copies of the outline, keep it in view in the wide-screen aside, and
// close the phone menu once an entry is picked. Without this script both
// outlines are plain lists of links.
(() => {
  "use strict";
  var links = Array.prototype.slice.call(document.querySelectorAll(".docs-toc a, .docs-toc-menu a"));
  if (!links.length) return;
  var aside = document.querySelector(".docs-toc");
  var menu = document.querySelector(".docs-toc-menu");

  // One target per heading id, in page order, with every link that points at it.
  var byId = new Map();
  links.forEach((a) => {
    var id = decodeURIComponent(a.hash.slice(1));
    var h = id && document.getElementById(id);
    if (!h) return;
    if (!byId.has(id)) byId.set(id, { heading: h, links: [] });
    byId.get(id).links.push(a);
  });
  var targets = Array.from(byId.values());
  if (!targets.length) return;

  var active = null;
  function mark(t) {
    if (t === active) return;
    if (active) active.links.forEach((a) => { a.removeAttribute("aria-current"); });
    active = t;
    if (!t) return;
    t.links.forEach((a) => { a.setAttribute("aria-current", "location"); });
    // Scroll the aside, never the page, so the marked entry stays visible.
    var a = aside && t.links.find((l) => aside.contains(l));
    if (a && aside.scrollHeight > aside.clientHeight) {
      const top = a.getBoundingClientRect().top - aside.getBoundingClientRect().top + aside.scrollTop;
      if (top < aside.scrollTop || top + a.offsetHeight > aside.scrollTop + aside.clientHeight) {
        aside.scrollTop = top - aside.clientHeight / 3;
      }
    }
  }

  // The current section is the last heading that has reached the top of the
  // viewport (under the sticky header); at the end of the page it is the last
  // one shown, so short final sections can still be marked.
  function update() {
    var shown = targets.filter((t) => t.heading.offsetParent !== null);
    if (!shown.length) return mark(null);
    var root = document.documentElement;
    if (window.innerHeight + window.scrollY >= root.scrollHeight - 2) return mark(shown[shown.length - 1]);
    var line = parseFloat(getComputedStyle(shown[0].heading).scrollMarginTop || "0") + 8;
    var passed = shown.filter((s) => s.heading.getBoundingClientRect().top <= line);
    mark(passed.length ? passed[passed.length - 1] : null);
  }

  var queued = false;
  function schedule() {
    if (queued) return;
    queued = true;
    window.requestAnimationFrame(() => { queued = false; update(); });
  }
  window.addEventListener("scroll", schedule, { passive: true });
  window.addEventListener("resize", schedule);
  window.addEventListener("hashchange", schedule);
  update();

  if (menu) {
    menu.addEventListener("click", (e) => {
      if (e.target.closest?.("a")) menu.open = false;
    });
  }
})();
