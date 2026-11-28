package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	usageURL = "https://isw.um.edu.mo/cdweb/pubapi/usages/fitness-room"
	pageURL  = "https://isw.um.edu.mo/cdweb/pages/fitnessRoomUsage"
)

// Usage is one reading of the fitness room counters.
type Usage struct {
	Users, Cap       int
	Team, TeamCap    int
	Waiting          int
	HasTeam, HasWait bool
	Time             string // Macau wall-clock time as reported by the server
}

var pairRe = regexp.MustCompile(`^\s*(\d+)\s*/\s*(\d+)\s*$`)

func parsePair(s string) (int, int, bool) {
	m := pairRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	return a, b, true
}

func parseUsage(body []byte) (Usage, error) {
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return Usage{}, fmt.Errorf("invalid JSON: %w", err)
	}
	str := func(k string) string {
		switch v := raw[k].(type) {
		case string:
			return v
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
		return ""
	}

	var u Usage
	var ok bool
	if u.Users, u.Cap, ok = parsePair(str("usage-count")); !ok {
		return Usage{}, fmt.Errorf("unexpected usage-count %q", str("usage-count"))
	}
	u.Team, u.TeamCap, u.HasTeam = parsePair(str("um-team-usage-count"))
	if w, err := strconv.Atoi(strings.TrimSpace(str("num-of-waiting"))); err == nil {
		u.Waiting, u.HasWait = w, true
	}
	u.Time = str("data-time")
	return u, nil
}

func fetchUsage(ctx context.Context, client *http.Client) (Usage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, usageURL, nil)
	if err != nil {
		return Usage{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (um-gym-tray)")
	resp, err := client.Do(req)
	if err != nil {
		return Usage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Usage{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Usage{}, err
	}
	return parseUsage(body)
}

// shortTime turns "2026-11-28 20:02:46" into "20:02".
func shortTime(s string) string {
	if t, err := time.Parse("2006-01-02 15:04:05", s); err == nil {
		return t.Format("15:04")
	}
	return s
}

func (u Usage) tooltip() string {
	s := fmt.Sprintf("澳大健身房 %d/%d", u.Users, u.Cap)
	if u.HasWait {
		s += fmt.Sprintf(" · 排隊 %d", u.Waiting)
	}
	if u.Time != "" {
		s += " · " + shortTime(u.Time)
	}
	return s
}

// macauClock formats t as HH:MM in Macau time (UTC+8), matching the server's timestamps.
func macauClock(t time.Time) string {
	return t.In(macau).Format("15:04")
}

var macau = time.FixedZone("CST", 8*3600)
