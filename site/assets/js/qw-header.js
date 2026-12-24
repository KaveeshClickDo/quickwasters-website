// The header's menus. Without this script they still work: the Services menu is a <details>, every group in it shows
// open, and the phone menu button is a link that shows the menu (#qw-nav:target). With it: the button opens and
// closes the menu in place, a mouse opens Services on hover, Esc or a click outside closes it (on phones, a tap on the
// dimmed page behind the menu), its height stays inside the window on wide screens, its groups fold on phones, and the
// link to the page you are on is marked.
(() => {
	const header = document.querySelector(".qw-header");
	if (!header) return;
	const nav = header.querySelector("#qw-nav");
	const toggle = header.querySelector(".qw-nav-toggle");
	const overlay = document.querySelector(".qw-nav-overlay"); // dims the page behind the open phone menu
	const menus = [...header.querySelectorAll(".qw-dd")];
	const wide = window.matchMedia("(min-width: 1024px)");

	const closeMenus = (except) => {
		for (const d of menus) if (d !== except) d.open = false;
	};

	// The phone menu.
	const isOpen = () => nav.classList.contains("qw-nav--open");
	const setOpen = (open) => {
		nav.classList.toggle("qw-nav--open", open);
		toggle.setAttribute("aria-expanded", String(open));
		if (overlay) overlay.classList.toggle("qw-nav-overlay--open", open);
	};
	if (nav && toggle) {
		toggle.setAttribute("role", "button");
		toggle.setAttribute("aria-expanded", "false");
		toggle.addEventListener("click", (e) => {
			e.preventDefault();
			setOpen(!isOpen());
		});
		toggle.addEventListener("keydown", (e) => {
			if (e.key === " ") {
				e.preventDefault();
				setOpen(!isOpen());
			}
		});
		wide.addEventListener("change", () => {
			setOpen(false);
			closeMenus();
		});
	}

	for (const d of menus) {
		const summary = d.querySelector("summary");
		// One open at a time, also in browsers that don't know <details name>.
		d.addEventListener("toggle", () => {
			if (d.open) closeMenus(d);
		});
		// On a wide screen, focus moving out of an open dropdown closes it.
		d.addEventListener("focusout", (e) => {
			if (wide.matches && e.relatedTarget && !d.contains(e.relatedTarget)) d.open = false;
		});
		// A mouse opens it on hover. A click straight after that keeps it open rather than closing it.
		let timer = 0;
		let hoverOpened = 0;
		const item = d.parentElement;
		item.addEventListener("pointerenter", (e) => {
			if (e.pointerType !== "mouse" || !wide.matches) return;
			clearTimeout(timer);
			timer = setTimeout(() => {
				if (!d.open) {
					d.open = true;
					hoverOpened = Date.now();
				}
			}, 120);
		});
		item.addEventListener("pointerleave", (e) => {
			if (e.pointerType !== "mouse" || !wide.matches) return;
			clearTimeout(timer);
			timer = setTimeout(() => {
				d.open = false;
			}, 250);
		});
		summary.addEventListener("click", (e) => {
			if (d.open && Date.now() - hoverOpened < 700) e.preventDefault();
		});
	}

	// The Services menu. On a wide screen it keeps inside the window and scrolls in itself if the window is short. On
	// phones each group folds to its title, which goes to its page, and an arrow that shows its pages.
	const mega = header.querySelector(".qw-mega");
	if (mega) {
		const d = mega.closest(".qw-dd");
		const fit = () => {
			if (d.open && wide.matches) mega.style.maxHeight = Math.max(100, window.innerHeight - mega.getBoundingClientRect().top - 16) + "px";
			else mega.style.removeProperty("max-height");
		};
		d.addEventListener("toggle", fit);
		window.addEventListener("resize", fit);
		wide.addEventListener("change", fit);
		mega.classList.add("qw-mega--folds");
		for (const button of mega.querySelectorAll(".qw-mega-toggle")) {
			button.addEventListener("click", () => {
				const open = button.getAttribute("aria-expanded") !== "true";
				button.setAttribute("aria-expanded", String(open));
				button.closest(".qw-mega-group").classList.toggle("qw-mega-group--open", open);
			});
		}
	}

	// Esc closes the open dropdown and puts focus back on its button, or closes the phone menu.
	document.addEventListener("keydown", (e) => {
		if (e.key !== "Escape") return;
		const open = menus.find((d) => d.open);
		if (open) {
			open.open = false;
			open.querySelector("summary").focus();
		} else if (nav && toggle && isOpen()) {
			setOpen(false);
			toggle.focus();
		}
	});

	// A click or tap outside the header closes everything.
	document.addEventListener("click", (e) => {
		if (header.contains(e.target)) return;
		closeMenus();
		if (nav && toggle && isOpen()) setOpen(false);
	});

	// Once the page has scrolled a little, the header settles closer to the top (qw-parts.css).
	{
		let ticking = false;
		const update = () => {
			header.classList.toggle("qw-header--scrolled", window.scrollY > 10);
			ticking = false;
		};
		update();
		window.addEventListener("scroll", () => {
			if (ticking) return;
			ticking = true;
			requestAnimationFrame(update);
		}, { passive: true });

		// The logo's own width, kept on a custom property, so the scrolled, single-row layout can reserve the same
		// width again on the menu's right, and so centre its links in the whole row rather than next to the logo.
		// offsetWidth, not the ResizeObserver entry's own contentRect, which excludes the column's padding.
		const logoColumn = header.querySelector(".qw-header-top");
		if (logoColumn) {
			new ResizeObserver(() => {
				header.style.setProperty("--qw-header-side-w", `${logoColumn.offsetWidth}px`);
			}).observe(logoColumn);
		}
	}

	// Mark the link to this page, and the menu item it's under. "/" is also Same Day Rubbish Removal, which marks
	// only Home; the Services menu's "Get a free quote" link is also Quote Price, which marks only Quote Price.
	const here = window.location.pathname.replace(/index\.html$/, "");
	for (const a of nav ? nav.querySelectorAll("a[href]") : []) {
		if (a.getAttribute("href") !== here) continue;
		a.setAttribute("aria-current", "page");
		if (a.classList.contains("qw-mega-promo-quote")) continue;
		const item = a.closest(".qw-nav-list > li");
		if (item && (here !== "/" || a.classList.contains("qw-nav-link"))) item.classList.add("qw-nav-item--current");
	}
})();

// The footer's big "Quick Wasters" wordmark gets a soft highlight sweep (its own moving SVG gradient, in
// footer.html), only while it's on screen and only for visitors who don't ask for less motion.
(() => {
	if (!("IntersectionObserver" in window)) return;
	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
	const wordmarks = [...document.querySelectorAll(".qw-footer-wordmark")];
	if (!wordmarks.length) return;
	const visible = new Set();

	const sync = () => {
		for (const wordmark of wordmarks) {
			wordmark.classList.toggle("qw-wordmark-motion", visible.has(wordmark) && !reduced.matches && !document.hidden);
		}
	};

	const observer = new IntersectionObserver(entries => {
		for (const entry of entries) {
			if (entry.isIntersecting) visible.add(entry.target);
			else visible.delete(entry.target);
		}
		sync();
	}, { threshold: .2 });
	wordmarks.forEach((wordmark) => observer.observe(wordmark));

	document.addEventListener("visibilitychange", sync);
	if (reduced.addEventListener) reduced.addEventListener("change", sync);
	else if (reduced.addListener) reduced.addListener(sync);
})();

// The closing "Ready to clear your space?" panel, on every page that has one: its border draws in once, and the
// button's shine loops while the section is in view.
(() => {
	if (!("IntersectionObserver" in window)) return;
	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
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
})();

// Back to top (the button in footer.html, on every page), once the page has scrolled past its first screen or so.
(() => {
	const up = document.querySelector(".qw-scroll-top");
	if (!up) return;
	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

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
})();

// A hero's postcode/service search bar ("Get Quote"), on every page that has one: the placeholder cycles through a
// few examples, and its two dropdowns (a button and a list, as in the design) write their choice into a hidden field.
(() => {
	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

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
})();

// A hero's search bar: a soft, travelling border trace.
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
