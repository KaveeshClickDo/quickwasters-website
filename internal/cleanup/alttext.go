package cleanup

import (
	"html"
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// altTexts are the words for the exported pages' pictures that had none, by the picture's address: what each shows,
// in a few plain words. "" marks decoration, an icon beside words that say the same: it gets alt="", so screen
// readers pass over it. A picture with words of its own keeps them. The pages rebuilt by hand carry their own.
var altTexts = map[string]string{
	"/images/Junk-Removal-Services-in-Chelsea.png":                                                 "Three smiling people in green T-shirts outdoors",
	"/images/Junk-Removal-Services-in-Fulham.png":                                                  "Three people in green T-shirts looking at clipboards outdoors",
	"/images/Rubbish-Removal-Camden-Widget.png":                                                    "",
	"/images/Rubbish-Removal-Chelsea-Widget.png":                                                   "",
	"/images/Rubbish-Removal-Fulham-Widget.png":                                                    "",
	"/images/Rubbish-Removal-Hammersmith-Widget.png":                                               "",
	"/images/Rubbish-Removal-Services-in-Camden.png":                                               "A pile of dumped rubbish, boxes and building debris on the grass beside a row of trees",
	"/images/Rubbish-Removal-Services-in-Chelsea.png":                                              "People in gloves picking up litter into green bags on the grass",
	"/images/Rubbish-Removal-Services-in-Fulham.png":                                               "Three people in green T-shirts looking at clipboards outdoors",
	"/images/Rubbish-Removal-Services-in-Hammersmith.png":                                          "Wheelie bins by the road, with a bin lorry behind",
	"/images/service-page/Rubbish-Removal-in-Camden.jpg":                                           "Rubbish Removal Camden banner, with a bin and a recycling symbol",
	"/images/service-page/Rubbish-Removal-in-Chelsea.jpg":                                          "Rubbish Removal Chelsea banner, with a bin and a hand picking up litter",
	"/images/service-page/Rubbish-Removal-in-Fulham.jpg":                                           "Rubbish Removal Fulham banner, with a recycling symbol and volunteers collecting litter",
	"/images/service-page/Rubbish-Removal-in-Hammersmith.jpg":                                      "Rubbish Removal Hammersmith banner, with a bin and two people in high-visibility vests picking up litter",
	"/images/Specialized-Junk-Removal-Services-in-Camden.png":                                      "Yellow, red, green and blue recycling bins in a row",
	"/images/Specialized-Junk-Removal-Services-in-Hammersmith.png":                                 "Volunteers in high-visibility vests picking up litter in a park",
	"/images/Waste-Removal-Process-in-Camden.png":                                                  "Hands sorting plastic bottles into a recycling bin",
	"/images/Waste-Removal-Process-in-Chelsea.png":                                                 "A worker in an orange high-visibility jacket",
	"/images/Waste-Removal-Process-in-Fulham.png":                                                  "A worker in orange high-visibility clothing wheeling an orange bin",
	"/images/Waste-Removal-Process-in-Hammersmith.png":                                             "A green wheelie bin beside a full black rubbish bag",
	"/wp-content/uploads/2024/07/Affordable-Dishwasher-Disposal-London.jpg":                        "A gloved hand at an open dishwasher",
	"/wp-content/uploads/2024/07/Best-Gas-Oven-Removal-in-London.jpg":                              "A clean kitchen with a gas oven and a cooker hood",
	"/wp-content/uploads/2024/07/Best-Tumble-Dryer-Disposal-Services.jpg":                          "A front-loading tumble dryer with laundry inside",
	"/wp-content/uploads/2024/07/Eco-Friendly-Man-and-Van-Rubbish-Removal.png":                     "A worker throwing a rubbish bag into a lorry",
	"/wp-content/uploads/2024/07/Fast-Dishwasher-Disposal-London.jpg":                              "A technician in blue overalls working on a dishwasher",
	"/wp-content/uploads/2024/07/Kitchen-Cupboard-Removal-Near-London.png":                         "Empty white kitchen cupboards with their doors open",
	"/wp-content/uploads/2024/07/kitchen-tiles-disposal-in-london.png":                             "A gloved hand scraping grout between white tiles",
	"/wp-content/uploads/2024/07/London-Kitchen-Cupboard-Removal-Services.png":                     "A man taking apart old kitchen cupboards",
	"/wp-content/uploads/2024/07/London-Kitchen-Removal.png":                                       "A woman sorting kitchen waste into recycling boxes",
	"/wp-content/uploads/2024/07/London-Tumble-Dryer-Disposal.jpg":                                 "A white tumble dryer",
	"/wp-content/uploads/2024/07/London-White-Goods-Disposal-Services.jpg":                         "A pile of old appliances and scrap metal",
	"/wp-content/uploads/2024/07/Man-and-Van-Rubbish-Removal-Services-in-London.png":               "A worker in orange high-visibility clothing loading a rubbish lorry",
	"/wp-content/uploads/2024/07/Organic-Waste-1.png":                                              "Food scraps in a compost bucket on the grass",
	"/wp-content/uploads/2024/07/Professional-cooker-removal-London.png":                           "A smiling woman carrying bags of rubbish",
	"/wp-content/uploads/2024/07/Professional-Dishwasher-Disposal-London.jpg":                      "A technician in blue overalls fixing an appliance in a kitchen",
	"/wp-content/uploads/2024/07/Professional-Kitchen-Removal-Services-in-London-.png":             "Green and yellow recycling bins in a kitchen",
	"/wp-content/uploads/2024/07/Professional-Microwave-Disposal-in-London.jpg":                    "A microwave on a kitchen counter",
	"/wp-content/uploads/2024/07/Professional-White-Goods-Disposal-London.jpg":                     "Hands taking apart an old appliance",
	"/wp-content/uploads/2024/07/Reliable-Dishwasher-Disposal-London.jpg":                          "Two workers in blue uniforms moving a dishwasher in a kitchen",
	"/wp-content/uploads/2024/07/Reliable-Gas-Oven-Removal-London.png":                             "A woman in a green top standing in front of a Quick Wasters van",
	"/wp-content/uploads/2024/07/Reliable-Man-and-Van-Rubbish-Collection.jpg":                      "A worker in high-visibility clothing at the back of a rubbish lorry",
	"/wp-content/uploads/2024/07/Reliable-Tumble-Dryer-Disposal-London.png":                        "A washing machine and a tumble dryer side by side",
	"/wp-content/uploads/2024/07/Removal-of-gas-cooker.jpg":                                        "Close-up of a gas cooker's burner",
	"/wp-content/uploads/2024/07/Tumble-Dryer-Near-Disposal.jpg":                                   "A white tumble dryer with its door open",
	"/wp-content/uploads/2024/07/Verminous-rubbish-1.png":                                          "Hands putting rubbish into a blue bag",
	"/wp-content/uploads/2024/07/White-Goods-Disposal-services-in-London.jpg":                      "A rubbish lorry on the road",
	"/wp-content/uploads/2024/12/Best-Decking-Removal-Services-London.png":                         "Two crew members in green standing by a Quick Wasters van",
	"/wp-content/uploads/2024/12/Carboard-Removal-Services-in-London.png":                          "A Quick Wasters van parked on a London street",
	"/wp-content/uploads/2024/12/Comprehensive-Shed-Clearance-Services-in-London-1.png":            "A Quick Wasters van parked outside a house",
	"/wp-content/uploads/2024/12/Shed-Clearance-Services-in-London.png":                            "A white van parked on a residential street",
	"/wp-content/uploads/2025/01/Affordable-Sofa-Removal-Services-in-London.png":                   "An old dark grey sofa in an empty room",
	"/wp-content/uploads/2025/01/Best-Commercial-Cleaning-Services-in-London.png":                  "A smiling cleaner in gloves and goggles holding a spray bottle and a cloth",
	"/wp-content/uploads/2025/01/Commercial-Cleaning-Experts-in-London.png":                        "A cleaner in a face mask dusting a wall with a long duster",
	"/wp-content/uploads/2025/01/Eco-friendly-Commercial-Cleaning-Services-in-London.png":          "A gloved hand wiping a glass window with a green cloth",
	"/wp-content/uploads/2025/01/Eco-Friendly-Flat-Clearance-in-London.png":                        "Old furniture and a small fridge on a patio, ready for collection",
	"/wp-content/uploads/2025/01/Eco-Friendly-Sofa-Removal-Services-in-London.png":                 "An old black leather sofa",
	"/wp-content/uploads/2025/01/Quick-Wasters-Reliable-Office-Cleaning-in-London.png.png":         "A cleaner in a face mask dusting a kitchen with a long duster",
	"/wp-content/uploads/2025/03/Environmental-Impact-of-improper-Mattress-Disposal.jpg":           "A Quick Wasters van parked by a house",
	"/wp-content/uploads/2025/03/Hippo-Bag-Collection-in-London.png":                               "A yellow skip bag full of garden waste on a pavement",
	"/wp-content/uploads/2025/03/London-Commercial-Waste-Disposal-Services.png":                    "Old office fans, heaters and boxes piled up for disposal",
	"/wp-content/uploads/2025/03/Smooth-Office-Rubbish-Removal-in-London.png":                      "A Quick Wasters van parked on a street",
	"/wp-content/uploads/2025/03/Types-of-Private-Bins-Quick-Wasters-Offers-in-London.png":         "A green commercial bin full of black rubbish bags",
	"/wp-content/uploads/2025/04/Affordable-Mattress-Removal-Services-in-London.png":               "An old mattress leaning against a wall outside",
	"/wp-content/uploads/2025/04/Hippo-Bag-Collection-in-London-Made-Easy-by-Quick-Wasters.png":    "A white bulk bag of garden waste on the grass",
	"/wp-content/uploads/2025/04/Old-Bed-Removal-Services-in-London.png":                           "An old wooden bed frame and mattress on the grass, waiting for collection",
	"/wp-content/uploads/2025/04/Old-Fridge-Removal-Services-Near-London.png":                      "An old fridge lying by a hedge, waiting for removal",
	"/wp-content/uploads/2025/04/Professional-Fridge-Removal-Services-in-London.png":               "A black drinks fridge with its cable unplugged",
	"/wp-content/uploads/2025/04/Request-Quick-Wasters-Washing-Machine-Disposal-in-London.png":     "A white washing machine",
	"/wp-content/uploads/2025/04/Washing-Machine-Disposal-and-Recycling-in-London.png":             "An old white washing machine",
	"/wp-content/uploads/2025/05/London-Waste-Management-Solutions-for-Small-Businesses.png":       "Flattened cardboard boxes and packaging waste in an office",
	"/wp-content/uploads/2025/07/Eco-Friendly-Flooring-Disposal-Services-in-London-1.png":          "Old floor tiles and bags of flooring waste piled by a wall",
	"/wp-content/uploads/2025/07/quick-floor-disposal-company-london-1.png":                        "A Quick Wasters van parked outside a building",
	"/wp-content/uploads/2026/03/Builders-and-Construction-Waste-Removal-in-Hackney-1024x683.webp": "Workers carrying bags of rubble and a crate of debris on a building site",
	"/wp-content/uploads/2026/03/Builders-and-Construction-Waste-Removal-in-Harrow-1024x683.webp":  "Workers loading rubble, timber and bags into a van, beside a wheelbarrow of debris",
	"/wp-content/uploads/2026/03/Business-Waste-Removal-in-Kilburn-1024x683.webp":                  "Three workers holding boxes of office files in front of a van",
	"/wp-content/uploads/2026/03/Commercial-Waste-Removal-and-Clearance-in-Harrow-1024x683.webp":   "Workers loading office chairs, boxes and bags into a van up a ramp",
	"/wp-content/uploads/2026/03/Construction-and-Builders-Waste-Removal-in-Kilburn-1024x683.webp": "Three workers with broken bricks, a wheelbarrow of rubble and timber",
	"/wp-content/uploads/2026/03/Garage-Waste-Removal-in-Hackney-1024x683.webp":                    "Two workers carrying boxes and bags out of a cluttered garage",
	"/wp-content/uploads/2026/03/Garden-Waste-Disposal-in-Kilburn-1024x683.webp":                   "Three workers with garden cuttings, a full garden waste bag and a rake",
	"/wp-content/uploads/2026/03/Household-Waste-Clearance-Ealing-1024x683.webp":                   "Two workers carrying boxes and a rolled-up rug out of a cluttered living room",
	"/wp-content/uploads/2026/03/Household-Waste-Clearance-in-Kilburn-1024x683.webp":               "Three workers carrying a rolled rug, a box of household items and a rubbish bag",
	"/wp-content/uploads/2026/03/Residential-Rubbish-Removal-Services-in-Harrow-1024x683.webp":     "Workers loading an armchair, a rolled rug and bags into a van outside a house",
}

// altAttr is an image tag's alt attribute, however the export wrote it.
var altAttr = regexp.MustCompile(`\s+alt=(?:"[^"]*"|'[^']*'|[^\s>]*)`)

// altText gives the pictures in altTexts their words, where they have none or alt="".
func altText(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag || t.Name != "img" {
			continue
		}
		addr, _ := t.Attr("src")
		words, listed := altTexts[addr]
		if !listed {
			continue
		}
		alt, has := t.Attr("alt")
		if strings.TrimSpace(alt) != "" || (has && words == "") {
			continue
		}
		tag := string(src[t.Start:t.End])
		attr := ` alt="` + html.EscapeString(words) + `"`
		out := strings.Replace(tag, "<img", "<img"+attr, 1)
		if loc := altAttr.FindStringIndex(tag); has && loc != nil {
			out = tag[:loc[0]] + attr + tag[loc[1]:]
		}
		if out == tag {
			continue
		}
		edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End, New: out})
		if words == "" {
			log.Add("images: alt=\"\" given to decoration", 1)
		} else {
			log.Add("images: alt text given", 1)
		}
	}
	return htmlscan.Apply(src, edits)
}
