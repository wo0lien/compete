package games

import (
	"reflect"
	"testing"
)

func TestTravleFixtures(t *testing.T) {
	checkFixture(t, "travle/win.txt", []Result{{
		Game: "travle", PuzzleID: 1392, Score: new(0), Detail: map[string]any{"grid": "✅🟩🟩✅✅"},
	}})
	checkFixture(t, "travle/fail.txt", []Result{{
		Game: "travle", PuzzleID: 1392, Tiebreak: new(3), Detail: map[string]any{"grid": "🟥🟥🟥🟥🟥🟥🟥🟧✅✅"},
	}})
	// Perfect beats +0: every guess was the next country of the best route.
	checkFixture(t, "travle/perfect.txt", []Result{{
		Game: "travle", PuzzleID: 1412, Score: new(-1), Detail: map[string]any{"grid": "✅✅✅"},
	}})
	if got := travle.ShowScore(new(-1)); got != "Perfect" {
		t.Errorf("ShowScore(-1) = %q, want Perfect", got)
	}
	if got := travle.ShowScore(new(0)); got != "+0" {
		t.Errorf("ShowScore(0) = %q, want +0", got)
	}
}

// Assumed variant format (#travle_<code>); replace with a real fixture once one is shared.
func TestTravleVariant(t *testing.T) {
	// Variant tags are travle_<map id>, numbered from each map's own start (USA #1209
	// on 2026-10-09; the format is from the site's share code).
	got := Parse("#travle_usa #1209 +2\n✅🟧✅\nhttps://travle.earth/usa")
	want := []Result{{Game: "travle", Variant: "usa", PuzzleID: 1209, Score: new(2), Detail: map[string]any{"grid": "✅🟧✅"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// US-state maps (usaca, usatx…) are variants too, with their own numbering.
func TestTravleStateVariant(t *testing.T) {
	rs := Parse("#travle_usaca #179 (2 away)\n🟥🟧✅")
	if len(rs) != 1 || rs[0].Variant != "usaca" || rs[0].PuzzleID != 179 || rs[0].Score != nil {
		t.Fatalf("Parse = %+v, want a failed usaca #179", rs)
	}
	if today, ok := travle.Today("usaca", at("2026-10-09T12:00:00Z")); !ok || today != rs[0].PuzzleID {
		t.Fatalf("Today(usaca) = %d, %v; want the shared #179", today, ok)
	}
}

// The site translates the words of its share text (issue #83). Texts built from
// its share code and its /locales/base/<lang>.json, 2026-12-18.
func TestTravleLanguages(t *testing.T) {
	for _, tc := range []struct {
		header          string
		score, tiebreak *int
	}{
		{"(3 entfernt)", nil, new(3)},
		{"(Schwieriger Modus) (1 entfernt) (2 Hinweise)", nil, new(1)},
		{"(3 loin)", nil, new(3)},
		{"(a 3)", nil, new(3)},
		{"(偏离12次)", nil, new(12)},
		{"(1 ヶ所離れています。)", nil, new(1)},
		{"(3ヶ所離れています。)", nil, new(3)},
		{"+0 (Perfekt)", new(-1), nil},
		{"+0 (Parfait)", new(-1), nil},
		{"+0 (🎌) (Perfect)", new(-1), nil}, // bonus round
		{"(hard mode) +2", new(2), nil},
		{"(hard mode) +0 (📝) (Perfect)", new(-1), nil},
		{"+0 (1 hint)", new(0), nil},
		{"+0 (indices)", new(0), nil}, // French leaves the count out
	} {
		got := Parse("#travle #1464 " + tc.header + "\n✅🟩\nhttps://travle.earth")
		want := []Result{{Game: "travle", PuzzleID: 1464, Score: tc.score, Tiebreak: tc.tiebreak, Detail: map[string]any{"grid": "✅🟩"}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", tc.header, got, want)
		}
	}
}

// A wording we don't know is refused, never recorded as something it may not be.
func TestTravleUnknownWording(t *testing.T) {
	for _, header := range []string{"(3 blorp)", "+0 (Blorp)", "(blorp) +2", "+0 (🎌) (Blorp)", "(3)"} {
		if got := Parse("#travle #1464 " + header + "\n✅🟩"); got != nil {
			t.Errorf("%s: got %+v, want nil", header, got)
		}
	}
}
