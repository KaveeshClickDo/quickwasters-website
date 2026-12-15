package cleanup

import (
	"testing"
)

func TestEmptyImages(t *testing.T) {
	const src = `<div class="cover-map">

  <!-- <img class="img-responsive" src=""> -->

  <img class="img-responsive" src="">
  <img class="map" src="/images/pages/coverage/map.png" alt="">
  <!-- <img src=""> and a note -->
</div>`
	// The tags go and their lines keep their indentation (written out, as editors drop spaces at a line's end).
	const want = "<div class=\"cover-map\">\n\n  \n\n  \n" + `  <img class="map" src="/images/pages/coverage/map.png" alt="">
  <!-- <img src=""> and a note -->
</div>`
	if n := EmptyImageTags([]byte(src)); n != 3 {
		t.Errorf("EmptyImageTags before = %d, want 3", n)
	}
	log := NewLog()
	got := string(emptyImages([]byte(src), log))
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if log.Counts["images: tag with no address removed"] != 1 || log.Counts["images: comment holding only a tag with no address removed"] != 1 {
		t.Errorf("log: %v", log.Counts)
	}
	// The comment with a note isn't only the tag, so it stays, and the check still counts it.
	if n := EmptyImageTags([]byte(got)); n != 1 {
		t.Errorf("EmptyImageTags after = %d, want 1", n)
	}
}
