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

const sampleStats = `{"days":30,"from":"2026-11-01 07:00:00","to":"2026-11-28 21:10:48","samples":5000,"cap":30,
"cells":[{"wd":5,"h":7,"avg":3.4,"n":40},{"wd":5,"h":8,"avg":9.0,"n":40},{"wd":5,"h":15,"avg":24.0,"n":40},
{"wd":5,"h":20,"avg":16.0,"n":40},{"wd":5,"h":21,"avg":28.6,"n":40},{"wd":0,"h":7,"avg":1.0,"n":40},
{"wd":5,"h":6,"avg":0.0,"n":40}]}`

func TestParseStats(t *testing.T) {
	s, err := parseStats([]byte(sampleStats))
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := s.cell(5, 15); !ok || c.Avg != 24 {
		t.Fatalf("cell(5,15) = %+v, %v", c, ok)
	}
	if _, ok := s.cell(1, 15); ok {
		t.Fatal("cell without data reported as present")
	}
	if _, err := parseStats([]byte(`{"samples":0,"cap":30}`)); err == nil {
		t.Fatal("empty summary accepted")
	}
}

func TestQuietHours(t *testing.T) {
	s, _ := parseStats([]byte(sampleStats))
	got := s.quietHours(5, 3)
	// Lowest three opening hours on Saturday, in clock order; 06:00 is before opening.
	want := []int{7, 8, 20}
	if len(got) != len(want) {
		t.Fatalf("quietHours = %+v", got)
	}
	for i, h := range want {
		if got[i].Hour != h {
			t.Fatalf("quietHours = %+v, want hours %v", got, want)
		}
	}
	if len(s.quietHours(2, 3)) != 0 {
		t.Fatal("quietHours for a weekday without data should be empty")
	}
}

func TestLayoutPopup(t *testing.T) {
	s, _ := parseStats([]byte(sampleStats))
	// Saturday 2026-11-28 20:30 Macau time.
	now := time.Date(2026, 11, 28, 20, 30, 0, 0, macau)
	u := Usage{Users: 26, Cap: 30, Team: 1, TeamCap: 5, HasTeam: true, HasWait: true, Time: "2026-11-28 20:29:10"}
	views := map[string]view{
		"full":    {Usage: u, HasUsage: true, Stats: s, Now: now},
		"loading": {Now: now},
		"failed":  {FailAt: "20:42", StatsErr: true, Now: now},
		"stale":   {Usage: u, HasUsage: true, FailAt: "20:42", Stats: s, Now: now},
	}
	for name, v := range views {
		ops := layoutPopup(v)
		texts := map[string]drawOp{}
		for _, op := range ops {
			if op.X < 0 || op.Y < 0 || op.X+op.W > popupW || op.Y+op.H > popupH {
				t.Errorf("%s: op outside the window: %+v", name, op)
			}
			if op.Kind == opText {
				texts[op.Text] = op
			}
		}
		if name != "full" {
			continue
		}
		for _, want := range []string{"26 / 30", "輪候 0 人", "校隊 1 / 5", "更新 20:29",
			"週六人較少：7 時（3 人）、8 時（9 人）、20 時（16 人）", "5000 筆記錄 · 11-01 至 11-28"} {
			if _, ok := texts[want]; !ok {
				t.Errorf("full: missing text %q", want)
			}
		}
		if texts["26 / 30"].Color != colAmber {
			t.Errorf("full: head count colour = %v", texts["26 / 30"].Color)
		}
		frames := 0
		for _, op := range ops {
			if op.Kind == opFrame {
				frames++
			}
		}
		if frames != 1 {
			t.Errorf("full: %d current-hour frames, want 1", frames)
		}
	}
}

func TestWeekdayIndex(t *testing.T) {
	if got := weekdayIndex(time.Date(2026, 11, 29, 12, 0, 0, 0, macau)); got != 6 {
		t.Fatalf("Sunday = %d, want 6", got)
	}
	if got := weekdayIndex(time.Date(2026, 11, 30, 12, 0, 0, 0, macau)); got != 0 {
		t.Fatalf("Monday = %d, want 0", got)
	}
}
