# What the language is made from

Each part of `reader.wasm`, where it is from, and what its own pages say of its licence. It is a
list, not legal advice. The texts are in `licenses/`, and `build-language.sh` puts them beside the
reader. The language as a whole is under this module's GPL-3.0 (`../LICENSE`).

## In reader.wasm

| Part | Where it is from, exactly | Its licence, in its own words |
| --- | --- | --- |
| Ruby 4.0.0, compiled to WebAssembly | the npm package `@ruby/4.0-wasm-wasi` 2.10.1, `dist/ruby.wasm`. The package's SHA-256 is `48ba7538…c2ce`, whole in `build/main.go`, and nothing else is built with. Ruby gives its revision as `553f1675f3`, the commit of its tag `v4.0.0` | Ruby's `COPYING`: "You can redistribute it and/or modify it under either the terms of the 2-clause BSDL (see the file BSDL), or the conditions below" (`ruby-BSDL`; `COPYING` whole in `ruby.wasm-NOTICE`) |
| what is inside that Ruby from others | the same file | listed, each with its notice, in Ruby's `LEGAL`, which is whole in `ruby.wasm-NOTICE`. That page says too what of LibYAML, zlib, wasi-libc, OpenSSL and wasi-vfs the ruby.wasm project's builds may contain |
| the ruby.wasm project's own code | the same file | "MIT" in its `package.json`; the text is `ruby.wasm-LICENSE` |
| `runtime.rb`, `stdlib.rb` | `internal/rubyvm/` of [`CurtisD4q/susynth-sonicpi`](https://github.com/CurtisD4q/susynth-sonicpi) at `269f15e`; git has them here first as they came, byte for byte, and then as changed. Its owner is this module's | GPL-3.0: that repository's `LICENSE`, by its owner's choice of 25 December 2026 |
| in `runtime.rb`: the tables of chords and scales | Sonic Pi's `chord.rb` and `scale.rb`, which say "Ported from Overtone" | "Permission is granted for use, copying, modification, and distribution of modified versions of this work as long as this notice is included" (`sonic-pi.txt`, 1). The notice is at the tables too |
| in `runtime.rb`: how a random number is read (`SPRng`), and `spread` | written again after Sonic Pi's `core.rb` and `lang/core.rb`, as the older repository says | the same notice at the head of both files; and Sonic Pi's `LICENSE.md` puts `app/`, but for two folders in it, under the MIT License (`sonic-pi.txt`, 2) |
| `names.txt`: the names of Sonic Pi's synths, effects and samples, how long each sample is, and what some synths are given when the code says nothing | written by `names.sh` from the older repository at `269f15e`: its `internal/synth/catalogue.go`, and the samples themselves, measured | GPL-3.0, as that repository. The samples are CC0 1.0, by Sonic Pi's `LICENSE.md` (`sonic-pi.txt`, 3); none is here |
| `answer.rb`, `build/shim.wat`, `build/canonical.wat`, `build/javascript.wat` | written for this module | GPL-3.0 |
| the five tables of random numbers | made by `chance/chance.go`, written for this module. The ways it names (splitmix64, noise after Voss and McCartney, noise after Perlin) are published methods, written out here anew | GPL-3.0 |

**Sonic Pi's own tables of random numbers are not here,** nor is anything made from them. The
build can read tables from a folder (`-tables`), for a test. What it builds so is not to be given out.

## Used to build and to test, and not in reader.wasm

| Part | Exactly | Its licence, in its own words |
| --- | --- | --- |
| Binaryen's `wasm-as` and `wasm-merge` | the npm package `binaryen` 134.0.0, SHA-256 in `build/main.go` | "Apache-2.0" in its `package.json`, and its `LICENSE` |
| wazero, which runs Ruby once as the reader is built, and the reader in the tests | `github.com/tetratelabs/wazero` v1.12.0 (`go.mod`) | the Apache License 2.0, its `LICENSE` |
| susynth's kit, for the tests | `go.mod` | the Apache License 2.0, its `LICENSE` |

## Not confirmed

- Ruby's file is taken as npm gives it. It was not built from Ruby's source here to compare.
- Which of the parts ruby.wasm's notice lists are really in this file, which is the build without
  Ruby's standard library, was not looked into. The notice is given whole.
- `runtime.rb` was not compared line by line with Sonic Pi's. What is said to follow it is what the
  older repository says.
- Sonic Pi's pages were read at `f4f8103` (26 December 2026). They are not all as they were on 28 November
  2026, when most of the runtime was written.
