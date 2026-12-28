package gutil

import (
	"fmt"
	"testing"
	"time"
)

func TestDateFormatMicroseconds(t *testing.T) {
	const layout = "yyyy-MM-dd hh:mm:ss.tttttt"
	tests := []struct {
		name string
		ns   int
		want string
	}{
		{"full", 379415000, "379415"},
		{"trailing zeros", 379400000, "379400"},
		{"leading zeros", 12000, "000012"},
		{"zero", 0, "000000"},
		{"sub-microsecond", 999, "000000"},
		{"truncation", 999999999, "999999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := time.Date(2017, 3, 22, 10, 21, 55, tt.ns, time.UTC)
			want := "2017-03-22 10:21:55." + tt.want
			seen := make(map[string]int)
			for i := 0; i < 100; i++ {
				seen[DateFormat(tm, layout)]++
			}
			t.Logf("correct=%d/100, distinct=%d", seen[want], len(seen))
			if len(seen) != 1 || seen[want] != 100 {
				t.Errorf("want %q on every call; got %v", want, seen)
			}
			for n := 1; n <= 6; n++ {
				token := fmt.Sprintf("%.*s", n, "tttttt")
				if got := DateFormat(tm, token); got != tt.want[:n] {
					t.Errorf("layout %q: got %q, want %q", token, got, tt.want[:n])
				}
			}
		})
	}
}

func TestDateFormatMixedTokens(t *testing.T) {
	tm := time.Date(2024, 1, 2, 23, 4, 5, 123456789, time.FixedZone("test", 8*3600))
	tests := []struct{ layout, want string }{
		{"yyyy/MM/dd hh:mm:ss", "2024/01/02 23:04:05"},
		{"t tt ttt tttt ttttt tttttt", "1 12 123 1234 12345 123456"},
		{"tttttt/tttttt yyyy yyyy MM mm", "123456/123456 2024 2024 01 04"},
		{"", ""},
		{"[X]", "[X]"},
	}
	for _, tt := range tests {
		if got := DateFormat(tm, tt.layout); got != tt.want {
			t.Errorf("layout %q: got %q, want %q", tt.layout, got, tt.want)
		}
	}
}
