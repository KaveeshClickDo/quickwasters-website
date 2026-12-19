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

	// The reviews carousel: arrows step card by card, dots jump to a page. As in the design, it moves on by itself
	// every 4 seconds while it's on screen; it waits while the pointer or the keyboard is on it, when the tab is
	// hidden and for visitors who ask for less motion.
	for (const root of document.querySelectorAll(".qw-testimonials [data-carousel]")) {
		const track = root.querySelector(".qw-carousel-track");
		const cards = [...track.children];
		const prev = root.querySelector('[data-direction="prev"]');
		const next = root.querySelector('[data-direction="next"]');
		const dots = root.querySelector(".qw-carousel-dots");
		let stops = [0]; // a handful of page positions, for the dots and autoplay
		let cardStops = [0]; // every card's own position, for the arrows
		let dotButtons = [];
		const goTo = (x) => track.scrollTo({ left: x, behavior: reduced.matches ? "instant" : "smooth" });
		const go = (i) => goTo(stops[i]);
		const nearest = (list) => list.reduce((best, x, i) => (Math.abs(x - track.scrollLeft) < Math.abs(list[best] - track.scrollLeft) ? i : best), 0);
		const current = () => nearest(stops);
		const currentCard = () => nearest(cardStops);
		const sync = () => {
			const cardIndex = currentCard();
			prev.disabled = cardIndex === 0;
			next.disabled = cardIndex === cardStops.length - 1;
			const dotIndex = current();
			dotButtons.forEach((dot, j) => dot.setAttribute("aria-current", String(dotIndex === j)));
		};

		let timer = null;
		let held = false; // the pointer or the keyboard is on it
		let seen = false; // it's on screen
		const stop = () => {
			clearInterval(timer);
			timer = null;
		};
		const start = () => {
			stop();
			if (held || !seen || reduced.matches || document.hidden) return;
			timer = setInterval(() => {
				const i = currentCard();
				goTo(cardStops[i >= cardStops.length - 1 ? 0 : i + 1]);
			}, 4000);
		};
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

		const maxDots = 8;
		const layout = () => {
			const max = Math.max(0, track.scrollWidth - track.clientWidth);
			cardStops = [0];
			for (const card of cards) {
				const x = Math.min(max, Math.max(0, card.offsetLeft - cards[0].offsetLeft));
				if (x - cardStops[cardStops.length - 1] > 2) cardStops.push(x);
			}
			if (max - cardStops[cardStops.length - 1] > 2) cardStops.push(max);

			// With more cards than dots would be useful for, spread a fixed number of dots evenly across the
			// full scrollable width instead of one per card, each still snapped to a real card's position.
			if (cardStops.length <= maxDots) {
				stops = cardStops;
			} else {
				stops = [...new Set(Array.from({ length: maxDots }, (_, i) => {
					const target = (max * i) / (maxDots - 1);
					return cardStops.reduce((best, x) => Math.abs(x - target) < Math.abs(best - target) ? x : best);
				}))];
			}
			dotButtons = stops.map((_, i) => {
				const dot = document.createElement("button");
				dot.type = "button";
				dot.setAttribute("aria-label", `Go to slide ${i + 1}`);
				dot.addEventListener("click", () => go(i));
				return dot;
			});
			dots.replaceChildren(...dotButtons);
			sync();
		};
		prev.addEventListener("click", () => goTo(cardStops[Math.max(0, currentCard() - 1)]));
		next.addEventListener("click", () => goTo(cardStops[Math.min(cardStops.length - 1, currentCard() + 1)]));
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

	/* Quick Wasters — clearance gallery (filmstrip dialog, opened by a click). */
	(() => {
		"use strict";

		function initGallery(grid) {
			if (grid.dataset.galleryReady) return;
			const tiles = [...grid.querySelectorAll(".qw-results-photo[data-qw-result]")];
			if (!tiles.length) return;
			grid.dataset.galleryReady = "true";

			const names = {
				driveway: "Driveway clearance", garden: "Garden clearance",
				garage: "Garage clearance", office: "Office clearance",
				"living-room": "Living room clearance", hallway: "Hallway clearance"
			};
			const projects = tiles.map(tile => ({
				tile,
				title: names[tile.dataset.qwResult] || "Waste clearance",
				thumb: tile.querySelector(":scope > img"),
				images: [...(tile.querySelector(".qw-results-pair")?.content.querySelectorAll("img") || [])]
			}));
			let activeIndex = 0;
			let dialogTrigger = null;

			const icons = {
				close: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="m6 6 12 12M18 6 6 18"/></svg>',
				prev: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m15 6-6 6 6 6"/></svg>',
				next: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>'
			};
			function makeDialog() {
				const panel = document.createElement("dialog");
				panel.className = "qw-gallery-panel qw-gallery-dialog";
				panel.setAttribute("aria-label", "Before and after clearance results");
				panel.innerHTML = `
    <div class="qw-gallery-header">
      <h3 class="qw-gallery-title" aria-live="polite"></h3>
      <button type="button" class="qw-gallery-close" aria-label="Close comparison">${icons.close}</button>
    </div>
    <div class="qw-gallery-images"></div>
    <div class="qw-gallery-filmstrip">
      <button type="button" class="qw-gallery-step qw-gallery-prev" aria-label="Previous clearance">${icons.prev}</button>
      <div class="qw-gallery-thumbnails" role="group" aria-label="Choose a clearance result"></div>
      <button type="button" class="qw-gallery-step qw-gallery-next" aria-label="Next clearance">${icons.next}</button>
    </div>`;
				const thumbnailList = panel.querySelector(".qw-gallery-thumbnails");
				const thumbButtons = projects.map((project, index) => {
					const button = document.createElement("button");
					button.type = "button";
					button.className = "qw-gallery-thumb";
					button.setAttribute("aria-label", project.title);
					button.setAttribute("aria-pressed", "false");
					if (project.thumb) {
						const img = project.thumb.cloneNode(false);
						img.alt = "";
						img.removeAttribute("id");
						img.sizes = "64px";
						img.loading = "lazy";
						button.append(img);
					}
					button.addEventListener("click", () => render(panel, index));
					thumbnailList.append(button);
					return button;
				});
				panel.thumbButtons = thumbButtons;
				panel.querySelector(".qw-gallery-prev").addEventListener("click", () => {
					render(panel, (activeIndex + projects.length - 1) % projects.length);
				});
				panel.querySelector(".qw-gallery-next").addEventListener("click", () => {
					render(panel, (activeIndex + 1) % projects.length);
				});
				panel.querySelector(".qw-gallery-close").addEventListener("click", () => closeDialog(panel));
				panel.addEventListener("keydown", event => {
					if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
						event.preventDefault();
						render(panel, (activeIndex + (event.key === "ArrowLeft" ? -1 : 1) + projects.length) % projects.length);
					}
				});
				return panel;
			}
			function render(panel, index) {
				activeIndex = index;
				const project = projects[index];
				panel.querySelector(".qw-gallery-title").textContent = project.title;
				panel.thumbButtons.forEach((button, i) => button.setAttribute("aria-pressed", String(i === index)));
				const images = panel.querySelector(".qw-gallery-images");
				images.replaceChildren();
				const sources = project.images.length === 2 ? project.images : (project.thumb ? [project.thumb] : []);
				images.classList.toggle("qw-gallery-combined", sources.length === 1);
				sources.forEach((source, i) => {
					const figure = document.createElement("figure");
					figure.className = i === 1 ? "qw-gallery-after" : "qw-gallery-before";
					const frame = document.createElement("div");
					frame.className = "qw-gallery-photo-frame";
					const image = source.cloneNode(false);
					image.loading = "eager";
					image.decoding = "async";
					image.sizes = "(max-width: 550px) 45vw, (max-width: 1100px) 40vw, 500px";
					image.addEventListener("error", () => {
						frame.textContent = "Image unavailable";
						frame.classList.add("qw-gallery-image-error");
					}, { once: true });
					frame.append(image);
					const caption = document.createElement("figcaption");
					caption.textContent = sources.length === 1 ? "Before and after" : (i === 0 ? "Before" : "After");
					figure.append(frame, caption);
					images.append(figure);
				});
			}

			const dialog = makeDialog();
			document.body.append(dialog);

			function openDialog(index) {
				dialogTrigger = projects[index].tile;
				render(dialog, index);
				if (typeof dialog.showModal === "function") dialog.showModal();
				else dialog.setAttribute("open", "");
				dialog.querySelector(".qw-gallery-close").focus({ preventScroll: true });
			}
			function closeDialog(panel) {
				if (typeof panel.close === "function") panel.close();
				else {
					panel.removeAttribute("open");
					dialogTrigger?.focus({ preventScroll: true });
				}
			}
			dialog.addEventListener("close", () => dialogTrigger?.focus({ preventScroll: true }));
			dialog.addEventListener("click", event => {
				if (event.target !== dialog) return;
				const rect = dialog.getBoundingClientRect();
				if (event.clientX < rect.left || event.clientX > rect.right ||
					event.clientY < rect.top || event.clientY > rect.bottom) closeDialog(dialog);
			});
			projects.forEach((project, index) => {
				project.tile.addEventListener("click", () => openDialog(index));
			});
		}

		function init() { document.querySelectorAll(".qw-results-grid").forEach(initGallery); }
		if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init, { once: true });
		else init();
	})();

	// Credentials: staggered entry, animated dividers, and one-time counters.
	const credentialSections = document.querySelectorAll(".qw-credentials");
	for (const section of credentialSections) {
		const cards = [...section.querySelectorAll(".qw-credential")];
		if (!cards.length || reduced.matches || !("IntersectionObserver" in window)) continue;

		const pendingFrames = new Map();
		let observer;
		const formatCounter = (el, number) => {
			const decimals = Number(el.dataset.qwDecimals || 0);
			el.textContent = (el.dataset.qwPrefix || "") + number.toFixed(decimals) + (el.dataset.qwSuffix || "");
		};

		function reveal(card) {
			if (card.classList.contains("qw-credential-seen")) return;
			observer.unobserve(card);
			const index = cards.indexOf(card);
			// Each desktop column has a 120ms stagger. On narrower layouts
			// the stagger resets for each row, so lower items reveal on scroll.
			const delay = (window.innerWidth <= 360 ? 0 : window.innerWidth <= 850 ? index % 2 : index) * 120;
			card.style.setProperty("--qw-credential-delay", delay + "ms");
			card.classList.add("qw-credential-seen");

			const el = card.querySelector("[data-qw-counter]");
			if (!el) return; // Registration number remains static.
			const target = Number(el.dataset.qwCounter);
			if (!Number.isFinite(target)) return;
			formatCounter(el, 0);
			const start = performance.now() + delay;
			function tick(now) {
				if (reduced.matches) {
					formatCounter(el, target);
					pendingFrames.delete(el);
					return;
				}
				const progress = Math.max(0, Math.min(1, (now - start) / 1200));
				const eased = 1 - Math.pow(1 - progress, 3);
				formatCounter(el, target * eased);
				if (progress < 1) pendingFrames.set(el, requestAnimationFrame(tick));
				else pendingFrames.delete(el);
			}
			pendingFrames.set(el, requestAnimationFrame(tick));
		}

		observer = new IntersectionObserver(entries => {
			entries.filter(entry => entry.isIntersecting)
				.sort((a, b) => cards.indexOf(a.target) - cards.indexOf(b.target))
				.forEach(entry => reveal(entry.target));
		}, { threshold: .15 });
		section.classList.add("qw-credentials-motion");
		cards.forEach(card => observer.observe(card));

		// If a visitor enables reduced motion while scrolling, complete all
		// values immediately and restore the original static section.
		const finishWithoutMotion = () => {
			if (!reduced.matches) return;
			observer.disconnect();
			pendingFrames.forEach(frame => cancelAnimationFrame(frame));
			pendingFrames.clear();
			cards.forEach(card => {
				card.classList.add("qw-credential-seen");
				const el = card.querySelector("[data-qw-counter]");
				if (el) formatCounter(el, Number(el.dataset.qwCounter));
			});
			section.classList.remove("qw-credentials-motion");
		};
		if (reduced.addEventListener) reduced.addEventListener("change", finishWithoutMotion);
		else if (reduced.addListener) reduced.addListener(finishWithoutMotion);
	}

	// Why Quick Wasters: reveal only the accordion panels, once per page load.
	if (!reduced.matches && "IntersectionObserver" in window) {
		for (const accordion of document.querySelectorAll(".qw-why-accordion")) {
			const panels = [...accordion.querySelectorAll(".qw-why-item")];
			if (!panels.length) continue;

			const observer = new IntersectionObserver(entries => {
				entries
					.filter(entry => entry.isIntersecting)
					.sort((a, b) => panels.indexOf(a.target) - panels.indexOf(b.target))
					.forEach(entry => {
						const panel = entry.target;
						const index = panels.indexOf(panel);
						const delay = (window.innerWidth <= 850 ? Math.min(index, 2) : index) * 85;
						panel.style.setProperty("--qw-why-reveal-delay", delay + "ms");
						panel.classList.add("qw-why-revealed");
						observer.unobserve(panel);
					});
			}, { threshold: 0.12 });

			accordion.classList.add("qw-why-reveal-enabled");
			panels.forEach(panel => {
				observer.observe(panel);

				// Make a panel visible immediately if reached via keyboard.
				panel.addEventListener("focusin", () => {
					panel.classList.add("qw-why-revealed", "qw-why-skip-reveal");
					observer.unobserve(panel);
				}, { once: true });
			});

			const stopMotion = () => {
				if (!reduced.matches) return;
				observer.disconnect();
				accordion.classList.remove("qw-why-reveal-enabled");
			};

			if (reduced.addEventListener) reduced.addEventListener("change", stopMotion);
			else if (reduced.addListener) reduced.addListener(stopMotion);
		}
	}

	// Pricing: lift the white panel, reveal pricing rows, then the information.
	if (!reduced.matches && "IntersectionObserver" in window) {
		for (const section of document.querySelectorAll(".qw-pricing-section")) {
			const panel = section.querySelector(".qw-pricing-panel");
			const info = section.querySelector(".qw-pricing-info");
			const rows = [...section.querySelectorAll(".qw-pricing-table tbody tr")];
			if (!panel || !rows.length) continue;

			const rowStart = 150;
			const rowStagger = 90;
			const rowDuration = 400;
			const sequenceEnd = rowStart + (rows.length - 1) * rowStagger + rowDuration;
			let startedAt = null;
			let observer;

			function revealPanel() {
				if (startedAt !== null) return;
				startedAt = performance.now();
				panel.classList.add("qw-pricing-seen");
				observer.unobserve(panel);
			}

			function revealInfo() {
				if (!info || info.classList.contains("qw-pricing-info-seen")) return;
				revealPanel();
				// On mobile, wait until the information is actually in view.
				const delay = Math.max(0, sequenceEnd - (performance.now() - startedAt));
				info.style.setProperty("--qw-price-info-delay", delay + "ms");
				info.classList.add("qw-pricing-info-seen");
				observer.unobserve(info);
			}

			function stopMotion() {
				observer.disconnect();
				section.classList.remove("qw-pricing-motion");
				panel.removeEventListener("focusin", stopMotion);
				if (reduced.removeEventListener) reduced.removeEventListener("change", onMotionPreference);
				else if (reduced.removeListener) reduced.removeListener(onMotionPreference);
			}

			function onMotionPreference() {
				if (reduced.matches) stopMotion();
			}

			rows.forEach((row, index) => {
				row.style.setProperty("--qw-price-row-delay", (rowStart + index * rowStagger) + "ms");
			});

			observer = new IntersectionObserver(entries => {
				for (const entry of entries) {
					if (!entry.isIntersecting) continue;
					if (entry.target === panel) revealPanel();
					else if (entry.target === info) revealInfo();
				}
			}, { threshold: 0.1 });

			// If focus is already inside, keep the entire table immediately visible.
			if (panel.contains(document.activeElement)) continue;
			section.classList.add("qw-pricing-motion");
			observer.observe(panel);
			if (info) observer.observe(info);
			panel.addEventListener("focusin", stopMotion, { once: true });

			if (reduced.addEventListener) reduced.addEventListener("change", onMotionPreference);
			else if (reduced.addListener) reduced.addListener(onMotionPreference);
		}
	}

	// Process timeline: stagger the three steps and draw the active underline.
	if (!reduced.matches && "IntersectionObserver" in window) {
		for (const group of document.querySelectorAll(".qw-process-steps")) {
			const steps = [...group.querySelectorAll(".qw-process-step")];
			if (!steps.length) continue;
			let observer;

			function reveal(step, skip = false) {
				if (skip) {
					step.classList.add("qw-process-skip-reveal");
					step.style.removeProperty("--qw-process-line-delay");
				}
				if (step.classList.contains("qw-process-seen")) return;

				const delay = steps.indexOf(step) * 130;
				step.style.setProperty("--qw-process-delay", delay + "ms");
				if (step.open && !skip) {
					// Start the underline near the end of this step's entrance.
					step.style.setProperty("--qw-process-line-delay", (delay + 500) + "ms");
				}
				step.classList.add("qw-process-seen");
				observer.unobserve(step);
			}

			observer = new IntersectionObserver(entries => {
				entries.filter(entry => entry.isIntersecting)
					.sort((a, b) => steps.indexOf(a.target) - steps.indexOf(b.target))
					.forEach(entry => reveal(entry.target));
			}, { threshold: 0.12 });

			group.classList.add("qw-process-motion");
			steps.forEach(step => {
				observer.observe(step);
				// Once closed, subsequent opens draw the line with a shorter delay.
				step.addEventListener("toggle", () => {
					if (!step.open) step.style.removeProperty("--qw-process-line-delay");
				});

				// Never leave a keyboard-focused step hidden or delayed.
				step.addEventListener("focusin", () => {
					// Skip unfinished entrance, but still allow future underline animations.
					reveal(step, true);
				}, { once: true });
				if (step.contains(document.activeElement)) reveal(step, true);
			});

			function stopMotion() {
				if (!reduced.matches) return;
				observer.disconnect();
				group.classList.remove("qw-process-motion");
				if (reduced.removeEventListener) reduced.removeEventListener("change", stopMotion);
				else if (reduced.removeListener) reduced.removeListener(stopMotion);
			}
			if (reduced.addEventListener) reduced.addEventListener("change", stopMotion);
			else if (reduced.addListener) reduced.addListener(stopMotion);
		}
	}

	// Waste types: the van photo's decorative frame, dots and corner spark pulse continuously while on screen.
	if ("IntersectionObserver" in window) {
		for (const frame of document.querySelectorAll(".qw-waste-frame")) {
			const section = frame.closest(".qw-waste");
			if (!section) continue;
			section.classList.add("qw-waste-motion");
			let seen = false;
			const sync = () => section.classList.toggle("qw-waste-in-view", seen && !reduced.matches && !document.hidden);
			new IntersectionObserver(([entry]) => {
				seen = entry.isIntersecting;
				sync();
			}, { threshold: .3 }).observe(frame);
			document.addEventListener("visibilitychange", sync);
			if (reduced.addEventListener) reduced.addEventListener("change", sync);
			else if (reduced.addListener) reduced.addListener(sync);
		}
	}

	// Ready to clear your space: the panel's border draws in once, and the button's shine loops while the section
	// is in view.
	if ("IntersectionObserver" in window) {
		for (const section of document.querySelectorAll(".qw-contact-section")) {
			const panel = section.querySelector(".qw-contact-panel");
			if (!panel) continue;
			section.classList.add("qw-contact-motion");
			let seen = false;
			const sync = () => {
				if (seen) panel.classList.add("qw-contact-seen");
				section.classList.toggle("qw-contact-in-view", seen && !reduced.matches && !document.hidden);
			};
			new IntersectionObserver(([entry]) => {
				seen = entry.isIntersecting;
				sync();
			}, { threshold: .2 }).observe(panel);
			document.addEventListener("visibilitychange", sync);
			if (reduced.addEventListener) reduced.addEventListener("change", sync);
			else if (reduced.addListener) reduced.addListener(sync);
		}
	}

	// YouTube showcase: feature first, then the three video previews.
	// Playback remains entirely controlled by the existing video handlers.
	if (!reduced.matches && "IntersectionObserver" in window) {
		for (const showcase of document.querySelectorAll(".qw-showcase")) {
			const feature = showcase.querySelector(".qw-showcase-feature");
			const sideCards = [...showcase.querySelectorAll(".qw-showcase-side .qw-showcase-card")];
			const targets = [feature, ...sideCards].filter(Boolean);
			if (!targets.length) continue;
			let observer;

			function reveal(target, skip = false) {
				if (skip) target.classList.add("qw-showcase-skip");
				if (target.classList.contains("qw-showcase-seen")) return;
				const index = sideCards.indexOf(target);
				// Side previews start 200ms later and stagger by 120ms.
				// Narrow phones show stacked cards, so each starts promptly.
				const delay = index < 0 ? 0 : window.innerWidth <= 560 ? 0 : 200 + index * 120;
				target.style.setProperty("--qw-showcase-delay", delay + "ms");
				target.classList.add("qw-showcase-seen");
				observer.unobserve(target);
			}

			observer = new IntersectionObserver(entries => {
				entries.filter(entry => entry.isIntersecting)
					.sort((a, b) => targets.indexOf(a.target) - targets.indexOf(b.target))
					.forEach(entry => reveal(entry.target));
			}, { threshold: 0.12 });

			showcase.classList.add("qw-showcase-motion");
			targets.forEach(target => {
				target.classList.add("qw-showcase-reveal");
				observer.observe(target);
				// Keyboard focus or video activation must not wait for a reveal.
				target.addEventListener("focusin", () => reveal(target, true), { once: true });
				if (target.contains(document.activeElement)) reveal(target, true);
			});

			function stopMotion() {
				if (!reduced.matches) return;
				observer.disconnect();
				showcase.classList.remove("qw-showcase-motion");
				if (reduced.removeEventListener) reduced.removeEventListener("change", stopMotion);
				else if (reduced.removeListener) reduced.removeListener(stopMotion);
			}

			if (reduced.addEventListener) reduced.addEventListener("change", stopMotion);
			else if (reduced.addListener) reduced.addListener(stopMotion);
		}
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

// Quick Wasters hero: a soft, travelling border trace.
// Append to qw-home.js (outside the existing IIFE).
(() => {
  const ns = "http://www.w3.org/2000/svg";
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)");

  function init() {
    for (const form of document.querySelectorAll(".qw-hero-search .qw-search-bar")) {
      if (form.querySelector(".qw-search-border-trace")) continue;

      const svg = document.createElementNS(ns, "svg");
      svg.classList.add("qw-search-border-trace");
      svg.setAttribute("aria-hidden", "true");
      svg.setAttribute("focusable", "false");

      const makeRect = (colour, width, opacity = 1) => {
        const rect = document.createElementNS(ns, "rect");
        rect.setAttribute("fill", "none");
        rect.setAttribute("stroke", colour);
        rect.setAttribute("stroke-width", String(width));
        rect.setAttribute("stroke-opacity", String(opacity));
        rect.setAttribute("stroke-linecap", "round");
        rect.setAttribute("pathLength", "1000");
        svg.append(rect);
        return rect;
      };

      // A very light stationary outline. The rest of the edge stays quiet.
      makeRect("#91b69a", 1, .32);

      // Overlay gradually shorter, increasingly bright strokes. All ends align,
      // producing one feathered tail that follows the actual rounded perimeter.
      const layers = 28;
      for (let i = 0; i < layers; i++) {
        const progress = i / (layers - 1);
        const length = 390 - progress * 360;
        const stroke = makeRect("#1f9637", 2.1, .065 + progress * .065);
        stroke.classList.add("qw-search-trace-line");
        stroke.setAttribute("stroke-dasharray", length + " " + (1000 - length));
        stroke.style.setProperty("--qw-trace-start", String(length));
        stroke.style.setProperty("--qw-trace-end", String(length - 1000));
      }

      // A dark leading tip, fading out to pale green behind it.
      [
        // [52, "#c5f69d", 2.3, .85],
        // [10, "#74d774", 2.3, .9],
		[20, "#1b8d39", 2.3, .8],
        [40, "#188b37", 2.3, .9],
		[10, "#1b8d39", 2.3, .7],
      ].forEach(([length, colour, width, opacity]) => {
        const stroke = makeRect(colour, width, opacity);
        stroke.classList.add("qw-search-trace-line");
        stroke.setAttribute("stroke-dasharray", length + " " + (1000 - length));
        stroke.style.setProperty("--qw-trace-start", String(length));
        stroke.style.setProperty("--qw-trace-end", String(length - 1000));
      });

      form.append(svg);

      const resize = () => {
        const w = form.clientWidth;
        const h = form.clientHeight;
        if (!w || !h) return;
        const inset = 1.2;
        const style = getComputedStyle(form);
        const radius = Math.max(0, Math.min(
          parseFloat(style.borderTopLeftRadius) || 0,
          w / 2, h / 2
        ) - inset);
        svg.setAttribute("viewBox", "0 0 " + w + " " + h);

        svg.querySelectorAll("rect").forEach(rect => {
          rect.setAttribute("x", String(inset));
          rect.setAttribute("y", String(inset));
          rect.setAttribute("width", String(Math.max(0, w - inset * 2)));
          rect.setAttribute("height", String(Math.max(0, h - inset * 2)));
          rect.setAttribute("rx", String(radius));
          rect.setAttribute("ry", String(radius));
        });
      };
      resize();
      if ("ResizeObserver" in window) new ResizeObserver(resize).observe(form);
      else window.addEventListener("resize", resize, { passive: true });

      // Run only while visible. Pausing retains the current position.
      let visible = !("IntersectionObserver" in window);
      const sync = () => form.classList.toggle(
        "qw-search-trace-active", visible && !document.hidden && !reduce.matches
      );
      if ("IntersectionObserver" in window) {
        new IntersectionObserver(([entry]) => {
          visible = entry.isIntersecting;
          sync();
        }, { threshold: .05 }).observe(form);
      }
      document.addEventListener("visibilitychange", sync);
      if (reduce.addEventListener) reduce.addEventListener("change", sync);
      else if (reduce.addListener) reduce.addListener(sync);
      sync();
    }
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init, { once: true });
  else init();
})();

// Trusted clients: reveal the underline and logo rows once, as they enter view.
(() => {
  function init() {
    if (!("IntersectionObserver" in window)) return;
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
    if (reduced.matches) return;

    document.querySelectorAll(".qw-partners").forEach(section => {
      if (section.classList.contains("qw-partners-motion-ready")) return;
      const heading = section.querySelector(".qw-partners-heading");
      const cells = [...section.querySelectorAll(".qw-partners-logos > li")];
      if (!heading || !cells.length) return;

      const observer = new IntersectionObserver(entries => {
        const visible = entries.filter(entry => entry.isIntersecting).map(entry => entry.target);
        if (visible.includes(heading)) {
          heading.classList.add("qw-partners-revealed");
          observer.unobserve(heading);
        }

        // Use actual grid row positions, so desktop (7), tablet (4) and
        // mobile (3) columns all reveal together by row, without hard-coded widths.
        const rows = [...new Set(visible.filter(el => el !== heading)
          .map(el => el.offsetTop))].sort((a, b) => a - b);

        rows.forEach((top, index) => {
          cells.filter(cell => cell.offsetTop === top &&
            !cell.classList.contains("qw-partners-revealed")).forEach(cell => {
            cell.style.setProperty("--qw-partners-delay", Math.min(index * 120, 480) + "ms");
            cell.classList.add("qw-partners-revealed");
            observer.unobserve(cell);
          });
        });
      }, { threshold: .1 });

      observer.observe(heading);
      cells.forEach(cell => observer.observe(cell));
      section.classList.add("qw-partners-motion-ready");

      // If reduced motion is enabled later, stop the reveal and show every logo.
      const stopForReducedMotion = () => {
        if (!reduced.matches) return;
        observer.disconnect();
        section.classList.remove("qw-partners-motion-ready");
        if (reduced.removeEventListener) reduced.removeEventListener("change", stopForReducedMotion);
        else if (reduced.removeListener) reduced.removeListener(stopForReducedMotion);
      };
      if (reduced.addEventListener) reduced.addEventListener("change", stopForReducedMotion);
      else if (reduced.addListener) reduced.addListener(stopForReducedMotion);
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init, { once: true });
  } else init();
})();