# susynth-sonicpi-module

What [susynth](https://github.com/CurtisD4q/susynth) has that comes from Sonic Pi, as a
module you add to susynth and take away again.

**Where this is.** Nothing is here yet but this page and the licence. This repository was
made on 24 December 2026 to hold two things, in this order:

1. **The built-in effects** (reverb, echo, distortion, the filters and the rest: 44 of them).
   They were ported from Sonic Pi's effects and are compiled into susynth today. They move
   here, to run as a small program of their own beside susynth, the way susynth's plug-in
   host does, so that they sound exactly as they do now and cost no more to run.
2. **Sonic Pi the language**, as a module, after that.

## Licence

GPL-3.0 (`LICENSE`), copyright Curtis D4Q for the code written for susynth.

Why GPL-3.0: Sonic Pi itself is under the MIT licence, but it makes its sound with
SuperCollider, which is under GPL-3.0, and the filters the effects share follow
SuperCollider's closely. Their owner chose GPL-3.0 to be safe. This is not legal advice.

susynth itself is under Apache 2.0 and holds none of this once the effects have moved.
