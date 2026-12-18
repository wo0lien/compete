package games

import (
	"regexp"
	"strings"
)

// travleWords: the words of Travle's share text in each language of the site,
// copied from its /locales/base/<lang>.json (results.sharetxt and
// results.dist.perfect, 2026-12-18). "#" is the count, "|" separates forms.
var travleWords = []struct{ lang, hard, away, perfect, hint string }{
	{"bg", "твърд режим", "# далеч", "перфектен", "# намек|# намеци"},
	{"cs", "tvrdý režim", "# pryč", "Perfektní", "# náznak|# rady"},
	{"da", "hård tilstand", "# væk", "Perfektionere", "# antydning|# hints"},
	{"de", "Schwieriger Modus", "# entfernt", "Perfekt", "# Hinweis|# Hinweise"},
	{"el", "σκληρή λειτουργία", "# μακριά", "Τέλειος", "# υπαινιγμός|# υποδείξεις"},
	{"en", "hard mode", "# away", "Perfect", "# hint|# hints"},
	{"es", "modo difícil", "a #", "Perfecto", "# pista|# pistas"},
	{"et", "kõva režiim", "# ära", "Täiuslik", "# vihje|# vihjeid"},
	{"fi", "kova tila", "# pois", "Täydellinen", "# vihje|# vihjeitä"},
	{"fr", "Mode difficile", "# loin", "Parfait", "# indice|indices"},
	{"hu", "kemény mód", "# el", "Tökéletes", "# célzás|# tippeket"},
	{"id", "mode keras", "# jauh", "Sempurna", "# petunjuk"},
	{"it", "modalità difficile", "# lontano", "Perfetto", "# suggerimento|# suggerimenti"},
	{"ja", "ハードモード", "# ヶ所離れています。|#ヶ所離れています。", "最小回答回数", "ヒント#つ"},
	{"ko", "하드 모드", "# 떨어져 있는", "완벽한", "# 힌트"},
	{"lt", "sunkus režimas", "# toli", "Tobula", "# užuomina|# užuominos"},
	{"lv", "cietais režīms", "# prom", "Perfekti", "# mājienu|# mājieni"},
	{"nl", "harde modus", "# weg", "Perfect", "# wenk|# tips"},
	{"pl", "tryb trudny", "# z dala", "Doskonale", "# wskazówka|# poradnik"},
	{"pt", "modo difícil", "# ausente", "Perfeito", "# dica|# dicas"},
	{"ro", "modul greu", "# departe", "Perfect", "# aluzie|# indicii"},
	{"ru", "жесткий режим", "# остался|# осталось", "Идеально", "# подсказка|# подсказки"},
	{"sk", "tvrdý režim", "# preč", "Perfektné", "# nápoveda|# nápovedy"},
	{"sl", "trdi način", "# proč", "Popoln", "# namig|# namigi"},
	{"sv", "hårt läge", "# bort", "Perfekt", "# antydan|# tips"},
	{"tr", "zor mod", "# uzak", "Mükemmel", "# ipucu"},
	{"uk", "жорсткий режим", "# геть", "ідеально", "# підказка|# підказки"},
	{"zh", "困难模式", "偏离#次", "完美", "#个提示"},
}

// travleRe follows the site's share code:
//
//	#travle[_map] #N [(hard)] +S|(away) [(bonus round)] [(perfect)|(hints)]
//
// Groups: map, number, score, away phrase, perfect, and any further "(", which
// is a wording we don't know.
var travleRe = func() *regexp.Regexp {
	var hard, away, perfect, hint []string
	for _, w := range travleWords {
		hard = append(hard, w.hard)
		away = append(away, w.away)
		perfect = append(perfect, w.perfect)
		hint = append(hint, w.hint)
	}
	anyOf := func(words []string) string {
		return strings.ReplaceAll(strings.Join(words, "|"), "#", `\d+`)
	}
	return regexp.MustCompile(`^#travle(?:_(\w+))? #(\d+)(?: \((?:` + anyOf(hard) + `)\))?` +
		` (?:\+(\d+)|\((` + anyOf(away) + `)\))(?: \((?:🎌|📝)\))?` +
		`(?: \((?:(` + anyOf(perfect) + `)|` + anyOf(hint) + `)\))?( \()?`)
}()
