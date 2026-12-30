// The message field's character counter: a plain progressive enhancement;
// the browser's maxlength and the existing server submission stay unchanged.
(() => {
  for (const field of document.querySelectorAll(".qw-quote-field")) {
    const textarea = field.querySelector("textarea[maxlength]");
    const counter = field.querySelector(".qw-quote-counter");
    if (!textarea || !counter) continue;

    const limit = textarea.maxLength;
    const sync = () => { counter.textContent = `${textarea.value.length} / ${limit}`; };
    textarea.addEventListener("input", sync);
    textarea.addEventListener("change", sync);
    window.addEventListener("pageshow", sync);
    textarea.form?.addEventListener("reset", () => requestAnimationFrame(sync));
    sync();
  }
})();

// Quote form: native image/video chooser, drag-and-drop feedback, and a chosen-files list (name, size, and a
// button to drop one file without reopening the native chooser). Client checks are for convenience; the server
// must validate the uploaded files.
//
// The limits are the CMS's and nginx's, written on the page: each file up to its input's data-max-bytes, and the
// whole form up to the form's data-max-files files and data-max-total bytes. A form over them would only fail once
// sent, so the browser holds it back and says why, under the input chosen last.
(() => {
  const formatSize = (bytes) => {
    const units = ["B", "KB", "MB", "GB"];
    let value = bytes, unit = 0;
    while (value >= 1024 && unit < units.length - 1) { value /= 1024; unit++; }
    return `${unit === 0 ? value : value.toFixed(2)} ${units[unit]}`;
  };
  const megabytes = (bytes) => `${Math.round(bytes / 1048576)} MB`;
  const ROOM = 64 * 1024; // what the form's other fields take of data-max-total

  // The whole form's own limit, over every file input in it, or "".
  const formError = (form) => {
    if (!form) return "";
    const files = Array.from(form.querySelectorAll('input[type="file"]')).flatMap((el) => Array.from(el.files || []));
    const maxFiles = Number(form.dataset.maxFiles || 0), maxTotal = Number(form.dataset.maxTotal || 0);
    if (maxFiles > 0 && files.length > maxFiles) return `Please send at most ${maxFiles} files here, and the rest on WhatsApp.`;
    if (maxTotal > 0 && files.reduce((n, file) => n + file.size, 0) > maxTotal - ROOM) {
      return `Together your files are over ${megabytes(maxTotal)}. Please send fewer or smaller ones here, and the rest on WhatsApp.`;
    }
    return "";
  };
  const syncs = new Map(); // a form: the sync of each of its upload zones
  let last = null; // the file input chosen last, under which the form's own limit shows
  const syncForm = (form) => (syncs.get(form) || []).forEach((sync) => sync());

  for (const zone of document.querySelectorAll(".qw-quote-request-form [data-upload]")) {
    const input = zone.querySelector('input[type="file"]');
    const status = document.getElementById(input?.id + "-status");
    const list = document.getElementById(input?.id + "-files");
    if (!input || !status || !list) continue;

    const maxBytes = Number(input.dataset.maxBytes || 0);
    const typePrefix = input.accept.split("/")[0] + "/";

    const sameFile = (a, b) => a.name === b.name && a.size === b.size && a.lastModified === b.lastModified;

    const applyFiles = (files) => {
      const data = new DataTransfer();
      files.forEach((file) => data.items.add(file));
      input.files = data.files;
    };

    // Picking files again replaces input.files with only the newly-chosen set (the browser's own
    // behaviour); merge it onto what was already chosen so a second pick adds files instead of
    // wiping out the first pick.
    let trackedFiles = Array.from(input.files || []);

    const mergeSelection = () => {
      if (!input.multiple) { trackedFiles = Array.from(input.files || []); return; }
      const incoming = Array.from(input.files || []);
      for (const file of incoming) {
        if (!trackedFiles.some((kept) => sameFile(kept, file))) trackedFiles.push(file);
      }
      applyFiles(trackedFiles);
    };

    const dropFile = (index) => {
      trackedFiles = trackedFiles.filter((_, i) => i !== index);
      applyFiles(trackedFiles);
      syncForm(input.form);
    };

    const renderList = (files) => {
      list.replaceChildren();
      files.forEach((file, index) => {
        const item = document.createElement("li");
        item.className = "qw-quote-file";

        const icon = document.createElementNS("http://www.w3.org/2000/svg", "svg");
        icon.setAttribute("viewBox", "0 0 24 24");
        icon.setAttribute("fill", "none");
        icon.setAttribute("stroke", "currentColor");
        icon.setAttribute("stroke-width", "1.6");
        icon.setAttribute("aria-hidden", "true");
        icon.classList.add("qw-quote-file-icon");
        icon.innerHTML = '<path d="M7 3h7l4 4v14H7z" stroke-linejoin="round"/><path d="M14 3v4h4" stroke-linejoin="round"/>';

        const info = document.createElement("span");
        info.className = "qw-quote-file-info";
        const name = document.createElement("strong");
        name.className = "qw-quote-file-name";
        name.textContent = file.name;
        const size = document.createElement("span");
        size.className = "qw-quote-file-size";
        size.textContent = formatSize(file.size);
        info.append(name, size);

        const remove = document.createElement("button");
        remove.type = "button";
        remove.className = "qw-quote-file-remove";
        remove.setAttribute("aria-label", `Remove ${file.name}`);
        remove.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18"/></svg>';
        remove.addEventListener("click", () => dropFile(index));

        item.append(icon, info, remove);
        list.append(item);
      });
    };

    const sync = () => {
      const files = Array.from(input.files || []);
      const wrongType = files.some(file => file.type && !file.type.startsWith(typePrefix));
      const tooLarge = maxBytes > 0 && files.some(file => file.size > maxBytes);
      const inputs = input.form ? Array.from(input.form.querySelectorAll('input[type="file"]')) : [input];
      const shows = last && inputs.includes(last) ? last : inputs[inputs.length - 1];
      const error = wrongType ? (typePrefix === "image/" ? "Please choose image files." : "Please choose video files.") :
        tooLarge ? `Please make sure each ${typePrefix === "image/" ? "photo" : "video"} is ${megabytes(maxBytes)} or smaller.` :
        input === shows ? formError(input.form) : "";
      input.setCustomValidity(error);
      status.classList.toggle("qw-quote-file-error", Boolean(error));
      status.textContent = error;
      renderList(files);
    };

    syncs.set(input.form, [...(syncs.get(input.form) || []), sync]);
    input.addEventListener("change", () => { last = input; mergeSelection(); syncForm(input.form); });
    // qw-photos.js has made the chosen photos smaller: keep those, so removing or adding a photo later doesn't bring
    // back the full-size ones.
    input.addEventListener("qw-photos-ready", () => { trackedFiles = Array.from(input.files || []); syncForm(input.form); });
    for (const eventName of ["dragenter", "dragover"]) {
      input.addEventListener(eventName, () => zone.classList.add("qw-quote-dragover"));
    }
    for (const eventName of ["dragleave", "drop", "dragend"]) {
      input.addEventListener(eventName, () => zone.classList.remove("qw-quote-dragover"));
    }
    input.form?.addEventListener("reset", () => requestAnimationFrame(() => { trackedFiles = []; syncForm(input.form); }));
    window.addEventListener("pageshow", sync);
    sync();
  }
})();