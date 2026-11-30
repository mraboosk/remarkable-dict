package main

// Morphology: which dictionary headwords an inflected word may come from.
// Every language gets exact matches plus the alias lines its packs ship ("=went  go:v.").
// A language can also register suffix rules; English is built in. To add one, append to suffixRules.

import (
	"strings"
	"unicode"
)

type cand struct{ lemma, pos string }

// from, to, part of speech the inflected form usually is
var suffixRules = map[string][][3]string{
	"en": {
		{"ies", "y", "n."}, {"ses", "s", "n."}, {"xes", "x", "n."}, {"zes", "z", "n."}, {"ches", "ch", "n."}, {"shes", "sh", "n."}, {"men", "man", "n."},
		{"es", "e", "n."}, {"es", "", "n."}, {"s", "", "n."}, {"ied", "y", "v."}, {"ed", "e", "v."}, {"ed", "", "v."}, {"ying", "ie", "v."}, {"ing", "e", "v."}, {"ing", "", "v."},
		{"iest", "y", "adj."}, {"ier", "y", "adj."}, {"est", "e", "adj."}, {"est", "", "adj."}, {"er", "e", "adj."}, {"er", "", "adj."}, {"ily", "y", "adv."}, {"ly", "", "adv."},
	},
}

// possessive endings stripped before lookup, per language
var possessives = map[string][]string{"en": {"'s", "s'"}}

func normalize(q, lang string) string {
	q = strings.TrimFunc(q, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) })
	q = strings.ToLower(q)
	q = strings.NewReplacer("’", "'", "‘", "'", "\u00ad", "").Replace(q)
	for _, suf := range possessives[lang] {
		if strings.HasSuffix(q, suf) && len(q) > 3 {
			q = strings.TrimSuffix(q, suf)
			if suf == "s'" {
				q += "s"
			}
		}
	}
	return strings.Join(strings.Fields(q), "_")
}

// bases lists possible headwords for a single word in pack p: shared morphology aliases
// (went -> go:v.), then suffix-rule stems, then the pack's own aliases.
func bases(p *Pack, w string) []cand {
	var out []cand
	for _, a := range shared[p.From][w] {
		out = append(out, cand{a.lemma, a.pos})
	}
	for _, r := range suffixRules[p.From] {
		if !strings.HasSuffix(w, r[0]) || len(w)-len(r[0]) < 2 {
			continue
		}
		b := w[:len(w)-len(r[0])] + r[1]
		out = append(out, cand{b, r[2]})
		if r[1] == "" && len(b) > 2 && b[len(b)-1] == b[len(b)-2] { // running -> runn -> run
			out = append(out, cand{b[:len(b)-1], r[2]})
		}
	}
	for _, a := range p.aliases[w] {
		out = append(out, cand{a.lemma, a.pos})
	}
	return out
}

// candidates returns the pack's headwords for w, best first: inflection bases that are verbs or
// adjectives (went -> go, running -> run), then the exact word, then plural and adverb bases.
func candidates(p *Pack, w string) []cand {
	forms := []string{w}
	if strings.Contains(w, "-") {
		forms = append(forms, strings.ReplaceAll(w, "-", "_"), strings.ReplaceAll(w, "-", ""))
	}
	var exact, strong, weak, own []cand
	for _, f := range forms {
		if p.has(f) {
			exact = append(exact, cand{f, ""})
		}
		if strings.Contains(f, "_") { // phrase: inflect the first word ("took off" -> take_off)
			parts := strings.SplitN(f, "_", 2)
			for _, b := range bases(p, parts[0]) {
				strong = append(strong, cand{b.lemma + "_" + parts[1], b.pos})
			}
			continue
		}
		for _, a := range p.aliases[f] {
			own = append(own, cand{a.lemma, a.pos})
		}
		for _, b := range bases(p, f) {
			if hasAlias(p.aliases[f], alias{b.lemma, b.pos}) {
				continue
			}
			if b.pos == "n." || b.pos == "adv." || b.pos == "" {
				weak = append(weak, b)
			} else {
				strong = append(strong, b)
			}
		}
	}
	seen := map[string]bool{}
	var out []cand
	for _, list := range [][]cand{strong, exact, weak, own} {
		for _, c := range list {
			if c.lemma != "" && !seen[c.lemma] && p.has(c.lemma) {
				seen[c.lemma] = true
				out = append(out, c)
			}
		}
	}
	return out
}
