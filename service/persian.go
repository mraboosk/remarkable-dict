package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed persian.json
var persianJSON []byte

var faWords map[string]map[string][]string
var faAliases map[string]string

func loadPersian() {
	var pair []json.RawMessage
	if json.Unmarshal(persianJSON, &pair) == nil && len(pair) == 2 {
		json.Unmarshal(pair[0], &faWords)
		json.Unmarshal(pair[1], &faAliases)
	}
}

var faPOS = map[string]string{"noun": "n.", "verb": "v.", "adjective": "adj.", "adverb": "adv."}

// A few common gaps in the upstream translation tables. These glosses were written for this app.
var commonPersian = map[string][]string{
	"serendipity": {"کشف خوشایندِ اتفاقی"},
	"favorite":    {"موردعلاقه", "محبوب"},
	"favourite":   {"موردعلاقه", "محبوب"},
	"breakfast":   {"صبحانه", "صبحانه خوردن"},
	"take_off":    {"بلند شدن از زمین", "درآوردن", "راه افتادن"},
	"give_up":     {"دست کشیدن", "تسلیم شدن"},
}

func persian(q string) []string {
	w := normalize(q)
	cs := candidates(w)
	if len(cs) > 0 && cs[0].lemma != w && cs[0].pos != "" {
		c := cs[0]
		if g := faWords[c.lemma][faPOS[c.pos]]; len(g) > 0 {
			return g
		}
		if g := commonPersian[c.lemma]; len(g) > 0 {
			return g
		}
	}
	order := []cand{{w, ""}}
	order = append(order, cs...)
	order = append(order, cand{faAliases[w], ""})
	for _, c := range order {
		if c.lemma == "" {
			continue
		}
		if g := commonPersian[c.lemma]; len(g) > 0 {
			return g
		}
		groups := faWords[c.lemma]
		if g := groups[faPOS[c.pos]]; c.pos != "" && len(g) > 0 {
			return g
		}
		// Avoid returning a noun translation for an inferred verb.
		if c.pos != "" {
			continue
		}
		out := []string{}
		seen := map[string]bool{}
		positions := []string{"n.", "v.", "adj.", "adv.", "prop.", "prep.", "pron.", "conj.", "interj.", "num.", "det.", "phrase", ""}
		// Show more than one sense before listing additional synonyms.
		for i := 0; i < 4; i++ {
			for _, pos := range positions {
				g := groups[pos]
				if i < len(g) && !seen[g[i]] {
					seen[g[i]] = true
					out = append(out, g[i])
				}
			}
		}

		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func withPersian(q string, res map[string]any) map[string]any {
	terms := persian(q)
	if len(terms) == 0 {
		return res
	}
	if len(terms) > 4 {
		terms = terms[:4]
	}
	res["persian"] = terms
	// Direction mark starts a separate RTL line without relying on rich-text rendering.
	header := string(rune(0x200f)) + strings.Join(terms, "، ")
	if res["found"] == true {
		en, _ := res["text"].(string)
		text := []rune(header + "\n" + en)
		if len(text) > 760 {
			text = append(text[:759], '…')
		}
		res["text"] = string(text)
	} else {
		res["found"] = true
		res["lemma"] = strings.ReplaceAll(normalize(q), "_", " ")
		res["text"] = header
	}
	return res
}
