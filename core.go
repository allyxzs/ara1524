package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Metric struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}
type Item struct {
	Title  string  `json:"title"`
	Detail string  `json:"detail"`
	Status string  `json:"status"`
	Value  float64 `json:"value"`
}
type Result struct {
	Agent    string   `json:"agent"`
	Score    float64  `json:"score"`
	Metrics  []Metric `json:"metrics"`
	Items    []Item   `json:"items"`
	Warnings []string `json:"warnings"`
	Steps    []string `json:"steps"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func (r Result) JSON() string {
	b, _ := json.MarshalIndent(r, "", "  ")
	return string(b)
}
func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
func trunc(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
var _ = fmt.Sprintf
type Topic struct {
	Name      string  `json:"name"`
	Priority  float64 `json:"priority"`
	Agreement float64 `json:"agreement"`
}
type Input struct {
	Participants    int     `json:"participants"`
	SessionsPlanned int     `json:"sessions_planned"`
	ChildrenInvolved bool   `json:"children_involved"`
	Topics          []Topic `json:"topics"`
}

func DemoInput() Input {
	return Input{Participants: 2, SessionsPlanned: 3, ChildrenInvolved: true, Topics: []Topic{
		{"Weekly schedule with the children", 5, 40},
		{"Holidays and birthdays", 4, 70},
		{"Shared expenses", 3, 55},
		{"School choices", 2, 85},
	}}
}

func Analyze(in Input) (Result, error) {
	if len(in.Topics) == 0 {
		return Result{}, fmt.Errorf("no topics")
	}
	topics := append([]Topic{}, in.Topics...)
	sort.SliceStable(topics, func(i, j int) bool { return topics[i].Priority > topics[j].Priority })
	sessions := in.SessionsPlanned
	if sessions < 1 {
		sessions = 1
	}
	totalPriority, sumAgreement := 0.0, 0.0
	for _, t := range topics {
		totalPriority += clamp(t.Priority, 1, 5)
		sumAgreement += clamp(t.Agreement, 0, 100)
	}
	sessionMinutes := 90.0
	var items []Item
	var warnings []string
	seen := map[string]bool{}
	warn := func(c string) {
		if !seen[c] {
			seen[c] = true
			warnings = append(warnings, c)
		}
	}
	gaps := 0
	for _, t := range topics {
		agr := clamp(t.Agreement, 0, 100)
		status := "partial_s"
		if agr >= 75 {
			status = "aligned_s"
		} else if agr < 50 {
			status = "contested_s"
			gaps++
		}
		minutes := round1(sessionMinutes * clamp(t.Priority, 1, 5) / totalPriority)
		if t.Priority >= 4 && agr < 50 {
			warn("low_agreement")
		}
		items = append(items, Item{t.Name, fmt.Sprintf("priority %.0f/5 · agreement %.0f%% · ~%.0f min/session", t.Priority, agr, minutes), status, agr})
	}
	if in.ChildrenInvolved {
		warn("children_professional")
	}
	if len(topics) > sessions*2 {
		warn("many_topics")
	}
	if in.Participants < 2 {
		warn("one_participant")
	}
	mean := round1(sumAgreement / float64(len(topics)))
	score := round1(clamp(mean-float64(gaps)*5, 0, 100))
	if warnings == nil {
		warnings = []string{}
	}
	return Result{Agent: agentID, Score: score,
		Metrics: []Metric{{"topics", float64(len(topics))}, {"participants", float64(in.Participants)}, {"sessions", float64(sessions)}, {"agreement", mean}, {"gaps", float64(gaps)}, {"minutes", round1(sessionMinutes / float64(len(topics)))}},
		Items: items, Warnings: warnings,
		Steps: []string{"set_ground_rules", "agenda_by_priority", "write_agreements", "review_date"}}, nil
}
