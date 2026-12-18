package main

import (
	"fmt"
	"html"
	"strings"
)

// chartSVG is deterministic: same demo data, same bytes.
func chartSVG() string {
	s, _ := plan(demoInput())
	max := 1.0
	for _, r := range s.Rows {
		if r.Value > max {
			max = r.Value
		}
	}
	h := 90 + len(s.Rows)*44
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 %d\" font-family=\"sans-serif\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"900\" height=\"%d\" fill=\"#07090d\"/>\n", h)
	fmt.Fprintf(&b, "<text x=\"40\" y=\"48\" font-size=\"28\" font-weight=\"bold\" fill=\"#f8fafc\">%s</text>\n", html.EscapeString(nameEN))
	for i, r := range s.Rows {
		y := 78 + i*44
		w := int(r.Value / max * 520)
		if w < 2 {
			w = 2
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"17\" fill=\"#cbd5e1\">%s</text>\n", y+18, html.EscapeString(r.Name))
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"8\" fill=\"%s\"/>\n", y, w, accent)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-size=\"17\" fill=\"#f8fafc\">%.1f</text>\n", 312+w, y+18, r.Value)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
