# remarkable-dict

Kindle-style dictionaries for the reMarkable 2. Triple-tap a word in a PDF (or double-tap it and tap **Define**) and a panel shows what each installed dictionary says about it. **Save word** adds it to an offline vocabulary deck you can review on the tablet. No Wi-Fi, no API key.

Dictionaries are pluggable packs. The defaults are an English → Persian translation dictionary and WordNet 3.0 English definitions:

```
‏صبحانه، صبحانه خوردن
breakfast
v.  1.  eat an early morning meal ("We breakfast at seven")
    2.  provide breakfast for
n.      the first meal of the day (usually in the morning)
```

Tested on reMarkable 2, OS 3.29.1.0, with [xovi](https://github.com/asivery/rm-xovi-extensions) v19.

## How it works

- `service/` is a small static Go server on `127.0.0.1:8737`. At startup it loads every pack in `/home/root/rmdict/dicts/` and answers from all of them, in each pack's `order`.
  - `GET /define?q=…` returns `{found, lemma, results[], text}`; each result is `{dict, name, kind, direction, font, separator, lemma, terms[], senses[{pos, n, text}]}`.
  - `GET /dicts` lists the installed packs. `GET /vocab` lists the deck; `POST /vocab {"q": "…"}` saves a word (deduplicated) with what each dictionary said. The deck is `/home/root/rmdict/vocabulary.json`.
  - Morphology: every language gets exact matches and its packs' alias lines. English also has suffix rules (`running` → run, `children's` → child) and phrasal verbs (`took off` → take off) in `service/morph.go`; add rules for another language there.
- `patches/<os version>/` are [qmldiff](https://github.com/asivery/qmldiff) files loaded by xovi's qt-resource-rebuilder:
  - `rmdict-define.qmd` adds **Define** to the PDF text-selection menu and draws the panel (each result in its pack's font and direction), with Save word and Vocabulary review.
  - `rmdict-tripletap.qmd` makes a finger triple-tap on a PDF word open the panel directly.
- `tablet/` holds the installer and the xovi hooks that start and stop the service with `xovi/start` and `xovi/stock`.

Text selection only works in PDFs with a real text layer, not notebooks or scanned pages.

## Dictionary packs

A pack is a folder `dicts/<id>/` with two files.

`manifest.json`:

| field | meaning |
|---|---|
| `id`, `name` | identifier and display name |
| `from`, `to` | language of the headwords and of the content (`en`, `fa`, …) |
| `kind` | `definition` (headword plus one row per sense) or `translation` (one line of short terms) |
| `order` | display order, low first |
| `direction` | `ltr` (default) or `rtl` |
| `font` | font family for the content, e.g. `Vazirmatn`; omit for the system font |
| `separator`, `maxTerms` | how translation terms are joined (default `, `) and how many are shown (default 4) |
| `sharedAliases` | lend this pack's alias lines to every pack with the same `from` (use for real morphology such as WordNet's irregular forms) |

`entries.tsv`, one line per headword (lowercase, spaces as `_`), plus alias lines:

```
breakfast	[{"pos":"n.","senses":[["the first meal of the day",""]]},{"pos":"v.","terms":["صبحانه خوردن"]}]
=went	go:v.
```

Parts of speech are short (`n.`, `v.`, `adj.`, `adv.`, or empty).

## Adding a dictionary

Add an entry to `dicts.json` and run `make`. Two builders exist in `data/build_packs.py`:

- `stardict`: any StarDict dictionary, from a URL to a zip or a local folder. For example, every pair from [koreader-dicts](https://danielgregorini.github.io/koreader-dicts/) works:

```json
{"id": "en-de", "name": "English → German", "from": "en", "to": "de", "kind": "translation", "order": 15,
 "builder": "stardict", "source": "https://github.com/DanielGregorini/koreader-dicts/releases/latest/download/en-de.zip",
 "license": "CC BY-SA 4.0", "attribution": "koreader-dicts en-de"}
```

  Optional: `termFilter` (regex a term must match, e.g. a script range), `extra` (a TSV of hand-written terms that go first), `fonts` (URLs fetched into the release; `url#name` renames a file).
- `wordnet`: Princeton WordNet 3.0 through NLTK.

For another format, add a function to `BUILDERS` that returns `(entries, aliases)`. Remove a dictionary by deleting its entry, or on the tablet by deleting its folder and running `systemctl restart rmdict`. You can also copy a finished pack folder straight to `/home/root/rmdict/dicts/` and restart the service.

## Build

Needs Go 1.23+ and Python 3 with `nltk` and `beautifulsoup4`.

```sh
make          # builds every pack in dicts.json, cross-compiles for armv7, writes rmdict-dist.tar.gz
make test     # a local binary; run it with -dicts build/dicts to try the API
```

## Install

1. Install xovi and qt-resource-rebuilder, then run `xovi/rebuild_hashtable` once.
2. Copy and run the installer:

```sh
scp rmdict-dist.tar.gz root@10.11.99.1:/home/root/
ssh root@10.11.99.1 'mkdir -p rmdict-dist && tar xzf rmdict-dist.tar.gz -C rmdict-dist && sh rmdict-dist/install.sh && xovi/start'
```

xovi is tethered: after a reboot the tablet is stock until `xovi/start` runs again. Packs, fonts and the deck live in `/home` and survive reboots.

**After an OS update**, run `xovi/rebuild_hashtable`. If the selection screen changed, the patches need a new `patches/<version>/` folder.

**Uninstall:** `xovi/stock`, then remove `/home/root/rmdict`, the two `rmdict-*.qmd` files from `xovi/exthome/qt-resource-rebuilder`, the `rmdict.sh` hooks and any fonts the packs installed in `/home/root/.local/share/fonts`.

## Credits and licenses

- Code in this repo: MIT (see `LICENSE`).
- The Define button's hook into the selection menu is adapted from [Verandi/RemarkableDictionary](https://github.com/Verandi/RemarkableDictionary) (MIT).
- Default packs, downloaded at build time; each built pack carries an `ATTRIBUTION` file:
  - [Princeton WordNet 3.0](https://wordnet.princeton.edu/), WordNet license.
  - [koreader-dicts en-fa](https://danielgregorini.github.io/koreader-dicts/en/en-fa/), from English Wiktionary via kaikki.org, CC BY-SA 4.0. A few common gaps are filled in `packs/en-fa/extra.tsv`.
  - Font [Vazirmatn](https://github.com/rastikerdar/vazirmatn), SIL Open Font License.

Built packs, binaries and fonts are not committed. Nothing from the reMarkable's own software is included: the patches only reference its names by qmldiff hash.
