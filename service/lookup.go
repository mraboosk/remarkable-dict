package main

import (
	"strings"
)

type SenseRow struct {
	Pos  string `json:"pos"`
	N    string `json:"n"`
	Text string `json:"text"`
}

// Result is one dictionary's answer; the panel draws them in pack order.
type Result struct {
	Dict      string     `json:"dict"`
	Name      string     `json:"name"`
	Kind      string     `json:"kind"`
	Direction string     `json:"direction"`
	Font      string     `json:"font,omitempty"`
	Separator string     `json:"separator"`
	Lemma     string     `json:"lemma"`
	Terms     []string   `json:"terms,omitempty"`
	Senses    []SenseRow `json:"senses,omitempty"`
}

func display(h string) string { return strings.ReplaceAll(h, "_", " ") }

// moveFirst puts the group with the hinted part of speech first.
func moveFirst(groups []Group, pos string) []Group {
	for i, g := range groups {
		if pos != "" && g.Pos == pos && i > 0 {
			out := []Group{g}
			out = append(out, groups[:i]...)
			return append(out, groups[i+1:]...)
		}
	}
	return groups
}

func senseRows(groups []Group) []SenseRow {
	var rows []SenseRow
	for gi, g := range groups {
		if gi >= 3 {
			break
		}
		max := 2
		if gi == 0 {
			max = 3
		}
		for si, s := range g.Senses {
			if si >= max {
				break
			}
			row := SenseRow{Text: s.Text}
			if si == 0 {
				row.Pos = g.Pos
			}
			if len(g.Senses) > 1 {
				row.N = string(rune('1'+si)) + "."
			}
			if si == 0 && s.Ex != "" && len(s.Ex) < 60 {
				row.Text += " (\"" + s.Ex + "\")"
			}
			rows = append(rows, row)
		}
	}
	return rows
}

// pickTerms takes the hinted part of speech's terms, else the first few of each group in turn.
func pickTerms(groups []Group, pos string, max int) []string {
	if pos != "" {
		for _, g := range groups {
			if g.Pos == pos && len(g.Terms) > 0 {
				return limit(g.Terms, max)
			}
		}
	}
	var out []string
	seen := map[string]bool{}
	for i := 0; i < max; i++ {
		for _, g := range groups {
			if i < len(g.Terms) && !seen[g.Terms[i]] {
				seen[g.Terms[i]] = true
				out = append(out, g.Terms[i])
			}
		}
	}
	return limit(out, max)
}

func limit(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func lookupPack(p *Pack, q string) []Result {
	w := normalize(q, p.From)
	if w == "" {
		return nil
	}
	cs := candidates(p, w)
	if len(cs) == 0 && strings.Contains(w, "_") { // phrase with no entry: its first word
		cs = candidates(p, strings.SplitN(w, "_", 2)[0])
	}
	var out []Result
	firsts := map[string]bool{}
	for _, c := range cs {
		groups := moveFirst(p.get(c.lemma), c.pos)
		if len(groups) == 0 {
			continue
		}
		r := Result{Dict: p.ID, Name: p.Name, Kind: p.Kind, Direction: p.Direction, Font: p.Font, Separator: p.Separator, Lemma: display(c.lemma)}
		if p.Kind == "translation" {
			r.Terms = pickTerms(groups, c.pos, p.MaxTerms)
			if len(r.Terms) == 0 {
				continue
			}
			return []Result{r} // one translation line per pack
		}
		r.Senses = senseRows(groups)
		if len(r.Senses) == 0 || firsts[r.Senses[0].Text] { // drop duplicates (well-being / wellbeing)
			continue
		}
		firsts[r.Senses[0].Text] = true
		out = append(out, r)
		if len(out) == 2 {
			break
		}
	}
	return out
}

// define asks every pack, in order, and builds the response.
func define(packs []*Pack, q string) map[string]any {
	res := map[string]any{"query": q, "found": false}
	if strings.TrimSpace(q) == "" {
		res["text"] = "Select a word first."
		return res
	}
	var results []Result
	for _, p := range packs {
		results = append(results, lookupPack(p, q)...)
	}
	if len(results) == 0 {
		res["text"] = "No dictionary entry for \"" + strings.TrimSpace(q) + "\"."
		return res
	}
	res["found"] = true
	res["results"] = results
	res["lemma"] = results[0].Lemma
	for _, r := range results { // prefer a definition's headword
		if r.Kind == "definition" {
			res["lemma"] = r.Lemma
			break
		}
	}
	res["text"] = plainText(results)
	return res
}

// plainText is a one-string rendering for clients without the panel.
func plainText(results []Result) string {
	var lines []string
	for _, r := range results {
		if len(r.Terms) > 0 {
			line := strings.Join(r.Terms, r.Separator)
			if r.Direction == "rtl" {
				line = "\u200f" + line
			}
			lines = append(lines, line)
			continue
		}
		lines = append(lines, r.Lemma)
		for _, s := range r.Senses {
			lines = append(lines, strings.TrimSpace(s.Pos+" "+s.N+" "+s.Text))
		}
	}
	t := strings.Join(lines, "\n")
	if rs := []rune(t); len(rs) > 760 {
		t = string(rs[:759]) + "…"
	}
	return t
}
