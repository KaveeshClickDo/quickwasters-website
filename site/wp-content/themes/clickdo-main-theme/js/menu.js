$(document).ready(function() {
  // Optional: close submenu when clicking outside the menu
  $(document).click(function() {
    $('.xsubmenu').slideUp();
    $('.xmenu li').removeClass('active');
  });

  // Prevent closing the submenu when clicking inside the menu
  $('.xmenu').click(function(event) {
    event.stopPropagation();
  });
});
