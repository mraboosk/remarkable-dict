"""Generate service/dict.tsv from Princeton WordNet 3.0 (via NLTK).

Lines: `lemma<TAB>[[pos,[[definition,example],...]],...]` (up to 6 senses per part of speech),
then `=form<TAB>lemma:pos|...` for WordNet's irregular forms (went -> go:verb).
"""
from pathlib import Path
import json
import nltk

here = Path(__file__).resolve().parent
store = Path.home() / ".cache" / "rmdict-nltk"  # private dir: NLTK refuses world-writable paths
store.mkdir(parents=True, exist_ok=True)
store.chmod(0o700)
nltk.download("wordnet", download_dir=str(store), quiet=True)
nltk.data.path.insert(0, str(store))
from nltk.corpus import wordnet as wn

POS = {"n": "noun", "v": "verb", "a": "adjective", "s": "adjective", "r": "adverb"}
lines = []
for lem in sorted({l.lower() for l in wn.all_lemma_names()}):
    groups, order = {}, []
    for s in wn.synsets(lem):
        p = POS[s.pos()]
        if p not in groups:
            groups[p] = []
            order.append(p)
        if len(groups[p]) < 6:
            ex = s.examples()
            groups[p].append([s.definition(), ex[0] if ex else ""])
    if order:
        lines.append(lem + "\t" + json.dumps([[p, groups[p]] for p in order], ensure_ascii=False, separators=(",", ":")))
exc = {}
for p, m in wn._exception_map.items():
    for form, targets in m.items():
        for t in targets:
            exc.setdefault(form.lower(), {})[t.lower()] = POS[p]
for form, ts in sorted(exc.items()):
    lines.append("=" + form + "\t" + "|".join(f"{t}:{p}" for t, p in sorted(ts.items())))
out = here.parent / "service" / "dict.tsv"
out.write_text("\n".join(lines) + "\n", encoding="utf8")
print(f"wrote {out} ({len(lines)} lines)")
