    (function($) {
        
        
        // Get the modal
var modal = document.getElementById("myModal");

// Get the button that opens the modal
var btn = document.getElementById("myBtn");

// Get the <span> element that closes the modal
var span = document.getElementsByClassName("close")[0];

// When the user clicks on the button, open the modal
if (btn && modal) btn.onclick = function() {
  modal.style.display = "block";
}

// When the user clicks on <span> (x), close the modal
if (span && modal) span.onclick = function() {
  modal.style.display = "none";
}

// When the user clicks anywhere outside of the modal, close it
window.onclick = function(event) {
  if (event.target == modal) {
    modal.style.display = "none";
  }
}
        
        $('ul.dropdown-menu [data-toggle=dropdown]').on('click', function(event) {
			event.preventDefault();
			event.stopPropagation(); 
			$(this).parent().siblings().removeClass('open');
			$(this).parent().toggleClass('open');
		});
		
		$('#intro-read-more').click(function() {
			$('#intro-silde').slideToggle();
			$('#intro-read-more').hide();
		});
		$('#intro-read-less').click(function() {
			$('#intro-silde').slideToggle();
			$('#intro-read-more').show();
		});
		
	  $('.scroll-btn').click(function(){
		  	$('html, body').animate({
				scrollTop: $("#myDiv").offset().top - 25
			}, 2000);
	  });
		
	  $('.autoplay').slick({
		  autoplay: true,
  			autoplaySpeed: 2000,
		  slidesToShow: 1,
		  slidesToScroll: 1,
		});
		$('.multiple-items').slick({
		  infinite: true,
		  slidesToShow: 3,
		  slidesToScroll: 3,
		  prevArrow:"<button type='button' class='slick-prev pull-left'><i class='fa fa-angle-left' aria-hidden='true'></i></button>",
          nextArrow:"<button type='button' class='slick-next pull-right'><i class='fa fa-angle-right' aria-hidden='true'></i></button>",
		  responsive: [
			{
			  breakpoint: 1024,
			  settings: {
				slidesToShow: 3,
				slidesToScroll: 3,
				infinite: true,
				dots: true
			  }
			},
			{
			  breakpoint: 600,
			  settings: {
				slidesToShow: 2,
				slidesToScroll: 2
			  }
			},
			{
			  breakpoint: 480,
			  settings: {
				slidesToShow: 1,
				slidesToScroll: 1
			  }
			}
			] 
		});
		
    
    })(jQuery);