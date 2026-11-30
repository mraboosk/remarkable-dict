package main

// A dictionary pack is a folder with manifest.json and entries.tsv (see README, "Dictionary packs").
// The service loads every pack under -dicts at startup; nothing about a language is compiled in
// except optional morphology (morph.go).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Manifest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	From      string `json:"from"`                // source language of the headwords, e.g. "en"
	To        string `json:"to"`                  // language of the content
	Kind      string `json:"kind"`                // "definition" (senses) or "translation" (short terms)
	Direction string `json:"direction,omitempty"` // "ltr" (default) or "rtl"
	Font      string `json:"font,omitempty"`      // font family for the content, e.g. "Vazirmatn"
	Separator string `json:"separator,omitempty"` // between translation terms, default ", "
	Order     int    `json:"order"`               // display order, low first
	MaxTerms  int    `json:"maxTerms,omitempty"`  // translation terms shown, default 4
	// SharedAliases lends this pack's "=form" lines to every pack with the same source language.
	// Use it for real morphology (WordNet's went -> go), not for a dictionary's own variant index.
	SharedAliases bool `json:"sharedAliases,omitempty"`
}

type Sense struct{ Text, Ex string }

type Group struct {
	Pos    string // short part of speech: "n.", "v.", "adj.", "adv." or "" when unknown
	Terms  []string
	Senses []Sense
}

type Pack struct {
	Manifest
	data    string
	index   map[string][2]int  // headword -> byte range of its JSON in data
	aliases map[string][]alias // this pack's "=form" lines
}

// An alias maps an inflected or variant form to a headword (books -> book, went -> go).
type alias struct{ lemma, pos string }

// shared holds the aliases of packs with sharedAliases, per source language.
var shared = map[string]map[string][]alias{}

func loadPacks(dir string) ([]*Pack, error) {
	manifests, _ := filepath.Glob(filepath.Join(dir, "*", "manifest.json"))
	var packs []*Pack
	for _, mpath := range manifests {
		raw, err := os.ReadFile(mpath)
		if err != nil {
			return nil, err
		}
		p := &Pack{index: map[string][2]int{}, aliases: map[string][]alias{}}
		if err := json.Unmarshal(raw, &p.Manifest); err != nil {
			return nil, fmt.Errorf("%s: %w", mpath, err)
		}
		if p.ID == "" {
			p.ID = filepath.Base(filepath.Dir(mpath))
		}
		if p.Kind != "translation" {
			p.Kind = "definition"
		}
		if p.Direction != "rtl" {
			p.Direction = "ltr"
		}
		if p.Separator == "" {
			p.Separator = ", "
		}
		if p.MaxTerms <= 0 {
			p.MaxTerms = 4
		}
		body, err := os.ReadFile(filepath.Join(filepath.Dir(mpath), "entries.tsv"))
		if err != nil {
			return nil, err
		}
		p.data = string(body)
		p.load()
		packs = append(packs, p)
	}
	sort.SliceStable(packs, func(i, j int) bool {
		if packs[i].Order != packs[j].Order {
			return packs[i].Order < packs[j].Order
		}
		return packs[i].ID < packs[j].ID
	})
	return packs, nil
}

func (p *Pack) load() {
	lang := p.aliases
	if p.SharedAliases {
		if shared[p.From] == nil {
			shared[p.From] = map[string][]alias{}
		}
		lang = shared[p.From]
	}
	for pos := 0; pos < len(p.data); {
		nl := strings.IndexByte(p.data[pos:], '\n')
		if nl < 0 {
			nl = len(p.data) - pos
		}
		line := p.data[pos : pos+nl]
		if tab := strings.IndexByte(line, '\t'); tab > 0 {
			key := line[:tab]
			if key[0] == '=' {
				for _, t := range strings.Split(line[tab+1:], "|") {
					lp := strings.SplitN(t, ":", 2)
					a := alias{lemma: lp[0]}
					if len(lp) == 2 {
						a.pos = lp[1]
					}
					if a.lemma != "" && !hasAlias(lang[key[1:]], a) {
						lang[key[1:]] = append(lang[key[1:]], a)
					}
				}
			} else {
				p.index[key] = [2]int{pos + tab + 1, pos + nl}
			}
		}
		pos += nl + 1
	}
}

func hasAlias(list []alias, a alias) bool {
	for _, x := range list {
		if x == a {
			return true
		}
	}
	return false
}

func (p *Pack) has(headword string) bool { _, ok := p.index[headword]; return ok }

// get decodes one entry: [{"pos": "n.", "terms": ["..."], "senses": [["text", "example"], ...]}, ...]
func (p *Pack) get(headword string) []Group {
	r, ok := p.index[headword]
	if !ok {
		return nil
	}
	var raw []struct {
		Pos    string     `json:"pos"`
		Terms  []string   `json:"terms"`
		Senses [][]string `json:"senses"`
	}
	if json.Unmarshal([]byte(p.data[r[0]:r[1]]), &raw) != nil {
		return nil
	}
	groups := make([]Group, 0, len(raw))
	for _, g := range raw {
		gr := Group{Pos: g.Pos, Terms: g.Terms}
		for _, s := range g.Senses {
			if len(s) == 0 {
				continue
			}
			sn := Sense{Text: s[0]}
			if len(s) > 1 {
				sn.Ex = s[1]
			}
			gr.Senses = append(gr.Senses, sn)
		}
		groups = append(groups, gr)
	}
	return groups
}
