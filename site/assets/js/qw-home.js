// The home page's controls, from the design (main.js). Everything here only improves what the HTML already shows:
// without JavaScript the accordions still open, the reviews scroll sideways, the gallery shows its photos and the quote
// search still sends the postcode to the quote page.
(() => {
	"use strict";

	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

	// The search field's placeholder cycles through a few examples instead of showing only one hint. It pauses
	// while the field has focus (so it doesn't change under someone reading or editing it), while the tab is
	// hidden, and for visitors who ask for less motion (the first, plainest example then just stays put).
	const searchInput = document.querySelector(".qw-search-bar input[name=search]");
	if (searchInput) {
		const examples = ["Enter Postcode or Waste Type", "Try SW1A 1AA", "E.g. Sofa Removal", "E.g. House Clearance"];
		let i = 0;
		let timer = null;
		const stop = () => {
			clearInterval(timer);
			timer = null;
		};
		const start = () => {
			stop();
			if (reduced.matches || document.hidden || document.activeElement === searchInput) return;
			timer = setInterval(() => {
				i = (i + 1) % examples.length;
				searchInput.placeholder = examples[i];
			}, 2600);
		};
		start();
		searchInput.addEventListener("focus", stop);
		searchInput.addEventListener("blur", start);
		document.addEventListener("visibilitychange", start);
		reduced.addEventListener("change", start);
	}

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

	// Accordions: one open at a time, sliding open and shut as in the design (at once for visitors who ask for less
	// motion). Without this script each <details> still opens and closes.
	for (const [group, item] of [[".qw-why-accordion", ".qw-why-item"], [".qw-process-steps", ".qw-process-step"], [".qw-faq-accordion", ".qw-faq-item"]]) {
		const items = [...document.querySelectorAll(`${group} ${item}`)];
		const motion = new Map(); // each item's running animation, and whether it opens or shuts it
		const slide = (el, open) => {
			const summary = el.querySelector(":scope > summary");
			motion.get(el)?.run.cancel();
			el.style.overflow = "hidden";
			const from = `${el.offsetHeight}px`;
			if (open) {
				el.style.height = from;
				el.open = true;
			}
			const to = `${open ? el.scrollHeight : summary.offsetHeight}px`;
			const run = el.animate({ height: [from, to] }, { duration: 250, easing: "ease-out" });
			motion.set(el, { run, open });
			run.onfinish = () => {
				el.open = open;
				motion.delete(el);
				el.style.height = el.style.overflow = "";
			};
		};
		for (const el of items) {
			el.querySelector(":scope > summary").addEventListener("click", (e) => {
				e.preventDefault();
				const running = motion.get(el);
				const opening = running ? !running.open : !el.open; // a second press while it moves turns it back
				if (reduced.matches) {
					if (opening) items.forEach((other) => other !== el && (other.open = false));
					el.open = opening;
					return;
				}
				if (opening) items.forEach((other) => other !== el && other.open && slide(other, false));
				slide(el, opening);
			});
		}
	}

	// The reviews carousel: arrows and a dot for each stop. As in the design, it moves on by itself every 4 seconds while
	// it's on screen; it waits while the pointer or the keyboard is on it, when the tab is hidden and for visitors who ask
	// for less motion, and its pause button stops it for good (anything that moves by itself needs one).
	for (const root of document.querySelectorAll(".qw-testimonials [data-carousel]")) {
		const track = root.querySelector(".qw-carousel-track");
		const cards = [...track.children];
		const prev = root.querySelector('[data-direction="prev"]');
		const next = root.querySelector('[data-direction="next"]');
		const dots = root.querySelector(".qw-carousel-dots");
		let stops = [0];
		let dotButtons = [];
		const go = (i) => track.scrollTo({ left: stops[i], behavior: reduced.matches ? "instant" : "smooth" });
		const current = () => stops.reduce((best, x, i) => (Math.abs(x - track.scrollLeft) < Math.abs(stops[best] - track.scrollLeft) ? i : best), 0);
		const sync = () => {
			const i = current();
			prev.disabled = i === 0;
			next.disabled = i === stops.length - 1;
			dotButtons.forEach((dot, j) => dot.setAttribute("aria-current", String(i === j)));
		};

		const pause = document.createElement("button");
		pause.type = "button";
		pause.className = "qw-carousel-pause";
		pause.innerHTML = '<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path class="qw-pause-icon" d="M7 5h3v14H7zM14 5h3v14h-3z"/><path class="qw-play-icon" d="M8 5v14l11-7z"/></svg>';
		let timer = null;
		let paused = false; // by its button
		let held = false; // the pointer or the keyboard is on it
		let seen = false; // it's on screen
		const stop = () => {
			clearInterval(timer);
			timer = null;
		};
		const start = () => {
			stop();
			pause.hidden = reduced.matches;
			if (paused || held || !seen || reduced.matches || document.hidden) return;
			timer = setInterval(() => {
				const i = current();
				go(i >= stops.length - 1 ? 0 : i + 1);
			}, 4000);
		};
		const label = () => {
			pause.setAttribute("aria-pressed", String(paused));
			pause.setAttribute("aria-label", paused ? "Play the reviews" : "Pause the reviews");
		};
		label();
		pause.addEventListener("click", () => {
			paused = !paused;
			label();
			if (!paused) held = false;
			start();
		});
		root.addEventListener("pointerenter", () => {
			held = true;
			stop();
		});
		root.addEventListener("pointerleave", () => {
			held = false;
			start();
		});
		root.addEventListener("focusin", () => {
			held = true;
			stop();
		});
		root.addEventListener("focusout", (e) => {
			if (root.contains(e.relatedTarget)) return;
			held = false;
			start();
		});
		document.addEventListener("visibilitychange", start);
		reduced.addEventListener("change", start);
		new IntersectionObserver(([entry]) => {
			seen = entry.isIntersecting;
			start();
		}, { threshold: 0.2 }).observe(root);

		const layout = () => {
			const max = Math.max(0, track.scrollWidth - track.clientWidth);
			stops = [0];
			for (const card of cards) {
				const x = Math.min(max, Math.max(0, card.offsetLeft - cards[0].offsetLeft));
				if (x - stops[stops.length - 1] > 2) stops.push(x);
			}
			if (max - stops[stops.length - 1] > 2) stops.push(max);
			dotButtons = stops.map((_, i) => {
				const dot = document.createElement("button");
				dot.type = "button";
				dot.setAttribute("aria-label", `Go to slide ${i + 1}`);
				dot.addEventListener("click", () => go(i));
				return dot;
			});
			dots.replaceChildren(pause, ...dotButtons);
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
	// "Cleared today": each photo's before and after, as in the design. A mouse resting on a photo shows them over the
	// gallery; a press opens them in a dialog (Esc, its close button or a click outside shuts it). The page names them in a
	// <template> in each photo's button, so they load only then.
	const grid = document.querySelector(".qw-clearance-grid");
	if (grid) {
		const photos = [...grid.querySelectorAll("button[data-clearance]")];
		const hover = window.matchMedia("(hover: hover) and (pointer: fine)");
		const loads = new Map();
		const preview = document.createElement("div");
		preview.className = "qw-clearance-preview";
		preview.setAttribute("aria-hidden", "true");
		preview.innerHTML = '<p class="qw-clearance-preview-heading"></p><div class="qw-clearance-preview-images"></div>';
		grid.append(preview);
		const dialog = document.createElement("dialog");
		dialog.className = "qw-clearance-preview-dialog";
		dialog.setAttribute("aria-labelledby", "qw-clearance-dialog-title");
		dialog.innerHTML = '<div class="qw-clearance-dialog-header"><h3 class="qw-clearance-preview-heading" id="qw-clearance-dialog-title"></h3><button type="button" class="qw-clearance-dialog-close" aria-label="Close image preview">&times;</button></div><div class="qw-clearance-preview-images"></div>';
		document.body.append(dialog);
		const versions = new WeakMap();
		let opener = null;
		let timer;
		const title = (photo) => photo.dataset.clearance.replace(/-/g, " ").replace(/^./, (c) => c.toUpperCase()) + " clearance";
		const pair = (photo) => [...(photo.querySelector(".qw-clearance-pair")?.content.querySelectorAll("img") || [])];
		const load = (img) => {
			const key = img.getAttribute("src");
			if (!loads.has(key)) {
				loads.set(key, new Promise((resolve) => {
					const image = document.importNode(img);
					image.onload = () => resolve(true);
					image.onerror = () => resolve(false);
				}));
			}
			return loads.get(key);
		};
		const figure = (img, label) => {
			const fig = document.createElement("figure");
			const image = document.importNode(img);
			image.removeAttribute("loading");
			fig.append(image);
			if (label) {
				const cap = document.createElement("figcaption");
				cap.textContent = label;
				fig.append(cap);
			}
			return fig;
		};
		const render = (target, photo) => {
			const version = (versions.get(target) || 0) + 1;
			versions.set(target, version);
			target.querySelector(".qw-clearance-preview-heading").textContent = title(photo);
			const images = target.querySelector(".qw-clearance-preview-images");
			const [before, after] = pair(photo);
			images.classList.add("qw-is-combined");
			images.replaceChildren(figure(photo.querySelector(":scope > img"), ""));
			if (!before || !after) return;
			Promise.all([load(before), load(after)]).then(([a, b]) => {
				if (versions.get(target) !== version || !a || !b) return;
				images.classList.remove("qw-is-combined");
				images.replaceChildren(figure(before, "Before"), figure(after, "After"));
			});
		};
		const hide = () => {
			clearTimeout(timer);
			preview.classList.remove("qw-is-visible");
		};
		for (const photo of photos) {
			photo.addEventListener("pointerenter", (e) => {
				if (!hover.matches || e.pointerType === "touch" || dialog.open) return;
				clearTimeout(timer);
				timer = setTimeout(() => {
					render(preview, photo);
					preview.classList.add("qw-is-visible");
				}, 160);
			});
			photo.addEventListener("pointerleave", hide);
			photo.addEventListener("click", () => {
				hide();
				opener = photo;
				render(dialog, photo);
				dialog.showModal();
			});
		}
		grid.addEventListener("pointerleave", hide);
		hover.addEventListener("change", hide);
		dialog.querySelector(".qw-clearance-dialog-close").addEventListener("click", () => dialog.close());
		dialog.addEventListener("click", (e) => {
			if (e.target !== dialog) return;
			const r = dialog.getBoundingClientRect();
			if (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom) dialog.close();
		});
		dialog.addEventListener("close", () => {
			opener?.focus({ preventScroll: true });
			opener = null;
		});
		document.addEventListener("keydown", (e) => e.key === "Escape" && hide());
	}

	// Back to top, once the page has scrolled past its first screen or so.
	const up = document.querySelector(".qw-scroll-top");
	if (up) {
		let ticking = false;
		const update = () => {
			up.classList.toggle("qw-is-visible", window.scrollY > 600);
			ticking = false;
		};
		update();
		window.addEventListener("scroll", () => {
			if (ticking) return;
			ticking = true;
			requestAnimationFrame(update);
		}, { passive: true });
		up.addEventListener("click", () => window.scrollTo({ top: 0, behavior: reduced.matches ? "instant" : "smooth" }));
	}
})();
