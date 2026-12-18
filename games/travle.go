package games

import (
	"fmt"
	"strings"
	"time"
)

var travle = Game{ID: "travle", Name: "Travle", URL: "https://travle.earth", Lang: "en",
	Tags: []string{"geography", "english"}, Fail: "fail", TiebreakKind: "away", Parse: parseTravle, show: showTravle,
	today: travleToday}

// parseTravle: "+N" is a win with N guesses over the optimal path, and
// "+0 (Perfect)" (each guess the next country of the route) is stored as -1 to
// rank above +0; "(N away)" is a fail N countries short, which ranks fails by
// closeness. A wording we don't know is refused rather than guessed.
func parseTravle(text string) []Result {
	m := travleRe.FindStringSubmatch(text)
	if m == nil || m[6] != "" {
		return nil
	}
	r := Result{Game: "travle", Variant: m[1], PuzzleID: atoi(m[2]), Detail: map[string]any{"grid": gridOf(text)}}
	switch {
	case m[5] != "":
		r.Score = new(-1)
	case m[3] != "":
		r.Score = new(atoi(m[3]))
	default:
		r.Tiebreak = new(atoi(strings.TrimFunc(m[4], func(r rune) bool { return r < '0' || r > '9' })))
	}
	return []Result{r}
}

func showTravle(score int) string {
	if score < 0 {
		return "Perfect"
	}
	return fmt.Sprintf("+%d", score)
}

// Travle resets at each player's own midnight; Paris stands in for everyone.
// ponytail: one timezone for all players; per-member timezones if groups spread out.
var travleLoc = mustLoad("Europe/Paris")

// travleStarts: each map has its own numbering (from the site's bundle, 2026-10-09).
var travleStarts = map[string]string{
	"":    "2022-12-15",
	"fra": "2023-06-19", "gbr": "2023-06-19", "irl": "2023-06-19", "ita": "2023-06-19",
	"rus": "2023-06-19", "ukr": "2023-06-19", "usa": "2023-06-19",
	"jpn": "2023-06-21",
	"mda": "2023-08-24", "prt": "2023-08-24", "rou": "2023-08-24",
	"ind": "2023-10-05", "mex": "2023-10-05", "benelux": "2023-10-05", "bra": "2023-10-05", "esp": "2023-10-05",
	"che": "2023-11-01", "bgr": "2023-11-01",
	"chn": "2024-01-09", "col": "2024-01-09", "deu": "2024-01-09", "nord": "2024-01-09", "tur": "2024-01-09",
	"arg": "2024-04-11", "aut": "2024-04-11",
	"kor":  "2024-05-04",
	"lotr": "2026-03-26",
	"ldn":  "2026-04-06",
	"grc":  "2026-04-07", "coast": "2026-04-07",
	"par":  "2026-04-09",
	"1880": "2026-05-13",
}

func travleToday(variant string, now time.Time) (int, bool) {
	start, ok := travleStarts[variant]
	if !ok && len(variant) == 5 && strings.HasPrefix(variant, "usa") { // US states: usaca, usatx…
		start, ok = "2026-04-14", true
	}
	if !ok {
		return 0, false // the weekly challenge, or a map we don't know
	}
	return dayNumber(now, travleLoc, start), true
}
