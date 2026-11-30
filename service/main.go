package main

// rmdict: offline dictionaries for the reMarkable 2. Listens on 127.0.0.1 only.
//   GET  /define?q=<selected text>  -> {query, found, lemma, results[], text}
//   GET  /dicts                     -> installed packs, in display order
//   GET  /vocab, POST /vocab {"q"}  -> the on-tablet vocabulary deck

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8737", "listen address")
	dictsDir := flag.String("dicts", "/home/root/rmdict/dicts", "folder of dictionary packs")
	logPath := flag.String("log", "/home/root/rmdict/lookups.jsonl", "lookup log (empty = off)")
	vocabPath := flag.String("vocab", "/home/root/rmdict/vocabulary.json", "vocabulary deck")
	flag.Parse()

	packs, err := loadPacks(*dictsDir)
	if err != nil {
		log.Fatal(err)
	}
	if len(packs) == 0 {
		log.Fatalf("no dictionary packs in %s", *dictsDir)
	}
	for _, p := range packs {
		log.Printf("pack %s (%s, %s→%s): %d entries", p.ID, p.Kind, p.From, p.To, len(p.index))
	}

	var logMu sync.Mutex
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok\n")) })
	http.HandleFunc("/dicts", func(w http.ResponseWriter, r *http.Request) {
		ms := make([]Manifest, 0, len(packs))
		for _, p := range packs {
			ms = append(ms, p.Manifest)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(ms)
	})
	http.HandleFunc("/define", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if len(q) > 200 {
			q = q[:200]
		}
		res := define(packs, q)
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
	http.HandleFunc("/vocab", vocabHandler(packs, *vocabPath))
	log.Fatal(http.ListenAndServe(*addr, nil))
}
