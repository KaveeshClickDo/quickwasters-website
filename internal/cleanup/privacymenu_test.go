package cleanup

import (
	"strings"
	"testing"
)

// The privacy page's side menu: tabs whose scripts are missing become links to their sections, which all stay shown.
func TestPrivacyMenu(t *testing.T) {
	const src = `<div class="col-sm-3 p-0 pp_side_menu"><div class="row">
	<div class="col-sm-12 p-0">
		<div class="pp_term_conditon tab1 active" tab="1">
			Data Request Form
		</div>
	</div>
	<div class="col-sm-12 p-0"><div class="pp_term_conditon tab2" tab="2">Terms and Condition</div></div>
	<div class="col-sm-12 p-0"><div class="pp_term_conditon tab3" tab="3">Data Privacy</div></div>
</div></div>
<div class="col-sm-9 privacy_policy"><div class="row">
	<div class="col-sm-12 tab1_content"><form id="mail_form"></form></div>
	<div class="col-sm-12 tab2_content"><p class="title2">TERMS &amp; CONDITIONS:</p></div>
	<div class="col-sm-12 tab3_content" id="privacy"><p>Data</p></div>
</div></div>`
	const want = `<div class="col-sm-3 p-0 pp_side_menu"><div class="row">
	<div class="col-sm-12 p-0">
		<div class="pp_term_conditon tab1 active">
			<a href="#data-request-form">Data Request Form</a>
		</div>
	</div>
	<div class="col-sm-12 p-0"><div class="pp_term_conditon tab2"><a href="#terms-and-condition">Terms and Condition</a></div></div>
	<div class="col-sm-12 p-0"><div class="pp_term_conditon tab3"><a href="#privacy">Data Privacy</a></div></div>
</div></div>
<div class="col-sm-9 privacy_policy"><div class="row">
	<div class="col-sm-12 tab1_content" id="data-request-form"><form id="mail_form"></form></div>
	<div class="col-sm-12 tab2_content" id="terms-and-condition"><p class="title2">TERMS &amp; CONDITIONS:</p></div>
	<div class="col-sm-12 tab3_content" id="privacy"><p>Data</p></div>
</div></div>`
	if p := PrivacyMenuProblems([]byte(src)); len(p) != 3 {
		t.Errorf("problems before: %q", p)
	}
	log := NewLog()
	got := string(privacyMenu([]byte(src), log))
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if p := PrivacyMenuProblems([]byte(got)); len(p) != 0 {
		t.Errorf("problems after: %q", p)
	}
	if log.Counts["privacy menu: item linked to its section"] != 3 {
		t.Errorf("log: %v", log.Counts)
	}
	// A link to a section that isn't there is a problem.
	broken := strings.Replace(got, `id="data-request-form"`, "", 1)
	if p := PrivacyMenuProblems([]byte(broken)); len(p) != 1 || !strings.Contains(p[0], "#data-request-form") {
		t.Errorf("problems with a missing section: %q", p)
	}
	// Other pages don't change.
	const other = `<div class="tab1_content"><p>x</p></div><div tab="1">y</div>`
	if got := string(privacyMenu([]byte(other), NewLog())); got != other {
		t.Errorf("changed another page: %s", got)
	}
}
