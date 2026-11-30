# make        -> dist/ with the ARM binary, patches, fonts and install script
# make data   -> regenerate the embedded dictionaries (needs python3 with nltk, beautifulsoup4)
.PHONY: all data dist test clean
all: dist

data: service/dict.tsv service/persian.json
service/dict.tsv:
	python3 data/build_wordnet.py
service/persian.json:
	python3 data/build_persian.py

dist: data
	rm -rf dist && mkdir -p dist/patches
	cd service && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../dist/rmdict .
	cp -r patches/* dist/patches/
	cp tablet/*.sh dist/
	sh scripts/fetch_fonts.sh
	tar czf rmdict-dist.tar.gz -C dist .

test: data
	cd service && go vet . && go build -o /tmp/rmdict-local . && echo "run /tmp/rmdict-local -addr 127.0.0.1:8737 -log '' -vocab /tmp/vocab.json"

clean:
	rm -rf dist rmdict-dist.tar.gz service/dict.tsv service/persian.json data/.en-fa.zip
