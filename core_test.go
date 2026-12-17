package main

import (
	"os"
	"strings"
	"testing"
)

func TestAgeBandBoundaries(t *testing.T) {
	cases := map[int]string{0: "baby", 11: "baby", 12: "toddler", 35: "toddler",
		36: "preschool", 71: "preschool", 72: "school", 143: "school", 144: "teen", 215: "teen"}
	for m, want := range cases {
		if got := AgeBand(m); got != want {
			t.Errorf("%d months: %s != %s", m, got, want)
		}
	}
}

func TestGuideDemoPriorityAndUrgent(t *testing.T) {
	s, err := Guide(DemoQuestions())
	if err != nil || s.Count != 7 || s.UrgentCount != 4 {
		t.Fatalf("%+v %v", s, err)
	}
	// urgency 5 first, younger child first: safety 20m before emotions 54m
	if s.Answers[0].Tema != "safety" || s.Answers[1].Tema != "emotions" || s.Answers[0].Prioridade != 1 {
		t.Fatalf("priority order wrong: %+v", s.Answers[:2])
	}
	for i := 1; i < len(s.Answers); i++ {
		if s.Answers[i].Urgencia > s.Answers[i-1].Urgencia {
			t.Fatal("not ordered by urgency")
		}
	}
	if s.ByTheme["emotions"] != 2 || s.ByBand["school"] != 2 {
		t.Fatalf("counts: %+v %+v", s.ByTheme, s.ByBand)
	}
}

func TestGuideValidation(t *testing.T) {
	bad := [][]Question{
		nil,
		{{IdadeMeses: -1, Tema: "sleep", Urgencia: 3}},
		{{IdadeMeses: 216, Tema: "sleep", Urgencia: 3}},
		{{IdadeMeses: 10, Tema: "tv", Urgencia: 3}},
		{{IdadeMeses: 10, Tema: "sleep", Urgencia: 0}},
		{{IdadeMeses: 10, Tema: "sleep", Urgencia: 6}},
	}
	for i, qs := range bad {
		if _, err := Guide(qs); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestGuidanceEveryThemeBandLang(t *testing.T) {
	for _, theme := range Themes {
		for _, band := range Bands {
			key := "guide_" + theme + "_" + band
			for _, lang := range []string{"en", "pt", "es"} {
				if strings.TrimSpace(I18N[lang][key]) == "" {
					t.Errorf("missing %s %s", lang, key)
				}
			}
		}
	}
}

func TestTrilingualKeysEquivalent(t *testing.T) {
	en := I18N["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(I18N[lang]) != len(en) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(I18N[lang]), len(en))
		}
		for k := range en {
			if _, ok := I18N[lang][k]; !ok {
				t.Errorf("%s missing key %s", lang, k)
			}
		}
	}
	page := pageHTML()
	for _, needle := range []string{"localStorage", "ara1156-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`"guide_sleep_baby"`, "Guia de Crianças", "Guía de Niños", "documentElement.lang"} {
		if !strings.Contains(page, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoQuestions()), ChartSVG(DemoQuestions())
	if a != b || !strings.Contains(a, "safety") || !strings.Contains(a, "#2dd4bf") {
		t.Fatal("chart")
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "11560"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
