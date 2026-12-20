// The message field's character counter: a plain progressive enhancement;
// the browser's maxlength and the existing server submission stay unchanged.
(() => {
  for (const field of document.querySelectorAll(".qw-reach-field")) {
    const textarea = field.querySelector("textarea[maxlength]");
    const counter = field.querySelector(".qw-reach-counter");
    if (!textarea || !counter) continue;

    const limit = textarea.maxLength;
    const sync = () => { counter.textContent = `${textarea.value.length} / ${limit}`; };
    textarea.addEventListener("input", sync);
    textarea.addEventListener("change", sync);
    window.addEventListener("pageshow", sync);
    sync();
  }
})();

// Contact details: the homepage showcase's once-only, staggered reveal.
// Keyboard focus reveals immediately; motion preferences are honoured.
(() => {
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  if (reduced.matches || !("IntersectionObserver" in window)) return;

  for (const card of document.querySelectorAll(".qw-reach-details-card")) {
    const rows = [...card.querySelectorAll(".qw-reach-details-list li")];
    if (!rows.length) continue;

    let observer;
    const reveal = (row, skip = false, delay = 0) => {
      if (skip) row.classList.add("qw-reach-skip");
      if (row.classList.contains("qw-reach-seen")) return;
      row.style.setProperty("--qw-reach-delay", delay + "ms");
      row.classList.add("qw-reach-seen");
      observer.unobserve(row);
    };

    observer = new IntersectionObserver(entries => {
      entries.filter(entry => entry.isIntersecting)
        .sort((a, b) => rows.indexOf(a.target) - rows.indexOf(b.target))
        .forEach((entry, index) => reveal(entry.target, false, window.innerWidth <= 560 ? 0 : index * 90));
    }, { threshold: .12 });

    card.classList.add("qw-reach-motion");
    rows.forEach(row => {
      observer.observe(row);
      row.addEventListener("focusin", () => reveal(row, true), { once: true });
      if (row.contains(document.activeElement)) reveal(row, true);
    });

    const stopMotion = () => {
      if (!reduced.matches) return;
      observer.disconnect();
      card.classList.remove("qw-reach-motion");
      if (reduced.removeEventListener) reduced.removeEventListener("change", stopMotion);
      else if (reduced.removeListener) reduced.removeListener(stopMotion);
    };
    if (reduced.addEventListener) reduced.addEventListener("change", stopMotion);
    else if (reduced.addListener) reduced.addListener(stopMotion);
  }
})();