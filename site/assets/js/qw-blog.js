// The blog's two helpers, on the pages the CMS draws (parts/head.html loads this). Without it the pages still work:
// the share buttons are links, the copy button stays hidden, and so does the back-to-top button.
(() => {
	const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

	// Copy a post's address (its share buttons' last).
	const copy = document.querySelector("[data-qw-copy]");
	const status = document.querySelector(".qw-post-share-status");
	if (copy && navigator.clipboard) {
		copy.hidden = false;
		copy.addEventListener("click", async () => {
			try {
				await navigator.clipboard.writeText(copy.dataset.qwCopy);
				if (status) status.textContent = "Link copied!";
			} catch {
				if (status) status.textContent = "Copy the link from your browser's address bar.";
			}
		});
	}

	// Back to top, once the page has scrolled past its first screen or so (as on the home page).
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
