$(document).ready(function() {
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

    setTimeout(function() {
        $('.p1').removeClass('hidden').addClass('animated fadeInDown');
        setTimeout(function() {
            $('.p2').removeClass('hidden').addClass('animated fadeInDown');
            setTimeout(function() {
                $('.p3').removeClass('hidden').addClass('animated fadeInDown');
                setTimeout(function() {
                    $('.p4').removeClass('hidden').addClass('animated fadeInDown');
                    setTimeout(function() {
                        $('.p5').removeClass('hidden').addClass('animated fadeInDown');
                        setTimeout(function() {
                            $('.p6').removeClass('hidden').addClass('animated fadeInDown');
                            setTimeout(function() {
                                $('.p7').removeClass('hidden').addClass('animated fadeInDown');
                                setTimeout(function() {
                                    $('.p8').removeClass('hidden').addClass('animated fadeInDown');
                                    setTimeout(function() {
                                        $('#cover-call').addClass('animated flash');
                                        setTimeout(function() {
                                            $('.plx-lady').removeClass('hidden').addClass('animated fadeInUp');
                                        }, 800);
                                    }, 600);
                                }, 500);
                            }, 500);
                        }, 500);
                    }, 500);
                }, 500);
            }, 500);
        }, 500);
    }, 500);
    $('#waste-located-bubble').on('change', function() {
        var selected_option = $("#waste-located-bubble option:selected").val();
        if (selected_option) {
            $('#waste_location_info_bubble').removeClass('hidden').addClass('animated fadeIn');
        } else {
            $('#waste_location_info_bubble').addClass('hidden');
        }
    });
    $('#parking-bubble').on('change', function() {
        var selected_option = $("#parking-bubble option:selected").val();
        if (selected_option == 'specified') {
            $('#parking_info_bubble').removeClass('hidden').addClass('animated fadeIn');
        } else {
            $('#parking_info_bubble').addClass('hidden');
        }
    });
    // $('#bubble-form').validate({
    //     submitHandler: function(form) {
    //         var form = $("#bubble-form")[0];
    //         var formData = new FormData(form);
    //         if(image_row_popup ===''){
    //             alert("Upload images to submit form");
    //         } else {
    //             $.ajax({
    //                 url: 'https://www.quickwasters.co.uk/qut-form-submit.php',
    //                 type: 'POST',
    //                 data: formData,
    //                 processData: false,
    //                 contentType: false,
    //                 beforeSend: function() {
    //                     $(".qp-form-alerts.bubble-alert").append('<div class="loader"></div>').fadeIn();
    //                 }
    //             }).done(function(data) {
    //                 console.log(data);
    //                 $(".qp-form-alerts.bubble-alert").empty();
    //                 $("#qp-attachments").html('');
    //                 $(".qp-form-alerts.bubble-alert").append('<p>Thank you for your Quote request, We will get back to you shortly !</p>').fadeIn();
    //                 setTimeout(function() {
    //                     $(".qp-form-alerts.bubble-alert").empty().fade();
    //                 }, 10000);
    //                 $("#bubble-form")[0].reset();
    //             });
    //         }
            
    //     }
    // });
    var image_row_popup = '';
    $('.image_row_popup').click(function() {
        $('#attachments').trigger('click');
        image_row_popup = $(this).attr("id");
        console.log("clicked ons: " + image_row_popup);
    });
    $('#attachments').on('change', function() {
        var popup_form = $("#bubble-form")[0];
        var popup_formData = new FormData(popup_form);
        $(".txt-label.row" + image_row_popup).text("Loading");
        upload_image(image_row_popup, popup_formData, 'popup');
    });
    $('#waste-located').on('change', function() {
        var selected_option = $("#waste-located option:selected").val();
        if (selected_option) {
            $('#waste_location_info').removeClass('hidden').addClass('animated fadeIn');
        } else {
            $('#waste_location_info').addClass('hidden');
        }
    });
    $('#parking').on('change', function() {
        var selected_option = $("#parking option:selected").val();
        if (selected_option == 'specified') {
            $('#parking_info').removeClass('hidden').addClass('animated fadeIn');
        } else {
            $('#parking_info').addClass('hidden');
        }
    });
    var form_submit_url = "https://www.quickwasters.co.uk";
    // $('#qp-page-form-pf').validate({
    //     submitHandler: function(form) {
    //         var form = $("#qp-page-form-pf")[0];
    //         var formData = new FormData(form);
    //         console.log(formData);
    //         if(image_row ===''){
    //             alert("Upload images to submit form");
    //         } else {
    //             $.ajax({
    //                 url: form_submit_url + '/qut-form-submit.php',
    //                 type: 'POST',
    //                 data: $('#qp-page-form-pf').serialize(),
    //                 processData: false,
    //                 contentType: false,
    //                 beforeSend: function() {
    //                     $(".qp-form-alerts.bubble-alert.pf").append('<div class="loader"></div>').fadeIn();
    //                 }
    //             }).done(function(data) {
    //                 console.log("ajax response : " + data);
    //                 $(".qp-form-alerts.bubble-alert").empty();
    //                 $("#qp-attachments.pf").html('');
    //                 $(".qp-form-alerts.bubble-alert.pf").append('<p>Thank you for your Quote request, We will get back to you shortly !</p>').fadeIn();
    //                 setTimeout(function() {
    //                     $(".qp-form-alerts.bubble-alert.pf").empty().fade();
    //                 }, 10000);
    //                 $("#qp-page-form-pf")[0].reset();
    //             });
    //         }
            
    //     }
    // });
    
    // $('#qp-page-form-pf').validate({
    //     submitHandler: function(form) {
    //         var form = $("#qp-page-form-pf")[0];
    //         var formData = new FormData(form);
    //         // console.log(formData);
    //         if(image_row ===''){
    //             alert("Upload images to submit form");
    //         } else {
    //             $.ajax({
    //                 url: form_submit_url + '/qut-form-submit.php',
    //                 type: 'POST',
    //                 data: formData,
    //                 processData: false,
    //                 contentType: false,
    //                 beforeSend: function() {
    //                     $(".qp-form-alerts.bubble-alert.pf").append('<div class="loader"></div>').fadeIn();
    //                 }
    //             }).done(function(data) {
    //                 console.log("ajax response : " + data);
    //                 $(".qp-form-alerts.bubble-alert").empty();
    //                 $("#qp-attachments.pf").html('');
    //                 $(".qp-form-alerts.bubble-alert.pf").append('<p>Thank you for your Quote request, We will get back to you shortly !</p>').fadeIn();
    //                 setTimeout(function() {
    //                     $(".qp-form-alerts.bubble-alert.pf").empty().fade();
    //                 }, 10000);
    //                 $("#qp-page-form-pf")[0].reset();
    //             });
    //         }
            
    //     }
    // });
    
    // var image_row = '';
    // $('.upload_row').click(function() {
    //     $('#attachment-pf').trigger('click');
    //     image_row = $(this).attr("id");
    //     console.log("clicked on: " + image_row);
    // });
    // $('#attachment-pf').on('change', function() {
    //     var form = $("#qp-page-form-pf")[0];
    //     var formData = new FormData(form);
    //     $(".txt-label.row" + image_row).text("Loading");
    //     upload_image(image_row, formData, 'page_form');
    // });

    // function upload_image(image_row, formData, call_type) {
    //     $.ajax({
    //         url: form_submit_url + '/qut-form-image-upload.php',            
    //         type: 'POST',
    //         data: formData,
    //         processData: false,
    //         contentType: false,
    //         beforeSend: function() {}
    //     }).done(function(data) {
    //         $("#" + image_row).css("display", "none");
    //         $(".progress-wrapper.row" + image_row).fadeOut("fast");
    //         $(".progress-tab.row" + image_row).css("width", "0");
    //         if (call_type == 'popup') {
    //             $("#qp-attachments").append('<span style="background-image:url(https://www.quickwasters.co.uk' + data + ');"></span>').fadeIn();
    //             var attachments = $("#popup_attachments").val();
    //             $("#popup_attachments").val(attachments + '<a href="https://www.quickwasters.co.uk' + data + '"><img style="max-width:1000px; height:auto;" src="https://www.quickwasters.co.uk' + data + '"/></a> ');
    //             $(".qp-form-alerts.bubble-alert").empty();
    //         } else {
    //             $("#qp-attachments.pf").append('<span style="background-image:url(' + form_submit_url + data + ');"></span>').fadeIn();
    //             var attachments_pf = $("#attachments-pf").val();
    //             $("#attachments-pf").val(attachments_pf + '<a href="' + form_submit_url + data + '"><img style="max-width:1000px; height:auto;" src="' + form_submit_url + data + '"/></a> ');
    //             console.log('ajax response :' + data);
    //             $(".qp-form-alerts.bubble-alert.pf").empty();
    //         }
    //     });
    // };
    $('#contact-form').submit(function(event) {
        event.preventDefault();
        var form = $(this)[0];
        var formData = new FormData(form);
        $.ajax({
            url: 'form-sending.php',
            type: 'POST',
            data: formData,
            processData: false,
            contentType: false,
            beforeSend: function() {
                $(".messages").append('<div class="loader"></div>').fadeIn();
            }
        }).done(function(data) {
            $(".messages").empty();
            $(".contact-success-msg").removeClass("hidden");
            setTimeout(function() {
                $(".contact-success-msg").fadeOut("slow");
            }, 1000);
            $("#contact-form")[0].reset();
        }).fail(function(data) {
            $(".messages").empty();
            $(".contact-error-msg").removeClass("hidden");
        });
    });
    $('#intro-read-more').click(function() {
        $('#intro-silde').slideToggle();
        $('#intro-read-more').hide();
    });
    $('#intro-read-less').click(function() {
        $('#intro-silde').slideToggle();
        $('#intro-read-more').show();
    });
    $('#intro-read-more-co').click(function() {
        $('#intro-silde-co').slideToggle();
        $('#intro-read-more-co').hide();
    });
    $('#intro-read-less-co').click(function() {
        $('#intro-silde-co').slideToggle();
        $('#intro-read-more-co').show();
    });
    $('#box-read-more-1').click(function() {
        $('#box-silde-1').slideToggle();
        $('#box-read-more-1').hide();
        $('#box-read-less-1').show();
    });
    $('#box-read-less-1').click(function() {
        $('#box-silde-1').slideToggle();
        $('#box-read-more-1').show();
        $('#box-read-less-1').hide();
    });
    $('#box-read-more-2').click(function() {
        $('#box-silde-2').slideToggle();
        $('#box-read-more-2').hide();
        $('#box-read-less-2').show();
    });
    $('#box-read-less-2').click(function() {
        $('#box-silde-2').slideToggle();
        $('#box-read-more-2').show();
        $('#box-read-less-2').hide();
    });
    $('#box-read-more-3').click(function() {
        $('#box-silde-3').slideToggle();
        $('#box-read-more-3').hide();
        $('#box-read-less-3').show();
    });
    $('#box-read-less-3').click(function() {
        $('#box-silde-3').slideToggle();
        $('#box-read-more-3').show();
        $('#box-read-less-3').hide();
    });
    $('#box-read-more-4').click(function() {
        $('#box-silde-4').slideToggle();
        $('#box-read-more-4').hide();
        $('#box-read-less-4').show();
    });
    $('#box-read-less-4').click(function() {
        $('#box-silde-4').slideToggle();
        $('#box-read-more-4').show();
        $('#box-read-less-4').hide();
    });
    $('#box-read-more-5').click(function() {
        $('#box-silde-5').slideToggle();
        $('#box-read-more-5').hide();
        $('#box-read-less-5').show();
    });
    $('#box-read-less-5').click(function() {
        $('#box-silde-5').slideToggle();
        $('#box-read-more-5').show();
        $('#box-read-less-5').hide();
    });
    $('#box-read-more-6').click(function() {
        $('#box-silde-6').slideToggle();
        $('#box-read-more-6').hide();
        $('#box-read-less-6').show();
    });
    $('#box-read-less-6').click(function() {
        $('#box-silde-6').slideToggle();
        $('#box-read-more-6').show();
        $('#box-read-less-6').hide();
    });
    $('#box-read-more-7').click(function() {
        $('#box-silde-7').slideToggle();
        $('#box-read-more-7').hide();
        $('#box-read-less-7').show();
    });
    $('#box-read-less-7').click(function() {
        $('#box-silde-7').slideToggle();
        $('#box-read-more-7').show();
        $('#box-read-less-7').hide();
    });
    $('#box-read-more-8').click(function() {
        $('#box-silde-8').slideToggle();
        $('#box-read-more-8').hide();
        $('#box-read-less-8').show();
    });
    $('#box-read-less-8').click(function() {
        $('#box-silde-8').slideToggle();
        $('#box-read-more-8').show();
        $('#box-read-less-8').hide();
    });
    $("#scroll-top-btn").click(function() {
        $("html, body").animate({
            scrollTop: 0
        }, "slow");
        return false;
    });

    function customPager() {
        $.each(this.owl.userItems, function(i) {
            var titleData = jQuery(this).find('img').attr('title');
            var paginationLinks = jQuery('.owl-pagination .owl-page span');
            $(paginationLinks[i]).append(titleData);
            $(this).attr('title', 'my tootip info');
        });
    }
    $("#owl-demo").owlCarousel({
        autoPlay: 8000,
        navigation: false,
        items: 5,
        loop: true,
        slideSpeed: 300,
        paginationSpeed: 700,
        singleItem: true,
        afterInit: customPager,
        afterUpdate: customPager,
        afterMove: moved,
    });

    function moved() {
        var owl = $(".owl-carousel").data('owlCarousel');
        if (owl.currentItem + 1 === owl.itemsAmount) {
            $('#layer-block-4 .layer-one').addClass('animated bounceInUp');
            $('#layer-block-4 .layer-two').addClass('animated bounceInUp');
            setTimeout(function() {
                $('#layer-block-4 .layer-three').removeClass('hidden').addClass('animated bounceIn');
                setTimeout(function() {
                    $('#layer-block-4 .layer-four').removeClass('hidden').addClass('animated bounceIn');
                }, 2500);
            }, 1500);
        }
        if (owl.currentItem + 1 === 2) {
            $('#layer-block-2 .layer-two').addClass('animated fadeIn');
            setTimeout(function() {
                $('#layer-block-2 .layer-three').removeClass('hidden').addClass('animated fadeInRight');
                setTimeout(function() {
                    $('#layer-block-2 .layer-four').removeClass('hidden').addClass('animated fadeInRight');
                    setTimeout(function() {
                        $('#layer-block-2 .layer-five').removeClass('hidden').addClass('animated fadeInRight');
                        setTimeout(function() {
                            $('#layer-block-2 .layer-one').addClass('animated pulse');
                        }, 1000);
                    }, 1000);
                }, 1000);
            }, 700);
        }
    }
    var cs = $('#client-slider');
    cs.owlCarousel({
        loop: true,
        autoplay: true,
        items: 5,
        dots: false,
        autoplayTimeout: 1700,
        nav: true,
        slideSpeed: 2700,
        navText: ["<span class='fa fa-chevron-left'></span>", "<span class='fa fa-chevron-right'></span>"],
        pagination: false,
        responsive: {
            0: {
                items: 1
            },
            600: {
                items: 3
            },
            1024: {
                items: 4
            },
            1025: {
                items: 5
            }
        }
    });
    $(".regular").slick({
        slidesToShow: 4,
        slidesToScroll: 1,
        autoplay: true,
        autoplaySpeed: 2000,
        speed: 1500,
        responsive: [{
            breakpoint: 1024,
            settings: {
                slidesToShow: 3,
                slidesToScroll: 3,
                infinite: true,
                dots: true
            }
        }, {
            breakpoint: 600,
            settings: {
                slidesToShow: 2,
                slidesToScroll: 2
            }
        }, {
            breakpoint: 480,
            settings: {
                slidesToShow: 1,
                slidesToScroll: 1
            }
        }]
    });
    $.fn.scrollEnd = function(callback, timeout) {
        $(this).scroll(function() {
            var $this = $(this);
            if ($this.data('scrollTimeout')) {
                clearTimeout($this.data('scrollTimeout'));
            }
            $this.data('scrollTimeout', setTimeout(callback, timeout));
        });
    };
    setTimeout(function() {
        $('#slide-1').removeClass('hidden').addClass('animated fadeIn');
    }, 4300);
    $('#get-quote-form').submit(function(event) {
        event.preventDefault();
        var pc = $('#sliderPostcode').val();
        if (typeof pc != "undefined") {
            $('#myModal').modal('show');
            $('#text_postcode').val(pc).css("background", "#cadfbd").attributeName = 'disabled';
        }
    });
    $('#get-quote-form-slide-two').submit(function(event) {
        event.preventDefault();
        var pc = $('#get-quote-form-slide-two #sliderPostcode').val();
        if (typeof pc != "undefined") {
            $('#myModal').modal('show');
            $('#text_postcode').val(pc).css("background", "#cadfbd").attributeName = 'disabled';
        }
    });
    $('#get-quote-form-slide-three').submit(function(event) {
        event.preventDefault();
        var pc = $('#get-quote-form-slide-three #sliderPostcode').val();
        if (typeof pc != "undefined") {
            $('#myModal').modal('show');
            $('#text_postcode').val(pc).css("background", "#cadfbd").attributeName = 'disabled';
        }
    });
    $('#get-quote-form-slide-four').submit(function(event) {
        event.preventDefault();
        var pc = $('#get-quote-form-slide-four #sliderPostcode').val();
        if (typeof pc != "undefined") {
            $('#myModal').modal('show');
            $('#text_postcode').val(pc).css("background", "#cadfbd").attributeName = 'disabled';
        }
    });
});

var pathur = window.location.pathname;
if(pathur == '/conatc-us.php') {

    function initMap() {
        var myLatLng = {
            lat: 51.613693,
            lng: -0.175684
        };
        var map = new google.maps.Map(document.getElementById('map-canvas'), {
            zoom: 14,
            center: myLatLng,
            scrollwheel: false,
        });
        var marker = new google.maps.Marker({
            position: myLatLng,
            map: map,
            title: '698-702 High Rd, London N12 9PY'
        });
    }
    google.maps.event.addDomListener(window, 'load', initMap);

}

$(window).scroll(function() {
    var scroll = $(document).scrollTop();
    if (scroll > 150) {
        $('.contact-backgrounder .contact-title').removeClass('no-visible');
        $('.contact-backgrounder .contact-title').addClass('animated zoomInDown');
    }
    if (scroll > 450) {
        $('.middle-content.new').addClass('truck-run');
    }
    if (scroll > 600) {
        $('.services-title h2').removeClass('hidden');
        $('.services-title h2').addClass('animated fadeInDown');
    }
    // $(window).scrollEnd(function() {
    //     if (scroll < 300) {
    //         $("#get-quote-bubble").removeClass('f');
    //     } else {
    //         $("#get-quote-bubble").addClass('f');
    //     }
    //     $(window).scroll(function() {
    //         $("#get-quote-bubble").removeClass('f');
    //     });
    // }, 200);
});


