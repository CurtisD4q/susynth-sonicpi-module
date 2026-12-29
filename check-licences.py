#!/usr/bin/env python3
"""check-licences.py holds a module archive to the lists of licences here.

  ./build.sh && tar -C dist -czf /tmp/sonicpi.tar.gz sonicpi
  ./check-licences.py /tmp/sonicpi.tar.gz

  ./build.sh effects && tar -C dist/effects -czf /tmp/effects.tar.gz sonicpi
  ./check-licences.py /tmp/effects.tar.gz

It opens the archive that is given out and looks at what is in it:

  - every file
  - every Go library in each helper program, and Go's own (read out of the
    program itself)
  - every package of susynth's kit that a helper is built with
  - every effect a helper has: the one for this computer is asked, as susynth
    asks it
  - every synth a helper has: it is asked too
  - every sample, which is to be the file that its row in samples/samples.tsv says
  - Sonic Pi the language, in whichever file has Ruby in it: see language()

Each has to be named in THIRD-PARTY.md, and code from elsewhere in
LICENSE-TEXTS.txt too, at the version that is in it. What is not, fails this
check, but for what licenses/missing.txt names: things known to have no entry. A
line there is not an entry and does not say that anything is all right: it
says what is missing. One that is no longer missing fails too, until its line
is taken out. The language has lists of its own, language/THIRD-PARTY.md and
language/licenses, and its own language/missing.txt.

It says whether there is an entry. It does not say whether the entry is true.
It needs go.
"""
import glob, hashlib, json, os, platform, re, subprocess, sys, tarfile, tempfile, zipfile

os.chdir(os.path.dirname(os.path.abspath(__file__)))


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


table, texts = read("THIRD-PARTY.md"), read("LICENSE-TEXTS.txt")
PAGES = {"LICENSE", "THIRD-PARTY.md", "LICENSE-TEXTS.txt"}
SAMPLES = "samples.zip"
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
        places = found.setdefault(item, (" or ".join(lists), []))[1]
        if where not in places:
            places.append(where)


def said(item):
    lists, where = found[item]
    return f"{', '.join(where)}: not in {lists}"


def quoted(name):
    return f"`{name}`" in table


def run(args, **more):
    return subprocess.run(args, check=True, stdout=subprocess.PIPE, text=True, **more).stdout


RUBY = b"/usr/local/lib/ruby/"  # where Ruby looks for its files: in every file that has Ruby in it


def language(name, data):
    """Look at the language: what the build puts into it, and what the bytes of
    the file that has Ruby in it say is there."""
    page = read("language/THIRD-PARTY.md")
    kept = "".join(read(f) for f in sorted(glob.glob("language/licenses/*")))
    joined = " ".join(kept.split())

    def lwant(item, in_page, in_kept=True):
        global looked
        looked += 1
        missing = [n for n, ok in (("language/THIRD-PARTY.md", in_page), ("language/licenses", in_kept)) if not ok]
        if missing:
            found.setdefault(f"language: {item}", (" or ".join(missing), [f"in {name}"]))

    # what of this repository goes in: the files the build carries, and its packages
    own = run(["go", "list", "-m"]).strip() + "/language"
    files = run(["go", "list", "-deps", "-f", "{{$p := .ImportPath}}{{$p}}{{range .EmbedFiles}}\n{{$p}}/{{.}}{{end}}", "./language/build"])
    for f in sorted(l[len(own) + 1:] for l in files.splitlines() if l.startswith(own + "/")):
        # a package goes by its folder's one file: chance is chance/chance.go
        lwant(f, f in ("build",) or f"`{f}`" in page or f"`{f}/{os.path.basename(f)}.go`" in page)

    # what is fetched to build with, each held to a version and a SHA-256
    for f in sorted(glob.glob("language/build/*.go")):
        for package, version, sum256 in re.findall(
                r'"https://registry\.npmjs\.org/((?:@[\w.-]+/)?[\w.-]+)/-/[\w.-]+?-(\d+\.\d+\.\d+)\.tgz",\s*"([0-9a-f]{64})"', read(f)):
            lwant(f"{package} {version}", re.search(rf"`{re.escape(package)}` {re.escape(version)}\b", page) is not None)

    # what the bytes say. A gem is a library of Ruby's, with its version in its folder's name,
    # which is there by itself, and in the paths that Ruby would look for the gem at
    gem_folder = rb"([A-Za-z][\w-]*-\d+(?:\.\d+)+)"
    gems = re.findall(rb"/bundle/gems/" + gem_folder + b"/", data) + re.findall(rb"(?<=\0)" + gem_folder + rb"(?=\0)", data)
    for gem in sorted({g.decode() for g in gems}):
        gem_name, version = gem.rsplit("-", 1)
        lwant(f"the gem {gem_name} {version}", re.search(rf"`{re.escape(gem_name)}` {re.escape(version)}\b", page) is not None)
    for part, sign, word in (("Rust's standard library", rb"/rustc/[0-9a-f]{40}/library/", "Rust's standard library"),
                             ("Prism, Ruby's parser", rb"/prism/prism\.c\0", "Prism"),
                             ("wasi-vfs", rb"wasi_vfs_", "wasi-vfs"),
                             ("wasi-libc", rb"Result not representable\0", "wasi-libc"),
                             ("OpenSSL", rb"OpenSSL \d+\.\d+\.\d+ ", "OpenSSL"),
                             ("zlib", rb"zlib", "zlib")):
        if re.search(sign, data):
            lwant(part, word in page, word in kept)
    # and whoever it names as a holder has to be in the texts
    for line in re.findall(rb"[Cc]opyright(?:::)?[ \t]*(?:[Cc]opyright)?[ \t]*(?:\([Cc]\)|\xc2\xa9)?[ \t]*\d{4}[-, \d]*(?:by )?([^\n\0]{3,70})", data):
        holder = " ".join(re.split(r"[<.;(\t]| All ", line.decode("utf-8", "replace"))[0].split()).strip(" ,")
        if holder:
            lwant(f"the holder {holder}", True, holder in joined)


def samples(name, file):
    """Look at the samples: each has a row, with its licence, and is the file that the row says."""
    page = read("SAMPLES.md")
    rows = {}
    for row in read("samples/samples.tsv").splitlines()[1:]:
        cell = row.split("\t")
        rows[cell[0]] = cell[6]
    with zipfile.ZipFile(file) as z:
        for f in z.namelist():
            sample = f.removesuffix(".flac")
            same = hashlib.sha256(z.read(f)).hexdigest() == rows.get(sample)
            want(f"the sample {sample}", f"in {name}", same and f"\n| `{sample}` | " in page.split("## Not in the module")[0])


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
    helpers = any(name.startswith(HELPER) for name in names)
    known_in = ["licenses/missing.txt"] if helpers else []
    asked = False
    for name in sorted(names):
        if name in PAGES | OURS or name == "SAMPLES.md":
            continue
        if name == SAMPLES:
            samples(name, f"{tmp}/{name}")
            continue
        with open(f"{tmp}/{name}", "rb") as f:
            data = f.read()
        if RUBY in data:
            language(name, data)
            known_in.append("language/missing.txt")
            if name == "reader.wasm":
                want(name, "in the archive", f"`{name}`" in read("language/THIRD-PARTY.md"))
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
            # and the synths: with the samples beside it, or an archive that has none
            if not os.path.exists(f"{tmp}/{SAMPLES}"):
                zipfile.ZipFile(f"{tmp}/{SAMPLES}", "w").close()
            answer = run([f"{tmp}/{name}", "voices"], input="names\n")
            synths = read("voices/THIRD-PARTY.md")
            for v in json.loads(re.search(r"^names\t(.*)$", answer, re.M).group(1))["voices"]:
                want(f"the synth {v}", f"in {name}", f"\n| `{v}` | " in synths)
    if helpers and not asked:
        sys.exit("no helper in the archive is for this computer, so its effects could not be asked for")

known = {}
for line in "".join(read(f) for f in known_in).splitlines():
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
    print(f"FAIL  {item} is not missing any more: take its line out of {' or '.join(known_in)}")
    bad = 1
if bad:
    print("\nSay what it is, where it is from and its licence in the list. Where nothing states a licence,\n"
          "leave the thing out: do not write an entry on a guess.")
sys.exit(bad)
