// Generic click-to-play YouTube preview, reused across pages: a normal link works without
// JS, and remains an external link until a video URL is supplied. The real thumbnail loads
// lazily, and a click swaps in an embedded, autoplaying player.
(() => {
	for (const link of document.querySelectorAll(".qw-video-preview")) {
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

		const poster = link.querySelector(".qw-video-poster");
		const label = link.querySelector(".qw-video-title");
		const frame = link.closest(".qw-video-frame");
		if (!poster || !frame) continue;

		const title = label ? label.textContent.trim() : "Play video";
		link.setAttribute("aria-label", `Play video: ${title}`);

		// YouTube always returns 200 for maxresdefault.jpg, even lacking one, serving a
		// 120x90 placeholder instead of a real error — so quality falls back on that size.
		const image = document.createElement("img");
		image.alt = "";
		image.loading = "lazy";
		image.decoding = "async";
		const qualities = ["maxresdefault", "sddefault", "hqdefault"];
		let attempt = 0;
		const tryNext = () => {
			if (attempt >= qualities.length) return;
			image.src = `https://i.ytimg.com/vi/${id}/${qualities[attempt++]}.jpg`;
		};
		image.addEventListener("load", () => {
			if (image.naturalWidth <= 120 && attempt < qualities.length) tryNext();
		});
		image.addEventListener("error", tryNext);
		tryNext();
		poster.append(image);

		const duration = link.dataset.duration;
		if (duration) {
			const badge = document.createElement("span");
			badge.className = "qw-video-duration";
			badge.textContent = duration;
			link.append(badge);
		}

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
