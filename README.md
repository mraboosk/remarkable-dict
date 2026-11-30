# remarkable-dict

Kindle-style dictionary for the reMarkable 2. Triple-tap a word in a PDF (or double-tap it and tap **Define**) and a panel shows the Persian translation, the headword and one English definition per line. **Save word** adds it to an offline vocabulary deck you can review on the tablet. No Wi-Fi, no API key.

```
‏صبحانه، صبحانه خوردن
breakfast
v.  1.  eat an early morning meal ("We breakfast at seven")
    2.  provide breakfast for
n.      the first meal of the day (usually in the morning)
```

Tested on reMarkable 2, OS 3.29.1.0, with [xovi](https://github.com/asivery/rm-xovi-extensions) v19.

## How it works

- `service/` is a small static Go server (`127.0.0.1:8737`) with WordNet 3.0 and an English to Persian table embedded. It handles inflections (`went` → go, `running` → run, `children's` → child) and phrasal verbs (`took off` → take off).
  - `GET /define?q=…` returns `{found, lemma, persian[], blocks[{lemma, senses[{pos, n, text}]}], text}`.
  - `GET /vocab` lists the deck; `POST /vocab {"q": "…"}` saves a word (deduplicated). The deck is `/home/root/rmdict/vocabulary.json`.
- `patches/<os version>/` are [qmldiff](https://github.com/asivery/qmldiff) files loaded by xovi's qt-resource-rebuilder:
  - `rmdict-define.qmd` adds the **Define** button to the PDF text-selection menu and draws the definition panel, with Save word and Vocabulary review.
  - `rmdict-tripletap.qmd` makes a finger triple-tap on a PDF word select it and open the panel directly (3.29 does nothing on three taps in PDFs).
- `tablet/` holds the installer and the xovi hooks that start and stop the service with `xovi/start` and `xovi/stock`.

Text selection only works in PDFs with a real text layer, not notebooks or scanned pages.

## Build

Needs Go 1.23+, Python 3 with `nltk` and `beautifulsoup4`, and curl.

```sh
make          # generates the data, cross-compiles for armv7, fetches the font, writes rmdict-dist.tar.gz
make test     # builds a local binary to try the API on your machine
```

## Install

1. Install xovi and qt-resource-rebuilder, then run `xovi/rebuild_hashtable` once.
2. Copy and run the installer:

```sh
scp rmdict-dist.tar.gz root@10.11.99.1:/home/root/
ssh root@10.11.99.1 'mkdir -p rmdict-dist && tar xzf rmdict-dist.tar.gz -C rmdict-dist && sh rmdict-dist/install.sh && xovi/start'
```

xovi is tethered: after a reboot the tablet is stock until `xovi/start` runs again. The font and the deck live in `/home` and survive reboots.

**After an OS update**, run `xovi/rebuild_hashtable`. If the selection screen changed, the patches need a new `patches/<version>/` folder.

**Uninstall:** `xovi/stock`, then remove `/home/root/rmdict`, the two `rmdict-*.qmd` files from `xovi/exthome/qt-resource-rebuilder`, the `rmdict.sh` hooks and the Vazirmatn fonts in `/home/root/.local/share/fonts`.

## Credits and licenses

- Code in this repo: MIT (see `LICENSE`).
- The Define button's hook into the selection menu is adapted from [Verandi/RemarkableDictionary](https://github.com/Verandi/RemarkableDictionary) (MIT).
- English definitions: [Princeton WordNet 3.0](https://wordnet.princeton.edu/), WordNet license, downloaded at build time.
- Persian translations: [koreader-dicts en-fa](https://danielgregorini.github.io/koreader-dicts/en/en-fa/), built from English Wiktionary via kaikki.org, CC BY-SA 4.0, downloaded at build time. A few common gaps are filled with glosses in `service/persian.go`.
- Persian font: [Vazirmatn](https://github.com/rastikerdar/vazirmatn), SIL Open Font License, fetched at build time.

The generated data, binaries and fonts are not committed. Nothing from the reMarkable's own software is included: the patches only reference its names by qmldiff hash.
