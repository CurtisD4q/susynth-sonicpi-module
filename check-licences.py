#!/usr/bin/env python3
"""check-licences.py holds a module archive to the lists of licences here.

  ./build.sh && tar -C dist -czf /tmp/sonicpi.tar.gz sonicpi
  ./check-licences.py /tmp/sonicpi.tar.gz

It opens the archive that is given out and looks at what is in it:

  - every file
  - every Go library in each helper program, and Go's own (read out of the
    program itself)
  - every package of susynth's kit that a helper is built with
  - every effect a helper has: the one for this computer is asked, as susynth
    asks it

Each has to be named in THIRD-PARTY.md, and code from elsewhere in
LICENSE-TEXTS.txt too, at the version that is in it. What is not, fails this
check, but for what licenses/missing.txt names: things known to have no entry. A
line there is not an entry and does not say that anything is all right: it
says what is missing. One that is no longer missing fails too, until its line
is taken out.

It says whether there is an entry. It does not say whether the entry is true.
It needs go.
"""
import json, os, platform, re, subprocess, sys, tarfile, tempfile

os.chdir(os.path.dirname(os.path.abspath(__file__)))


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


table, texts = read("THIRD-PARTY.md"), read("LICENSE-TEXTS.txt")
PAGES = {"LICENSE", "THIRD-PARTY.md", "LICENSE-TEXTS.txt"}
OURS = {"module.json"}  # written by build.sh, and under LICENSE as the rest of this repository is
KIT = "github.com/CurtisD4q/susynth"
HELPER = "susynth-sonicpi-fx"

found = {}  # what has no entry -> which list wants it, and where the thing is
looked = 0


def want(item, where, in_table, in_texts=True):
    global looked
    looked += 1
    lists = [n for n, ok in (("THIRD-PARTY.md", in_table), ("LICENSE-TEXTS.txt", in_texts)) if not ok]
    if lists:
        found.setdefault(item, (" or ".join(lists), []))[1].append(where)


def said(item):
    lists, where = found[item]
    return f"{', '.join(where)}: not in {lists}"


def quoted(name):
    return f"`{name}`" in table


def run(args, **more):
    return subprocess.run(args, check=True, stdout=subprocess.PIPE, text=True, **more).stdout


if len(sys.argv) != 2:
    sys.exit(__doc__)
with tempfile.TemporaryDirectory() as tmp:
    names = []
    with tarfile.open(sys.argv[1]) as tar:
        for m in tar:
            if m.isdir():
                continue
            name = m.name.split("/", 1)[1]
            if not m.isfile() or "/" in name:
                sys.exit(f"{m.name}: the module is files in one folder")
            names.append(name)
            with open(f"{tmp}/{name}", "wb") as f:
                f.write(tar.extractfile(m).read())
    for page in sorted(PAGES - set(names)):
        sys.exit(f"the archive has no {page}")
    asked = False
    for name in sorted(names):
        if name in PAGES | OURS:
            continue
        kind = re.fullmatch(re.escape(HELPER) + r"-(\w+)-(\w+)", name)
        want(name, "in the archive", quoted(HELPER) if kind else quoted(name))
        if not kind:
            continue

        # what Go says is compiled into this very file
        info = run(["go", "version", "-m", f"{tmp}/{name}"])
        want("Go's standard library", f"in {name}", "Go's standard library and runtime" in table,
             "Go's standard library and runtime: LICENSE" in texts)
        for path, version in re.findall(r"^\t(?:dep|=>)\t(\S+)\t(\S+)", info, re.M):
            want(f"{path} {version}", f"in {name}", quoted(path), f"{path} {version}: LICENSE" in texts)
        goos, goarch = kind.groups()
        deps = run(["go", "list", "-deps", f"./cmd/{HELPER}"],
                   env={**os.environ, "GOOS": goos, "GOARCH": goarch, "CGO_ENABLED": "0"})
        row = next((l for l in table.splitlines() if l.startswith("| susynth's `kit/`")), "")
        for p in deps.split():
            if p.startswith(KIT + "/"):
                part = p[len(KIT) + 1:].removeprefix("kit/")
                want(f"susynth's {p[len(KIT) + 1:]}", f"in {name}", p.startswith(KIT + "/kit/") and f"`{part}`" in row)

        # the effects, from the helper itself
        here = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
        if (goos, goarch) == (platform.system().lower(), here):
            os.chmod(f"{tmp}/{name}", 0o755)
            answer = run([f"{tmp}/{name}"], input="names\n")
            for e in json.loads(re.search(r"^names\t(.*)$", answer, re.M).group(1)):
                want(f"the effect {e['name']}", f"in {name}", f"\n| `{e['name']}` | " in table)
            asked = True
    if not asked:
        sys.exit("no helper in the archive is for this computer, so its effects could not be asked for")

known = {}
for line in read("licenses/missing.txt").splitlines():
    if line.strip() and not line.startswith("#"):
        item, _, why = line.partition(" | ")
        known[item.strip()] = why.strip()
print(f"{sys.argv[1]}: {len(names)} files; {looked} things looked for in the lists")
for item in sorted(found.keys() & known.keys()):
    print(f"missing, and known to be: {item} ({said(item)})")
bad = 0
for item in sorted(found.keys() - known.keys()):
    print(f"FAIL  {item} has no entry ({said(item)})")
    bad = 1
for item in sorted(known.keys() - found.keys()):
    print(f"FAIL  {item} is not missing any more: take its line out of licenses/missing.txt")
    bad = 1
if bad:
    print("\nSay what it is, where it is from and its licence in the list. Where nothing states a licence,\n"
          "leave the thing out: do not write an entry on a guess.")
sys.exit(bad)
