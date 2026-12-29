# What the language is made from

Each part of `reader.wasm`, where it is from, and what its own pages say of its licence. It is a
list, not legal advice. The texts are in `licenses/`, and `build.sh whole` puts them beside the
reader. The language as a whole is under this module's GPL-3.0 (`../LICENSE`).

**The owner's rule: what has no clear licence is left out.** Where a source states none, the thing is
not here, and is in the list "Left out" below. Nothing is included on a reading or a guess.

## In reader.wasm

| Part | Where it is from, exactly | Its licence, in its own words |
| --- | --- | --- |
| Ruby 4.0.0, compiled to WebAssembly | the npm package `@ruby/4.0-wasm-wasi` 2.10.1, `dist/ruby.wasm`. The package's SHA-256 is `48ba7538…c2ce`, whole in `build/main.go`, and nothing else is built with. Ruby gives its revision as `553f1675f3`, the commit of its tag `v4.0.0` | Ruby's `COPYING`: "You can redistribute it and/or modify it under either the terms of the 2-clause BSDL (see the file BSDL), or the conditions below" (`ruby-BSDL`; `COPYING` whole in `ruby.wasm-NOTICE`) |
| what is inside that Ruby from others | the same file | Ruby's `LEGAL`, which is whole in `ruby.wasm-NOTICE`: "All the files in this distribution are covered under either the Ruby's license (see the file COPYING) or public-domain except some files mentioned below", and then each of those with its notice. What it names with no licence is left out: see below. The same page gives the licences of zlib, OpenSSL (Apache License 2.0), wasi-libc and wasi-vfs, which are in this Ruby; it names LibYAML too, which is not |
| Prism, Ruby's parser | the same file. It is `prism/` in Ruby's source, whose `prism/version.h` says 1.7.0. Neither that folder nor `LEGAL` names a licence for it by itself | Prism's own repository, `github.com/ruby/prism`, at `v1.7.0` (`df55403`): the MIT text, "Copyright 2022-present, Shopify Inc." (`prism.txt`). Later versions say "Ruby developers" |
| Rust's standard library 1.92.0, and what it brings | the same file: it comes with wasi-vfs, which is written in Rust, and which the ruby.wasm project takes at 0.6.2. The bytes name `/rustc/ded5c06cf21d2b93bffd5d884aa6e96934ee4234/library/`, `core`, `alloc` and `std`, and hashbrown 0.15.5 | "Except as otherwise noted, Rust is licensed under the Apache License, Version 2.0 […] or the MIT license […], at your option" (`COPYRIGHT` at that commit), and hashbrown "MIT OR Apache-2.0": both are taken under MIT. Its tables of Unicode's letters are under "Unicode-3.0", and compiler-builtins under "MIT AND Apache-2.0 WITH LLVM-exception" with more in its own words. All of it is in `rust.txt` |
| the ruby.wasm project's own code | the same file | "MIT" in its `package.json`; the text is `ruby.wasm-LICENSE`. The part of it written in C is compiled into Ruby itself, and is how `shim.wat` asks Ruby anything. The project calls it, with some Ruby files, the gem js 2.10.1; those files are left out: see below |
| `runtime.rb`, `stdlib.rb` | `internal/rubyvm/` of [`CurtisD4q/susynth-sonicpi`](https://github.com/CurtisD4q/susynth-sonicpi) at `269f15e`; git has them here first as they came, byte for byte, and then as changed. Its owner is this module's | GPL-3.0: that repository's `LICENSE`, by its owner's choice of 25 December 2026 |
| in `runtime.rb`: the tables of chords and scales | Sonic Pi's `chord.rb` and `scale.rb`, which say "Ported from Overtone". Overtone is under "The MIT License", by its `LICENSE` | "Permission is granted for use, copying, modification, and distribution of modified versions of this work as long as this notice is included" (`sonic-pi.txt`, 1). The notice is at the tables too |
| in `runtime.rb`: how a random number is read (`SPRng`), and `spread` | written again after Sonic Pi's `app/server/ruby/core.rb` and `lang/core.rb` | Sonic Pi's `LICENSE.md`: everything in `app/` but `app/web` and `app/plugin` "is under the MIT License" (`sonic-pi.txt`, 2). Both files have the notice above at their head as well |
| in `runtime.rb`: the `midi` words (`midi_note_on`, `midi_cc` and the rest) | written again after Sonic Pi's `lang/midi.rb`: which options each takes, and what it sends | Sonic Pi's `LICENSE.md`: everything in `app/` but `app/web` and `app/plugin` "is under the MIT License" (`sonic-pi.txt`, 2). Both files have the notice above at their head as well |
| `names.txt`: the names of Sonic Pi's synths, effects and samples, how long each sample is, what some synths are given when the code says nothing, and which options go by the tempo | written by `names.sh` from the older repository at `269f15e`, and the samples themselves, measured. Each of the 31 values given is the one in Sonic Pi's `app/server/ruby/lib/sonicpi/synths/synthinfo.rb`: compared on 27 December 2026. Which options go by the tempo is read from that file at `68a38d0` by `tempo.rb` | GPL-3.0, as that repository, and MIT, as `synthinfo.rb`. The samples are CC0 1.0, by Sonic Pi's `LICENSE.md` (`sonic-pi.txt`, 3); none is here |
| `ranges.txt`: what Sonic Pi lets each option of its synths, sample players and effects be | written by `ranges.rb` from Sonic Pi's `app/server/ruby/lib/sonicpi/synths/synthinfo.rb` at `68a38d0` | MIT: Sonic Pi's `LICENSE.md` (`sonic-pi.txt`, 2), and the notice at the head of the file as for the chords |
| in `runtime.rb`: the numbers of three tunings (`TUNINGS`) | Sonic Pi's `app/server/ruby/lib/sonicpi/tuning.rb` at `68a38d0`; the rest there is written here | the same |
| `answer.rb`, `build/shim.wat`, `build/canonical.wat`, `build/javascript.wat` | written for this module | GPL-3.0 |
| the five tables of random numbers | made by `chance/chance.go`, written for this module. The ways it names (splitmix64, noise after Voss and McCartney, noise after Perlin) are published methods, written out here anew | GPL-3.0 |

## Left out, for want of a clear licence

| What | Why | What is there instead |
| --- | --- | --- |
| Ruby's tables for the encoding Big5 and its kin (`enc/trans/ucm/*.ucm`) | the files say "Copyright (C) 2001-2005, International Business Machines Corporation and others. All Rights Reserved." and no more, and so does `LEGAL` | nothing: Ruby says "code converter not found" |
| those for Shift_JIS and EUC-JP (`enc/trans/JIS`, `enc/trans/CP`) | "For terms of use, see http://www.unicode.org/terms_of_use.html", or only that they are made from Unicode's data | the same |
| those for GB2312 and GB12345 (`enc/trans/GB`) | made "as explicitly permitted in the file's copyright notice", which is not there to read | the same |
| the rest of that kind: GBK, GB18030, Korean, the emoji of Japanese telephones, ISO-2022-JP, EBCDIC, CESU-8, UTF8-MAC | these state no licence of their own, and `LEGAL`'s words for the whole cover them. They are left out with the others because no set needs one | the same |
| Sonic Pi's tables of random numbers (`etc/buffers/rand-stream*.wav`) | its `LICENSE.md` puts Sonic Pi as a whole under the AGPL, lists the parts that are under something else, and does not name these. Nor does the `README.md` beside them say | the five tables `chance/` makes. So a set that leaves something to chance plays other notes than in Sonic Pi, unless the person has a Sonic Pi: then the module reads the tables of that one (`chance/put.go`, which has their SHA-256 and nothing else of them) |
| 79.5898, the note of `sc808_cowbell` in the older program | it is the number of a design after "SC-808", of which Sonic Pi's `LICENSE.md` says that "the original carries no formal licence text" | 79.59, which `synthinfo.rb` has, under the MIT License |

## Left out, for no set needs them

npm's file has four gems (libraries written in Ruby) in a folder `/bundle`, beside Ruby's own files. `ruby.wasm-NOTICE`
says of them only that they are "licenced by their own license declared in their gemspecs". They are not here:
every file of that folder is zeros in `reader.wasm`, and Ruby finds an empty folder.

| What | What it is for |
| --- | --- |
| test-unit 3.6.2, and power_assert 2.0.3, which it uses | tests of Ruby programs |
| logger 1.7.0 | a log of what a program does. `require "logger"` in a set does what it did: nothing, and no mistake |
| the Ruby files of js 2.10.1, and its source | using a browser's JavaScript from Ruby. There is none here |

`build/gems.go` leaves them out, and does not build with a Ruby that has any other gem in that folder.

## How the tables are left out

`build/leaveout.go` makes Ruby's tables zeros in the file, and does not build with a Ruby that has a family
of them nobody has looked at. A test asks for them. npm's file still has them, and it is only fetched, never given out.

Ruby's old benchmarks, of which `LEGAL` says "legal situation of these files are unclear", are not in
npm's file: they are Ruby programs, and none is there.

The build has no way to take other tables of random numbers in: `reader.wasm` always has this module's own.

## Used to build and to test, and not in reader.wasm

| Part | Exactly | Its licence, in its own words |
| --- | --- | --- |
| Binaryen's `wasm-as` and `wasm-merge` | the npm package `binaryen` 134.0.0, SHA-256 in `build/main.go` | "Apache-2.0" in its `package.json`, and its `LICENSE` |
| wazero, which runs Ruby once as the reader is built, and the reader in the tests | `github.com/tetratelabs/wazero` v1.12.0 (`go.mod`) | the Apache License 2.0, its `LICENSE` |
| susynth's kit, for the tests | `go.mod` | the Apache License 2.0, its `LICENSE` |

## Not confirmed

- Ruby's file is taken as npm gives it. It was not built from Ruby's source here to compare.
- Ruby's own tables of what is a letter, and of capitals and small ones (`enc/unicode/17.0.0`), are made from
  Unicode's data. They name no licence themselves; `LEGAL`'s words for the whole cover them, and Ruby does not
  run without them.
- Which parts of Rust's library the linker kept cannot be read from the bytes, which name only those above. What such a library is made
  with, by its own `Cargo.toml` at that commit for `wasm32-unknown-unknown`, and what each says of its licence: dlmalloc 0.2.10 and
  rustc-demangle 0.1.26 ("MIT/Apache-2.0"; their texts are in `rust.txt`), cfg-if 1.0.1 ("MIT OR Apache-2.0"), and, to name the places in a program that has
  failed, addr2line 0.25.0, gimli 0.32.0, object 0.37.3 ("MIT" or "Apache-2.0"), miniz_oxide 0.8.9 ("MIT OR Zlib OR Apache-2.0"), adler2 2.0.1
  ("0BSD OR MIT OR Apache-2.0") and memchr 2.7.5 ("Unlicense OR MIT"). wasi-vfs itself names one library more, `wasi` 0.11.1 ("Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT"). The bytes show no sign of any of these.
- `runtime.rb` was not compared line by line with Sonic Pi's.
- Sonic Pi's pages were read at `f4f8103` (26 December 2026).
