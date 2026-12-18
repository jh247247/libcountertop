package screens

import (
	"testing"
	"time"
)

func TestPhotoCaption(t *testing.T) {
	midnight := time.Date(2017, 1, 1, 0, 15, 0, 0, time.FixedZone("AWST", 8*3600))
	for _, c := range []struct {
		place string
		taken time.Time
		want  string
	}{
		{"Perth, Australia", midnight, "Perth, Australia · 1 Jan 2017"},
		{"", midnight, "1 Jan 2017"},
		{"Australia", time.Time{}, "Australia"},
		{"", time.Time{}, ""},
	} {
		if got := photoCaption(c.place, c.taken); got != c.want {
			t.Errorf("caption = %q, want %q", got, c.want)
		}
	}
}
