package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"
)

// view is everything the popup shows.
type view struct {
	Usage    Usage
	HasUsage bool
	FailAt   string // Macau HH:MM of the last failed fetch, "" if the last one worked
	Stats    *Stats
	StatsErr bool
	Now      time.Time // Macau time
}

var current struct {
	sync.Mutex
	view
}

func snapshot() view {
	current.Lock()
	defer current.Unlock()
	v := current.view
	v.Now = time.Now().In(macau)
	return v
}

type opKind int

const (
	opRect opKind = iota
	opFrame
	opText
)

type align int

const (
	alignLeft align = iota
	alignCenter
	alignRight
)

// drawOp is one drawing instruction in 96-dpi pixels; the platform code scales it.
type drawOp struct {
	Kind       opKind
	X, Y, W, H int
	Color      color.NRGBA
	Text       string
	Size       int
	Bold       bool
	Align      align
}

const (
	popupW   = 378
	popupH   = 322
	popupPad = 14
	labelW   = 30
	cellW    = 20
	cellH    = 19
	gridTop  = 126
)

var (
	colBg      = color.NRGBA{0xff, 0xff, 0xff, 0xff}
	colText    = color.NRGBA{0x20, 0x21, 0x24, 0xff}
	colMuted   = color.NRGBA{0x5f, 0x63, 0x68, 0xff}
	colEmpty   = color.NRGBA{0xe8, 0xea, 0xed, 0xff}
	weekdayZh  = [7]string{"一", "二", "三", "四", "五", "六", "日"}
	gridBottom = gridTop + 7*cellH
)

// weekdayIndex maps Go's Sunday-based weekday to 0 = Monday.
func weekdayIndex(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }

// layoutPopup returns the drawing instructions for the popup. Its size is fixed
// (popupW x popupH) so the window never has to resize while visible.
func layoutPopup(v view) []drawOp {
	inner := popupW - 2*popupPad
	text := func(x, y, w, h int, s string, size int, c color.NRGBA, a align, bold bool) drawOp {
		return drawOp{Kind: opText, X: x, Y: y, W: w, H: h, Text: s, Size: size, Color: c, Align: a, Bold: bold}
	}
	ops := []drawOp{
		{Kind: opRect, X: 0, Y: 0, W: popupW, H: popupH, Color: colBg},
		text(popupPad, 10, inner, 20, "澳大健身房", 14, colText, alignLeft, true),
	}

	switch {
	case v.FailAt != "":
		ops = append(ops, text(popupPad, 10, inner, 20, "更新失敗 "+v.FailAt, 12, colRed, alignRight, false))
	case v.HasUsage:
		ops = append(ops, text(popupPad, 10, inner, 20, "更新 "+shortTime(v.Usage.Time), 12, colMuted, alignRight, false))
	}

	if v.HasUsage {
		u := v.Usage
		ops = append(ops, text(popupPad, 34, 150, 44, fmt.Sprintf("%d / %d", u.Users, u.Cap), 32, levelColor(u.Users, u.Cap), alignLeft, true))
		wait, team := "輪候 —", "校隊 —"
		if u.HasWait {
			wait = fmt.Sprintf("輪候 %d 人", u.Waiting)
		}
		if u.HasTeam {
			team = fmt.Sprintf("校隊 %d / %d", u.Team, u.TeamCap)
		}
		ops = append(ops,
			text(popupPad+160, 38, inner-160, 18, wait, 13, colText, alignLeft, false),
			text(popupPad+160, 58, inner-160, 18, team, 13, colText, alignLeft, false))
	} else {
		msg := "載入中…"
		if v.FailAt != "" {
			msg = "無法取得即時人數"
		}
		ops = append(ops, text(popupPad, 34, inner, 44, msg, 16, colMuted, alignLeft, false))
	}

	ops = append(ops, text(popupPad, 84, inner, 18, "近 30 天平均人數（星期 × 小時）", 13, colText, alignLeft, true))

	gridX := popupPad + labelW
	for h := firstHour; h <= lastHour; h++ {
		ops = append(ops, text(gridX+(h-firstHour)*cellW, gridTop-18, cellW, 16, fmt.Sprint(h), 11, colMuted, alignCenter, false))
	}
	today, hourNow := weekdayIndex(v.Now), v.Now.Hour()
	for wd := 0; wd < 7; wd++ {
		y := gridTop + wd*cellH
		c := colMuted
		if wd == today {
			c = colText
		}
		ops = append(ops, text(popupPad, y, labelW-6, cellH-1, weekdayZh[wd], 12, c, alignCenter, wd == today))
		for h := firstHour; h <= lastHour; h++ {
			x := gridX + (h-firstHour)*cellW
			cell, ok := StatCell{}, false
			if v.Stats != nil {
				cell, ok = v.Stats.cell(wd, h)
			}
			if !ok {
				ops = append(ops, drawOp{Kind: opRect, X: x, Y: y, W: cellW - 1, H: cellH - 1, Color: colEmpty})
			} else {
				n := int(math.Round(cell.Avg))
				ops = append(ops,
					drawOp{Kind: opRect, X: x, Y: y, W: cellW - 1, H: cellH - 1, Color: levelColor(n, v.Stats.Cap)},
					text(x, y, cellW-1, cellH-1, fmt.Sprint(n), 11, colBg, alignCenter, false))
			}
			if wd == today && h == hourNow {
				ops = append(ops, drawOp{Kind: opFrame, X: x - 1, Y: y - 1, W: cellW + 1, H: cellH + 1, Color: colText})
			}
		}
	}

	line1, line2 := statsLines(v)
	ops = append(ops,
		text(popupPad, gridBottom+8, inner, 18, line1, 13, colText, alignLeft, false),
		text(popupPad, gridBottom+30, inner, 16, line2, 11, colMuted, alignLeft, false))
	return ops
}

// statsLines returns the "quiet hours today" line and the footnote.
func statsLines(v view) (string, string) {
	s := v.Stats
	if s == nil {
		if v.StatsErr {
			return "歷史數據載入失敗", "稍後會自動重試"
		}
		return "歷史數據載入中…", ""
	}
	line1 := "今天（週" + weekdayZh[weekdayIndex(v.Now)] + "）暫無歷史數據"
	if quiet := s.quietHours(weekdayIndex(v.Now), 3); len(quiet) > 0 {
		parts := make([]string, len(quiet))
		for i, c := range quiet {
			parts[i] = fmt.Sprintf("%d 時（%d 人）", c.Hour, int(math.Round(c.Avg)))
		}
		line1 = "週" + weekdayZh[weekdayIndex(v.Now)] + "人較少：" + strings.Join(parts, "、")
	}
	line2 := fmt.Sprintf("%d 筆記錄 · %s 至 %s", s.Samples, monthDay(s.From), monthDay(s.To))
	if daysBetween(s.From, s.To) < 7 {
		line2 += " · 不足 7 天，僅供參考"
	}
	return line1, line2
}

// monthDay turns "2026-11-28 20:23:07" into "11-28".
func monthDay(s string) string {
	if len(s) >= 10 {
		return s[5:10]
	}
	return s
}

func daysBetween(from, to string) int {
	const layout = "2006-01-02 15:04:05"
	a, err1 := time.Parse(layout, from)
	b, err2 := time.Parse(layout, to)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}
