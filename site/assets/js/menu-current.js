// Marks the menu item of the page being shown, as WordPress did when it sent each page. The header is one shared
// file now, so the page can't carry the marks itself. Looks only: crawlers see the same links either way.
(function () {
  var menu = document.getElementById('mega-menu-primary');
  if (!menu) return;
  var here = location.pathname.replace(/index\.html$/, '');
  if (here.charAt(here.length - 1) !== '/') here += '/';
  var links = menu.querySelectorAll('a.mega-menu-link');
  for (var i = 0; i < links.length; i++) {
    var a = links[i];
    var href = a.getAttribute('href') || '';
    if (href === '' || href.charAt(0) === '#') continue; // menu headings such as "Services" open a sub-menu
    var path;
    try {
      path = new URL(href, location.href).pathname;
    } catch (e) {
      continue;
    }
    if (path !== here) continue;
    a.setAttribute('aria-current', 'page');
    var li = a.parentElement;
    li.classList.add('mega-current-menu-item', 'mega-current_page_item');
    var parent = true;
    for (var up = li.parentElement; up && up !== menu; up = up.parentElement) {
      if (up.tagName !== 'LI') continue;
      up.classList.add('mega-current-menu-ancestor', 'mega-current_page_ancestor');
      if (parent) {
        up.classList.add('mega-current-menu-parent', 'mega-current_page_parent');
        parent = false;
      }
    }
  }
})();
