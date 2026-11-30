# make        -> rmdict-dist.tar.gz: ARM binary, dictionary packs, fonts, patches, installer
# make packs  -> build/dicts/<id>/ for every entry in dicts.json (needs python3, nltk, beautifulsoup4)
# make test   -> a local binary serving build/dicts
.PHONY: all packs dist test clean
all: dist

packs:
	python3 data/build_packs.py

dist: packs
	rm -rf dist && mkdir -p dist
	cd service && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../dist/rmdict .
	cp -r build/dicts dist/dicts
	mkdir -p dist/fonts && cp -r build/fonts/. dist/fonts/ 2>/dev/null || true
	cp -r patches dist/patches
	cp tablet/*.sh dist/
	tar czf rmdict-dist.tar.gz -C dist .

test:
	cd service && go vet . && go build -o ../build/rmdict-local .
	@echo "run: build/rmdict-local -addr 127.0.0.1:8737 -dicts build/dicts -log '' -vocab /tmp/vocab.json"

clean:
	rm -rf build dist rmdict-dist.tar.gz
