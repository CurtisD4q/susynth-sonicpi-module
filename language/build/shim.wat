;; What susynth asks a module by (its kit/modwire): susynth_alloc,
;; susynth_call and susynth_free, over the Ruby this is joined to. Written for
;; this module.
;;
;; A question is put to Ruby as a line of Ruby: a call of __ask (answer.rb) with
;; the question as a here-document, which Ruby takes as it stands. A question is
;; one line of JSON, so it has no line that ends the here-document.
;;
;; susynth_alloc leaves room round the question for that, so the question is
;; never copied:
;;
;;   p-24  the block's start, and its size: what is given back to Ruby
;;   p-15  __ask(<<'\01')\n           15 bytes
;;   p     the question
;;   p+n   \n\01\n and a zero         4 bytes
(module
  (import "ruby" "memory" (memory 1))
  (import "ruby" "cabi_realloc" (func $realloc (param i32 i32 i32 i32) (result i32)))
  (import "ruby" "cabi_post_rstring-ptr" (func $give_back (param i32)))
  (import "ruby" "canonical_abi_drop_rb-abi-value" (func $drop (param i32)))
  (import "ruby" "rb-eval-string-protect: func(str: string) -> tuple<handle<rb-abi-value>, s32>"
    (func $eval (param i32 i32) (result i32)))
  (import "ruby" "rstring-ptr: func(value: handle<rb-abi-value>) -> string"
    (func $text (param i32) (result i32)))

  ;; where an answer's place and size are put, to give it back
  (global $answer (mut i32) (i32.const 0))

  ;; what the build has done to Ruby has been done: a WASI reactor has this
  (func (export "susynth_initialize"))

  (func (export "susynth_alloc") (param $size i32) (result i32)
    (local $p i32)
    (local.set $p (call $realloc (i32.const 0) (i32.const 0) (i32.const 8)
      (i32.add (local.get $size) (i32.const 28))))
    (i32.store (local.get $p) (local.get $p))
    (i32.store offset=4 (local.get $p) (i32.add (local.get $size) (i32.const 28)))
    (i32.add (local.get $p) (i32.const 24)))

  (func (export "susynth_call") (param $p i32) (param $size i32) (result i64)
    (local $end i32) (local $got i32) (local $value i32) (local $at i32) (local $n i32)
    ;; __ask(<<'\01')\n, the 15 bytes before the question
    (i64.store offset=0 align=1 (i32.sub (local.get $p) (i32.const 15)) (i64.const 0x3c3c286b73615f5f)) ;; __ask(<<
    (i32.store offset=8 align=1 (i32.sub (local.get $p) (i32.const 15)) (i32.const 0x29270127))         ;; '\01')
    (i32.store8 offset=12 (i32.sub (local.get $p) (i32.const 15)) (i32.const 0x20))
    (i32.store8 offset=13 (i32.sub (local.get $p) (i32.const 15)) (i32.const 0x20))
    (i32.store8 offset=14 (i32.sub (local.get $p) (i32.const 15)) (i32.const 0x0a))
    ;; \n\01\n and a zero, after it
    (local.set $end (i32.add (local.get $p) (local.get $size)))
    (i32.store align=1 (local.get $end) (i32.const 0x000a010a))
    (local.set $got (call $eval (i32.sub (local.get $p) (i32.const 15)) (i32.add (local.get $size) (i32.const 18))))
    (local.set $value (i32.load (local.get $got)))
    (local.set $n (i32.load offset=4 (local.get $got)))
    (call $give_back (i32.sub (local.get $p) (i32.const 24)))
    ;; __ask has an answer for everything: a state that is not 0 is a Ruby
    ;; that can no longer be asked
    (if (local.get $n) (then (unreachable)))
    (local.set $got (call $text (local.get $value)))
    (local.set $at (i32.load (local.get $got)))
    (local.set $n (i32.load offset=4 (local.get $got)))
    (call $drop (local.get $value))
    (i64.or
      (i64.shl (i64.extend_i32_u (local.get $at)) (i64.const 32))
      (i64.extend_i32_u (local.get $n))))

  (func (export "susynth_free") (param $p i32)
    (if (i32.eqz (global.get $answer))
      (then (global.set $answer (call $realloc (i32.const 0) (i32.const 0) (i32.const 4) (i32.const 8)))))
    (i32.store (global.get $answer) (local.get $p))
    (i32.store offset=4 (global.get $answer) (i32.const 1))
    (call $give_back (global.get $answer))))
