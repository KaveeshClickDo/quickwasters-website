// The home page's controls, from the design (main.js). Everything here only improves what the HTML already shows:
// without JavaScript the accordions still open, the reviews scroll sideways, and the quote search still sends the
// postcode to the quote page.
(() => {
	"use strict";

	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

	// The search bar's dropdowns: a button and a list, as in the design; the choice goes in a hidden field.
	const selects = [...document.querySelectorAll("[data-select]")];
	const parts = (select) => ({
		trigger: select.querySelector(".qw-custom-select-trigger"),
		list: select.querySelector(".qw-custom-select-list"),
	});
	const closeSelect = (select) => {
		const { trigger, list } = parts(select);
		list.hidden = true;
		trigger.setAttribute("aria-expanded", "false");
	};
	const openSelect = (select) => {
		selects.forEach((other) => other !== select && closeSelect(other));
		const { trigger, list } = parts(select);
		list.hidden = false;
		trigger.setAttribute("aria-expanded", "true");
		(list.querySelector('[aria-selected="true"]') || list.querySelector("li"))?.focus();
	};
	for (const select of selects) {
		const { trigger, list } = parts(select);
		const value = select.querySelector(".qw-custom-select-value");
		const field = select.querySelector('input[type="hidden"]');
		const options = [...list.querySelectorAll("li")];
		trigger.addEventListener("click", () => (list.hidden ? openSelect(select) : closeSelect(select)));
		const choose = (option) => {
			for (const o of options) {
				o.setAttribute("aria-selected", String(o === option));
				o.classList.toggle("qw-selected", o === option);
			}
			value.textContent = option.textContent;
			if (field) field.value = option.dataset.value ?? option.textContent;
			closeSelect(select);
			trigger.focus();
		};
		options.forEach((option, i) => {
			option.addEventListener("click", () => choose(option));
			option.addEventListener("keydown", (e) => {
				if (e.key === "Enter" || e.key === " ") {
					e.preventDefault();
					choose(option);
				} else if (e.key === "ArrowDown") {
					e.preventDefault();
					options[Math.min(i + 1, options.length - 1)].focus();
				} else if (e.key === "ArrowUp") {
					e.preventDefault();
					options[Math.max(i - 1, 0)].focus();
				} else if (e.key === "Escape") {
					closeSelect(select);
					trigger.focus();
				}
			});
		});
	}
	if (selects.length) {
		document.addEventListener("click", (e) => selects.forEach((s) => !s.contains(e.target) && closeSelect(s)));
		document.addEventListener("keydown", (e) => e.key === "Escape" && selects.forEach(closeSelect));
	}

	// Accordions: one open at a time, also in browsers that don't know <details name>.
	for (const [group, item] of [[".qw-why-accordion", ".qw-why-item"], [".qw-process-steps", ".qw-process-step"], [".qw-faq-accordion", ".qw-faq-item"]]) {
		const items = [...document.querySelectorAll(`${group} ${item}`)];
		for (const opened of items) {
			opened.addEventListener("toggle", () => {
				if (opened.open) items.forEach((other) => other !== opened && (other.open = false));
			});
		}
	}

	// The reviews carousel: arrows, and a dot for each stop.
	for (const root of document.querySelectorAll(".qw-testimonials [data-carousel]")) {
		const track = root.querySelector(".qw-carousel-track");
		const cards = [...track.children];
		const prev = root.querySelector('[data-direction="prev"]');
		const next = root.querySelector('[data-direction="next"]');
		const dots = root.querySelector(".qw-carousel-dots");
		let stops = [0];
		const go = (i) => track.scrollTo({ left: stops[i], behavior: reduced.matches ? "instant" : "smooth" });
		const current = () => stops.reduce((best, x, i) => (Math.abs(x - track.scrollLeft) < Math.abs(stops[best] - track.scrollLeft) ? i : best), 0);
		const sync = () => {
			const i = current();
			prev.disabled = i === 0;
			next.disabled = i === stops.length - 1;
			[...dots.children].forEach((dot, j) => dot.setAttribute("aria-current", String(i === j)));
		};
		const layout = () => {
			const max = Math.max(0, track.scrollWidth - track.clientWidth);
			stops = [0];
			for (const card of cards) {
				const x = Math.min(max, Math.max(0, card.offsetLeft - cards[0].offsetLeft));
				if (x - stops[stops.length - 1] > 2) stops.push(x);
			}
			if (max - stops[stops.length - 1] > 2) stops.push(max);
			dots.replaceChildren(...stops.map((_, i) => {
				const dot = document.createElement("button");
				dot.type = "button";
				dot.setAttribute("aria-label", `Go to slide ${i + 1}`);
				dot.addEventListener("click", () => go(i));
				return dot;
			}));
			sync();
		};
		prev.addEventListener("click", () => go(Math.max(0, current() - 1)));
		next.addEventListener("click", () => go(Math.min(stops.length - 1, current() + 1)));
		track.addEventListener("scroll", sync, { passive: true });
		new ResizeObserver(layout).observe(track);
		layout();
	}

	// Videos load from YouTube only when played. In the showcase, every card plays in the big one.
	const cards = [...document.querySelectorAll(".qw-video-card")];
	const close = (card, focus) => {
		const player = card.querySelector(".qw-video-player");
		const play = card.querySelector(".qw-video-play");
		player.replaceChildren();
		player.hidden = true;
		play.hidden = false;
		if (focus) play.focus();
	};
	for (const card of cards) {
		const play = card.querySelector(".qw-video-play");
		play.addEventListener("click", () => {
			const target = card.closest(".qw-showcase")?.querySelector(".qw-showcase-main-card") || card;
			cards.forEach((other) => close(other, false));
			const url = new URL(card.dataset.videoUrl);
			url.searchParams.set("autoplay", "1");
			url.searchParams.set("playsinline", "1");
			url.searchParams.set("rel", "0");
			const frame = document.createElement("iframe");
			frame.src = url.href;
			frame.title = play.getAttribute("aria-label").replace(/^Play /, "");
			frame.allow = "accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share";
			frame.allowFullscreen = true;
			frame.referrerPolicy = "strict-origin-when-cross-origin";
			const shut = document.createElement("button");
			shut.type = "button";
			shut.textContent = "×";
			shut.setAttribute("aria-label", "Close video");
			shut.addEventListener("click", () => {
				close(target, false);
				play.focus();
			});
			const player = target.querySelector(".qw-video-player");
			player.replaceChildren(frame, shut);
			player.hidden = false;
			target.querySelector(".qw-video-play").hidden = true;
			shut.focus({ preventScroll: true });
			if (target !== card) target.scrollIntoView({ block: "center", behavior: reduced.matches ? "instant" : "smooth" });
		});
		card.addEventListener("keydown", (e) => {
			if (e.key === "Escape" && !card.querySelector(".qw-video-player").hidden) close(card, true);
		});
	}
})();
