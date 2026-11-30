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

type vocabCard struct {
	Word       string   `json:"word"`
	Persian    []string `json:"persian,omitempty"`
	Definition string   `json:"definition,omitempty"`
}

func vocabHandler(path string) http.HandlerFunc {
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
			res := withPersian(input.Query, define(input.Query))
			if res["found"] != true {
				http.Error(w, "No definition to save", 422)
				return
			}
			card.Word, _ = res["lemma"].(string)
			card.Persian, _ = res["persian"].([]string)
			if blocks, ok := res["blocks"].([]map[string]any); ok && len(blocks) > 0 {
				if senses, ok := blocks[0]["senses"].([]map[string]string); ok {
					lines := []string{}
					for _, s := range senses {
						if len(lines) == 3 {
							break
						}
						lines = append(lines, strings.TrimSpace(s["pos"]+" "+s["text"]))
					}
					card.Definition = strings.Join(lines, "\n")
				}
			}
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
		if r.Method == "POST" {
			exists := false
			for _, old := range cards {
				if normalize(old.Word) == normalize(card.Word) {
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
