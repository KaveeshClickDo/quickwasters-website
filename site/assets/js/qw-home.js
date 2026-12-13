// The home page's extras. Everything here only improves what the HTML already shows:
// with JavaScript off, the accordions still open, the reviews scroll sideways,
// and the video link opens the YouTube channel.
(() => {
	"use strict";

	const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)");

	// Accordions: one open at a time, also in browsers that don't know <details name>.
	if (!("name" in HTMLDetailsElement.prototype)) {
		document.addEventListener("toggle", (event) => {
			const opened = event.target;
			if (!(opened instanceof HTMLDetailsElement) || !opened.open) return;
			const name = opened.getAttribute("name");
			if (!name || !opened.closest("main")) return;
			for (const other of document.querySelectorAll("main details[name]")) {
				if (other !== opened && other.getAttribute("name") === name) other.open = false;
			}
		}, true);
	}

	// Long reviews: show the first lines and a "Read more" button.
	const parts = [...document.querySelectorAll(".qw-review-quote, .qw-review-reply")];
	parts.forEach((el) => el.classList.add("qw-clamp"));
	const long = new Set(parts.filter((el) => el.scrollHeight > el.clientHeight + 2));
	const cards = new Map();
	for (const el of parts) {
		if (!long.has(el)) {
			el.classList.remove("qw-clamp");
			continue;
		}
		const card = el.closest(".qw-review");
		if (!cards.has(card)) cards.set(card, []);
		cards.get(card).push(el);
	}
	for (const clamped of cards.values()) {
		const button = document.createElement("button");
		button.type = "button";
		button.className = "qw-review-toggle";
		button.textContent = "Read more";
		button.setAttribute("aria-expanded", "false");
		clamped[clamped.length - 1].after(button);
		button.addEventListener("click", () => {
			const open = button.getAttribute("aria-expanded") !== "true";
			clamped.forEach((el) => el.classList.toggle("qw-clamp", !open));
			button.setAttribute("aria-expanded", String(open));
			button.textContent = open ? "Show less" : "Read more";
		});
	}

	// Carousels: previous and next buttons, turned off at either end.
	for (const carousel of document.querySelectorAll("[data-carousel]")) {
		const track = carousel.querySelector(".qw-carousel-track");
		const controls = carousel.querySelector(".qw-carousel-controls");
		if (!track || !controls) continue;
		const prev = controls.querySelector('[data-direction="prev"]');
		const next = controls.querySelector('[data-direction="next"]');
		const update = () => {
			const max = track.scrollWidth - track.clientWidth;
			controls.hidden = max <= 3;
			prev.disabled = track.scrollLeft <= 3;
			next.disabled = track.scrollLeft >= max - 3;
		};
		const move = (direction) => {
			track.scrollBy({
				left: direction * track.clientWidth,
				behavior: reduceMotion.matches ? "auto" : "smooth",
			});
		};
		prev.addEventListener("click", () => move(-1));
		next.addEventListener("click", () => move(1));
		let frame = 0;
		const schedule = () => {
			if (!frame) frame = requestAnimationFrame(() => {
				frame = 0;
				update();
			});
		};
		track.addEventListener("scroll", schedule, { passive: true });
		window.addEventListener("resize", schedule);
		update();
	}

	// Video: the link opens YouTube; a plain click plays the channel's uploads here instead.
	for (const box of document.querySelectorAll(".qw-video[data-embed]")) {
		const link = box.querySelector(".qw-video-play");
		if (!link) continue;
		link.addEventListener("click", (event) => {
			if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
			event.preventDefault();
			const src = new URL(box.dataset.embed);
			src.searchParams.set("autoplay", "1");
			src.searchParams.set("playsinline", "1");
			src.searchParams.set("rel", "0");
			const player = document.createElement("iframe");
			player.src = src.href;
			player.title = "Quick Wasters videos on YouTube";
			player.allow = "accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share";
			player.allowFullscreen = true;
			player.referrerPolicy = "strict-origin-when-cross-origin";
			link.replaceWith(player);
			player.focus();
		});
	}
})();
