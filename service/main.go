package main

// rmdict: offline WordNet dictionary for the reMarkable 2.
// GET /define?q=<selected text> -> JSON {query, found, lemma, text, entries}. Listens on 127.0.0.1 only.

import (
	_ "embed"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"
)

//go:embed dict.tsv
var data string

type sense struct{ Def, Ex string }
type group struct {
	Pos    string
	Senses []sense
}
type entry struct {
	Lemma  string  `json:"lemma"`
	Groups []group `json:"groups"`
}

var (
	index = map[string][2]int{} // lemma -> [start,end) of JSON in data
	exc   = map[string][]string{}
	logMu sync.Mutex
)

func load() {
	pos := 0
	for pos < len(data) {
		nl := strings.IndexByte(data[pos:], '\n')
		if nl < 0 {
			nl = len(data) - pos
		}
		line := data[pos : pos+nl]
		tab := strings.IndexByte(line, '\t')
		if tab > 0 {
			k := line[:tab]
			if k[0] == '=' {
				exc[k[1:]] = strings.Split(line[tab+1:], "|")
			} else {
				index[k] = [2]int{pos + tab + 1, pos + nl}
			}
		}
		pos += nl + 1
	}
}

func get(lemma string) *entry {
	r, ok := index[lemma]
	if !ok {
		return nil
	}
	var raw [][]json.RawMessage
	if json.Unmarshal([]byte(data[r[0]:r[1]]), &raw) != nil {
		return nil
	}
	e := &entry{Lemma: strings.ReplaceAll(lemma, "_", " ")}
	for _, g := range raw {
		var p string
		var ss [][]string
		json.Unmarshal(g[0], &p)
		json.Unmarshal(g[1], &ss)
		gr := group{Pos: p}
		for _, s := range ss {
			gr.Senses = append(gr.Senses, sense{s[0], s[1]})
		}
		e.Groups = append(e.Groups, gr)
	}
	return e
}

// suffix rules: from, to, part of speech the inflected form usually is
var rules = [][3]string{
	{"ies", "y", "noun"}, {"ses", "s", "noun"}, {"xes", "x", "noun"}, {"zes", "z", "noun"}, {"ches", "ch", "noun"}, {"shes", "sh", "noun"}, {"men", "man", "noun"},
	{"es", "e", "noun"}, {"es", "", "noun"}, {"s", "", "noun"}, {"ied", "y", "verb"}, {"ed", "e", "verb"}, {"ed", "", "verb"}, {"ying", "ie", "verb"}, {"ing", "e", "verb"}, {"ing", "", "verb"},
	{"iest", "y", "adjective"}, {"ier", "y", "adjective"}, {"est", "e", "adjective"}, {"est", "", "adjective"}, {"er", "e", "adjective"}, {"er", "", "adjective"}, {"ily", "y", "adverb"}, {"ly", "", "adverb"},
}

type cand struct{ lemma, pos string }

func normalize(q string) string {
	q = strings.TrimFunc(q, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) })
	q = strings.ToLower(q)
	q = strings.NewReplacer("’", "'", "‘", "'", "\u00ad", "").Replace(q)
	for _, suf := range []string{"'s", "s'"} {
		if strings.HasSuffix(q, suf) && len(q) > 3 {
			q = strings.TrimSuffix(q, suf)
			if suf == "s'" {
				q += "s"
			}
		}
	}
	return strings.Join(strings.Fields(q), "_")
}

func has(s string) bool { _, ok := index[s]; return ok }

// bases returns dictionary lemmas the single word w may be an inflection of (not w itself).
func bases(w string) []cand {
	var out []cand
	for _, e := range exc[w] {
		lp := strings.SplitN(e, ":", 2)
		if len(lp) == 2 {
			out = append(out, cand{lp[0], lp[1]})
		}
	}
	for _, r := range rules {
		if !strings.HasSuffix(w, r[0]) || len(w)-len(r[0]) < 2 {
			continue
		}
		b := w[:len(w)-len(r[0])] + r[1]
		if has(b) {
			out = append(out, cand{b, r[2]})
		}
		if r[1] == "" && len(b) > 2 && b[len(b)-1] == b[len(b)-2] && has(b[:len(b)-1]) {
			out = append(out, cand{b[:len(b)-1], r[2]})
		}
	}
	return out
}

func candidates(w string) []cand {
	out, seen := []cand{}, map[string]bool{}
	add := func(c cand) {
		if !seen[c.lemma] && has(c.lemma) {
			seen[c.lemma] = true
			out = append(out, c)
		}
	}
	forms := []string{w}
	if strings.Contains(w, "-") {
		forms = append(forms, strings.ReplaceAll(w, "-", "_"), strings.ReplaceAll(w, "-", ""))
	}
	var exact, strong, weak []cand
	for _, f := range forms {
		if has(f) {
			exact = append(exact, cand{f, ""})
		}
		if strings.Contains(f, "_") { // phrase: inflect the first word ("took off" -> take_off)
			parts := strings.SplitN(f, "_", 2)
			for _, b := range bases(parts[0]) {
				if p := b.lemma + "_" + parts[1]; has(p) {
					strong = append(strong, cand{p, b.pos})
				}
			}
			continue
		}
		for _, b := range bases(f) {
			if b.pos == "noun" || b.pos == "adverb" {
				weak = append(weak, b)
			} else {
				strong = append(strong, b)
			}
		}
	}
	// went -> go, running -> run before the noun "running"; glasses, quickly keep their own entry first.
	for _, l := range [][]cand{strong, exact, weak} {
		for _, c := range l {
			add(c)
		}
	}
	return out
}

var short = map[string]string{"noun": "n.", "verb": "v.", "adjective": "adj.", "adverb": "adv."}

// senseLines returns one line per definition: "n. 1. ...", "   2. ...".
func senseLines(e *entry) []string {
	var lines []string
	for gi, g := range e.Groups {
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
			prefix := short[g.Pos] + " "
			if si > 0 {
				prefix = strings.Repeat(" ", len(short[g.Pos])+1)
			}
			if len(g.Senses) > 1 {
				prefix += string(rune('1'+si)) + ". "
			}
			line := prefix + s.Def
			if si == 0 && s.Ex != "" && len(s.Ex) < 60 {
				line += " (\"" + s.Ex + "\")"
			}
			lines = append(lines, line)
		}
	}
	return lines
}

func render(es []*entry) string {
	var lines []string
	for _, e := range es {
		lines = append(lines, e.Lemma)
		lines = append(lines, senseLines(e)...)
	}
	t := strings.Join(lines, "\n")
	if r := []rune(t); len(r) > 700 {
		t = string(r[:697]) + "…"
	}
	return t
}

// senseItems gives the panel separate columns, so every definition starts at the same indent.
func senseItems(e *entry) []map[string]string {
	var out []map[string]string
	for gi, g := range e.Groups {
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
			item := map[string]string{"pos": "", "n": "", "text": s.Def}
			if si == 0 {
				item["pos"] = short[g.Pos]
			}
			if len(g.Senses) > 1 {
				item["n"] = string(rune('1'+si)) + "."
			}
			if si == 0 && s.Ex != "" && len(s.Ex) < 60 {
				item["text"] += " (\"" + s.Ex + "\")"
			}
			out = append(out, item)
		}
	}
	return out
}

// blocks is the structured form the on-tablet panel draws: one block per headword.
func blocks(es []*entry) []map[string]any {
	var out []map[string]any
	for _, e := range es {
		out = append(out, map[string]any{"lemma": e.Lemma, "lines": senseLines(e), "senses": senseItems(e)})
	}
	return out
}

func define(q string) map[string]any {
	w := normalize(q)
	res := map[string]any{"query": q, "found": false}
	if w == "" {
		res["text"] = "Select a word first."
		return res
	}
	cs := candidates(w)
	if len(cs) == 0 && strings.Contains(w, "_") { // phrase with no entry: first word
		cs = candidates(strings.SplitN(w, "_", 2)[0])
	}
	var es []*entry
	firstDefs := map[string]bool{}
	for _, c := range cs {
		e := get(c.lemma)
		if e == nil || len(e.Groups) == 0 || firstDefs[e.Groups[0].Senses[0].Def] {
			continue
		}
		firstDefs[e.Groups[0].Senses[0].Def] = true
		if c.pos != "" { // show the likely part of speech first
			for i, g := range e.Groups {
				if g.Pos == c.pos && i > 0 {
					e.Groups = append([]group{g}, append(append([]group{}, e.Groups[:i]...), e.Groups[i+1:]...)...)
					break
				}
			}
		}
		es = append(es, e)
		if len(es) == 2 {
			break
		}
	}
	if len(es) == 0 {
		res["text"] = "No dictionary entry for \"" + strings.TrimSpace(q) + "\"."
		return res
	}
	res["found"] = true
	res["lemma"] = es[0].Lemma
	res["entries"] = es
	res["text"] = render(es)
	res["blocks"] = blocks(es)
	return res
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8737", "listen address")
	logPath := flag.String("log", "/home/root/rmdict/lookups.jsonl", "lookup log (empty = off)")
	vocabPath := flag.String("vocab", "/home/root/rmdict/vocabulary.json", "local vocabulary deck")
	flag.Parse()
	http.HandleFunc("/vocab", vocabHandler(*vocabPath))
	load()
	loadPersian()
	log.Printf("rmdict: %d lemmas, %d exceptions, listening on %s", len(index), len(exc), *addr)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok\n")) })
	http.HandleFunc("/define", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if len(q) > 200 {
			q = q[:200]
		}
		res := withPersian(q, define(q))
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(res)
		if *logPath != "" && res["found"] == true {
			logMu.Lock()
			if f, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				json.NewEncoder(f).Encode(map[string]any{"at": time.Now().Unix(), "q": q, "lemma": res["lemma"]})
				f.Close()
			}
			logMu.Unlock()
		}
	})
	log.Fatal(http.ListenAndServe(*addr, nil))
}
