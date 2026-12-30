// Cookie choices and the tracking tags (README, "Cookie choices and tracking"). The banner at the top of the header
// part asks before anything is set: "Accept all", "Reject all" (the two look the same) or "Choose cookies", with
// statistics and advertising as separate choices, both off. The choice is kept in one cookie, qw_consent, for 180
// days, and asked again when VERSION changes. "Cookie Settings" in the footer opens the choices again. Turning a kind
// off removes its cookies, and the page starts again if one of its tags was already running.
//
// The tags are the live site's, by the IDs on the banner (data-ga4, data-clicky, data-pixel). Statistics loads Google
// Analytics 4 and Clicky; advertising loads the Facebook Pixel and lets Google's advertising features run (Google's
// consent mode). They load only where the server turns them on: nginx writes data-tags="on" into the banner on the
// real site and "off" on the test site and in development, where this script only says in the browser console what
// the choice would have loaded. Without JavaScript nothing is asked and nothing loads.
(() => {
	const box = document.getElementById("qw-consent");
	if (!box) return;
	const on = box.dataset.tags === "on";
	const COOKIE = "qw_consent";
	const VERSION = "1"; // raise it when the tags change, so every visitor is asked again
	const DAYS = 180;

	// The visitor's choice, or null if there is none for this VERSION.
	const read = () => {
		const c = document.cookie.split("; ").find((x) => x.startsWith(COOKIE + "="));
		const m = c && /^(\d+)\.s([01])\.a([01])$/.exec(c.slice(COOKIE.length + 1));
		return m && m[1] === VERSION ? { stats: m[2] === "1", ads: m[3] === "1" } : null;
	};
	const write = (choice) => {
		const secure = location.protocol === "https:" ? "; Secure" : "";
		document.cookie = `${COOKIE}=${VERSION}.s${+choice.stats}.a${+choice.ads}; Max-Age=${DAYS * 86400}; Path=/; SameSite=Lax${secure}`;
	};

	// The tags, which kind each needs, and what the console calls them where they're off.
	const ids = { ga4: box.dataset.ga4, clicky: box.dataset.clicky, pixel: box.dataset.pixel };
	const kind = { ga4: "stats", clicky: "stats", pixel: "ads" };
	const names = { ga4: "Google Analytics", clicky: "Clicky", pixel: "the Facebook Pixel" };
	const wanted = (choice) => Object.keys(kind).filter((t) => ids[t] && choice[kind[t]]);
	const loaded = new Set();

	const script = (src, attrs = {}) => {
		const s = document.createElement("script");
		s.async = true;
		for (const [k, v] of Object.entries(attrs)) s.setAttribute(k, v);
		s.src = src;
		document.head.append(s);
	};
	// What Google may store and use: statistics alone keeps GA4's advertising features off.
	const google = (choice) => ({
		analytics_storage: choice.stats ? "granted" : "denied",
		ad_storage: choice.ads ? "granted" : "denied",
		ad_user_data: choice.ads ? "granted" : "denied",
		ad_personalization: choice.ads ? "granted" : "denied",
	});
	const tags = {
		ga4(id, choice) {
			window.dataLayer = window.dataLayer || [];
			window.gtag = function () {
				window.dataLayer.push(arguments); // gtag.js reads the arguments object as it is
			};
			window.gtag("consent", "default", google(choice));
			window.gtag("js", new Date());
			window.gtag("config", id);
			script("https://www.googletagmanager.com/gtag/js?id=" + encodeURIComponent(id));
		},
		clicky(id) {
			script("https://static.getclicky.com/js", { "data-id": id }); // the same tag as the live site's
		},
		pixel(id) {
			// Meta's base code, written out: calls wait in a queue until fbevents.js arrives and takes them over.
			const fbq = function () {
				if (fbq.callMethod) fbq.callMethod.apply(fbq, arguments);
				else fbq.queue.push(arguments);
			};
			if (!window._fbq) window._fbq = fbq;
			fbq.push = fbq;
			fbq.loaded = true;
			fbq.version = "2.0";
			fbq.queue = [];
			window.fbq = fbq;
			fbq("init", id);
			fbq("track", "PageView");
			script("https://connect.facebook.net/en_US/fbevents.js");
		},
	};

	const apply = (choice) => {
		if (loaded.has("ga4") && on) window.gtag("consent", "update", google(choice));
		const load = wanted(choice).filter((t) => !loaded.has(t));
		for (const t of load) loaded.add(t);
		if (!load.length) return;
		if (!on) {
			console.info(`Tracking is off on this copy of the site. On the real site, this choice loads ${load.map((t) => names[t]).join(", ")}.`);
			return;
		}
		for (const t of load) tags[t](ids[t], choice);
	};

	// The cookies the tags set on this site, by kind: Google Analytics (_ga, _ga_<id>) and Clicky (_jsuid and the rest)
	// for statistics; the Facebook Pixel (_fbp, _fbc) and Google's advertising (_gcl_…) for advertising. Each is removed
	// for this host and each domain above it, as the tags may set them on either.
	const cookies = {
		stats: /^(?:_ga(?:_|$)|_gid$|_gat|_jsuid$|_first_pageview$|_eventqueue$|_referrer_og$|_utm_og$|_heatmaps_g2g_)/,
		ads: /^(?:_fbp$|_fbc$|_gcl_)/,
	};
	const clear = (kinds) => {
		const host = location.hostname.split(".");
		const domains = [""];
		for (let i = 0; i < host.length - 1; i++) domains.push("; Domain=" + host.slice(i).join("."));
		for (const c of document.cookie.split("; ")) {
			const name = c.split("=")[0];
			if (!kinds.some((k) => cookies[k].test(name))) continue;
			for (const d of domains) document.cookie = `${name}=; Max-Age=0; Path=/${d}`;
		}
	};

	const panel = box.querySelector(".qw-consent-choices");
	const choose = box.querySelector('[data-qw-consent="choose"]');
	const checks = { stats: box.querySelector('[name="qw-consent-stats"]'), ads: box.querySelector('[name="qw-consent-ads"]') };
	let opener = null; // the Cookie Settings button that opened the choices, which gets the focus back

	const setPanel = (open) => {
		panel.hidden = !open;
		choose.setAttribute("aria-expanded", String(open));
	};
	const show = (settings) => {
		const choice = read();
		for (const k of Object.keys(checks)) checks[k].checked = !!(choice && choice[k]);
		setPanel(settings);
		box.hidden = false;
		if (settings) box.querySelector(".qw-consent-title").focus();
	};
	const hide = () => {
		box.hidden = true;
		if (opener) opener.focus();
		opener = null;
	};
	const save = (choice) => {
		write(choice);
		hide();
		clear(Object.keys(cookies).filter((k) => !choice[k]));
		// A tag already running keeps running until the page is left, so start it again without it.
		if ([...loaded].some((t) => !choice[kind[t]])) {
			location.reload();
			return;
		}
		apply(choice);
	};

	box.addEventListener("click", (e) => {
		const b = e.target.closest("[data-qw-consent]");
		if (!b) return;
		switch (b.dataset.qwConsent) {
			case "all":
				save({ stats: true, ads: true });
				break;
			case "none":
				save({ stats: false, ads: false });
				break;
			case "choose":
				setPanel(panel.hidden);
				if (!panel.hidden) checks.stats.focus();
				break;
			case "save":
				save({ stats: checks.stats.checked, ads: checks.ads.checked });
				break;
		}
	});
	// Esc closes the choices opened from Cookie Settings, changing nothing. A first visit's banner stays until a choice.
	box.addEventListener("keydown", (e) => {
		if (e.key === "Escape" && opener && read()) hide();
	});
	for (const item of document.querySelectorAll(".qw-footer-cookies")) {
		item.hidden = false;
		item.querySelector("button").addEventListener("click", (e) => {
			opener = e.currentTarget;
			show(true);
		});
	}

	const choice = read();
	if (choice) apply(choice);
	else show(false);
})();
