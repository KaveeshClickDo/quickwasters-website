// About — Our Goal: reveal only the four feature rows, once, as they enter view.
(() => {
	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
	if (reduced.matches || !("IntersectionObserver" in window)) return;

	for (const section of document.querySelectorAll(".qw-about-goal")) {
		const points = [...section.querySelectorAll(".qw-about-goal-point")];
		const observer = new IntersectionObserver((entries) => {
			const visible = entries.filter(entry => entry.isIntersecting)
				.sort((a, b) => points.indexOf(a.target) - points.indexOf(b.target));

			visible.forEach((entry, index) => {
				entry.target.style.setProperty("--qw-goal-delay", `${index * 90}ms`);
				entry.target.classList.add("qw-about-goal-revealed");
				observer.unobserve(entry.target);
			});
		}, { threshold: .2 });

		points.forEach(point => observer.observe(point));
	}
})();

// About — Our Goal: load the YouTube player only when requested.
// A normal link works without JS, and remains a channel link until a video URL is supplied.
(() => {
	for (const link of document.querySelectorAll(".qw-about-goal-preview")) {
		let url;
		try {
			url = new URL(link.href);
		} catch {
			continue;
		}

		let id = "";
		const host = url.hostname.toLowerCase();
		if (host === "youtu.be") {
			id = url.pathname.split("/")[1] || "";
		} else if (["www.youtube.com", "youtube.com", "m.youtube.com", "www.youtube-nocookie.com", "youtube-nocookie.com"].includes(host)) {
			id = url.searchParams.get("v") || url.pathname.match(/^\/(?:embed|shorts)\/([\w-]+)/)?.[1] || "";
		}
		if (!/^[\w-]{11}$/.test(id)) continue;

		const title = "Licensed Waste Disposal Company in London";
		const poster = link.querySelector(".qw-about-goal-poster");
		const label = link.querySelector(".qw-about-goal-video-title");
		const frame = link.closest(".qw-about-goal-video");
		if (!poster || !label || !frame) continue;

		link.setAttribute("aria-label", `Play video: ${title}`);
		label.textContent = title;
		const image = document.createElement("img");
		image.alt = "";
		image.loading = "lazy";
		image.decoding = "async";
		image.src = `https://i.ytimg.com/vi/${id}/hqdefault.jpg`;
		image.addEventListener("error", () => image.remove(), { once: true });
		poster.append(image);

		link.addEventListener("click", event => {
			if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
			event.preventDefault();

			const iframe = document.createElement("iframe");
			iframe.title = title;
			iframe.src = `https://www.youtube-nocookie.com/embed/${id}?autoplay=1&rel=0`;
			iframe.allow = "accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share";
			iframe.referrerPolicy = "strict-origin-when-cross-origin";
			iframe.allowFullscreen = true;
			frame.replaceChildren(iframe);
			iframe.focus();
		});
	}
})();

// About — customer video testimonials: reuse the homepage's click-to-play,
// one active video, close button, Escape and focus restoration behaviour.
(() => {
  for (const section of document.querySelectorAll(".qw-about-testimonials")) {
    const cards = [...section.querySelectorAll(".qw-about-testimonial-card")];

    const close = (card, focus = false) => {
      const player = card.querySelector(".qw-about-testimonial-player");
      const play = card.querySelector(".qw-about-testimonial-play");
      if (!player || !play) return;
      player.replaceChildren();
      player.hidden = true;
      play.hidden = false;
      if (focus) play.focus({ preventScroll: true });
    };

    for (const card of cards) {
      const play = card.querySelector(".qw-about-testimonial-play");
      const player = card.querySelector(".qw-about-testimonial-player");
      const poster = card.querySelector(".qw-about-testimonial-poster");
      const label = card.querySelector(".qw-about-testimonial-caption strong");
      if (!play || !player || !poster || !label) continue;

      let url;
      try { url = new URL(play.href); } catch { continue; }
      let id = "";
      const host = url.hostname.toLowerCase();
      if (host === "youtu.be") {
        id = url.pathname.split("/")[1] || "";
      } else if (["www.youtube.com", "youtube.com", "m.youtube.com",
        "www.youtube-nocookie.com", "youtube-nocookie.com"].includes(host)) {
        id = url.searchParams.get("v") || url.pathname.match(/^\/(?:embed|shorts)\/([\w-]+)/)?.[1] || "";
      }

      // A channel link remains a normal link until the real video URL is supplied.
      if (!/^[\w-]{11}$/.test(id)) continue;

      const title = label.textContent.trim();
      play.setAttribute("aria-label", "Play " + title);
      const img = document.createElement("img");
      img.alt = "";
      img.loading = "lazy";
      img.decoding = "async";
      img.src = "https://i.ytimg.com/vi/" + id + "/hqdefault.jpg";
      img.addEventListener("error", () => img.remove(), { once: true });
      poster.append(img);

      play.addEventListener("click", event => {
        if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        cards.forEach(other => close(other));

        const iframe = document.createElement("iframe");
        iframe.src = "https://www.youtube-nocookie.com/embed/" + id + "?autoplay=1&playsinline=1&rel=0";
        iframe.title = title;
        iframe.allow = "accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share";
        iframe.allowFullscreen = true;
        iframe.referrerPolicy = "strict-origin-when-cross-origin";

        const shut = document.createElement("button");
        shut.type = "button";
        shut.textContent = "×";
        shut.setAttribute("aria-label", "Close video");
        shut.addEventListener("click", () => close(card, true));

        player.replaceChildren(iframe, shut);
        player.hidden = false;
        play.hidden = true;
        shut.focus({ preventScroll: true });
      });

      card.addEventListener("keydown", event => {
        if (event.key === "Escape" && !player.hidden) close(card, true);
      });
    }
  }
})();

// About — customer videos: use the homepage showcase reveal (once),
// with 120ms spacing, immediate mobile/keyboard reveal, and reduced-motion support.
(() => {
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  if (reduced.matches || !("IntersectionObserver" in window)) return;

  for (const section of document.querySelectorAll(".qw-about-testimonials")) {
    const cards = [...section.querySelectorAll(".qw-about-testimonial-card")];
    if (!cards.length) continue;

    let observer;
    const reveal = (card, skip = false) => {
      if (skip) card.classList.add("qw-about-testimonial-skip");
      if (card.classList.contains("qw-about-testimonial-seen")) return;
      const delay = window.innerWidth <= 560 ? 0 : cards.indexOf(card) * 120;
      card.style.setProperty("--qw-about-testimonial-delay", delay + "ms");
      card.classList.add("qw-about-testimonial-seen");
      observer.unobserve(card);
    };

    observer = new IntersectionObserver(entries => {
      entries.filter(entry => entry.isIntersecting)
        .sort((a, b) => cards.indexOf(a.target) - cards.indexOf(b.target))
        .forEach(entry => reveal(entry.target));
    }, { threshold: .12 });

    section.classList.add("qw-about-testimonials-motion");
    cards.forEach(card => {
      observer.observe(card);
      card.addEventListener("focusin", () => reveal(card, true), { once: true });
      if (card.contains(document.activeElement)) reveal(card, true);
    });

    const stopMotion = () => {
      if (!reduced.matches) return;
      observer.disconnect();
      section.classList.remove("qw-about-testimonials-motion");
      if (reduced.removeEventListener) reduced.removeEventListener("change", stopMotion);
      else if (reduced.removeListener) reduced.removeListener(stopMotion);
    };
    if (reduced.addEventListener) reduced.addEventListener("change", stopMotion);
    else if (reduced.addListener) reduced.addListener(stopMotion);
  }
})();