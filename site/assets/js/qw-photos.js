/* Customers' photos made smaller in their browser before a form sends them: at most 2048 pixels on the longest side,
   saved again as JPEG, which also leaves the photo's location data behind. A phone's photo of several MB goes as a few
   hundred KB, so the form is sent sooner on a phone's data. Videos, GIFs and photos the browser can't read (an
   iPhone's HEIC photo on a PC) go as they are, and so does a photo that wouldn't get smaller. The CMS checks every
   file as before.

   Each file input in a form that posts to /api/forms/ is handled when its files are chosen: the form's buttons wait
   meanwhile, and a line under the input says how it went. Then the input gets a qw-photos-ready event, so a page that
   keeps its own list of the chosen files (the quote page's) can keep the smaller ones. */
(function () {
	"use strict";

	var MAX_SIDE = 2048;
	var QUALITY = 0.85;
	var FORM_LIMIT = 30 * 1024 * 1024; // what the CMS takes in one form

	if (!window.createImageBitmap || !window.DataTransfer || !window.File) return;

	function toBlob(canvas) {
		return new Promise(function (resolve) { canvas.toBlob(resolve, "image/jpeg", QUALITY); });
	}

	// shrink gives a promise of the file to send in place of file.
	function shrink(file) {
		if (!/^image\//.test(file.type) || /gif|svg/.test(file.type)) return Promise.resolve(file);
		return createImageBitmap(file, { imageOrientation: "from-image" }).then(function (bitmap) {
			var scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
			var canvas = document.createElement("canvas");
			canvas.width = Math.max(1, Math.round(bitmap.width * scale));
			canvas.height = Math.max(1, Math.round(bitmap.height * scale));
			var ctx = canvas.getContext("2d");
			// A see-through part (in a screenshot, say) on white, as JPEG has no see-through.
			ctx.fillStyle = "#fff";
			ctx.fillRect(0, 0, canvas.width, canvas.height);
			ctx.imageSmoothingQuality = "high";
			ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
			bitmap.close();
			return toBlob(canvas);
		}).then(function (blob) {
			// A photo the same size or smaller is sent as it is now, without its location data; a bigger one isn't.
			if (!blob || blob.type !== "image/jpeg" || blob.size > file.size * 1.1) return file;
			var name = String(file.name || "photo").replace(/\.[^.\/\\]*$/, "") + ".jpg";
			return new File([blob], name, { type: "image/jpeg", lastModified: file.lastModified || Date.now() });
		}).catch(function () {
			return file; // one the browser can't read: as it is
		});
	}

	function size(bytes) {
		return bytes >= 1024 * 1024 ? (bytes / 1024 / 1024).toFixed(1) + " MB" : Math.max(1, Math.round(bytes / 1024)) + " KB";
	}

	// note is the line under the input's box (the quote page's drop zone) that says how it went.
	function note(input) {
		var box = input.closest(".forminator-multi-upload, [data-upload]") || input;
		var line = box.nextElementSibling;
		if (!line || !line.classList.contains("qw-photos-note")) {
			line = document.createElement("p");
			line.className = "qw-photos-note";
			line.setAttribute("aria-live", "polite");
			line.style.cssText = "margin:8px 0 0;font-size:15px;font-weight:600;line-height:1.4;color:#0b7b27;";
			box.insertAdjacentElement("afterend", line);
		}
		return line;
	}

	document.addEventListener("change", function (e) {
		var input = e.target;
		if (!input.matches || !input.matches('form[action^="/api/forms/"] input[type="file"]') || !input.files || !input.files.length) return;
		var files = Array.prototype.slice.call(input.files);
		if (!files.some(function (f) { return /^image\//.test(f.type) && !/gif|svg/.test(f.type); })) return;
		var form = input.form;
		var buttons = Array.prototype.slice.call(form.querySelectorAll('button[type="submit"], input[type="submit"], button:not([type])'));
		buttons.forEach(function (b) { b.disabled = true; });
		var line = note(input);
		var before = files.reduce(function (n, f) { return n + f.size; }, 0);
		var out = [];
		var i = 0;
		var next = function () {
			if (i >= files.length) return Promise.resolve();
			line.textContent = files.length > 1 ? "Getting your photos ready… (" + (i + 1) + " of " + files.length + ")" : "Getting your photo ready…";
			return shrink(files[i]).then(function (f) {
				out.push(f);
				i++;
				return next();
			});
		};
		next().then(function () {
			var dt = new DataTransfer();
			out.forEach(function (f) { dt.items.add(f); });
			input.files = dt.files;
			input.dispatchEvent(new CustomEvent("qw-photos-ready", { bubbles: true }));
			var after = out.reduce(function (n, f) { return n + f.size; }, 0);
			var all = Array.prototype.reduce.call(form.querySelectorAll('input[type="file"]'), function (n, el) {
				return n + Array.prototype.reduce.call(el.files || [], function (m, f) { return m + f.size; }, 0);
			}, 0);
			line.textContent = (out.length === 1 ? "Ready to send" : "All " + out.length + " ready to send") +
				(after < before ? " (" + size(before) + " made " + size(after) + ")." : ".") +
				(all > FORM_LIMIT ? " Together they're over 30 MB: send fewer here, and the rest by WhatsApp." : "");
		}, function () {
			line.textContent = "";
		}).then(function () {
			buttons.forEach(function (b) { b.disabled = false; });
		});
	});
})();
