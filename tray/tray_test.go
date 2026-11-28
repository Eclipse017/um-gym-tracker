package main

import (
	"encoding/binary"
	"image/color"
	"testing"
	"time"
)

func TestParseUsage(t *testing.T) {
	body := []byte(`{"usage-count":"21 / 30","um-team-usage-count":"0 / 5","num-of-waiting":"00","data-time":"2026-11-28 15:16:46","cdapp.usage-page.fitnessroom.title":"x"}`)
	u, err := parseUsage(body)
	if err != nil {
		t.Fatal(err)
	}
	want := Usage{Users: 21, Cap: 30, Team: 0, TeamCap: 5, Waiting: 0, HasTeam: true, HasWait: true, Time: "2026-11-28 15:16:46"}
	if u != want {
		t.Fatalf("got %+v, want %+v", u, want)
	}
	if got := u.tooltip(); got != "澳大健身房 21/30 · 排隊 0 · 15:16" {
		t.Fatalf("tooltip = %q", got)
	}
}

func TestParseUsageRejectsMissingCount(t *testing.T) {
	for _, body := range []string{`{}`, `{"usage-count":"CLOSED"}`, `not json`} {
		if _, err := parseUsage([]byte(body)); err == nil {
			t.Errorf("parseUsage(%q) returned no error", body)
		}
	}
}

func TestParseUsageOptionalFields(t *testing.T) {
	u, err := parseUsage([]byte(`{"usage-count":"3/30"}`))
	if err != nil {
		t.Fatal(err)
	}
	if u.HasTeam || u.HasWait || u.Users != 3 {
		t.Fatalf("got %+v", u)
	}
}

func TestLevelColor(t *testing.T) {
	cases := []struct {
		users, cap int
		want       color.NRGBA
	}{{0, 30, colGreen}, {17, 30, colGreen}, {18, 30, colAmber}, {26, 30, colAmber}, {27, 30, colRed}, {30, 30, colRed}, {5, 0, colGrey}}
	for _, c := range cases {
		if got := levelColor(c.users, c.cap); got != c.want {
			t.Errorf("levelColor(%d,%d) = %v, want %v", c.users, c.cap, got, c.want)
		}
	}
}

func TestEncodeICO(t *testing.T) {
	ico := usageIcon(Usage{Users: 24, Cap: 30})
	le := binary.LittleEndian
	if le.Uint16(ico[2:]) != 1 || le.Uint16(ico[4:]) != 1 {
		t.Fatal("bad ICONDIR")
	}
	if ico[6] != iconSize || ico[7] != iconSize {
		t.Fatal("bad entry size")
	}
	size, off := le.Uint32(ico[14:]), le.Uint32(ico[18:])
	if int(off+size) != len(ico) {
		t.Fatalf("entry says %d bytes at %d, file is %d", size, off, len(ico))
	}
	if h := int32(le.Uint32(ico[off+8:])); h != 2*iconSize {
		t.Fatalf("DIB height = %d", h)
	}
}

func TestItoa2(t *testing.T) {
	for n, want := range map[int]string{0: "0", 7: "7", 10: "10", 30: "30", 99: "99"} {
		if got := itoa2(n); got != want {
			t.Errorf("itoa2(%d) = %q", n, got)
		}
	}
}

func TestMacauClock(t *testing.T) {
	utc := time.Date(2026, 11, 28, 12, 32, 0, 0, time.UTC)
	if got := macauClock(utc); got != "20:32" {
		t.Fatalf("macauClock = %q", got)
	}
}
