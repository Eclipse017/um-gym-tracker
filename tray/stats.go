package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
)

// statsURL is written by collect.py on the repo's data branch.
const statsURL = "https://raw.githubusercontent.com/Eclipse017/um-gym-tracker/data/stats30.json"

const (
	firstHour = 7 // the fitness room opens 07:00-23:00
	lastHour  = 22
)

// StatCell is the average head count for one weekday (0 = Monday) and hour.
type StatCell struct {
	Weekday int     `json:"wd"`
	Hour    int     `json:"h"`
	Avg     float64 `json:"avg"`
	N       int     `json:"n"`
}

// Stats is the 30-day summary of the shared history.
type Stats struct {
	Days    int        `json:"days"`
	From    string     `json:"from"`
	To      string     `json:"to"`
	Samples int        `json:"samples"`
	Cap     int        `json:"cap"`
	Cells   []StatCell `json:"cells"`
}

func parseStats(body []byte) (*Stats, error) {
	var s Stats
	if err := json.Unmarshal(body, &s); err != nil {
		return nil, err
	}
	if s.Cap <= 0 || s.Samples <= 0 {
		return nil, errors.New("stats: empty summary")
	}
	return &s, nil
}

func fetchStats(ctx context.Context, client *http.Client) (*Stats, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, statsURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return parseStats(body)
}

// cell returns the entry for a weekday and hour, if there is data for it.
func (s *Stats) cell(weekday, hour int) (StatCell, bool) {
	for _, c := range s.Cells {
		if c.Weekday == weekday && c.Hour == hour && c.N > 0 {
			return c, true
		}
	}
	return StatCell{}, false
}

// quietHours returns up to n opening hours of the weekday with the lowest
// average head count, in clock order.
func (s *Stats) quietHours(weekday, n int) []StatCell {
	var cells []StatCell
	for h := firstHour; h <= lastHour; h++ {
		if c, ok := s.cell(weekday, h); ok {
			cells = append(cells, c)
		}
	}
	sort.SliceStable(cells, func(i, j int) bool { return cells[i].Avg < cells[j].Avg })
	if len(cells) > n {
		cells = cells[:n]
	}
	sort.Slice(cells, func(i, j int) bool { return cells[i].Hour < cells[j].Hour })
	return cells
}
