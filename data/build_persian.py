from pathlib import Path
import zipfile, gzip, struct, re, json
from collections import defaultdict
from bs4 import BeautifulSoup
import io, urllib.request
p = Path(__file__).resolve().parent
SRC = 'https://github.com/DanielGregorini/koreader-dicts/releases/latest/download/en-fa.zip'
zpath = p/'.en-fa.zip'
if not zpath.exists():
    zpath.write_bytes(urllib.request.urlopen(SRC, timeout=60).read())
z = zipfile.ZipFile(zpath)
idx = z.read('en-fa/en-fa.idx'); blob = gzip.decompress(z.read('en-fa/en-fa.dict.dz'))
keys=[]; rows=defaultdict(dict); i=0
script=re.compile('[آ-ی]')
def key(s): return '_'.join(s.lower().split())
while i<len(idx):
    k=idx.index(bytes(1),i); start,size=struct.unpack_from('>II',idx,k+1); w=key(idx[i:k].decode()); i=k+9
    keys.append(w)
    soup=BeautifulSoup(blob[start:start+size].decode(),'html.parser')
    for div in soup.find_all('div'):
        tags=div.find_all('b',recursive=False)
        if not tags: continue
        tag=div.find('i',recursive=False); pos=tag.get_text(strip=True) if tag else ''
        group=rows[w].setdefault(pos,[])
        for b in tags:
            for t in re.split('[,،]',b.get_text(' ',strip=True)):
                t=t.strip()
                if script.search(t) and t not in group and len(t)<=75: group.append(t)
# Keep real headwords ahead of alias matches; an alias is consulted only if
# morphology and the dictionary cannot provide a direct match.
syn=z.read('en-fa/en-fa.syn'); aliases={}; i=0
while i<len(syn):
    k=syn.index(bytes(1),i); target=keys[struct.unpack_from('>I',syn,k+1)[0]]; w=key(syn[i:k].decode()); i=k+5
    if w not in rows and target in rows: aliases.setdefault(w,target)
(p.parent/'service'/'persian.json').write_text(json.dumps([rows,aliases],ensure_ascii=False,separators=(',',':')),encoding='utf8')
print(len(rows),len(aliases))
