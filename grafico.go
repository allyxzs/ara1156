package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders urgency bars per demo question, in priority order,
// over turquoise waves. Deterministic byte-for-byte.
func ChartSVG(questions []Question) string {
	s, _ := Guide(questions)
	colors := map[string]string{"sleep": "#2dd4bf", "food": "#22d3ee", "play": "#5eead4",
		"school": "#38bdf8", "safety": "#fb7185", "emotions": "#facc15"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 520" role="img" aria-label="Question urgency by priority">` + "\n")
	b.WriteString(`<rect width="880" height="520" fill="#04181c"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e6fbf7">ARA 1156 — Urgency by priority (1-5)</text>` + "\n")
	for i, a := range s.Answers {
		y := 76 + i*52
		w := float64(a.Urgencia) / 5 * 440
		label := fmt.Sprintf("#%d %s · %dm", a.Prioridade, a.Tema, a.IdadeMeses)
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#c9f2ec">%s</text>`, y+22, label))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, w, colors[a.Tema]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%d/5</text>`+"\n", 312+w, y+22, a.Urgencia))
	}
	b.WriteString(`<path d="M0 470 Q 110 430 220 470 T 440 470 T 660 470 T 880 470 V520 H0 Z" fill="#0e7490" opacity=".55"/>` + "\n")
	b.WriteString(`<path d="M0 495 Q 110 460 220 495 T 440 495 T 660 495 T 880 495 V520 H0 Z" fill="#2dd4bf" opacity=".4"/>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
