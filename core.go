package main

import (
	"fmt"
	"sort"
)

// Question is one caregiver question: age in months, a theme and urgency 1-5.
type Question struct {
	IdadeMeses int    `json:"idade_meses"`
	Tema       string `json:"tema"` // sleep|food|play|school|safety|emotions
	Urgencia   int    `json:"urgencia"`
}

// Answer is a question enriched with its age band and guidance key.
// The guidance text itself lives in the i18n dictionaries (guidance.go),
// so the page and the CLI render the same words in EN/PT/ES.
type Answer struct {
	IdadeMeses  int    `json:"idade_meses"`
	Tema        string `json:"tema"`
	Urgencia    int    `json:"urgencia"`
	Faixa       string `json:"faixa"` // baby|toddler|preschool|school|teen
	GuidanceKey string `json:"guidance_key"`
	Prioridade  int    `json:"prioridade"`
	Urgente     bool   `json:"urgente"`
}

type Summary struct {
	Agent       string         `json:"agent"`
	Date        string         `json:"date"`
	Count       int            `json:"count"`
	UrgentCount int            `json:"urgent_count"`
	ByTheme     map[string]int `json:"by_theme"`
	ByBand      map[string]int `json:"by_band"`
	Answers     []Answer       `json:"answers"` // ordered by priority
}

var Themes = []string{"sleep", "food", "play", "school", "safety", "emotions"}
var Bands = []string{"baby", "toddler", "preschool", "school", "teen"}

// AgeBand maps age in months to a developmental band:
// baby 0-11, toddler 12-35, preschool 36-71, school 72-143, teen 144-215.
func AgeBand(months int) string {
	switch {
	case months < 12:
		return "baby"
	case months < 36:
		return "toddler"
	case months < 72:
		return "preschool"
	case months < 144:
		return "school"
	default:
		return "teen"
	}
}

func validTheme(t string) bool {
	for _, v := range Themes {
		if v == t {
			return true
		}
	}
	return false
}

// Guide validates the questions, attaches band + guidance key to each and
// orders them by priority: higher urgency first, then younger child first.
func Guide(questions []Question) (Summary, error) {
	if len(questions) == 0 {
		return Summary{}, fmt.Errorf("no questions")
	}
	if len(questions) > 50 {
		return Summary{}, fmt.Errorf("too many questions (max 50)")
	}
	s := Summary{Agent: "ara1156", Date: "2026-12-17", Count: len(questions),
		ByTheme: map[string]int{}, ByBand: map[string]int{}}
	for i, q := range questions {
		if q.IdadeMeses < 0 || q.IdadeMeses > 215 {
			return Summary{}, fmt.Errorf("question %d: idade_meses must be 0-215", i+1)
		}
		if !validTheme(q.Tema) {
			return Summary{}, fmt.Errorf("question %d: tema must be sleep|food|play|school|safety|emotions", i+1)
		}
		if q.Urgencia < 1 || q.Urgencia > 5 {
			return Summary{}, fmt.Errorf("question %d: urgencia must be 1-5", i+1)
		}
		band := AgeBand(q.IdadeMeses)
		a := Answer{IdadeMeses: q.IdadeMeses, Tema: q.Tema, Urgencia: q.Urgencia,
			Faixa: band, GuidanceKey: "guide_" + q.Tema + "_" + band, Urgente: q.Urgencia >= 4}
		if a.Urgente {
			s.UrgentCount++
		}
		s.ByTheme[q.Tema]++
		s.ByBand[band]++
		s.Answers = append(s.Answers, a)
	}
	sort.SliceStable(s.Answers, func(i, j int) bool {
		if s.Answers[i].Urgencia != s.Answers[j].Urgencia {
			return s.Answers[i].Urgencia > s.Answers[j].Urgencia
		}
		if s.Answers[i].IdadeMeses != s.Answers[j].IdadeMeses {
			return s.Answers[i].IdadeMeses < s.Answers[j].IdadeMeses
		}
		return s.Answers[i].Tema < s.Answers[j].Tema
	})
	for i := range s.Answers {
		s.Answers[i].Prioridade = i + 1
	}
	return s, nil
}

// DemoQuestions is the deterministic offline demo (fictional, fixed date).
func DemoQuestions() []Question {
	return []Question{
		{8, "sleep", 4},
		{30, "food", 2},
		{54, "emotions", 5},
		{96, "school", 3},
		{168, "emotions", 4},
		{20, "safety", 5},
		{84, "play", 1},
	}
}
