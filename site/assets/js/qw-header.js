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
