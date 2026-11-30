package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// A card keeps what each dictionary said when the word was saved.
type cardEntry struct {
	Dict      string `json:"dict"`
	Direction string `json:"direction"`
	Font      string `json:"font,omitempty"`
	Text      string `json:"text"`
}

type vocabCard struct {
	Word    string      `json:"word"`
	Entries []cardEntry `json:"entries"`
	// Cards saved by version 1 (before dictionary packs).
	Persian    []string `json:"persian,omitempty"`
	Definition string   `json:"definition,omitempty"`
}

func cardFrom(res map[string]any) vocabCard {
	card := vocabCard{}
	card.Word, _ = res["lemma"].(string)
	results, _ := res["results"].([]Result)
	used := map[string]bool{}
	for _, r := range results {
		if used[r.Dict] { // the first answer of each dictionary
			continue
		}
		used[r.Dict] = true
		e := cardEntry{Dict: r.Dict, Direction: r.Direction, Font: r.Font}
		if len(r.Terms) > 0 {
			e.Text = strings.Join(r.Terms, r.Separator)
		} else {
			var lines []string
			for _, s := range r.Senses {
				if len(lines) == 3 {
					break
				}
				lines = append(lines, strings.TrimSpace(s.Pos+" "+s.Text))
			}
			e.Text = strings.Join(lines, "\n")
		}
		card.Entries = append(card.Entries, e)
	}
	return card
}

// upgrade turns a version 1 card into the entries form.
func upgrade(c vocabCard) vocabCard {
	if len(c.Entries) == 0 {
		if len(c.Persian) > 0 {
			c.Entries = append(c.Entries, cardEntry{Dict: "en-fa", Direction: "rtl", Font: "Vazirmatn", Text: strings.Join(c.Persian, "، ")})
		}
		if c.Definition != "" {
			c.Entries = append(c.Entries, cardEntry{Dict: "wordnet", Direction: "ltr", Text: c.Definition})
		}
	}
	c.Persian, c.Definition = nil, ""
	return c
}

func vocabHandler(packs []*Pack, path string) http.HandlerFunc {
	var mu sync.Mutex
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "POST" {
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Method not allowed", 405)
			return
		}
		var card vocabCard
		if r.Method == "POST" {
			media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if media != "application/json" {
				http.Error(w, "JSON required", 415)
				return
			}
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
			var input struct {
				Query string `json:"q"`
			}
			if d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF || len(input.Query) > 200 {
				http.Error(w, "Invalid word", 400)
				return
			}
			res := define(packs, input.Query)
			if res["found"] != true {
				http.Error(w, "No definition to save", 422)
				return
			}
			card = cardFrom(res)
		}
		mu.Lock()
		defer mu.Unlock()
		cards := []vocabCard{}
		if data, err := os.ReadFile(path); err == nil {
			if json.Unmarshal(data, &cards) != nil {
				http.Error(w, "Could not read deck", 500)
				return
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			http.Error(w, "Could not read deck", 500)
			return
		}
		if cards == nil {
			cards = []vocabCard{}
		}
		for i := range cards {
			cards[i] = upgrade(cards[i])
		}
		if r.Method == "POST" {
			exists := false
			for _, old := range cards {
				if strings.EqualFold(old.Word, card.Word) {
					exists = true
					break
				}
			}
			if !exists {
				if len(cards) >= 5000 {
					http.Error(w, "Deck is full", 409)
					return
				}
				cards = append([]vocabCard{card}, cards...)
				if writeDeck(path, cards) != nil {
					http.Error(w, "Could not save deck", 500)
					return
				}
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			json.NewEncoder(w).Encode(map[string]any{"alreadySaved": exists})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(cards)
	}
}

func writeDeck(path string, cards []vocabCard) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".vocab-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err = json.NewEncoder(f).Encode(cards); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
