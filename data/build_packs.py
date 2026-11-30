"""Build the dictionary packs listed in dicts.json into build/dicts/<id>/, and their fonts into build/fonts/.

A pack is manifest.json plus entries.tsv:
  headword<TAB>[{"pos": "n.", "terms": ["..."], "senses": [["text", "example"], ...]}, ...]
  =form<TAB>headword:pos|headword:pos          (inflections and variants; pos may be empty)
Headwords are lowercase with spaces as underscores. Builders live below; add one to BUILDERS.

Usage: python3 data/build_packs.py [--config dicts.json] [id ...]     (default: every entry)
"""
from pathlib import Path
import gzip, json, re, struct, sys, urllib.request, zipfile

ROOT = Path(__file__).resolve().parent.parent
OUT = ROOT / "build"
CACHE = Path.home() / ".cache" / "rmdict"   # private dir: NLTK refuses world-writable paths
POS = {"n": "n.", "noun": "n.", "v": "v.", "verb": "v.", "a": "adj.", "s": "adj.", "adj": "adj.", "adjective": "adj.",
       "r": "adv.", "adv": "adv.", "adverb": "adv."}
MANIFEST_KEYS = ("id", "name", "from", "to", "kind", "direction", "font", "separator", "order", "maxTerms", "sharedAliases")


def key(s):
    return "_".join(s.lower().split())


def short_pos(p):
    p = (p or "").strip().lower()
    return POS.get(p.rstrip("."), p)


def fetch(url, name=None):
    CACHE.mkdir(parents=True, exist_ok=True)
    CACHE.chmod(0o700)
    path = CACHE / (name or url.rsplit("/", 1)[-1])
    if not path.exists():
        path.write_bytes(urllib.request.urlopen(url, timeout=120).read())
    return path


# ---------------------------------------------------------------- builders
# Each returns (entries, aliases): entries {headword: [group, ...]}, aliases {form: {(headword, pos), ...}}

def build_wordnet(cfg):
    import nltk
    store = CACHE / "nltk"
    store.mkdir(parents=True, exist_ok=True)
    store.chmod(0o700)
    nltk.download("wordnet", download_dir=str(store), quiet=True)
    nltk.data.path.insert(0, str(store))
    from nltk.corpus import wordnet as wn
    entries, aliases = {}, {}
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
            entries[lem] = [{"pos": p, "senses": groups[p]} for p in order]
    for p, m in wn._exception_map.items():
        for form, targets in m.items():
            for t in targets:
                aliases.setdefault(form.lower(), set()).add((t.lower(), POS[p]))
    return entries, aliases


def build_stardict(cfg):
    """Any StarDict dictionary (.ifo/.idx/.dict[.dz]/.syn), from a zip or tar URL or a local folder.
    HTML entries shaped like koreader-dicts (<i>pos</i> <b>terms</b> — gloss) keep their structure;
    anything else becomes plain-text senses. "termFilter" keeps only terms matching a regex."""
    from bs4 import BeautifulSoup
    src = cfg["source"]
    files = {}
    if re.match(r"https?://", src):
        path = fetch(src, cfg["id"] + "-" + src.rsplit("/", 1)[-1])
    else:
        path = (ROOT / src).resolve()
    if path.is_dir():
        for f in path.rglob("*"):
            files[f.name] = f.read_bytes()
    else:
        with zipfile.ZipFile(path) as z:
            for n in z.namelist():
                files[n.rsplit("/", 1)[-1]] = z.read(n)
    def one(suffix):
        for n, b in files.items():
            if n.endswith(suffix):
                return b
        return None
    ifo = dict(l.split("=", 1) for l in one(".ifo").decode().splitlines() if "=" in l)
    off64 = ifo.get("idxoffsetbits") == "64"
    idx = one(".idx") or gzip.decompress(one(".idx.gz"))
    blob = one(".dict") or gzip.decompress(one(".dict.dz"))
    typ = ifo.get("sametypesequence", "m")
    keep = re.compile(cfg["termFilter"]) if cfg.get("termFilter") else None

    def parse(raw):
        text = raw.decode("utf-8", "replace")
        groups = []
        if "h" in typ or "x" in typ:
            soup = BeautifulSoup(text, "html.parser")
            blocks = [d for d in soup.find_all("div") if d.find("b", recursive=False) or d.find("i", recursive=False)] or [soup]
            for div in blocks:
                tag = div.find("i", recursive=False)
                g = {"pos": short_pos(tag.get_text(strip=True)) if tag else "", "terms": [], "senses": []}
                for b in div.find_all("b", recursive=False):
                    for t in re.split("[,،;]", b.get_text(" ", strip=True)):
                        t = t.strip()
                        if t and len(t) <= 75 and (not keep or keep.search(t)) and t not in g["terms"]:
                            g["terms"].append(t)
                for chunk in re.split(r"<br\s*/?>", str(div)):
                    s = BeautifulSoup(chunk, "html.parser").get_text(" ", strip=True)
                    if "—" in s:
                        s = s.split("—", 1)[1].strip()
                        if s:
                            g["senses"].append([s, ""])
                if g["terms"] or g["senses"]:
                    groups.append(g)
        if not groups:
            lines = [l.strip() for l in re.sub(r"<[^>]+>", "\n", text).splitlines() if l.strip()]
            if lines:
                groups.append({"pos": "", "terms": [], "senses": [[l, ""] for l in lines[:6]]})
        return groups

    entries, keys, i = {}, [], 0
    while i < len(idx):
        k = idx.index(b"\0", i)
        word = key(idx[i:k].decode("utf-8", "replace"))
        if off64:
            start, size = struct.unpack_from(">QI", idx, k + 1); i = k + 13
        else:
            start, size = struct.unpack_from(">II", idx, k + 1); i = k + 9
        keys.append(word)
        groups = parse(blob[start:start + size])
        if groups:
            entries.setdefault(word, []).extend(groups)
    aliases = {}
    syn = one(".syn")
    if syn:
        i = 0
        while i < len(syn):
            k = syn.index(b"\0", i)
            form = key(syn[i:k].decode("utf-8", "replace")); target = keys[struct.unpack_from(">I", syn, k + 1)[0]]; i = k + 5
            if form not in entries and target in entries:
                aliases.setdefault(form, set()).add((target, ""))
    return entries, aliases


BUILDERS = {"wordnet": build_wordnet, "stardict": build_stardict}


def apply_extra(entries, path):
    """Hand-written terms (headword, pos, a|b|c) go first."""
    for line in (ROOT / path).read_text(encoding="utf8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        head, pos, terms = (line.split("\t") + ["", ""])[:3]
        head, pos, terms = key(head), short_pos(pos), [t for t in terms.split("|") if t]
        entries[head] = [{"pos": pos, "terms": terms, "senses": []}] + entries.get(head, [])


def write_pack(cfg, entries, aliases):
    d = OUT / "dicts" / cfg["id"]
    d.mkdir(parents=True, exist_ok=True)
    manifest = {k: cfg[k] for k in MANIFEST_KEYS if k in cfg}
    (d / "manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf8")
    lines = []
    for head in sorted(entries):
        groups = [{k: v for k, v in g.items() if v} | {"pos": g.get("pos", "")} for g in entries[head]]
        lines.append(head + "\t" + json.dumps(groups, ensure_ascii=False, separators=(",", ":")))
    for form in sorted(aliases):
        lines.append("=" + form + "\t" + "|".join(f"{h}:{p}" for h, p in sorted(aliases[form])))
    (d / "entries.tsv").write_text("\n".join(lines) + "\n", encoding="utf8")
    (d / "ATTRIBUTION").write_text(f"{cfg.get('name', cfg['id'])}\nLicense: {cfg.get('license', 'see source')}\n{cfg.get('attribution', '')}\n", encoding="utf8")
    print(f"{cfg['id']}: {len(entries)} entries, {len(aliases)} aliases -> {d}")


def fetch_fonts(cfg):
    for url in cfg.get("fonts", []):
        url, _, name = url.partition("#")
        f = OUT / "fonts" / (name or url.rsplit("/", 1)[-1])
        f.parent.mkdir(parents=True, exist_ok=True)
        f.write_bytes(fetch(url, name or None).read_bytes())


def main():
    import argparse
    ap = argparse.ArgumentParser(description="Build dictionary packs")
    ap.add_argument("--config", default=str(ROOT / "dicts.json"))
    ap.add_argument("ids", nargs="*")
    args = ap.parse_args()
    cfgs = json.loads(Path(args.config).read_text(encoding="utf8"))["dictionaries"]
    wanted = set(args.ids)
    for cfg in cfgs:
        if wanted and cfg["id"] not in wanted:
            continue
        entries, aliases = BUILDERS[cfg["builder"]](cfg)
        if cfg.get("extra"):
            apply_extra(entries, cfg["extra"])
        write_pack(cfg, entries, aliases)
        fetch_fonts(cfg)


if __name__ == "__main__":
    main()
