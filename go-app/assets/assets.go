package assets

import (
	_ "embed"
	"regexp"
	"strings"

	"fyne.io/fyne/v2"
)

//go:embed joystick-timone.svg
var timoneSVG []byte

//go:embed joystick-coda.svg
var codaSVG []byte

//go:embed joystick-alettoni.svg
var alettoniSVG []byte

var (
	reSciUpper   = regexp.MustCompile(`([0-9])E([+-][0-9]+)`)
	reInchAttr   = regexp.MustCompile(`(width|height)="([0-9]+(?:\.[0-9]+)?)in"`)
	reStyleBlock = regexp.MustCompile(`(?s)<style[^>]*>\s*(?:<!\[CDATA\[)?(.*?)(?:\]\]>)?\s*</style>`)
	reDefsOpen   = regexp.MustCompile(`<defs[^>]*>`)
)

var (
	TimoneResource   = fyne.NewStaticResource("joystick-timone.svg", sanitizeVisioSVG(timoneSVG))
	CodaResource     = fyne.NewStaticResource("joystick-coda.svg", sanitizeVisioSVG(codaSVG))
	AlettoniResource = fyne.NewStaticResource("joystick-alettoni.svg", sanitizeVisioSVG(alettoniSVG))
)

// sanitizeVisioSVG adatta gli SVG esportati da Visio al parser oksvg di Fyne:
// 1. converte le unità "in" in "pt" supportate da oksvg;
// 2. normalizza la notazione scientifica "E-" in "e-" (oksvg accetta solo 'e');
// 3. sposta il blocco <style> dentro <defs> senza CDATA/spazi così le classi CSS vengono lette.
func sanitizeVisioSVG(raw []byte) []byte {
	s := string(raw)
	s = reInchAttr.ReplaceAllString(s, `${1}="${2}pt"`)
	s = reSciUpper.ReplaceAllString(s, `${1}e${2}`)

	if m := reStyleBlock.FindStringSubmatch(s); len(m) == 2 {
		css := strings.TrimSpace(m[1])
		s = reStyleBlock.ReplaceAllString(s, "")
		styleTag := "<style type=\"text/css\">" + css + "</style>"
		if loc := reDefsOpen.FindStringIndex(s); loc != nil {
			s = s[:loc[1]] + styleTag + s[loc[1]:]
		}
	}
	return []byte(s)
}
