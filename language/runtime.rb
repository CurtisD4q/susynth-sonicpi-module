# Sonic Pi's language, in Ruby: play, sample, live_loop, sync and the rest, and
# the scheduler that runs them. It was susynth-sonicpi's
# (internal/rubyvm/runtime.rb at 269f15e; git keeps it here as it came). What
# susynth asks and is answered is in answer.rb, which is loaded after this.
#
# Changing a live_loop that is playing starts a new version of it from the
# beginning of the pass the old one is in. The new version runs silently until
# the moment the change is heard from, then takes over, so it is heard in
# place, in time. If it fails before that moment the old version simply keeps
# playing; if it fails later, the last version that worked comes back, in time.
#
# Time is in seconds from the set's start. Every live_loop, in_thread and run is
# a Fiber with its own virtual time; sleep moves that time forward and hands
# control back to the scheduler, which always resumes the thread that is
# furthest behind. Nothing here waits, or looks at a clock.

$__synths = []
$__synthset = {} # $__synths, to look up
$__voices = {} # the synths susynth says there are
# There is no locale in the sandbox, and a text that is printed is in UTF-8
Encoding.default_external = Encoding::UTF_8

$__samples = []
$__sampleset = {} # $__samples, to look up
$__silent = {} # Sonic Pi's synths and samples that are not here to be played ("synth piano")
$__sdur = {}
$__own_sdur = {} # and the person's own samples, as they are now
$__warned = {}
$__caps = []

# Whether this machine can do something optional (live audio in, plug-ins),
# by its name in $__caps. Nothing is on: susynth does these itself, or not yet.
def __cap?(name)
  $__caps.include?(name.to_s)
end

def __warn_once(key, msg)
  return if $__warned[key]
  $__warned[key] = true
  __said(msg)
end

# ---- threads and the scheduler ------------------------------------------------

class SusynthStop < Exception; end

# SusynthNoSleep is raised in a thread that runs on without sleeping, to
# abandon it (the guard below). It was a throw, to a catch around every
# thread: but in WebAssembly an exception that passes over a catch on its
# way out leaves that catch's 23 KB of memory behind for good, and every
# loop a run of the code replaces is ended by one (__end_fiber). That was
# 23 KB for each loop of every run, for as long as susynth-sonicpi ran.
class SusynthNoSleep < Exception; end

# One of each is made, and raised again each time: an exception kept after
# it is rescued (ruby.wasm keeps some, backtrace and all, from stale words
# in memory it reads conservatively) is then at most these two.
$__stop_exc = SusynthStop.new
$__nosleep_exc = SusynthNoSleep.new

class SusynthThread
  # part is the part of the set it plays as; old, whether it is of a run before
  # the last; still and still_at, how often it has gone on with its time not
  # moving; doer, what it does is counted by; quiet, what it has done as it catches up;
  # by, the thread of its part that started it; stopped, for having done too much
  attr_accessor :part, :old, :still, :still_at, :doer, :quiet, :by, :stopped
  # how often it has changed each sound since it last slept (__change_at)
  attr_accessor :deltas
  # the effect it began in, and that of the block it is to go on with
  attr_accessor :given_name # what the set calls a thread, where it does (in_thread name:)
  attr_accessor :sounded # whether a loop has played anything in its round
  attr_accessor :good_len # how long the last round of a loop that worked was: [seconds, beats]
  attr_accessor :quiet_round # a loop that tells nobody of its rounds (auto_cue: false)
  attr_accessor :fx, :last_ctx # last_ctx is what is set above a loop in the newest run, and block_ctx in the one it began in
  attr_accessor :name, :kind, :time, :fiber, :ctx, :block, :next_block, :next_ctx,
                :slept, :alive, :wait_from, :seq, :start, :beat, :path, :told, :starts, :pass_told, :synced, :synced_to, :gave, :pass_gave, :began, :pass_beat,
                :deck, :run_id, :next_run, :mute_until, :retire_at, :prev, :block_ctx,
                :good_block, :good_ctx, :good_run, :pass_start, :pass_ticks, :pass_rng,
                :pass_iter, :iteration
end

$__deck = 0      # the set being played; older numbers are the old set

# __silent? is true while a new version of a loop catches up with the old one:
# it runs, but nothing it plays, cues or prints is sent.
def __silent?(th) = !th.nil? && !th.mute_until.nil? && th.time < th.mute_until - 1e-9

# __tname is the name a thread is known by.
def __tname(th) = th.name.to_s

$__run = []
$__waiting = Hash.new { |h, k| h[k] = [] }
$__loops = {}
$__seq = 0
$__cur = nil
$__cue_log = false
$__nosleep_hit = false
$__nosleep_line = 0
$__nosleep_left = 0
$__nosleep_n = 0

# A live_loop that never sleeps never yields its fiber, which would wedge the
# whole sandbox. While a fiber is resumed, count what its own code does (not
# the runtime's) and abandon just that fiber if it runs on too long. Other
# loops keep their place in the scheduler. It goes by the count alone, and not
# by a clock as well, so that a set plays the same on a slow computer.
#
# Code that runs is armed (__arm): each block, lambda and method body
# in it calls __btick, and each while/until/for pass __tick, so the count
# costs a call per pass. A run whose code could not be armed, or that
# evaluates strings of code, is traced instead: $__guard, a line trace,
# is enabled around each of its fibers' resumes. That is how every run was
# guarded before, and it was most of the time a step took when a loop woke:
# enabling and disabling a line trace rewrites every method Ruby has loaded,
# and every line Ruby runs while it is on calls the trace.
$__traced_runs = {}
$__guard_on = false # true while __step resumes a fiber, until the guard fires
$__guard = TracePoint.new(:line, :call, :b_call) do |tp|
  next if $__nosleep_hit || tp.path.start_with?("-e")
  $__nosleep_n += 1
  overdue = $__nosleep_n >= 4_000
  next unless overdue
  $__nosleep_hit = true
  $__nosleep_line = tp.lineno
  $__nosleep_n = 0
  tp.disable
  raise $__nosleep_exc
end

# __btick is planted at the start of every block, lambda and method body in
# armed code. A pass costs 4 of the budget: about what the line trace counted
# for a short block (the call, a line or two, the iterator's own lines), so a
# runaway loop is stopped after about as many passes as before.
def __btick
  return if !$__guard_on || $__nosleep_hit
  n = ($__nosleep_n += 4)
  overdue = n >= 4_000
  return unless overdue
  $__nosleep_hit = true
  $__nosleep_line = __buffer_line(caller_locations(1, 12))
  $__nosleep_n = 0
  $__guard_on = false
  raise $__nosleep_exc
end

# An empty `while true; end` never changes line and never calls a method, so
# the trace above does not see it. __planted plants one __tick per pass in
# while/until/for; __tick shares the same budget and abandons the fiber.
def __tick
  $__nosleep_n += 1
  overdue = $__nosleep_n >= 4_000
  return unless overdue
  $__nosleep_hit = true
  $__nosleep_line = __buffer_line(caller_locations(1, 12))
  $__nosleep_n = 0
  raise $__nosleep_exc
end

# __arm_spins plants them, and nothing else, in code that is to be traced.
def __arm_spins(code)
  __planted(code, __plants(__parse(code)), false)
rescue SyntaxError
  code
end

# __arm plants __btick at the start of every block, lambda and method body
# in code, on the line where the body starts, so line numbers stay as they
# are, and __tick in each while/until/for. It returns nil
# when code is not to be armed (it evaluates strings of code) or cannot be,
# and the run is traced instead; if Ruby will not take what it returns,
# __eval_armed falls back to tracing too.
#
# plants are the nodes of its syntax tree that a tick goes in, where the tree has been walked
# already (__reading).
def __arm(code, plants = nil)
  return nil if __trace?(code)
  __planted(code, plants || __plants(RubyVM::AbstractSyntaxTree.parse(code)), true)
rescue SyntaxError, ArgumentError, NoMethodError, TypeError
  nil
end

# What a tree has nothing in to look at: most of a set's nodes are these, and to ask one
# for its children takes as long as to go on to the next.
AST_LEAVES = %i[INTEGER FLOAT RATIONAL IMAGINARY LIT SYM STR XSTR REGX LVAR DVAR IVAR GVAR CVAR CONST NIL TRUE FALSE SELF
                ZLIST].to_h { |t| [t, true] }.freeze

# __walk goes through a syntax tree once, and tells of each node of the types that are asked for: itself, what was given
# for the one it is in, its type, and its children (nil: it is a leaf).
def __walk(node, inside, types, tell, type = node.type)
  return (tell.call(node, inside, type, nil) if types.key?(type)) if AST_LEAVES.key?(type)
  kids = node.children
  inside = tell.call(node, inside, type, kids) if types.key?(type)
  kids.each do |c|
    case c
    when RubyVM::AbstractSyntaxTree::Node
      of = c.type
      __walk(c, inside, types, tell, of) if !AST_LEAVES.key?(of) || types.key?(of)
    when Array then c.each { |x| __walk(x, inside, types, tell) if x.is_a?(RubyVM::AbstractSyntaxTree::Node) }
    end
  end
end

# The nodes that a tick is planted in, each with its type and its children.
PLANTED = %i[WHILE UNTIL FOR ITER LAMBDA DEFN DEFS].to_h { |t| [t, true] }.freeze
def __plants(ast)
  found = []
  __walk(ast, nil, PLANTED, ->(node, _, type, kids) { found << [node, type, kids] })
  found
end

# __planted is code with its ticks: __btick only when bodies says so.
def __planted(code, plants, bodies)
  starts = [0]
  code.each_line { |l| starts << starts.last + l.bytesize }
  at = ->(line, col) { starts[line - 1] + col }
  src = code.b
  ins = [] # [offset, text]
  plants.each do |node, type, kids|
    case type
    when :WHILE, :UNTIL
      # in what the loop asks before each pass, wherever it is written: before
      # the loop's lines, or after them (x += 1 while y)
      ask = kids[0]
      if ask.is_a?(RubyVM::AbstractSyntaxTree::Node)
        ins << [at.(ask.first_lineno, ask.first_column), "(__tick; "]
        ins << [at.(ask.last_lineno, ask.last_column), ")"]
      end
    when :FOR
      # before its end, so that an empty one is counted too
      e = at.(node.last_lineno, node.last_column) - 3
      ins << [e, "; __tick; "] if e >= 0 && src.byteslice(e, 3) == "end"
    else
      scope = kids.last
      __plant(node, scope, src, at, ins, type != :ITER && type != :LAMBDA) if bodies && scope.is_a?(RubyVM::AbstractSyntaxTree::Node) && scope.type == :SCOPE
    end
  end
  out, from = "".b, 0
  ins.each_with_index.sort_by { |(o, _), i| [o, i] }.each do |(o, t), _|
    out << src.byteslice(from, o - from) << t
    from = o
  end
  out << src.byteslice(from, src.bytesize - from)
  out.force_encoding(code.encoding)
  raise ArgumentError, "a tick in the middle of a letter" unless out.valid_encoding?
  out
end

# __plant arms one body: "__btick; " before its first statement, or before
# the closing `}` or `end` of an empty one. An endless method (def f = x)
# has no statements to stand before, so its body is wrapped: (__btick; x).
def __plant(node, scope, src, at, ins, method)
  body = scope.children[2]
  if body.nil?
    e = at.(node.last_lineno, node.last_column)
    if src.byteslice(e - 1, 1) == "}"
      ins << [e - 1, "__btick; "]
    elsif e >= 3 && src.byteslice(e - 3, 3) == "end"
      ins << [e - 3, "__btick; "]
    else
      raise ArgumentError, "no end to arm"
    end
    return
  end
  b = at.(body.first_lineno, body.first_column)
  before = method ? src.byteslice([b - 64, 0].max, [b, 64].min).rstrip : ""
  if before.end_with?("=") && !before.end_with?("==")
    ins << [b, "(__btick; "]
    ins << [at.(body.last_lineno, body.last_column), ")"]
  else
    ins << [b, "__btick; "]
  end
end

# __trace? says whether code evaluates strings of code: those are not armed,
# so its run is traced.
def __trace?(code) = code.match?(/\b(?:eval|instance_eval|class_eval|module_eval)\b/)

# __eval_armed evaluates armed code, or, with armed nil, plain code under
# the line trace. If Ruby will not take the armed code (a fault in __arm),
# it evaluates the plain code under the trace instead, and the rest of the
# run is traced too: nothing of it has run, since Ruby compiles all of the
# code before it runs any. Only that SyntaxError does this: one from
# compiling this very code (its path), raised where none of it is running.
# Code that runs and compiles other code (run_code) and fails is an error
# in the code, and is reported as one.
def __eval_armed(armed, plain, path, line, run_id, where = TOPLEVEL_BINDING)
  return __traced { where.eval(plain, path, line) } unless armed
  begin
    where.eval(armed, path, line)
  rescue SyntaxError => e
    raise unless e.path == path && (e.backtrace_locations || []).none? { |l| l.path == path }
    $__traced_runs[run_id.to_i] = true if run_id
    __traced { where.eval(__arm_spins(plain), path, line) }
  end
end

# __traced runs the block under the line trace, while a fiber runs (it is
# the guard's), unless the trace is on already: a traced run's resume has
# it on, and turning it off here would leave the rest of that resume
# unguarded.
def __traced
  return yield if !$__guard_on || $__guard.enabled?
  $__guard.enable
  begin
    yield
  ensure
    $__guard.disable
  end
end

# SPRng is Sonic Pi's random stream (SonicPi::Core::SPRand): every random
# number is read from a fixed table of 441000 values, at seed + index, so the
# same code makes the same choices each time. The tables are this module's own
# (chance/), or those of a person's own Sonic Pi (__take_tables, answer.rb): then
# the choices are Sonic Pi's. Each thread has its own;
# nidx counts the threads it has started, which seeds them.
$__rstreams = {}
class SPRng
  attr_accessor :seed, :idx, :nidx, :src
  def initialize(seed = 0, idx = 0, nidx = 0, src = :white)
    @seed, @idx, @nidx, @src = seed, idx, nidx, src
  end

  def peek(max = 1, i = @idx, s = @seed)
    d = $__rstreams[@src] || $__rstreams[:white]
    return Random.rand * max unless d
    j = (((s + i) + 1) % 441000).to_i # scsynth swallows the first value
    v = d.getbyte(2 * j) | (d.getbyte(2 * j + 1) << 8)
    v -= 65536 if v >= 32768
    (v / 32768.0) * max
  end

  def rand!(max = 1)
    __say_tables unless $__tables_said
    i = @idx
    @idx += 1
    peek(max, i)
  end

  def rand_i!(max) = rand!(max).to_i

  # child is the stream of a thread this one starts (in_thread, live_loop)
  def child(seed = nil)
    unless seed
      seed = peek(441000, @nidx)
      @nidx += 1
    end
    SPRng.new(seed + @seed, 0, @nidx, @src)
  end

  # shuffle as Sonic Pi does it: swaps read from a stream seeded from this one
  def shuffle(a)
    a = a.dup
    os, oi = @seed, @idx
    @seed, @idx = rand_i!(441000), 0
    n = a.size
    n.times do
      x, y = rand!(n).to_i, rand!(n).to_i
      a[x], a[y] = a[y], a[x]
    end
    @seed, @idx = os, oi + 1
    a
  end
end

# The tempo of a set that gives none, as in Sonic Pi from 5.1 on. Before, it was 60.
BPM = 120.0

# bpm is the tempo as it is heard: what was set (base), times density. That is the one that sleeps,
# and every time of a sound, go by.
# link is whether the thread keeps to the grid (use_bpm :link), and unset that no tempo has been given:
# then Sonic Pi has it on a clock of 120 that goes on from the start, and beat is that clock's.
def __default_ctx
  { bpm: BPM, base: BPM, unset: true, synth: :beep, sdef: {}, smpdef: {}, transpose: 0, octave: 0,
    rng: SPRng.new, ticks: {}, density: 1.0 }
end

$__main_ctx = __default_ctx

def __ctx
  $__cur ? $__cur.ctx : $__main_ctx
end

def __inherit(c, rng)
  { bpm: c[:bpm], base: c[:base], unset: c[:unset], link: c[:link], lpos: c[:lpos], synth: c[:synth], sfz: c[:sfz], plugin: c[:plugin], sends: c[:sends], bus: c[:bus], sdef: c[:sdef].dup, smpdef: c[:smpdef].dup,
    transpose: c[:transpose], octave: c[:octave], rng: rng || SPRng.new, ticks: {}, density: c[:density],
    last: c[:last], cents: c[:cents], tuning: c[:tuning], seconds: c[:seconds], checks: c[:checks], osc: c[:osc], middef: c[:middef] }
end

def __buffer_line(locs)
  l = (locs || []).find { |x| x.path == "buffer" }
  l ? l.lineno : 0
end

def __report(e, th)
  line = __buffer_line(e.backtrace_locations)
  if line.zero? && th.block && (loc = th.block.source_location) && loc[0] == "buffer"
    line = loc[1]
  end
  msg = e.message.to_s.lines.first.to_s.strip
  msg = "#{e.class}: #{msg}" unless e.instance_of?(RuntimeError)
  if e.is_a?(NoMemoryError)
    # susynth gives Ruby a fixed amount of memory
    msg = "Ruby's memory is full: this keeps more than it can hold (#{msg})"
  end
  where = th.kind == :loop ? "live_loop :#{th.name}: " : ""
  __wrong(line, th, where + msg)
end

def __branch(parent) = parent.path + [(parent.starts += 1) - 1]

def __spawn(kind, name, parent, at, ctx: nil, &body)
  __room_for_a_thread if kind != :run
  th = SusynthThread.new
  th.name, th.kind, th.alive = name, kind, true
  th.time = parent ? at : __clock_from(at)
  th.told, th.starts, th.path = 0, 0, parent ? __branch(parent) : [$__taken_runs || 0]
  th.start, th.beat = parent ? [parent.start, parent.beat] : [at, 0.0]
  th.seq = ($__seq += 1)
  th.deck = parent ? parent.deck : $__deck
  th.run_id = parent&.run_id
  th.mute_until = parent&.mute_until
  th.iteration = 0
  th.still, th.still_at, th.doer = 0, at, SusynthDoer.new(th)
  $__work += NOTE_WORK if parent
  th.part = __part_of(name, kind, parent)
  th.by = parent if parent && parent.part == th.part
  # a run starts at seed 0, as each run does in Sonic Pi; threads seed theirs
  # from their parent's stream
  pc = parent ? parent.ctx : $__main_ctx
  th.ctx = ctx || __inherit(pc, kind == :run ? SPRng.new : pc[:rng].child)
  __on_the_clock(th) unless parent # a run of a set that plays begins later than at 0
  th.ctx[:bus] = th.fx = __fx_hold(th.ctx[:bus])
  th.began = th.ctx.merge(rng: th.ctx[:rng].dup)
  th.fiber = Fiber.new do
    begin
      body.call(th)
    rescue SusynthStop
    rescue SusynthNoSleep
      line = $__nosleep_line.to_i
      $__nosleep_hit = false
      where = th.kind == :loop ? "live_loop :#{th.name}: " : ""
      __wrong(line, th, where + "did not sleep: add a sleep inside the loop")
      __loop_fallback(th) if th.kind == :loop
    rescue Exception => e
      __report(e, th)
    end
    :done
  end
  $__run << th
  th
end

def __finish(th)
  return unless th.alive
  __ended(th)
  th.alive = false
  $__run.delete(th)
  $__waiting.each_value { |list| list.delete(th) }
  key = [th.deck, th.name]
  $__loops.delete(key) if th.kind == :loop && $__loops[key].equal?(th)
  __end_fiber(th)
  fx, th.fx = th.fx, nil
  __fx_drop(fx)
end

# __end_fiber ends a finished thread's fiber where it stopped (at a sleep or
# a sync), so its stack is given back. Left suspended, a fiber keeps its
# stack, and Ruby (in WebAssembly) reads every live stack for what it still
# holds, so a stack left behind can keep older loops alive in a chain: each
# run of the code left more of them, Ruby's memory grew without end, and
# susynth-sonicpi's collector took longer and longer, until notes came late.
def __end_fiber(th)
  f = th.fiber
  return unless f&.alive? && !f.equal?(Fiber.current)
  cur = $__cur
  $__cur = nil # nothing it does while it unwinds is played
  begin
    f.raise($__stop_exc)
  rescue FiberError, SusynthStop
    # a fiber that never started has no stack to give back
  ensure
    $__cur = cur
  end
end

def __nosleep_finish(th)
  return unless th && th.alive
  line = 0
  if th.block && (loc = th.block.source_location) && loc[0] == "buffer"
    line = loc[1]
  end
  where = th.kind == :loop ? "live_loop :#{th.name}: " : ""
  __wrong(line, th, where + "did not sleep: add a sleep inside the loop")
  __loop_fallback(th) if th.kind == :loop
  __finish(th)
end

def __step(th)
  # an old version of a loop stops where its new version takes over
  if th.retire_at && th.time >= th.retire_at - 1e-9
    __finish(th)
    return
  end
  $__cur = th
  $__nosleep_hit = false
  $__nosleep_n = 0
  traced = $__traced_runs.key?(th.run_id.to_i)
  $__guard_on = true
  $__guard.enable if traced
  begin
    r = th.fiber.resume
  ensure
    $__guard.disable if traced
    $__guard_on = false
    $__cur = nil
  end
  case r
  when :sleep
  when Array # [:sync, name]
    $__run.delete(th)
    $__waiting[r[1]] << th
  else
    __finish(th)
  end
end

def __kill_named(name)
  name = name.to_s.sub(/\A:/, "")
  list = ($__run + $__waiting.values.flatten).uniq.select { |th| th.alive && __tname(th) == name }
  if list.empty?
    __said(":#{name} is not running")
    return
  end
  list.each { |th| __finish(th) }
end

def __stop_all
  $__main_ctx = __default_ctx
  ($__run + $__waiting.values.flatten).uniq.each { |th| __finish(th) }
  $__run.clear
  $__waiting.clear
  $__loops.clear
  $__told_of.clear
  $__live_audio.clear
  $__buses.clear
  # the next run is sent the grid again; an old point left here would time
  # that run's first beats on a tempo that is no longer playing
  $__grid.clear
end

def __threads = ($__run + $__waiting.values.flatten).uniq.select(&:alive)

# Settings made at the top level of a run (use_bpm, use_synth…) also become the
# defaults for later runs, so ^E on a single loop keeps the file's tempo even
# though the use_bpm line wasn't part of that block. A full run resets them.
def __top_set(key, val)
  __ctx[key] = val
  $__main_ctx[key] = val if $__cur && $__cur.kind == :run
  nil
end

def __need_thread(what)
  raise "#{what} only works inside running code" unless $__cur
  $__cur
end

# ---- timing -------------------------------------------------------------------

def sleep(beats)
  th = __need_thread("sleep")
  b = beats.is_a?(Numeric) ? beats.to_f : beats.to_s.to_f
  raise ArgumentError, "sleep needs a number of beats" if b.nan? || b.infinite?
  if th.ctx[:link] && b.positive?
    # in step with the shared grid: so many of its beats on from here
    __grid_move(th, __grid_pos(th) + b / th.ctx[:density])
  else
    __later(th, b)
  end
  th.deltas = nil unless b.zero?
  th.synced = nil
  # Sonic Pi lets time go backwards (a negative sleep) and a sleep inside
  # time_warp only moves that block's time: neither hands control back.
  return nil if b.negative? || th.ctx[:warp]
  th.slept = true
  Fiber.yield(:sleep)
  nil
end

# The time of a thread is as Sonic Pi has it, to the last bit: each sleep is added to the time of day in seconds, which a number of
# this kind holds in steps of a quarter of a millionth. So four quarters of a beat end now a step before one whole, now one after it, by
# the tempo, and whether a sync hears a cue of that very moment, or waits for the next, goes by it. The time of day is
# always this one here, so that a set plays the same each time.
CLOCK = 1_800_000_000.0
CLOCK_STEP = 2.0**-22
def __clock(t) = (CLOCK + t) - CLOCK
def __clock_from(t) = (c = __clock(t)) < t ? c + CLOCK_STEP : c # the first there is, from then on

# __later moves a thread so many beats on. At the tempo a set has where it says none the time is worked out from the beat, as Sonic Pi
# has it from its clock, in millionths.
def __later(th, b)
  c = th.ctx
  th.beat += b / c[:density]
  th.time = c[:unset] ? __clock((th.beat * 60.0 / c[:base]).round(6)) : (CLOCK + th.time + b * (60.0 / c[:bpm])) - CLOCK
end

def wait(beats) = beats.is_a?(Symbol) ? sync(beats) : sleep(beats)


# What a set is told of, by cue, set, a loop's round or from outside, is kept by its path (/cue/go),
# in the order Sonic Pi has for what is told at one time: by the time; then a loop's round before
# all else; then by the thread, one before those it starts, and those in the order they are started;
# then as the thread told it. at is that place, and bpm the tempo of the thread, or :link for what
# comes from outside, which has the set's own.
SusynthTold = Struct.new(:at, :time, :val, :beat, :bpm)
ROUND = -100
OUTSIDE = [-1].freeze

# __place is where a thread is in that order
def __place(th, prio = 0) = [(th.time * 1e9).round, prio, th.path, th.told]

$__told_of = {} # by path, the first first

def __put_event(path, e)
  list = ($__told_of[path] ||= [])
  i = list.size
  i -= 1 while i.positive? && (list[i - 1].at <=> e.at).positive?
  return list[i - 1] = e if i.positive? && list[i - 1].at == e.at # a loop's new version tells it again
  list.insert(i, e)
  list.shift while list.size > 256 || (list.size > 1 && list.first.time < e.time - 120)
end

# __paths is what a name stands for: a text for its path, with patterns as in OSC, and a symbol for any
# of three.
$__path_of = {}
def __paths(name)
  $__path_of.clear if $__path_of.size > 1000
  $__path_of[name] ||= if name.is_a?(Symbol) then %w[cue set live_loop].map { |k| "/#{k}/#{__segment(name)}" }.freeze
                       else __pattern(name.to_s.start_with?("/") ? name.to_s : "/cue/#{name}")
                       end
end

def __segment(name) = name.to_s.gsub(/[\s#*,?\/\[\]{}]/, "_")

def __pattern(path)
  return [path].freeze unless path.match?(/[*?\[{]/)
  Regexp.new("\\A" + path.gsub(/\/\*\*(?=\/|\z)|\*|\?|\[!?[^\]\/]*\]|\{[^}\/]*\}|[^*?\[{\/]+|./m) do |x|
    case x
    when "/**" then "(?:/.*)?"
    when "*" then "[^/]*"
    when "?" then "."
    when /\A\[!?(.+)\]\z/ then "[#{"^" if x[1] == "!"}#{Regexp.escape($1).gsub("\\-", "-")}]"
    when /\A\{(.*)\}\z/ then "(?:#{$1.split(",").map { |y| Regexp.escape(y.strip) }.join("|")})"
    else Regexp.escape(x)
    end
  end + "\\z")
end

def __lists(paths) = paths.is_a?(Regexp) ? $__told_of.filter_map { |k, v| v if paths.match?(k) } : paths.filter_map { |k| $__told_of[k] }

# sync waits for the first that comes after where the thread is, or after what it waited for last, where it
# has not slept since.
def sync(*names, bpm_sync: false, **_opts)
  th = __need_thread("sync")
  raise "sync cannot wait within a time_warp" if th.ctx[:warp]
  __warn_once("sync nil", "sync has no name to wait for: it waits for ever, as in Sonic Pi") if names.first.nil?
  th.slept = true
  th.deltas = nil
  from = th.synced || __place(th)
  paths = names.first.nil? ? [].freeze : __paths(names.first)
  e = __lists(paths).filter_map { |l| (i = l.bsearch_index { |x| (x.at <=> from).positive? }) && l[i] }.min_by(&:at)
  if e then __woken(th, e)
  else
    th.wait_from = from
    Fiber.yield([:sync, paths])
  end
  e = th.synced_to
  __bpm_of_cue(th.ctx, e.bpm) if bpm_sync
  e.val
end

def sync_bpm(*names, **o) = sync(*names, **o, bpm_sync: true)

def __woken(th, e)
  th.time, th.beat, th.synced, th.synced_to = e.time, e.beat, e.at, e
  __on_the_clock(th)
end

def __bpm_of_cue(c, bpm)
  c[:unset] = false unless bpm == :link
  __bpm(c, bpm == :link ? __grid_bpm($__cur.time) : bpm, link: bpm == :link)
end

def __cue(path, val, prio)
  th = $__cur
  return if __silent?(th)
  __tell_event(path, SusynthTold.new(__place(th, prio), th.time, val, th.beat, th.ctx[:link] ? :link : th.ctx[:bpm]))
end

# __tell_event keeps what is told, and wakes what waits for it.
def __tell_event(path, e)
  __put_event(path, e)
  $__waiting.keys.each do |paths|
    next unless paths.is_a?(Regexp) ? paths.match?(path) : paths.include?(path)
    woken, keep = $__waiting[paths].partition { |w| w.alive && (e.at <=> w.wait_from).positive? }
    woken.each do |w|
      __woken(w, e)
      $__run << w
    end
    keep.empty? ? $__waiting.delete(paths) : ($__waiting[paths] = keep)
  end
  nil
end

def __cue_path(name, kind)
  return "/#{kind}/#{__segment(name)}" unless name.is_a?(String)
  (name.start_with?("/") ? name : "/cue/#{name}").gsub(/[\s#*,?\[\]{}]/, "_")
end

def cue(name, *args, **kw)
  th = __need_thread("cue")
  __cue(__cue_path(name, "cue"), kw.empty? ? args.freeze : (args.empty? ? kw : args + [kw]).freeze, 0)
  th.told += 1
  nil
end

# stop ends this thread; stop :name ends the loop or thread called name.
def stop(name = nil)
  raise SusynthStop if name.nil?
  __kill_named(name)
  nil
end

def live_loop(name = nil, **opts, &blk)
  unless name.is_a?(Symbol) || name.is_a?(String)
    raise ArgumentError, "live_loop needs a name, like: live_loop :drums do"
  end
  raise ArgumentError, "live_loop :#{name} needs a do ... end block" unless blk
  raise ArgumentError, "live_loop :#{name}: its block takes one value at the most" if blk.arity > 1
  name = name.to_sym
  return nil if $__stopped[name.to_s]
  $__section_loops << name if $__section_loops
  parent = __need_thread("live_loop")
  cur = $__loops[[parent.deck, name]]
  parent.starts += 1 if cur&.alive
  # Sonic Pi starts every live_loop with in_thread, which seeds the thread
  # from the parent's stream even when the loop is already running
  rng = parent.ctx[:rng].child
  rng.seed, rng.idx, rng.nidx = opts[:seed], 0, 0 if opts[:seed]
  if cur && cur.alive
    unless $__section_loops && cur.pass_start
      # As in Sonic Pi: the round that has begun is played to its end, and the next has the new code. The loop is the
      # one it was: its ticks, its chances, its synth and the effects it began in.
      cur.old = nil
      cur.quiet_round = !opts.fetch(:auto_cue, true)
      cur.next_block, cur.next_ctx, cur.next_run = blk, parent.ctx.dup, parent.run_id
      return nil
    end
    # A section of a song begins at its time, whatever round the loop is in.
    # The new version starts where the old one's pass started and is heard
    # from now.
    cur.retire_at = parent.time
    $__retiring << cur
    __loop_version(name, blk, parent.ctx.dup, parent, cur.pass_start, prev: cur, mute_until: parent.time)
    return nil
  end
  __loop_version(name, blk, parent.ctx.dup, parent, parent.time, opts: opts, rng: rng).quiet_round = !opts.fetch(:auto_cue, true)
  nil
end

# __loop_version starts a thread for a live_loop. With prev it continues
# prev's pass: the same ticks, random numbers and pass number.
def __loop_version(name, blk, pctx, parent, at, opts: {}, prev: nil, mute_until: nil, rng: nil)
  th = __loop_thread(name, parent, at, __inherit(pctx, rng), opts)
  th.block, th.block_ctx, th.last_ctx, th.mute_until, th.prev = blk, pctx, pctx, mute_until, prev
  if prev
    th.ctx[:ticks] = prev.pass_ticks.dup if prev.pass_ticks
    th.ctx[:rng] = prev.pass_rng.dup if prev.pass_rng
    th.iteration = prev.pass_iter || 0
    th.path, th.told = prev.path, prev.pass_told || prev.told
    th.start, th.beat, th.gave = prev.start, prev.pass_beat || prev.beat, prev.pass_gave
    # what prev was playing until now is what to go back to if this fails
    th.good_block, th.good_ctx, th.good_run, th.good_len = prev.block, prev.block_ctx, prev.run_id, prev.good_len
  end
  $__loops[[th.deck, name]] = th
  th
end

# __loop_thread starts the thread a live_loop runs on. The block is made
# here, not where the thread is set up, so it holds only what it uses: a
# block made in __loop_version would hold that method's prev, the version
# it took over from, and so every earlier version of the loop in a chain,
# each with its fiber and stack, for as long as the loop played.
def __loop_thread(name, parent, at, ctx, opts)
  __spawn(:loop, name, parent, at, ctx: ctx) { |me| __loop_body(me, opts) }
end

# sync_bpm: takes the place of sync:, as in Sonic Pi
def __first_sync(sync, bpm)
  if bpm then sync_bpm(bpm)
  elsif sync then sync(sync)
  end
end

# A pass is given what the one before gave, and the first init:, or 0.
def __loop_body(me, opts)
  me.gave = opts.fetch(:init, 0) if me.gave.nil?
  sleep(opts[:delay]) if opts[:delay] # first, and then what it waits for, as in Sonic Pi
  __first_sync(opts[:sync], opts[:sync_bpm])
  loop do
    if me.next_block
      me.good_ctx = __inherit(me.ctx, nil) # what the one that worked had, if this one fails
      __loop_changed(me)
      me.block, me.run_id = me.next_block, me.next_run
      me.next_block = me.next_ctx = nil
    end
    me.pass_start, me.pass_beat = me.time, me.beat
    me.pass_ticks = me.ctx[:ticks].dup
    me.pass_rng = me.ctx[:rng].dup
    me.pass_iter, me.pass_gave = me.iteration, me.gave
    me.pass_told = me.told
    unless me.quiet_round
      __cue("/live_loop/#{__segment(me.name)}", [].freeze, ROUND)
      me.told += 1
    end
    me.slept = me.sounded = false
    begin
      me.gave = me.block.call(me.gave)
      raise "did not sleep: add a sleep inside the loop" unless me.slept
    rescue SusynthStop, SusynthNoSleep
      raise
    rescue Exception => e
      __report(e, me)
      __loop_fallback(me)
      return
    end
    me.iteration += 1
    me.good_block, me.good_run, me.good_len = me.block, me.run_id, [me.time - me.pass_start, me.beat - me.pass_beat]
    # a pass has worked, so the version this one took over from is never
    # gone back to (__loop_fallback): let it go
    me.prev = nil
  end
end

# __loop_changed is what a set that is run again sets for a loop that plays on, above it and round it. The tempo is taken: susynth counts
# its bars by it. The rest is not, as in Sonic Pi, and that is said.
BEGAN_WITH = { synth: "synth", sdef: "synth defaults", smpdef: "sample defaults", transpose: "transpose", octave: "octave", cents: "tuning", tuning: "tuning" }.freeze
def __loop_changed(me)
  began, was, now = me.block_ctx, me.last_ctx, me.next_ctx
  me.last_ctx = now
  if was[:base] != now[:base] || was[:link] != now[:link]
    __bpm(me.ctx, now[:base], link: now[:link])
    me.ctx[:unset] = now[:unset]
    __on_the_clock(me)
  end
  other = BEGAN_WITH.filter_map { |k, v| v if now[k] != was[k] && now[k] != began[k] }.uniq
  round = __fx_round(now[:bus])
  other << "effects" if round != __fx_round(was[:bus]) && round != __fx_round(began[:bus])
  return if other.empty?
  __undone("began #{me.name}", ":#{me.name} plays on with the #{other.join(" and the ")} it began with, as in Sonic Pi: to hear the new, stop the loop or play from the start")
end

# __fx_round is what the effects round a thing are, as the set has them.
def __fx_round(fx) = fx ? __fx_round(fx.into) + [[fx.name, fx.set]] : []

# __loop_fallback keeps a loop playing when a new version of it fails: the old
# version carries on if it has not handed over yet, otherwise the last version
# that worked is back where its next round would begin; or at once, for this very round,
# where nothing of it had sounded or slept. A version that has worked
# before and now fails stops, as it always did: starting it again would fail again.
def __loop_fallback(me)
  key = [me.deck, me.name]
  return unless $__loops[key].equal?(me)
  pv = me.prev
  if __silent?(me) && pv&.alive
    pv.retire_at = nil
    $__loops[key] = pv
    __said(":#{me.name} kept the old version")
    return
  end
  gb = me.good_block
  return if gb.nil? || gb.equal?(me.block) || me.pass_start.nil?
  at, beat = me.pass_start, me.pass_beat
  if !me.sounded && !me.slept
    fb = __loop_again(me, gb, me.good_run, at, beat, me.good_ctx, me.pass_ticks, me.pass_rng)
    fb.told, fb.gave = me.pass_told, me.pass_gave
    return __said(":#{me.name} went back to the version that worked")
  end
  if me.good_len && me.good_len[0] > 1e-6
    rounds = [((me.time - at) / me.good_len[0] - 1e-6).ceil, 1].max
    at, beat = at + rounds * me.good_len[0], beat + rounds * me.good_len[1]
  end
  at, beat = me.time, me.beat if at < me.time
  fb = __loop_again(me, gb, me.good_run, at, beat, me.good_ctx, me.ctx[:ticks], me.ctx[:rng])
  fb.gave = me.pass_gave
  __said(":#{me.name} went back to the version that worked")
end

# __loop_again has a thread of its own go on with a loop from a time, with a code of its.
def __loop_again(me, block, run_id, at, beat, ctx, ticks, rng)
  th = __loop_thread(me.name, me, at, __inherit(ctx, rng.dup), {})
  th.ctx[:ticks] = ticks.dup
  th.block, th.run_id, th.block_ctx, th.last_ctx = block, run_id, me.block_ctx, me.last_ctx
  th.path, th.told, th.start, th.beat, th.gave, th.iteration = me.path, me.told, me.start, beat, me.gave, me.iteration
  th.quiet_round, th.old = me.quiet_round, nil
  $__loops[[me.deck, me.name]] = th
end

# __loops_freed has a loop that waits for a round of one that is gone take its new code now: nothing would wake it.
def __loops_freed(gone)
  $__loops.values.each do |me|
    next unless me.next_block && $__waiting.any? { |paths, l| l.include?(me) && paths.is_a?(Array) && gone.any? { |g| paths.include?("/live_loop/#{__segment(g)}") } }
    th = __loop_again(me, me.block, me.run_id, [me.time, $__now].max, me.beat + ($__now - me.time) * me.ctx[:bpm] / 60.0 / me.ctx[:density], me.ctx, me.ctx[:ticks], me.ctx[:rng])
    th.next_block, th.next_ctx, th.next_run = me.next_block, me.next_ctx, me.next_run
    __finish(me)
  end
end

# ---- arrangement ------------------------------------------------------------
# A song is sections played one after another, each so many bars long (four
# beats a bar). A section's block starts its live_loops; when the next
# section starts, the loops it does not start again are stopped, and the
# last section's loops stop when it ends (or the song goes round again with
# repeat: true). Each section cues its name, so other code can sync on it.
# This is susynth's own; Sonic Pi has no arrangement.
#
#   song do
#     section :intro, bars: 4 do
#       live_loop(:drums) { sample :bd_haus; sleep 1 }
#     end
#     section :verse, bars: 8 do
#       live_loop(:drums) { sample :bd_haus; sleep 1 }
#       live_loop(:bass) { play :e2; sleep 0.5 }
#     end
#   end
$__section_loops = nil
$__sections = nil

def section(name, bars: 4, &blk)
  raise ArgumentError, "section goes inside song do ... end" unless $__sections
  raise ArgumentError, "section :#{name} needs a do ... end block" unless blk
  raise ArgumentError, "section :#{name} needs bars: of at least 1" unless bars.to_f >= 1
  $__sections << [name.to_s.sub(/\A:/, "").to_sym, bars.to_f, blk]
  nil
end

# The song that is playing, for goto_section and the footer: its sections'
# names, the one playing, and a jump that has been asked for.
$__song = nil

# goto_section :chorus has the song that is playing go to that section when
# the one playing now ends, instead of the next in order. at: :bar goes at
# the next bar line; hold: true stays in the section, going round it, until
# another goto_section. :next, :previous and :again mean what they say
# (unless a section has that name). From the keys: Alt+j and Alt+J go to
# the next and previous section, Alt+g asks for a name, Alt+h holds.
def goto_section(name, at: :end, hold: false)
  s = $__song
  unless s && s[:thread].alive
    __warn_once("goto", "goto_section needs a song playing (song do ... end)")
    return nil
  end
  raise ArgumentError, "goto_section's at: is :end (when this section ends) or :bar (the next bar line), not #{at.inspect}" unless %i[end bar].include?(at.to_s.to_sym)
  n = name.to_s.sub(/\A:/, "").to_sym
  cur = s[:names].index(s[:current]) || 0
  i = s[:names].index(n)
  i ||= case n
        when :next then (cur + 1) % s[:names].size
        when :previous, :prev then (cur - 1) % s[:names].size
        when :again then cur
        end
  raise ArgumentError, "the song has no section :#{n}; it has #{s[:names].map(&:inspect).join(', ')}" unless i
  s[:goto] = { index: i, at: at.to_s.to_sym, hold: hold ? true : false }
  nil
end

def song(name: :song, repeat: false, &blk)
  raise ArgumentError, "song needs a do ... end block with sections in it" unless blk
  outer = $__sections
  $__sections = []
  begin
    blk.call
    parts = $__sections
  ensure
    $__sections = outer
  end
  raise ArgumentError, "a song needs at least one section" if parts.empty?
  in_thread(name: name) do
    me = __need_thread("song")
    st = $__song = { names: parts.map(&:first), thread: me, hold: false, goto: nil }
    playing = []
    i = 0
    loop do
      sname, bars, sblk = parts[i]
      $__section_loops = []
      begin
        sblk.call
        started = $__section_loops
      ensure
        $__section_loops = nil
      end
      (playing - started).each { |l| __kill_named(l) }
      playing = started
      cue sname
      st[:current], st[:bars] = sname, bars
      __said("section :#{sname} (#{bars.to_i == bars ? bars.to_i : bars} bars)")
      # a bar at a time, so a jump asked for at: :bar is taken at the next one
      done = 0.0
      while done < bars
        step = [1.0, bars - done].min
        sleep step * 4
        done += step
        break if st[:goto] && st[:goto][:at] == :bar
      end
      g, st[:goto] = st[:goto], nil
      if g
        i = g[:index]
        st[:hold] = g[:hold]
      elsif !st[:hold]
        i += 1
        if i >= parts.size
          break unless repeat
          i = 0
        end
      end
    end
    playing.each { |l| __kill_named(l) }
    if $__song.equal?(st)
      $__song = nil
    end
  end
  nil
end

def in_thread(name: nil, delay: 0, sync: nil, sync_bpm: nil, seed: nil, **_opts, &blk)
  parent = __need_thread("in_thread")
  n = name ? name.to_sym : :thread
  rng = parent.ctx[:rng].child(seed) # before the name check, as in Sonic Pi
  return nil if name && $__stopped[n.to_s]
  if name && (cur = __threads.find { |t| t.given_name == n })
    # one of this name is playing, and plays on, as in Sonic Pi
    parent.starts += 1
    cur.old = nil
    return nil
  end
  th = __spawn(:thread, n, parent, parent.time, ctx: __inherit(parent.ctx, rng)) do
    sleep(delay) if delay.to_f > 0
    __first_sync(sync, sync_bpm)
    blk.call
  end
  th.block = blk # where it is in the set, for what is said of it
  th.given_name = n if name
  nil
end

def at(times = [0], values = nil, &blk)
  raise ArgumentError, "at needs a do ... end block" unless blk
  times = times.is_a?(Numeric) ? [times] : times.to_a
  vals = (values || times).to_a # with no values, the times
  times.each_with_index do |t, i|
    in_thread do
      sleep(t)
      case blk.arity
      when 0 then blk.call
      when 1 then blk.call(vals[i % vals.size])
      when 2 then blk.call(t, values ? vals[i % vals.size] : i)
      when 3 then blk.call(t, vals[i % vals.size], i)
      else raise ArgumentError, "the block of at takes up to three things: the time, the value and the count"
      end
    end
  end
  nil
end

def density(d, &blk)
  raise ArgumentError, "density needs a do ... end block" unless blk
  raise ArgumentError, "density must be above 0" unless d.is_a?(Numeric) && d.positive?
  reps = d < 1 ? 1 : d.to_i
  __denser(d) { reps.times { |i| blk.arity.zero? ? blk.call : blk.call(i) } }
  nil
end

# __denser runs its block at so many times the tempo, whatever tempo is set in it.
def __denser(d)
  c = __ctx
  old = c[:density]
  __density(c, old * d.to_f)
  yield
ensure
  __density(c, old)
end

def __density(c, d)
  c[:density] = d
  __bpm(c, c[:base])
end

def __bpm(c, base, link: c[:link])
  c[:base], c[:bpm], c[:link] = base, base * c[:density], link
end

def __on_the_clock(th) = (th.beat = th.time * th.ctx[:base] / 60 if th.ctx[:unset])

# The grid is susynth-sonicpi's beat grid as Go keeps it: which beat falls at which
# moment, and the tempo from there. When susynth-sonicpi follows a Link session the
# grid is the session's, so code that keeps to it (use_bpm :link) plays in
# time with every other program in the session, tempo changes and all. Go
# sends a new piece of grid whenever it changes ("grid" below): each piece
# is [from this time, this beat falls then, tempo].
$__grid = []

def __grid_put(t0, b0, bpm)
  $__grid.reject! { |g| g[0] >= t0 }
  $__grid << [t0, b0, bpm]
  $__grid.shift while $__grid.size > 32
end

def __grid_at(t)
  seg = $__grid.first
  $__grid.each do |g|
    break if g[0] > t
    seg = g
  end
  seg || [0.0, 0.0, $__main_ctx[:base]]
end

def __grid_beat(t)
  g = __grid_at(t)
  g[1] + (t - g[0]) * g[2] / 60.0
end

def __grid_bpm(t) = __grid_at(t)[2]

# The time the grid reaches beat b, for a thread now at time from: through
# every piece of grid between here and there.
def __grid_time(b, from)
  segs = $__grid.empty? ? [__grid_at(from)] : $__grid
  idx = 0
  segs.each_with_index { |g, k| idx = k if g[0] <= from }
  t = from
  loop do
    g = segs[idx]
    t = g[0] + (b - g[1]) * 60.0 / g[2]
    nxt = segs[idx + 1]
    break unless nxt && t > nxt[0]
    idx += 1
  end
  [t, from].max
end

# A thread that keeps to the grid counts in beats, not seconds: it knows the
# beat it is on, and each sleep takes it to a later beat, wherever the grid
# then puts that beat. So when the tempo changes while it sleeps, or the
# session's beat is moved, its next note is back on the beat.
def __grid_pos(th)
  pos = th.ctx[:lpos]
  pos && (pos[0] - th.time).abs < 1e-9 ? pos[1] : __grid_beat(th.time)
end

def __grid_move(th, beat)
  th.time = __grid_time(beat, th.time)
  th.ctx[:lpos] = [th.time, beat]
  __bpm(th.ctx, __grid_bpm(th.time))
  th.beat = beat
end

def __link_on(c)
  __warn_once("nolink", "Link is off in Settings, so use_bpm :link keeps to susynth's own tempo") unless __cap?(:link)
  __bpm(c, __grid_bpm($__cur ? $__cur.time : 0.0), link: true)
  c[:unset] = false
  $__cur.beat = __grid_beat($__cur.time) if $__cur
end

# link waits for the session's next bar line (quantum beats long), as in
# Sonic Pi, and keeps this thread to the session's tempo from then on.
def link(quantum = 4, phase = 0, **_o)
  th = __need_thread("link")
  __link_on(th.ctx)
  q = quantum.to_f
  q = 4.0 unless q.positive?
  b = __grid_pos(th)
  __grid_move(th, ((b - phase.to_f) / q - 1e-9).ceil * q + phase.to_f)
  return nil if th.ctx[:warp]
  th.slept = true
  Fiber.yield(:sleep)
  nil
end

def link_sync(quantum = 4, phase = 0, **o) = link(quantum, phase, **o)

# set_link_bpm! changes the tempo for everyone in the Link session (or, with
# Link off, susynth's own tempo), from the time the code has reached.
def set_link_bpm!(bpm)
  raise ArgumentError, "set_link_bpm! needs a tempo, like set_link_bpm! 120" unless bpm.is_a?(Numeric) && bpm.positive?
  __undone("set_link_bpm!", "set_link_bpm! does nothing in susynth")
  nil
end

MIDI_CLOCK = "the tempo of a MIDI clock (use_bpm :midi) is not followed here: the set's own goes on"
def use_bpm(b, *_port, **_o, &blk)
  raise ArgumentError, "use_bpm does not take a block, use with_bpm" if blk
  if b.to_s == "link"
    c = __ctx
    __link_on(c)
    if $__cur && $__cur.kind == :run
      $__main_ctx[:link] = true
    end
    return nil
  end
  return __warn_once("bpm midi", MIDI_CLOCK) if b == :midi || b.is_a?(Array)
  unless b.is_a?(Numeric) && b.positive?
    # a tempo read with get before anything set it
    __warn_once("bpm#{b.inspect}", "use_bpm #{b.inspect} isn't a tempo here; keeping #{__ctx[:bpm].round(2)} bpm")
    return nil
  end
  c = __ctx
  __bpm(c, b.to_f, link: false)
  c[:unset] = false
  if $__cur&.kind == :run
    __bpm($__main_ctx, b.to_f, link: false)
    __tempo(c[:bpm])
  end
  nil
end

def with_bpm(b, *_port, **_o, &blk)
  raise ArgumentError, "with_bpm needs a do ... end block" unless blk
  c = __ctx
  old, was, unset = c[:base], c[:link], c[:unset]
  if b.to_s == "link"
    __link_on(c)
  elsif b.is_a?(Numeric) && b.positive?
    __bpm(c, b.to_f, link: false)
    c[:unset] = false
  else
    use_bpm(b) # which says why not
  end
  blk.call
ensure
  if c
    __bpm(c, old, link: was)
    __on_the_clock($__cur) if $__cur && (c[:unset] = unset)
  end
end

def current_bpm = __ctx[:bpm]
def vt = $__cur ? $__cur.time - $__cur.start : 0.0
def beat = $__cur ? $__cur.beat : 0.0
def rt(t) = t.to_f * current_bpm / 60.0
def bt(t) = t.to_f * 60.0 / current_bpm

# ---- notes, chords, scales ------------------------------------------------------

NOTE_BASE = { "c" => 0, "d" => 2, "e" => 4, "f" => 5, "g" => 7, "a" => 9, "b" => 11 }.freeze

def note(n, octave: nil)
  case n
  when nil, :r, :rest, :R then nil
  when Numeric then n
  when Symbol, String
    s = n.to_s.downcase
    return nil if s == "r" || s == "rest"
    m = s.match(/\A([a-g])(s|b|#|f|n)?(-?\d+)?\z/)
    raise ArgumentError, "#{n.inspect} isn't a note (try :c4, :fs3, :eb2 or 60)" unless m
    v = NOTE_BASE[m[1]]
    v += 1 if m[2] == "s" || m[2] == "#"
    v -= 1 if m[2] == "b" || m[2] == "f"
    oct = octave || (m[3] ? m[3].to_i : 4)
    v + (oct + 1) * 12
  else
    raise ArgumentError, "#{n.inspect} isn't a note"
  end
end

def note_info(n) = note(n)
def midi_to_hz(n) = 440.0 * 2**((note(n) - 69) / 12.0)
def hz_to_midi(f) = 69 + 12 * Math.log2(f.to_f / 440.0)

# The two tables that follow, CHORDS and SCALES, are Sonic Pi's
# (app/server/ruby/lib/sonicpi/chord.rb and scale.rb, "Ported from Overtone"), and
# have its notice:
#
#   Copyright 2013, 2014, 2015, 2016 by Sam Aaron (http://sam.aaron.name).
#   All rights reserved.
#
#   Permission is granted for use, copying, modification, and
#   distribution of modified versions of this work as long as this
#   notice is included.

# Sonic Pi's chords, plus :power, :sus and :m7b9.
CHORDS = {
  "1" => [0], "5" => [0, 7], "+5" => [0, 4, 8], "m+5" => [0, 3, 8], "sus2" => [0, 2, 7],
  "sus4" => [0, 5, 7], "6" => [0, 4, 7, 9], "m6" => [0, 3, 7, 9], "7sus2" => [0, 2, 7, 10],
  "7sus4" => [0, 5, 7, 10], "7-5" => [0, 4, 6, 10], "halfdiminished" => [0, 3, 6, 10],
  "7+5" => [0, 4, 8, 10], "m7+5" => [0, 3, 8, 10], "9" => [0, 4, 7, 10, 14],
  "m9" => [0, 3, 7, 10, 14], "m7+9" => [0, 3, 7, 10, 14], "maj9" => [0, 4, 7, 11, 14],
  "9sus4" => [0, 5, 7, 10, 14], "9-5" => [0, 4, 6, 10, 14], "6*9" => [0, 4, 7, 9, 14],
  "m6*9" => [0, 3, 7, 9, 14], "7-9" => [0, 4, 7, 10, 13], "m7-9" => [0, 3, 7, 10, 13],
  "7-10" => [0, 4, 7, 10, 15], "7+9" => [0, 4, 7, 10, 15], "7-11" => [0, 4, 7, 10, 16],
  "7-13" => [0, 4, 7, 10, 20], "9+5" => [0, 4, 8, 10, 14], "m9+5" => [0, 3, 8, 10, 14],
  "7+5-9" => [0, 4, 8, 10, 13], "m7+5-9" => [0, 3, 8, 10, 13], "11" => [0, 4, 7, 10, 14, 17],
  "m11" => [0, 3, 7, 10, 14, 17], "maj11" => [0, 4, 7, 11, 14, 17], "11+" => [0, 4, 7, 10, 14, 18],
  "m11+" => [0, 3, 7, 10, 14, 18], "13" => [0, 4, 7, 10, 14, 17, 21],
  "m13" => [0, 3, 7, 10, 14, 17, 21], "maj13" => [0, 4, 7, 11, 14, 17, 21], "add2" => [0, 2, 4, 7],
  "add4" => [0, 4, 5, 7], "add9" => [0, 4, 7, 14], "add11" => [0, 4, 7, 17],
  "add13" => [0, 4, 7, 21], "madd2" => [0, 2, 3, 7], "madd4" => [0, 3, 5, 7],
  "madd9" => [0, 3, 7, 14], "madd11" => [0, 3, 7, 17], "madd13" => [0, 3, 7, 21],
  "major" => [0, 4, 7], "maj" => [0, 4, 7], "M" => [0, 4, 7], "minor" => [0, 3, 7],
  "min" => [0, 3, 7], "m" => [0, 3, 7], "major7" => [0, 4, 7, 11], "maj7" => [0, 4, 7, 11],
  "dom7" => [0, 4, 7, 10], "7" => [0, 4, 7, 10], "M7" => [0, 4, 7, 11], "minor7" => [0, 3, 7, 10],
  "min7" => [0, 3, 7, 10], "m7" => [0, 3, 7, 10], "minor_major7" => [0, 3, 7, 11],
  "mM7" => [0, 3, 7, 11], "mmaj7" => [0, 3, 7, 11], "augmented" => [0, 4, 8], "a" => [0, 4, 8],
  "diminished" => [0, 3, 6], "dim" => [0, 3, 6], "i" => [0, 3, 6], "diminished7" => [0, 3, 6, 9],
  "dim7" => [0, 3, 6, 9], "i7" => [0, 3, 6, 9], "halfdim" => [0, 3, 6, 10],
  "m7b5" => [0, 3, 6, 10], "m7-5" => [0, 3, 6, 10], "minor6" => [0, 3, 7, 9],
  "major6" => [0, 4, 7, 9], "minor9" => [0, 3, 7, 10, 14], "major9" => [0, 4, 7, 11, 14],
  "minor11" => [0, 3, 7, 10, 14, 17], "major11" => [0, 4, 7, 11, 14, 17],
  "minor13" => [0, 3, 7, 10, 14, 17, 21], "power" => [0, 7], "sus" => [0, 5, 7],
  "m7b9" => [0, 3, 7, 10, 13]
}.freeze

# Sonic Pi's scales as steps between notes, plus
# :natural_minor, :kumai and :gong_scale. The Turkish makams use fractions of a semitone.
SCALES = {
  diatonic: [2, 2, 1, 2, 2, 2, 1], ionian: [2, 2, 1, 2, 2, 2, 1], major: [2, 2, 1, 2, 2, 2, 1],
  dorian: [2, 1, 2, 2, 2, 1, 2], phrygian: [1, 2, 2, 2, 1, 2, 2], lydian: [2, 2, 2, 1, 2, 2, 1],
  mixolydian: [2, 2, 1, 2, 2, 1, 2], aeolian: [2, 1, 2, 2, 1, 2, 2], minor: [2, 1, 2, 2, 1, 2, 2],
  locrian: [1, 2, 2, 1, 2, 2, 2], hex_major6: [2, 2, 1, 2, 2, 3], hex_dorian: [2, 1, 2, 2, 3, 2],
  hex_phrygian: [1, 2, 2, 3, 2, 2], hex_major7: [2, 2, 3, 2, 2, 1], hex_sus: [2, 3, 2, 2, 1, 2],
  hex_aeolian: [3, 2, 2, 1, 2, 2], minor_pentatonic: [3, 2, 2, 3, 2], yu: [3, 2, 2, 3, 2],
  major_pentatonic: [2, 2, 3, 2, 3], gong: [2, 2, 3, 2, 3], egyptian: [2, 3, 2, 3, 2],
  shang: [2, 3, 2, 3, 2], jiao: [3, 2, 3, 2, 2], zhi: [2, 3, 2, 2, 3], ritusen: [2, 3, 2, 2, 3],
  whole_tone: [2, 2, 2, 2, 2, 2], whole: [2, 2, 2, 2, 2, 2],
  chromatic: [1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1], harmonic_minor: [2, 1, 2, 2, 1, 3, 1],
  melodic_minor_asc: [2, 1, 2, 2, 2, 2, 1], hungarian_minor: [2, 1, 3, 1, 1, 3, 1],
  octatonic: [2, 1, 2, 1, 2, 1, 2, 1], messiaen1: [2, 2, 2, 2, 2, 2],
  messiaen2: [1, 2, 1, 2, 1, 2, 1, 2], messiaen3: [2, 1, 1, 2, 1, 1, 2, 1, 1],
  messiaen4: [1, 1, 3, 1, 1, 1, 3, 1], messiaen5: [1, 4, 1, 1, 4, 1],
  messiaen6: [2, 2, 1, 1, 2, 2, 1, 1], messiaen7: [1, 1, 1, 2, 1, 1, 1, 1, 2, 1],
  super_locrian: [1, 2, 1, 2, 2, 2, 2], hirajoshi: [2, 1, 4, 1, 4], kumoi: [2, 1, 4, 2, 3],
  neapolitan_major: [1, 2, 2, 2, 2, 2, 1], bartok: [2, 2, 1, 2, 1, 2, 2],
  bhairav: [1, 3, 1, 2, 1, 3, 1], locrian_major: [2, 2, 1, 1, 2, 2, 2],
  ahirbhairav: [1, 3, 1, 2, 2, 1, 2], enigmatic: [1, 3, 2, 2, 2, 1, 1],
  neapolitan_minor: [1, 2, 2, 2, 1, 3, 1], pelog: [1, 2, 4, 1, 4], augmented2: [1, 3, 1, 3, 1, 3],
  scriabin: [1, 3, 3, 2, 3], harmonic_major: [2, 2, 1, 2, 1, 3, 1],
  melodic_minor_desc: [2, 1, 2, 2, 1, 2, 2], romanian_minor: [2, 1, 3, 1, 2, 1, 2],
  hindu: [2, 2, 1, 2, 1, 2, 2], iwato: [1, 4, 1, 4, 2], melodic_minor: [2, 1, 2, 2, 2, 2, 1],
  diminished2: [2, 1, 2, 1, 2, 1, 2, 1], marva: [1, 3, 2, 1, 2, 2, 1],
  melodic_major: [2, 2, 1, 2, 1, 2, 2], indian: [4, 1, 2, 3, 2], spanish: [1, 3, 1, 2, 1, 2, 2],
  prometheus: [2, 2, 2, 5, 1], diminished: [1, 2, 1, 2, 1, 2, 1, 2], todi: [1, 2, 3, 1, 1, 3, 1],
  leading_whole: [2, 2, 2, 2, 2, 1, 1], augmented: [3, 1, 3, 1, 3, 1],
  purvi: [1, 3, 2, 1, 1, 3, 1], chinese: [4, 2, 1, 4, 1], lydian_minor: [2, 2, 2, 1, 1, 2, 2],
  blues_major: [2, 1, 1, 3, 2, 3], blues_minor: [3, 2, 1, 1, 3, 2],
  lydian_dominant: [2, 2, 2, 1, 2, 1, 2], acoustic: [2, 2, 2, 1, 2, 1, 2],
  altered: [1, 2, 1, 2, 2, 2, 2], phrygian_dominant: [1, 3, 1, 2, 1, 2, 2],
  double_harmonic: [1, 3, 1, 2, 1, 3, 1], byzantine: [1, 3, 1, 2, 1, 3, 1],
  cargah: [2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906],
  buselik: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  buselik_2: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  kurdi: [0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  rast: [2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132],
  acemli_rast: [2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038],
  ussak: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  bayati: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  bayati_2: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  isfahan: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  isfahan_2: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  hicaz_humayun: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  hicaz_humayun_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  hicaz: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  hicaz_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038],
  uzzal: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  uzzal_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  zirguleli_hicaz: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  zirguleli_hicaz_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  huseyni: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  huseyni_2: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  muhayyer: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  gulizar: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  neva: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  neva_2: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038],
  tahir: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  tahir_2: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038],
  karcigar: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038],
  suznak: [2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  suznak_2: [2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  mahur: [2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906],
  acem_asiran: [2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906],
  nihavend: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  nihavend_2: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  sultani_yegah: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  sultani_yegah_2: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  kurdili_hicazkar: [0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  kurdili_hicazkar_2: [0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  kurdili_hicazkar_3: [0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038],
  kurdili_hicazkar_4: [0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  kurdili_hicazkar_5: [0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  zirguleli_suznak: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  zirguleli_suznak_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  zirguleli_suznak_3: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038],
  hicazkar: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  hicazkar_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  evcara: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  evcara_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 1.8113207547169812],
  evcara_3: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906],
  evcara_4: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132],
  suzidil: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  suzidil_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  sedaraban: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  sedaraban_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  segah: [1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  segah_2: [1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  huzzam: [1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  huzzam_2: [1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  bayati_araban: [1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  acem_kurdi: [0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038],
  sehnaz: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038],
  sehnaz_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  sehnaz_3: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  sehnaz_4: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  saba: [1.8113207547169812, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  dugah: [1.8113207547169812, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  dugah_2: [1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  evic: [1.1320754716981132, 2.0377358490566038, 1.8113207547169812],
  evic_2: [1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132],
  bestenigar: [1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  ferahnak: [1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  sevkefza: [2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906],
  sevkefza_2: [2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  sevkefza_3: [2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 1.1320754716981132, 2.716981132075472, 1.1320754716981132, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  ferahfeza: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.1320754716981132, 2.716981132075472, 1.1320754716981132],
  ferahfeza_2: [2.0377358490566038, 0.9056603773584906, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  yegah: [2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 0.9056603773584906, 2.0377358490566038],
  yegah_2: [2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038, 2.0377358490566038, 1.8113207547169812, 1.1320754716981132, 2.0377358490566038],
  natural_minor: [2, 1, 2, 2, 1, 2, 2], kumai: [2, 1, 4, 2, 3], gong_scale: [2, 2, 3, 2, 3]
}.freeze

# both without the three that are ours alone
def chord_names = Ring.new((CHORDS.keys - %w[power sus m7b9]).sort)
def scale_names = Ring.new((SCALES.keys - %i[natural_minor kumai gong_scale]).sort)

# with a name alone, the steps of the chord or scale: they are from 0
def chord(root, name = nil, invert: nil, num_octaves: 1, **_opts)
  root, name = 0, root unless name
  iv = CHORDS[name.to_s] or raise ArgumentError, "unknown chord #{name.inspect} (try :major :minor :m7 :dom7 :sus4 …)"
  r = note(root)
  notes = (0...num_octaves.to_i).flat_map { |o| iv.map { |i| r + i + 12 * o } }
  invert ? chord_invert(notes, invert) : ring(*notes)
end

def chord_invert(notes, shift)
  raise ArgumentError, "chord_invert needs a list of notes and how often to turn it, not #{shift.inspect}" unless shift.is_a?(Numeric)
  n = notes.to_a.dup
  return ring if n.empty?
  shift.round.abs.times do
    if shift.positive? then n << (n.shift + 12)
    else n = [n.pop - 12, *n].sort
    end
  end
  ring(*n.sort)
end

def scale(root, name = nil, num_octaves: 1, **_opts)
  root, name = 0, root unless name
  iv = SCALES[name.to_sym] or raise ArgumentError, "unknown scale #{name.inspect} (try :major :minor :minor_pentatonic :dorian …)"
  n = note(root)
  out = [n]
  num_octaves.to_i.times { iv.each { |s| out << (n += s) } }
  ring(*out)
end

ROMAN = { "I" => 1, "V" => 5, "X" => 10, "L" => 50, "C" => 100, "D" => 500, "M" => 1000 }.freeze

# __degree_index is a degree, a number or a Roman one (:iv, "4"), counted from 0.
def __degree_index(d)
  n = d.is_a?(Numeric) ? d : Integer(d.to_s, exception: false)
  if n.nil? && d.to_s.match?(/\AM{0,4}(CM|CD|D?C{0,4})(XC|XL|L?X{0,4})(IX|IV|V?I{0,4})\z/i)
    v = d.to_s.upcase.chars.map { |c| ROMAN[c] }
    n = v.each_with_index.sum { |x, i| x < (v[i + 1] || 0) ? -x : x }
  end
  raise ArgumentError, "unknown degree #{d.inspect}: a number from 1, or a Roman one, as :iv" unless n&.positive?
  n - 1
end

# What may stand before a degree: perfect, and up or down by one or two
RAISED = { "p" => 0, "aa" => 2, "a" => 1, "dd" => -2, "d" => -1 }.freeze

def degree(d, tonic, sc)
  up = 0
  unless d.is_a?(Numeric)
    d = d.to_s.downcase
    before, up = RAISED.find { |k, _| d.start_with?(k) } || ["", 0]
    d = d.delete_prefix(before)
  end
  s = scale(tonic, sc).to_a
  octave, i = __degree_index(d).divmod(s.size - 1)
  s[i] + octave * (s.last - s.first) + up
end

def chord_degree(d, tonic, sc = :major, number_of_notes = 4, invert: 0, **_opts)
  i, n = __degree_index(d), number_of_notes
  per = scale(tonic, sc).size - 1
  s = scale(tonic, sc, num_octaves: [(i + n * 2.0) / per, 2].max.ceil).to_a
  chord_invert((0...n).map { |k| s[i + 2 * k] }.compact, invert)
end

# ---- rings and helpers ------------------------------------------------------------

# What is made of a ring is a ring, and of a ramp a ramp.
class Ring
  include Enumerable
  def initialize(a) = @a = a.to_a
  def [](i, len = nil)
    return like(@a[i, len] || []) if len
    return like(@a[i] || []) if i.is_a?(Range)
    @a.empty? ? nil : @a[at(i)]
  end
  def at(i) = i.to_i % @a.size
  def like(a) = self.class.new(a)
  def each(&b) = @a.each(&b)
  def size = @a.size
  alias length size
  def empty? = @a.empty?
  def to_a = @a.dup
  alias to_ary to_a
  def ring = self
  def tick(k = :___default, **o) = self[tick_counter_advance(k, o)]
  def look(k = :___default, offset: nil, **_o) = self[__looked(k, offset)]
  def choose = (i = __ctx[:rng].rand_i!(@a.size)) && (@a.empty? ? nil : @a[i % @a.size])
  alias sample choose
  def shuffle = like(__ctx[:rng].shuffle(@a))
  def reverse = like(@a.reverse)
  def rotate(n = 1) = like(@a.rotate(n))
  def mirror(n = 1) = like((@a + @a.reverse) * n)
  def reflect(n = 1)
    once = @a + @a.reverse.drop(1)
    like(once + once.drop(1) * [n - 1, 0].max)
  end
  def repeat(n = 2) = like(@a * [n, 1].max)
  def stretch(n) = like(@a.flat_map { |x| [x] * n.to_i })
  def take(n) = n.negative? ? reverse.take(-n) : like(@a.cycle.first(n))
  def take_last(n = 1) = like(@a.last(n))
  def drop_last(n = 1) = like(n > size ? [] : @a[0...size - n])
  def drop(n) = like(@a.drop(n))
  def butlast = drop_last(1)
  def butfirst = drop(1)
  def first(n = nil) = n ? like(@a.first(n)) : @a.first
  def last(n = nil) = n ? like(@a.last(n)) : @a.last
  def max(n = nil, &b) = n ? like(@a.max(n, &b)) : @a.max(&b)
  def min(n = nil, &b) = n ? like(@a.min(n, &b)) : @a.min(&b)
  %i[map collect select filter reject flat_map sort sort_by uniq compact flatten values_at].each do |m|
    define_method(m) { |*a, &b| (x = @a.send(m, *a, &b)).is_a?(Array) ? like(x) : x }
  end
  # a number moves every note: chord(:e3, :minor) + 12
  def +(o) = o.respond_to?(:to_a) && !o.nil? ? like(@a + o.to_a) : like(@a.map { |x| x + o.to_f })
  def -(o) = o.respond_to?(:to_a) && !o.nil? ? like(@a - o.to_a) : like(@a.map { |x| x - o.to_f })
  def *(o) = like(@a * o)
  def scale(f) = like(@a.map { |x| x * f.to_f })
  def ==(o) = o.respond_to?(:to_a) && @a == o.to_a
  def to_s = @a.empty? ? "(#{word})" : "(#{word} #{@a.map(&:inspect).join(', ')})"
  def word = "ring"
  alias inspect to_s
  def method_missing(m, *a, &b)
    r = @a.respond_to?(m) ? @a.send(m, *a, &b) : super
    r.is_a?(Array) ? like(r) : r
  end
  def respond_to_missing?(m, p = false) = @a.respond_to?(m, p) || super
end

# A tick is kept as what look gives and what the next tick begins from.
def tick_counter_advance(k, o = {})
  k = k.to_sym if k.is_a?(String)
  t = __ctx[:ticks]
  step = o[:step] || 1
  at = (t[k] ? t[k][1] : 0) + step - 1
  t[k] = [at, at + 1]
  at + (o[:offset] || 0)
end

def __looked(k, offset = nil) = (__ctx[:ticks][k.is_a?(String) ? k.to_sym : k]&.first || 0) + (offset || 0)

class Array
  def ring = Ring.new(self)
  def tick(k = :___default, **o) = Ring.new(self).tick(k, **o)
  def look(k = :___default, **o) = Ring.new(self).look(k, **o)
  def choose = Ring.new(self).choose
end

class Range
  def ring = Ring.new(to_a)
  def tick(*a, **o) = ring.tick(*a, **o)
  def choose = ring.choose
end

def tick(k = :___default, **o) = tick_counter_advance(k.is_a?(Symbol) ? k : k.to_s.to_sym, o)
def look(k = :___default, offset: nil, **_o) = __looked(k.to_s.to_sym, offset)
def tick_reset(k = :___default) = __ctx[:ticks].delete(k.to_s.to_sym) && nil
def tick_reset_all = __ctx[:ticks].clear && nil
def tick_set(k, v = nil)
  k, v = :___default, k if v.nil?
  __ctx[:ticks][k.to_s.to_sym] = [v, v]
  v
end

def ring(*a) = Ring.new(a)
def knit(*a) = Ring.new(a.each_slice(2).flat_map { |v, n| [v] * n.to_i })
def bools(*a) = Ring.new(a.map { |x| x == true || x == 1 })

# range is in whole steps up or down to its end, as numbers with a point: rounded, so that ten steps of 0.1 come to 1.
def range(s, e, by = 1, step: nil, inclusive: false, **_o)
  st = (step || by).to_f.abs
  raise ArgumentError, "range needs a step: that is not 0" if st.zero?
  out, x, e = [], s.to_f, e.to_f
  up = x < e
  return Ring.new([]) if x == e
  while (v = x.round(14)) && (up ? v < e : v > e) || (inclusive && v == e)
    out << v
    x += up ? st : -st
  end
  Ring.new(out)
end
def stretch(*args)
  raise ArgumentError, "stretch needs an even number of arguments, you passed: #{args.size}" unless args.size.even?
  Ring.new(args.each_slice(2).flat_map do |vals, n|
    vals = [vals] unless vals.respond_to?(:flat_map)
    knit(*vals.flat_map { |v| [v, n] }).to_a
  end)
end

def line(s, f, steps: 4, inclusive: false, **_o)
  s, f = s.to_f, f.to_f
  return Ring.new([]) if s == f
  raise ArgumentError, "line needs steps: above 0" unless steps.positive?
  range(0, steps).scale((f - s) / (inclusive ? steps - 1 : steps)) + s
end

# spread is Sonic Pi's Bjorklund: the same hits in the same places.
def __redistribute(v1, v2)
  out = []
  out.unshift(v1.shift + v2.shift) while !v1.empty? && !v2.empty?
  v1.empty? ? [out, v2] : [out, v1]
end
def spread(hits, total, rotate: nil, **_o)
  hits, total = hits.to_i, total.to_i
  return Ring.new([true] * total) if hits >= total
  return Ring.new([false] * total) if hits <= 0
  v1, v2 = __redistribute([[true]] * hits, [[false]] * (total - hits))
  v1, v2 = __redistribute(v1, v2) while v2.length > 1
  res = (v1 + v2).flatten
  if rotate.is_a?(Numeric)
    n = rotate.abs
    while n > 0
      n -= 1 if res.rotate!.first == true
    end
  end
  Ring.new(res)
end

def quantise(n, step) = (n.to_f / step).round * step
alias quantize quantise
def factor?(a, b) = (a % b).zero?

# randomness: deterministic per thread, like Sonic Pi
def rrand(a, b, step: nil, **_o)
  a, b, q = note(a), note(b), step
  return q ? quantise(a, q) : a if a == b
  r = __ctx[:rng].rand!((a - b).abs) + [a, b].min
  q ? quantise(r, q) : r
end
def __range_args(r) = [r.begin.to_f, r.end.to_f]
def rrand_i(a, b, **_o)
  a, b = note(a), note(b)
  return a if a == b
  __ctx[:rng].rand_i!((a - b).abs.to_i + 1) + [a, b].min
end
def rand(m = 1)
  return 0.0 if m == 0
  m.is_a?(Range) ? rrand(note(m.min), note(m.max)) : __ctx[:rng].rand!(m)
end
def rand_i(m = 2)
  return 0 if m == 0
  m.is_a?(Range) ? rrand_i(m.min, m.max) : __ctx[:rng].rand_i!(note(m))
end
def rand_look(*a) = (r = rand(*a)) && rand_back && r
def dice(n = 6) = rrand_i(1, n)
def one_in(n) = n.to_i < 1 ? false : rrand_i(1, n.to_i) == 1

# on runs its block only when the condition is true (Sonic Pi's `on`).
def on(cond, &blk) = __true?(cond) ? blk.call : nil

# __true? is what on, and the option on:, take for yes: a number that is not 0, true, and a block
# that gives one of these.
def __true?(v)
  case v
  when Numeric then v != 0
  when Proc then __true?(v.call)
  else v == true
  end
end
def choose(list = nil) = list.nil? ? ->(c) { c.to_a.choose } : list.to_a.choose
# pick with no list picks from the one it is given then: sample "tabla_", pick
def pick(list = nil, n = 1, *_a, **o)
  list, n = nil, list if list.is_a?(Numeric)
  return ->(l) { l.to_a.pick(n, o) } if list.nil?
  list.pick(n, o)
end
def shuffle(list) = list.respond_to?(:shuffle) ? list.shuffle : list.to_a.shuffle
def use_random_seed(s)
  r = __ctx[:rng]
  r.seed, r.idx, r.nidx = s, 0, 0
  nil
end
def with_random_seed(s, &blk)
  r = __ctx[:rng]
  os, oi, on = r.seed, r.idx, r.nidx
  r.seed, r.idx, r.nidx = s, 0, 0
  blk.call
ensure
  r.seed, r.idx, r.nidx = os, oi, on if r
end
def rand_reset = (__ctx[:rng].idx = 0) && nil
def rand_skip(n = 1) = (__ctx[:rng].idx += n) && __ctx[:rng].peek

# ---- sound ---------------------------------------------------------------------------

# Effects that play the block as it is (none: the autotuner is our own design).
FX_DRY = %i[].freeze

def __with(key, val, &blk)
  c = __ctx
  old = c[key]
  c[key] = val
  blk.call
ensure
  c[key] = old if c
end

# use_synth :sfz, file: "~/sounds/piano.sfz" plays an SFZ instrument with
# the built-in sample player: no plug-in needed. Notes are played as on any
# synth; vel: (0 to 1) picks the velocity layer, amp: the level.
$__sfz = {}
def __sfz_use(file)
  raise ArgumentError, "use_synth :sfz needs its instrument: use_synth :sfz, file: \"~/sounds/piano.sfz\"" unless file.is_a?(String) && !file.strip.empty?
  path = file.strip
  __undone("sfz", "synth :sfz is silent here: an instrument is given to a loop in a comment, as # NAME plays sfz #{File.basename(path, ".*")}")
  $__sfz[path] ||= $__sfz.size + 1
end

def use_synth(s, file: nil, &blk)
  raise ArgumentError, "use_synth does not take a block, use with_synth" if blk
  if s.to_s.sub(/\A:/, "") == "sfz"
    __top_set(:sfz, __sfz_use(file))
    return __top_set(:synth, :sfz)
  end
  raise ArgumentError, "file: goes with use_synth :sfz" if file
  __top_set(:synth, __synth_name(s))
end

def with_synth(s, file: nil, &blk)
  if s.to_s.sub(/\A:/, "") == "sfz"
    id = __sfz_use(file)
    return __with(:sfz, id) { __with(:synth, :sfz, &blk) }
  end
  __with(:synth, __synth_name(s), &blk)
end

# __sfz_play plays a note on the SFZ instrument in use.
def __sfz_play(n, o, c)
  n = 52 if n == :__none
  nn = note(o.key?(:note) ? o[:note] : n)
  return nil if nn.nil?
  unless c[:sfz]
    __warn_once("sfznone", "synth :sfz needs an instrument first: use_synth :sfz, file: \"piano.sfz\"; the note is skipped")
    return nil
  end
  nn += __moved(c)
  bpm = __arg_bpm(c)
  env = %i[attack decay sustain]
  o = __lasting(o, 0) if o.key?(:duration)
  held = env.any? { |k| o.key?(k) } ? env.sum { |k| __beats(o, k, bpm) || 0.0 } : 60.0 / bpm
  ev = { n: nn.to_f, amp: (o[:amp] || 1).to_f, pan: (o[:pan] || 0).to_f, s: held, zi: c[:sfz],
         gv: (o[:vel] || o[:velocity] || 0.8).to_f.clamp(0.0, 1.0) }
  ev[:r] = __beats(o, :release, bpm) if o.key?(:release)
  ev[:a] = __beats(o, :attack, bpm) if o.key?(:attack)
  cut = o[:cutoff] || o[:lpf]
  ev[:cutoff] = cut.to_f if cut.is_a?(Numeric)
  ev[:bus] = c[:bus] if c[:bus]
  __sends(ev, c)
  id = __node_id
  ev[:id] = id
  # a number from 0 up to 1 for instruments that pick a sample by chance;
  # it comes from the note's number, so the code's own random numbers are
  # left as they were
  ev[:zr] = (id * 0.6180339887) % 1.0
  __emit("p", "sfz", ev)
  th = $__cur
  SusynthNode.new(:synth, :sfz, th && th.time + held, __told(id))
end

def current_synth = __ctx[:synth]
def synth_names = $__synths.map(&:to_sym)
# sample_names :ambi is the group's samples, in the order of their names
def sample_names(group)
  names = $__samples.select { |n| n.start_with?("#{group}_") }
  raise ArgumentError, "there is no group of samples #{group.inspect}" if names.empty?
  Ring.new(names.sort.map(&:to_sym))
end
def all_sample_names = Ring.new($__samples.map(&:to_sym))
def fx_names = $__fxunits.map(&:to_sym)

SOUND_IN = %w[sound_in sound_in_stereo].freeze
LIVE_IN = "what comes in from outside is not heard here: live_audio and the synth :sound_in are silent"
SAMPLE_PLAYERS = %w[mono_player stereo_player basic_mono_player basic_stereo_player].freeze

# __synth_name is the name of a synth, as a set gives it. One that there is none of
# is said, once, and its notes are silent (play): no other plays in its place.
def __synth_name(s)
  n = s.to_s
  n = n.sub(/\A:/, "") if n.start_with?(":")
  __warn_once("synth #{n}", __no_synth(n)) unless __synth?(n)
  n.to_sym
end

def __synth?(n) = $__synths.empty? || $__synthset.key?(n) || $__voices.key?(n) || SOUND_IN.include?(n) || SAMPLE_PLAYERS.include?(n)
def __no_synth(n) = "there is no synth :#{n}: it is silent"

def __check_synth(s) = __synth_name(s)

# __silent says once that a sound of Sonic Pi's is not here. Its notes are
# given as any are, and nothing plays in its place.
def __silent(kind, n)
  __warn_once("silent #{kind} #{n}", __silent_words(kind, n)) if $__silent.key?("#{kind} #{n}")
end

def __silent_words(kind, n) = "the #{kind} :#{n} isn't in this module; it is silent"

# __hashed is options that may have come in a hash of their own, as play 60, {amp: 0.5} or play 60, o has them, or by a text ("amp" => 0.5).
def __hashed(rest, opts)
  opts = rest.last.merge(opts) if rest.last.is_a?(Hash)
  opts.any? { |k, _| k.is_a?(String) } ? opts.transform_keys(&:to_sym) : opts
end

# __opts_given is that with each value as Sonic Pi takes it: what a lambda gives, and 1 and 0 for true and false. What is read
# as it is written keeps its own.
AS_WRITTEN = %i[on slice onset path synth].freeze
def __opts_given(rest, opts)
  opts = __hashed(rest, opts)
  return opts unless opts.any? { |_, v| v.is_a?(Proc) || v == true || v == false || (v.is_a?(Float) && !v.finite?) }
  opts.filter_map do |k, v|
    next [k, v] if AS_WRITTEN.include?(k)
    v = v.call if v.is_a?(Proc)
    next [k, v == true ? 1 : (v == false ? 0 : v)] unless v.is_a?(Float) && !v.finite?
    __warn_once("nan #{k}", "#{k}: #{v} is no number that can be played, and is left out")
  end.to_h
end

def use_synth_defaults(*h, **o) = __top_set(:sdef, __hashed(h, o))
def use_merged_synth_defaults(*h, **o) = __top_set(:sdef, __ctx[:sdef].merge(__hashed(h, o)))
def with_synth_defaults(*h, **o, &blk) = __with(:sdef, __hashed(h, o), &blk)
def with_merged_synth_defaults(*h, **o, &blk) = __with(:sdef, __ctx[:sdef].merge(__hashed(h, o)), &blk)
def use_sample_defaults(*h, **o) = __top_set(:smpdef, __hashed(h, o))
def use_merged_sample_defaults(*h, **o) = __top_set(:smpdef, __ctx[:smpdef].merge(__hashed(h, o)))
def with_sample_defaults(*h, **o, &blk) = __with(:smpdef, __hashed(h, o), &blk)
def use_transpose(n) = __top_set(:transpose, n)
def with_transpose(n, &blk) = __with(:transpose, n, &blk)
def current_transpose = __ctx[:transpose]
def use_octave(n) = __top_set(:octave, n)
def with_octave(n, &blk) = __with(:octave, n, &blk)

def with_fx(name, *rest, **opts, &blk)
  name = if name.is_a?(Symbol)
           $__fxname[name] ||= name.to_s.sub(/\A:/, "").sub(/\Afx_/, "").to_sym
         else
           name.to_s.sub(/\A:/, "").sub(/\Afx_/, "").to_sym
         end
  opts = __opts_given(rest, opts).dup
  reps = opts.delete(:reps) || 1
  if name == :none || (opts.key?(:on) && !__true?(opts[:on])) # here nil is no, as in Sonic Pi, where a sound with on: nil plays
    node = SusynthNode.new(:fx, name, nil, [], opts)
    r = nil
    reps.to_i.times { r = blk.call(node) }
    return r
  end
  return __with_fx_unit(name, reps, opts, &blk) if $__fxunitset.key?(name.name) && EFFECTS.include?(name.name)
  node = SusynthNode.new(:fx, name, nil, [], opts)
  msg = FX_DRY.include?(name) ? "does nothing in susynth" : "isn't available in susynth"
  __warn_once("fx#{name}", "with_fx #{name.inspect} #{msg}; the block plays without it")
  r = nil
  reps.to_i.times { r = blk.call(node) }
  r
end

# $__fxunits are the effects that run as units on a bus of their own (the
# list comes from Go with the catalogue). The block's notes and samples go
# to the unit's bus; units inside units feed the one around them.
$__fxunits = []
$__fxunitset = {} # $__fxunits, to look up
$__fxname = {} # :fx_reverb's name as with_fx takes it (:reverb), worked out once

def __with_fx_unit(name, reps, opts, &blk)
  c = __ctx
  id = __node_id
  outer = c[:bus]
  # the options that are numbers (true and false are 1 and 0), in one pass
  num = {}
  opts.each do |k, v|
    if v.is_a?(Numeric)
      num[k] = v.to_f
    elsif v == true
      num[k] = 1
    elsif v == false
      num[k] = 0
    end
  end
  # sidechain: :kick was to have the effect listen to the loop :kick: that is
  # susynth's own, and a comment's to say (# bass ducks under kick)
  if (sc = opts[:sidechain])
    if name.to_s == "compressor" || name.to_s.start_with?("plugin:")
      __sidechain_name(sc)
      __warn_once("sc#{name}", "sidechain: is not heard here: with_fx :#{name} listens to what is in it")
    else
      __warn_once("sc#{name}", "sidechain: is for with_fx :compressor and effect plug-ins that have a sidechain input; :#{name} takes no notice of it")
    end
  end
  th = $__cur
  line = 0
  if th
    line = __buffer_line(caller_locations(1, 3))
    line = __buffer_line(caller_locations(1, 12)) if line.zero?
  end
  __check_options("fx_#{name}", "the effect :#{name}", num)
  fx = SusynthFX.new(id, name.to_s, __fx_opts(name.to_s, num, __arg_bpm(c)), outer, th ? th.part : "main", line, 0, false, false, nil, nil, nil, num)
  node = SusynthNode.new(:fx, name, nil, [id], opts)
  node.unit!(fx)
  c[:bus] = __fx_hold(fx)
  __fx_give(fx, th) if th && !__silent?(th)
  r = nil
  begin
    if (n = reps.to_i) == 1
      r = blk.call(node)
    else
      n.times { r = blk.call(node) }
    end
  ensure
    c[:bus] = outer
    __fx_drop(fx)
  end
  r
end

# An effect of the code's, as with_fx opens it. holds is what plays into it, or may:
# its block, the threads that began in it and those of an effect that lies in it. As
# in Sonic Pi a loop that begins inside plays through it for as long as it goes on,
# and the effect ends with the last. given is whether susynth has been told of it:
# what a new version of a loop opens as it catches up is told with the first note
# that is heard. again is the one that took its place, where a loop whose effect
# has ended comes back. sounds is the part that has played into it, or true where that
# has been said to be several. at is when it opens, set its options as the set has them, and last when the last sound in it is.
SusynthFX = Struct.new(:id, :name, :opts, :into, :part, :line, :holds, :given, :ended, :again, :sounds, :at, :set, :last)

# Which options go by the tempo is Sonic Pi's own list (names.txt, tempo.rb); all others are
# in seconds at any tempo. beats are a sound's options that do, slides those of them that
# slide: sets, and own what each is, in beats, where a set gives none.
SusynthTimed = Struct.new(:beats, :slides, :own)
$__tempo = {} # a sound's line of names.txt, and from the first time it is asked for its SusynthTimed

def __timed(name)
  t = $__tempo[name] || $__tempo["beep"] # an instrument of susynth's own
  return t if t.is_a?(SusynthTimed)
  own = {}
  beats = t.to_s.split(";").to_h do |x|
    k, v = x.split("=", 2)
    own[k.to_sym] = v.to_f if v
    [k.to_sym, true]
  end
  $__tempo[name] = SusynthTimed.new(beats, beats.keys.select { |k| k.end_with?("slide") }, own)
end

# __fx_opts are an effect's options with their times in seconds. At another tempo than 60
# what goes by it is told, where a set gives none, too. slide: is in seconds as the effect
# starts and in beats when it is changed, as in Sonic Pi.
def __fx_opts(name, num, bpm, change: false)
  tm = __timed("fx_#{name}")
  k = 60.0 / bpm
  out = {}
  tm.own.each { |o, v| out[o.name] = v * k } unless change || k == 1
  num.each { |o, v| out[o.name] = tm.beats.key?(o) ? v * k : v.to_f unless o == :slide }
  tm.slides.each { |o| out[o.name] = num[:slide] * (change ? k : 1.0) unless num.key?(o) } if num[:slide]
  out
end

def __fx_live(fx)
  return fx unless fx.ended
  fx.again ||= SusynthFX.new(__node_id, fx.name, fx.opts.dup, fx.into, fx.part, fx.line, 0, false, false, nil)
  __fx_live(fx.again)
end

def __fx_hold(fx)
  return nil unless fx
  fx = __fx_live(fx)
  fx.into = __fx_hold(fx.into) if fx.holds.zero?
  fx.holds += 1
  fx
end

def __fx_drop(fx)
  return if fx.nil? || (fx.holds -= 1).positive?
  fx.ended = true
  __fx_ended(fx) if fx.given
  __fx_drop(fx.into)
end

def __beats(o, k, bpm) = o.key?(k) ? o[k].to_f * 60.0 / bpm : nil

# __fx gives a sample its own pitch: (a shift in semitones that keeps the
# speed): the voice shifts it itself, the way Sonic Pi's sample player does.
# Every with_fx effect runs as a unit on a bus of its own (__with_fx_unit).
def __fx(out, _bpm, sample: false, pitch: 0)
  if sample && pitch.is_a?(Numeric) && pitch != 0
    { k: 12, mix: 1.0, org: 0.0, off: 0, inv: 0, a: pitch.to_f, dl: 100.0 }.each { |k, v| out[:"x0#{k}"] = v }
  end
  out
end

def __emit(kind, name, o, delay = 0.0)
  th = __need_thread(kind == "s" ? "sample" : "play")
  # the caller's caller is nearly always the code itself: one frame first
  l = caller_locations(2, 1)&.first
  line = l && l.path == "buffer" ? l.lineno : __buffer_line(caller_locations(2, 12))
  return if __silent?(th)
  th.sounded = true
  __event(kind, name, o, th, line, delay)
end

# __told is a sound's number as its node has it: none where nobody was told of the
# sound, as the loop catches up. Then there is nothing to change.
def __told(id) = __silent?($__cur) ? [] : [id]

# A node stands for a sound that has started (a note, a sample or an effect),
# so code that keeps hold of one (s = play 60 ... control s, note: 65) runs.
class SusynthNode
  attr_reader :kind, :name, :t_end, :ids, :opts
  attr_accessor :player # of a sample: the one of Sonic Pi's that plays it there
  attr_accessor :gone # it was killed: nothing changes it any more
  def initialize(kind, name, t_end, ids = [], opts = nil)
    @kind, @name, @t_end, @ids, @opts = kind, name, t_end, ids, opts
  end
  attr_reader :fx
  def unit!(fx) = (@fx = fx)
  def unit? = !@fx.nil?
  def control(**o) = Object.send(:control, self, **o)
  def kill(**_o) = Object.send(:kill, self)
  # what it was given, with its times in seconds
  def args = @opts.is_a?(Proc) ? (@opts = @opts.call) : @opts || {}
  def pause(**_o) = __warn_once("pause", "a sound cannot be paused here: it plays on") || self
  def run(**_o) = self
  def live? = $__cur.nil? || @t_end.nil? || $__cur.time < @t_end
  alias alive? live?
  alias running? live?
  def destroyed? = !live?
  def paused? = false
  def to_s = "(node #{@kind} #{@name})"
  alias inspect to_s
end

def play(n = :__none, *rest, **opts, &_blk)
  if n.is_a?(Hash)
    opts = n.merge(opts)
    n = :__none
  end
  opts = __opts_given(rest, opts)
  n = n.call if n.is_a?(Proc)
  if (blk = _blk) # what is to be done with the sound goes on beside the set
    node = play(n, **opts)
    in_thread { blk.call(node) } if node
    return node
  end
  # a chord, whose notes share its level
  many = [opts[:notes], opts[:note], n].find { |x| x.is_a?(Array) || x.is_a?(Ring) }
  if many
    many = many.to_a
    amp = (opts[:amp] || __ctx[:sdef][:amp] || 1).to_f / [many.size, 1].max
    nodes = many.map { |x| play(x, **opts.except(:note, :notes), amp: amp) }.compact
    return nil if nodes.empty?
    __ctx[:last] = SusynthNode.new(:chord, nodes.first.name, nodes.map(&:t_end).compact.max, nodes.flat_map(&:ids))
    return __ctx[:last]
  end
  none = n == :__none
  n = 52 if none
  c = __ctx
  o = c[:sdef].empty? ? opts : __opts_given([], c[:sdef].merge(opts))
  return nil if __off?(o)
  o = o.compact if o.any? { |k, v| v.nil? && k != :note }
  sn = o.delete(:synth) || c[:synth]
  __warn_once("outbus", "out_bus: / in_bus: aren't in susynth; the sound goes to the main mix") if o.key?(:out_bus) || o.key?(:in_bus)
  if (pl = c[:plugin]) && !opts.key?(:synth) && __cap?(:plugins)
    return __plugin_play(pl, none ? :__none : n, opts, c)
  end
  return __sfz_play(none ? :__none : n, o, c) if sn.to_s == "sfz"
  if SAMPLE_PLAYERS.include?(sn.to_s)
    # mono_player and stereo_player play a sample file through synth
    return nil unless (path = o[:path])
    return sample(path, **o.except(:path, :note, :on))
  end
  s = __synth_name(sn)
  return nil unless __synth?(s.name)
  o = __lasting(o, 1, $__ndef[s.to_s] || {}) if o.key?(:duration)
  o = $__ndef[s.to_s].merge(o) if $__ndef.key?(s.to_s)
  if SOUND_IN.include?(s.to_s)
    unless __cap?(:sound_in)
      __warn_once("sndin", LIVE_IN)
      return nil
    end
    # Sonic Pi's sound_in holds for its sustain (1 beat) with no release
    o = { sustain: 1, release: 0 }.merge(o)
    n = 60
    none = false
  end
  __silent("synth", s) unless $__silent.empty?
  n = $__nnote[s.to_s] if none && $__nnote.key?(s.to_s)
  nn = note(o.key?(:note) ? o.delete(:note) : n)
  return nil if nn.nil?
  return __warn_once("nan", "a note of #{nn} has no pitch, and is silent") if nn.is_a?(Float) && !nn.finite?
  nn = __tuned(nn + __moved(c) + o[:pitch].to_f, c)
  bpm = __arg_bpm(c)
  tm = __timed(s.name)
  __check_options(s.name, ":#{s}", o.key?(:note) ? o : o.merge(note: nn))
  ev = { n: nn.to_f, amp: (o[:amp] || 1).to_f, pan: (o[:pan] || 0).to_f }
  # written out, not walked: this runs for every note
  k = tm.beats.key?(:attack) ? 60.0 / bpm : 1.0 # the drum machine's are in seconds
  ev[:a] = o[:attack].to_f * k if o.key?(:attack)
  ev[:d] = o[:decay].to_f * k if o.key?(:decay)
  ev[:s] = o[:sustain].to_f * k if o.key?(:sustain)
  ev[:r] = o.key?(:release) ? o[:release].to_f * k : 60.0 / bpm
  ev[:al] = o[:attack_level].to_f if o.key?(:attack_level)
  ev[:dl] = o[:decay_level].to_f if o.key?(:decay_level)
  ev[:sl] = o[:sustain_level].to_f if o.key?(:sustain_level)
  ev[:cal] = o[:cutoff_attack_level].to_f if o.key?(:cutoff_attack_level)
  ev[:cdl] = o[:cutoff_decay_level].to_f if o.key?(:cutoff_decay_level)
  ev[:csl] = o[:cutoff_sustain_level].to_f if o.key?(:cutoff_sustain_level)
  ev[:ca] = o[:cutoff_attack].to_f * k if o.key?(:cutoff_attack)
  ev[:cd] = o[:cutoff_decay].to_f * k if o.key?(:cutoff_decay)
  ev[:cs] = o[:cutoff_sustain].to_f * k if o.key?(:cutoff_sustain)
  ev[:cr] = o[:cutoff_release].to_f * k if o.key?(:cutoff_release)
  ev[:cmin] = o[:cutoff_min].to_f if o.key?(:cutoff_min)
  ev[:ec] = o[:env_curve].to_f if o[:env_curve].is_a?(Numeric)
  ev[:cutoff] = o[:cutoff].to_f if o[:cutoff]
  ev[:res] = o[:res].to_f if o[:res]
  ev[:bus] = c[:bus] if c[:bus]
  __sends(ev, c)
  ev[:o_input] = o[:input].to_f if SOUND_IN.include?(s.to_s) && o[:input]
  __synth_opts(ev, s.to_s, o, bpm, tm)
  __fx(ev, bpm)
  id = __node_id
  ev[:id] = id
  __slides(o, ev, tm, 60.0 / bpm, 1.0)
  __emit("p", s, ev)
  th = $__cur
  c[:last] = SusynthNode.new(:synth, s, th && th.time + ev[:a].to_f + ev[:d].to_f + ev[:s].to_f + ev[:r].to_f, __told(id), -> { __args(ev).merge(note: nn) })
end

def synth(name, *rest, **opts, &blk)
  opts = __opts_given(rest, opts)
  return play(**opts, &blk) if name.nil?
  play(opts.key?(:note) ? opts[:note] : :__none, synth: name, **opts.except(:note), &blk)
end

# __lasting is a sound's options with duration: as the sustain: that makes it that long. own is what its synth has where the set names nothing.
def __lasting(o, release, own = {})
  o = o.dup
  d = o.delete(:duration)
  o[:sustain] = [0, d - (o[:attack] || own[:attack] || 0) - (o[:decay] || own[:decay] || 0) - (o[:release] || own[:release] || release)].max if d && !o.key?(:sustain)
  o
end

# __moved is how far a set has its notes moved, in semitones.
$__cents = 0
def __moved(c) = c[:transpose] + c[:octave] * 12 + ((c[:cents] || 0) + $__cents) / 100.0

# __arg_bpm is the tempo that the times of a sound go by: with use_arg_bpm_scaling false they are seconds.
def __arg_bpm(c) = c[:seconds] ? 60.0 : c[:bpm]

# SYNTH_OPTS are the synth-specific options the voices read, as the event
# key each goes under.
SYNTH_OPTS = { detune: :det, divisor: :div, depth: :dep, vel: :vel, vibrato_rate: :vr, vibrato_depth: :vd,
               vibrato_delay: :vdl, vibrato_onset: :von, pulse_width: :pw, dpulse_width: :dpw }.freeze

# The voices ported straight from Sonic Pi's own designs
# (internal/synth/native.go) take their options by Sonic Pi's names.
# The ported synths, the notes they play when none is named, the defaults of
# their designs and the options that are lengths of time all come from Go
# (internal/synth/catalogue.go) when Ruby starts: see the "cat" message.
$__nat = {}
$__nnote = {}
$__ndef = {}
$__osym = {} # :o_cutoff for :cutoff, made once

# what play has made its own of, or is only for it to read
PLAY_DONE = %i[note amp pan on slide out_bus in_bus].to_h { |k| [k, true] }.freeze

# The mod_ synths sweep their note up by mod_range semitones on an
# oscillator (a pulse by default) one mod_phase beats long.
def __synth_opts(ev, synth, o, bpm, tm)
  if o.any? { |k, _| SYNTH_OPTS.key?(k) }
    SYNTH_OPTS.each { |k, d| ev[d] = o[k].to_f if o[k].is_a?(Numeric) }
  end
  # the voices are Sonic Pi's own designs and read every option by its name
  tm.own.each { |k, v| ev[$__osym[k] ||= :"o_#{k}"] = v * 60.0 / bpm unless o.key?(k) } if bpm != 60
  o.each do |k, val|
    next if PLAY_DONE.key?(k) || !(val.is_a?(Numeric) || val == true || val == false)
    val = val == true ? 1 : (val == false ? 0 : val)
    val = val.to_f * 60.0 / bpm if tm.beats.key?(k)
    ev[$__osym[k] ||= :"o_#{k}"] = val.to_f
  end
  return unless synth.start_with?("mod_")
  ev[:mr] = (o[:mod_range] || 5).to_f
  ev[:mp] = (o[:mod_phase] || 0.25).to_f * 60.0 / bpm
  ev[:mw] = (o[:mod_wave] || 1).to_i
  ev[:mpw] = (o[:mod_pulse_width] || 0.5).to_f
  ev[:moff] = (o[:mod_phase_offset] || 0).to_f
  ev[:minv] = o[:mod_invert_wave].to_f if o[:mod_invert_wave]
end

def play_chord(notes, *rest, **opts) = play(notes.to_a, *rest, **opts)

# These two sleep between notes, so a loop is often stopped in the middle
# of one. They walk the notes with while, not each: an exception that ends
# a replaced loop (__end_fiber) and passes over each on its way out leaves
# 23 KB behind for good in WebAssembly.
def play_pattern(notes, *rest, **opts) = play_pattern_timed(notes, 1, *rest, **opts)

# Each note is held for its time, up to the next. Where the set says something of its fades, the whole
# of it is as long as that instead, and where it says how long, it is that. A list is a value for each note.
FADES = %i[attack decay release attack_level decay_level sustain_level env_curve].freeze
def play_pattern_timed(notes, times, *rest, **opts)
  opts = rest.last.to_h.merge(opts) if rest.last.respond_to?(:to_h) && !rest.last.is_a?(Array)
  ts = times.is_a?(Numeric) ? [times] : times.to_a
  key = if opts.key?(:sustain) || opts.key?(:duration) then nil
        else FADES.any? { |k| opts.key?(k) } ? :duration : :sustain
        end
  lists = opts.select { |_, v| v.is_a?(Array) || v.is_a?(Ring) }
  ns = notes.to_a
  i = 0
  while i < ns.size
    t = ts[i % ts.size]
    o = lists.empty? ? opts.dup : opts.merge(lists.transform_values { |v| v.ring[i] })
    o[key] = t if key
    play(ns[i], **o)
    sleep t
    i += 1
  end
  nil
end

SAMPLE_EXT = /\.(wav|wave|aif|aiff|flac|ogg|oga|mp3)\z/i

# __sample_path? is true for a string that names a file or folder rather
# than filtering the built-in sample names.
def __sample_path?(s) = s.include?("/") || s.include?("\\") || s.start_with?("~") || s.match?(SAMPLE_EXT)

# __file_name is the name susynth gives a file in the samples folder: My Loop.wav is my_loop.
def __file_name(path) = path.tr("\\", "/").split("/").last.to_s.downcase.sub(SAMPLE_EXT, "").gsub(" ", "_").gsub("#", "_sharp_")

# __sample_file is the sample a file's path means: the person's own of its name, as a set has no files
# of its own. nil, and it is said, for one there is not: a sample of Sonic Pi's by that name is another sound.
def __sample_file(path)
  n = __file_name(path)
  return n if __own?(n)
  # a folder in the samples folder is one sample, and its files are that by their numbers
  bank = __file_name(path.tr("\\", "/").split("/")[-2].to_s)
  why = if path.match?(SAMPLE_EXT) && __own?(bank) then "susynth has the folder #{bank} as one sample, whose files are by their numbers: sample :#{bank}, 0 and so on"
        else "put it in susynth's samples folder#{__to_rename(n)}, and it plays as :#{__nameable(n)}"
        end
  __warn_once("smpp#{path}", "sample #{path.inspect}: a set reads no files: #{why}. It is silent")
  nil
end

def __own?(n) = $__own_sdur.key?(n) || ($__sampleset.key?(n) && !$__names[:samples].key?(n))

# __nameable is a name that susynth can give a sample: small letters, numbers, _ and -, 31 at the most.
def __nameable(n)
  return n if n.match?(/\A[a-z0-9][a-z0-9_-]{0,30}\z/)
  x = n.gsub(/[^a-z0-9-]+/, "_").gsub(/\A[_-]+|_+\z/, "")[0, 31]
  x.empty? ? "sample" : x
end
def __to_rename(n) = __nameable(n) == n ? "" : " by a name it can take, as #{__nameable(n)}"

# __sample_filter picks a built-in sample the way Sonic Pi's filters do:
# every string or symbol must be part of the name, a number picks the nth
# match and a proc (or lambda) narrows the list.
def __sample_filter(args)
  idx = 0
  list = $__samples.sort
  args.each do |a|
    case a
    when Numeric then idx = a.round
    when Symbol then list = list.select { |n| n == a.name }
    when String then list = list.select { |n| n.include?(a.downcase) }
    when Regexp then list = list.select { |n| n.match?(a) }
    when Proc then list = Array(a.call(list)).map(&:to_s)
    end
  end
  list.empty? ? nil : list[idx % list.size]
end

def __sample_picked(args)
  n = __sample_filter(args)
  __warn_once("smpf#{args.inspect}", "no sample matches #{args.map(&:inspect).join(', ')}; it is skipped") unless n
  n
end

def sample(name = nil, *rest, **opts, &blk)
  if blk
    node = sample(name, *rest, **opts)
    in_thread { blk.call(node) } if node
    return node
  end
  opts = __opts_given(rest, opts)
  rest = rest[..-2] if rest.last.is_a?(Hash)
  idx = rest.first.is_a?(Integer) ? rest.first : nil
  c = __ctx
  o = c[:smpdef].empty? ? opts : __opts_given([], c[:smpdef].merge(opts))
  return nil if __off?(o)
  o = o.compact if o.any? { |_, v| v.nil? }
  o = __lasting(o, 0) if o.key?(:duration)
  name = name.first if name.is_a?(Array) && name.size == 1
  # several names are to be all of them the sample's, as in Sonic Pi, which plays nothing then
  return __sample_picked([*name, *rest]) && nil if name.is_a?(Array) || (name.is_a?(Symbol) && rest.any? { |x| x.is_a?(Symbol) || x.is_a?(String) })
  case name
  when SusynthBuffer
    n = name.sample_name
  when Symbol
    n = name.to_s
    if !$__sampleset.key?(n) && $__buffers.key?(n)
      n = $__buffers[n].sample_name # a recording by its name: sample :take
    elsif !$__samples.empty? && !$__sampleset.key?(n)
      __warn_once("smp#{n}", "sample #{name.inspect} isn't in susynth; it is skipped")
      return nil
    end
  when String
    if __sample_path?(name) # a folder, and what to look for in it, too
      n = __sample_file(name) or return nil
    else
      n = __sample_picked([name] + rest) or return nil
      idx = nil
    end
  when nil
    return nil
  when Regexp
    return nil unless (n = __sample_picked([name] + rest))
    idx = nil
  else raise ArgumentError, "sample needs a name like :bd_haus or a path to a .wav file"
  end
  __silent("sample", n) unless $__silent.empty?
  __warn_once("outbus", "out_bus: / in_bus: aren't in susynth; the sound goes to the main mix") if o.key?(:out_bus) || o.key?(:in_bus)
  bpm = __arg_bpm(c)
  st, fi = __sample_region(o)
  player = __player_of(o)
  __check_options(player, "the sample #{n}", o)
  # the player has a pre_amp: before its compressor; susynth's own voice has none
  before = $__voices.empty? ? (o[:pre_amp] || 1).to_f : 1.0
  ev = { amp: (o[:amp] || 1).to_f * before, pan: (o[:pan] || 0).to_f, rate: __sample_rate(n, o, c[:bpm]) }
  ev[:st] = st.round(6) if st != 0
  ev[:fi] = fi.round(6) if fi != 1
  ev[:i] = idx if idx
  cut = o[:cutoff] || o[:lpf]
  ev[:cutoff] = cut.to_f if cut.is_a?(Numeric)
  ev[:hpf] = o[:hpf].to_f if o[:hpf].is_a?(Numeric)
  ev[:res] = o[:res].to_f if o[:res]
  # written out, not walked: this runs for every sample. A sample's envelope is in
  # seconds at any tempo, as in Sonic Pi
  ev[:a] = o[:attack].to_f if o.key?(:attack)
  ev[:d] = o[:decay].to_f if o.key?(:decay)
  ev[:s] = o[:sustain].to_f if o.key?(:sustain)
  ev[:r] = o[:release].to_f if o.key?(:release)
  ev.delete(:s) if ev[:s] && ev[:s] < 0 # sustain: -1 is Sonic Pi's "to the end"
  __warn_once("onsets", "#{ONSETS}; the whole sample plays") if o[:onset]
  ev[:bus] = __ctx[:bus] if __ctx[:bus]
  __sends(ev, __ctx)
  pitch = o[:pitch]
  # pitch_stretch: fits the sample to that many beats as beat_stretch: does,
  # and shifts the pitch back by as much as the speed moved it, so the
  # tempo changes and the pitch does not (a time-stretch, as in Sonic Pi)
  # stretch_mode: :tones or :beats does it a better way than grains: a
  # stretched copy of the sample is worked out once and played as it is.
  if (ps = o[:pitch_stretch]) && ps.to_f > 0 && (d = __sample_seconds(n))
    k = d / (ps.to_f * 60.0 / c[:bpm])
    if (mode = __stretch_mode(o[:stretch_mode])) > 0
      ev[:stk], ev[:stm] = k, mode
    elsif k > 0
      pitch = (pitch || 0).to_f - 12 * Math.log2(k)
    end
  elsif o[:stretch_mode]
    __warn_once("stmode", "stretch_mode: goes with pitch_stretch: (the beats to fit the sample to); alone it does nothing")
  end
  __fx(ev, bpm, sample: true, pitch: pitch)
  # the rest are the player's: how options slide, its filters' envelopes, norm:,
  # compress: and so on
  tm = __timed(player)
  o.each do |k, v|
    v = v ? 1 : 0 if v == true || v == false
    ev[:"o_#{k}"] = tm.beats.key?(k) ? v * 60.0 / bpm : v if v.is_a?(Numeric) && !SAMPLE_DONE.key?(k)
  end
  id = __node_id
  ev[:id] = id
  __slides(o, ev, tm, 60.0 / bpm, 1.0)
  $__loaded[n] ||= $__cur ? $__cur.time : 0.0
  __emit("s", n, ev)
  c[:last] = SusynthNode.new(:sample, n, nil, __told(id), -> { __args(ev) }).tap { |x| x.player = player }
end

# The options with which Sonic Pi has its plain player play a sample (simple_sampler_args in lang/sound.rb), which has
# fewer rules.
PLAIN = %i[amp amp_slide amp_slide_shape amp_slide_curve pan pan_slide pan_slide_shape pan_slide_curve cutoff cutoff_slide cutoff_slide_shape
           cutoff_slide_curve lpf lpf_slide lpf_slide_shape lpf_slide_curve hpf hpf_slide hpf_slide_shape hpf_slide_curve rate slide beat_stretch rpitch
           attack decay sustain release attack_level decay_level sustain_level env_curve on].to_h { |k| [k, true] }.freeze

def __player_of(o) = o.each_key.all? { |k| PLAIN.key?(k) } ? "basic_stereo_player" : "stereo_player"

# what sample has made its own of, or is only for it to read
SAMPLE_DONE = %i[amp pan cutoff lpf hpf res attack decay sustain release rate rpitch pitch start finish slice
                 num_slices onset beat_stretch pitch_stretch stretch_mode slide on out_bus in_bus].to_h { |k| [k, true] }.freeze

# __sample_region is the part of a sample to play, as fractions: start:,
# finish:, and slice: of num_slices: (16 by default).
def __sample_region(o)
  st = (o[:start] || 0).to_f
  fi = (o[:finish] || 1).to_f
  if o.key?(:slice) && !o[:slice].nil?
    n = (o[:num_slices] || 16).to_i
    n = 16 if n <= 0
    sl = o[:slice]
    sl = __ctx[:rng].rand_i!(n) if sl == :rand
    if sl.is_a?(Proc)
      sl = sl.call(Ring.new((0...n).map { |i| { start: i / n.to_f, finish: (i + 1) / n.to_f, index: i } }))
      sl = sl.first if sl.is_a?(Array) || sl.is_a?(Ring)
      raise ArgumentError, "slice: needs a number, or what gives { start: 0, finish: 0.125 }" unless sl.is_a?(Hash) && sl[:start].is_a?(Numeric) && sl[:finish].is_a?(Numeric)
      a, w = sl[:start].to_f, (sl[:finish] - sl[:start]).to_f
    else
      a, w = (sl.round % n).to_f / n, 1.0 / n
    end
    st, fi = a + st * w, a + fi * w
  end
  [st.clamp(0.0, 1.0), fi.clamp(0.0, 1.0)]
end

# __stretch_mode is stretch_mode: as the number the engine takes: 0 for
# grains (Sonic Pi's way), 1 for :tones, 2 for :beats.
def __stretch_mode(m)
  case m.to_s
  when "", "grain", "grains" then 0
  when "tones", "tone" then 1
  when "beats", "beat" then 2
  else raise ArgumentError, "stretch_mode: is :tones (melodies, chords, voices), :beats (drums) or :grain (as Sonic Pi does it), not #{m.inspect}"
  end
end

# __sample_rate is the speed to play at: rate:, rpitch: (semitones), and
# beat_stretch: (fit the whole sample to that many beats).
def __sample_rate(n, o, bpm)
  r = (o[:rate] || 1).to_f
  r *= 2**(o[:rpitch].to_f / 12) if o[:rpitch]
  bs = o[:beat_stretch] || o[:pitch_stretch]
  # a stretched copy plays at its own speed: it is already the right length
  bs = nil if o[:pitch_stretch] && !o[:beat_stretch] && __stretch_mode(o[:stretch_mode]) > 0
  if bs && bs.to_f > 0 && (d = __sample_seconds(n))
    r *= d / (bs.to_f * 60.0 / bpm)
  end
  r
end

# __off? is whether on: says that a thing is not to be.
def __off?(o) = !o[:on].nil? && !__true?(o[:on])

def __sample_seconds(name)
  name = name.to_s.sub(/\A:/, "")
  if name.start_with?("@rec") && (b = $__buffers.values.find { |x| x.sample_name == name })
    return b.seconds
  end
  # the person's own is the one that is meant; 0 is one whose length nobody knows
  d = $__own_sdur.fetch(name) { return $__sdur[name] }
  return d if d.positive?
  __warn_once("len#{name}", "how long the sample :#{name} is, its file does not say: what goes by its length (beat_stretch:, pitch_stretch:) does nothing, and sample_duration is 1")
  nil
end

# sample_duration is how many beats a sample plays for at the current bpm,
# with the same options sample takes.
def sample_duration(name = nil, *rest, **opts)
  opts = rest.first.merge(opts) if rest.first.is_a?(Hash)
  n = name
  n = __sample_path?(name) ? __sample_file(name) : __sample_filter([name] + rest) if name.is_a?(String)
  d = __sample_seconds(n.to_s) or return 1.0
  bpm = current_bpm
  o = __ctx[:smpdef].merge(opts)
  st, fi = __sample_region(o)
  r = __sample_rate(n, o, bpm).abs
  r = 1.0 if r.zero?
  secs = d * (fi - st).abs / r
  if o.key?(:sustain) && o[:sustain].to_f >= 0
    secs = [secs, o[:attack].to_f + o[:decay].to_f + o[:sustain].to_f + o[:release].to_f].min
  end
  __ctx[:seconds] ? secs : secs * bpm / 60.0
end
# Nothing is to be loaded here before it plays. Which samples a set has loaded, or played, is kept for sample_loaded?:
# from when, as one that is played is loaded beside the set, in Sonic Pi.
$__loaded = {}
def __sample_name(s) = s.to_s.sub(/\A:/, "")
def load_sample(*a) = load_samples(*a)
def load_samples(*a) = a.flatten.each { |s| $__loaded[__sample_name(s)] = -1.0 } && nil
def sample_free(*a) = a.flatten.each { |s| $__loaded.delete(__sample_name(s)) } && nil
def sample_free_all = $__loaded.clear && nil
def sample_loaded?(s = nil, *_a) = (at = $__loaded[__sample_name(s)]) ? $__cur.nil? || $__cur.time > at : false

$__node_id = 0
def __node_id = ($__node_id += 1)

# __slides adds the slide times (in seconds) a sound starts with or a
# control asks for: note_slide: (nsl), amp_slide: (asl), pan_slide: (psl),
# cutoff_slide: (cusl), rate_slide: (rsl). slide: sets each that goes by the tempo in
# this sound. beat is how long a beat is, and slide what slide: is a number of: seconds as
# a sound starts, and beats in control, as in Sonic Pi. Written out, not walked from a
# table: this runs for every note.
SLIDE_KEYS = { note_slide: :nsl, amp_slide: :asl, pan_slide: :psl, cutoff_slide: :cusl, rate_slide: :rsl }.freeze
def __slides(o, ev, tm, beat, slide)
  if (v = o[:slide]).is_a?(Numeric)
    tm.slides.each { |k| ev[SLIDE_KEYS[k] || ($__osym[k] ||= :"o_#{k}")] = v.to_f * slide unless o.key?(k) }
  end
  ev[:nsl] = v.to_f * (tm.beats.key?(:note_slide) ? beat : 1.0) if (v = o[:note_slide])
  ev[:asl] = v.to_f * (tm.beats.key?(:amp_slide) ? beat : 1.0) if (v = o[:amp_slide])
  ev[:psl] = v.to_f * (tm.beats.key?(:pan_slide) ? beat : 1.0) if (v = o[:pan_slide])
  ev[:cusl] = v.to_f * (tm.beats.key?(:cutoff_slide) ? beat : 1.0) if (v = o[:cutoff_slide])
  ev[:rsl] = v.to_f * (tm.beats.key?(:rate_slide) ? beat : 1.0) if (v = o[:rate_slide])
end

def __args(ev) = __options(ev).transform_keys(&:to_sym)

# What Sonic Pi lets each option be (ranges.txt): by the synth, stereo_player for a sample, or an effect with fx_
# before its name; then by the option.
$__ranges = {}

def __rules(name, k) = $__ranges.dig(name, k == :cutoff && name.end_with?("_player") ? :lpf : k)

# __fault is what is wrong with an option by Sonic Pi's rules, in words, or nil.
def __fault(name, k, v, all = {}, change: false)
  return ("0 or above" if v.is_a?(Numeric) && v.negative?) if k.end_with?("_slide")
  if !change && name.end_with?("_player") && v.is_a?(Numeric) && (%i[beat_stretch pitch_stretch].include?(k) || (k == :num_slices && all[:slice]))
    return (k == :num_slices ? v.round : v).positive? ? nil : "above 0"
  end
  rules = __rules(name, k) or return
  v = v == true ? 1 : (v == false ? 0 : v)
  return unless v.is_a?(Numeric)
  rules.each do |kind, a, b|
    case kind
    when "fixed" then return FIXED if change
    when ">=" then return "#{a.zero? ? "0 or above" : "#{a} or above"}" if v < a
    when ">" then return "above #{a}" if v <= a
    when "<=" then return "#{b} at the most" if v > b
    when "<" then return "below #{b}" if v >= b
    when ".." then return "from #{a} to #{b}" unless v.between?(a, b)
    when "<>" then return "between #{a} and #{b}" unless v > a && v < b
    when "one" then return "one of #{a.join(", ")}" unless a.include?(v)
    when "not" then return "not #{a}" if v == a
    when "or" then return "0 or above, or #{a}" if v.negative? && v != a
    when "with" then return "with #{a}: #{b} at the most" if all[a.to_sym].is_a?(Numeric) && v + all[a.to_sym] > b
    end
  end
  nil
end

# Sonic Pi stops the thread at an option that is out of its range. Here the set plays on with it, and is told,
# once for each; with use_arg_checks true it is as there, and with false nobody is told.
PLAYS_ON = "Sonic Pi ends the loop there; here it plays on"
FIXED = "fixed"
def __faulty(k, v, called, fault)
  return "#{k}: of #{called} cannot be changed while it sounds" if fault == FIXED
  "#{k}: #{v} for #{called} is out of its range, which is #{fault}"
end
def __check_options(name, called, o, change: false)
  checks = __ctx[:checks]
  return if checks == false || !$__ranges.key?(name) || __silent?($__cur)
  o.each do |k, v|
    next unless (fault = __fault(name, k, v, o, change: change))
    raise ArgumentError, __faulty(k, v, called, fault) if checks
    __warn_once("range #{name} #{k}", "#{__faulty(k, v, called, fault)}. #{PLAYS_ON}")
  end
end
def use_arg_checks(on = true) = __top_set(:checks, !!on)
def with_arg_checks(on = true, &blk) = __with(:checks, !!on, &blk)

# control changes a sound that is playing: its note, amp, pan, cutoff or
# (for a sample) rate, gliding over the *_slide time.
def control(node = :__last, *rest, **opts)
  opts = __opts_given(rest, opts)
  node = __ctx[:last] if node == :__last # the last sound of the thread, or of the one it began in
  return nil if node.nil? || __off?(opts)
  return node.to_a.each { |x| control(x, **opts) } if node.is_a?(Array) || node.is_a?(Ring)
  return nil if !node.is_a?(SusynthNode) || node.gone
  if node.kind == :fx && node.unit?
    num = opts.select { |_, v| v.is_a?(Numeric) || v == true || v == false }
    num = num.transform_values { |v| v == true ? 1 : (v == false ? 0 : v.to_f) }
    node.opts&.merge!(opts)
    __check_options("fx_#{node.name}", "the effect :#{node.name}", num, change: true)
    __fx_change(node.fx, num, __ctx[:bpm]) if $__cur && !__silent?($__cur)
    return node
  end
  if node.kind == :fx
    # the effect's new settings apply to the sounds that start from now on
    node.opts&.merge!(opts.reject { |k, _| k.to_s.end_with?("_slide") })
    return nil
  end
  th = __need_thread("control")
  bpm = th.ctx[:bpm] # use_arg_bpm_scaling is of what a sound begins with, and not of its changes, as in Sonic Pi
  ev = {}
  notes = opts[:notes] || (opts.key?(:note) ? opts[:note] || :r : nil)
  notes = (notes.is_a?(Array) || notes.is_a?(Ring) ? notes.to_a : [notes]).map { |x| x == :r || x == :rest ? 0 : (x = note(x)) && __tuned(x + __moved(th.ctx) + opts[:pitch].to_f, th.ctx) }
  if node.kind == :chord && opts.key?(:amp) && notes.any?
    opts = opts.merge(amp: opts[:amp].to_f / [node.ids.size, 1].max)
  end
  %i[amp pan cutoff rate].each { |k| ev[k] = opts[k].to_f if opts.key?(k) && opts[k].is_a?(Numeric) }
  tm = __timed(node.player || node.name.to_s)
  opts.each do |k, v|
    next if !v.is_a?(Numeric) || %i[note notes on slide amp pan cutoff rate].include?(k)
    ev[:"o_#{k}"] = tm.beats.key?(k) ? v * 60.0 / bpm : v
  end
  __slides(opts, ev, tm, 60.0 / bpm, 60.0 / bpm)
  __check_options(node.player || node.name.to_s, node.kind == :sample ? "the sample #{node.name}" : ":#{node.name}", opts, change: true)
  # the notes of a chord go to those of the new one, in their order and round again
  node.ids.each_with_index do |id, i|
    one = ev.merge(id: id)
    n = notes[i % notes.size]
    one[:n] = n.to_f if n
    __emit("c", node.name, one) if one.size > 1
  end
  node
end

# ---- MIDI -------------------------------------------------------------------
# From Sonic Pi's app/server/ruby/lib/sonicpi/lang/midi.rb: what each word takes, and
# what it sends. Each message goes to susynth, which sends it at its moment to the MIDI
# output in Settings, and to no other whatever port: says.

# __midi_args is a word's values, and its options over the defaults of use_midi_defaults.
def __midi_args(args, o)
  hashes, values = args.partition { |x| x.is_a?(Hash) }
  call = hashes.reduce({}) { |a, h| a.merge(h.to_h { |k, v| [k.to_sym, v] }) }.merge(o)
  [values, (__ctx[:middef] || {}).merge(call), call]
end

def __midi_on?(o) = !(o.key?(:on) && [nil, false, 0].include?(o[:on]))

# __midi_channels are the channels named, from 0: a number, a list of them, or "*" for all.
def __midi_channels(c)
  list = c.is_a?(Array) || c.is_a?(Ring) ? c.to_a : [c || 1]
  return (0..15).to_a if list.any? { |x| x.to_s == "*" }
  list.map { |x| x.to_i.clamp(1, 16) - 1 }.uniq
end

def __midi_port(o)
  ports = o[:port]
  ports = (ports.is_a?(Array) || ports.is_a?(Ring) ? ports.to_a : [ports]).compact.map(&:to_s)
  ports.include?("*") ? "" : ports.join(", ")
end

def __midi7(v) = note(v).to_f.round.clamp(0, 127)

# __midi_num is a value from 0 to 127 as the options or the call have it, or as a share of 1.
def __midi_num(v, o, names, shares)
  v = names.filter_map { |n| o[n] }.first || v
  return __midi7(v) if v
  (f = shares.filter_map { |n| o[n] }.first) ? (f.to_f * 127).round.clamp(0, 127) : 127
end
def __midi_vel(v, o) = __midi_num(v, o, %i[velocity vel], %i[velocity_f vel_f])
def __midi_val(v, o) = __midi_num(v, o, %i[value val], %i[value_f val_f])

# __midi_key is the key of a note, moved as play's is.
def __midi_key(n, o)
  n = o[:note] if n.nil?
  n = n.to_a.first if (n.is_a?(Array) || n.is_a?(Ring)) && n.to_a.size == 1
  c = __ctx
  (note(n) + c[:transpose] + c[:octave] * 12 + o[:pitch].to_f).round.clamp(0, 127)
end

# __midi gives a message, for each channel where it is one to a channel.
def __midi(o, status, *data, channels: nil, delay: 0.0, pairs: nil, off: false)
  (channels || [0]).each_with_index do |ch, i|
    ev = { bytes: [status + ch, *data], port: __midi_port(o) }
    ev.update(pair: pairs[i], off: off) if pairs
    __emit("m", "midi", ev, delay)
  end
  nil
end

def __midi_note(status, args, o)
  (n, vel), o = __midi_args(args, o)
  return nil if rest?(n) && !(n.nil? && o[:note]) || !__midi_on?(o)
  __midi(o, status, __midi_key(n, o), __midi_vel(vel, o), channels: __midi_channels(o[:channel] || o[:chan]))
end
def midi_note_on(*args, **o) = __midi_note(0x90, args, o)
def midi_note_off(*args, **o) = __midi_note(0x80, args, o)

# midi is a note and, a hundredth of a beat before sustain: is over, its end.
def midi(*args, **o)
  (n, vel), o = __midi_args(args, o)
  return nil if rest?(n) && !(n.nil? && o[:note]) || !__midi_on?(o)
  return midi_all_notes_off(o) if n == :off
  th = __need_thread("midi")
  key, chans = __midi_key(n, o), __midi_channels(o[:channel] || o[:chan])
  pairs = chans.map { [false] } # whether the note was given: then its end is too, whatever comes between
  held = [(o[:sustain] || 1).to_f - 0.01, 0.0].max * 60.0 / th.ctx[:bpm]
  __midi(o, 0x90, key, __midi_vel(vel, o), channels: chans, pairs: pairs)
  __midi(o, 0x80, key, (o[:release_velocity] || 127).round.clamp(0, 127), channels: chans, pairs: pairs, off: true, delay: held)
end

def __midi_two(status, args, o)
  (n, v), o = __midi_args(args, o)
  return nil if rest?(n) || !__midi_on?(o)
  __midi(o, status, __midi7(n), __midi_val(v, o), channels: __midi_channels(o[:channel] || o[:chan]))
end
def midi_cc(*args, **o) = __midi_two(0xB0, args, o)
def midi_poly_pressure(*args, **o) = __midi_two(0xA0, args, o)

def midi_channel_pressure(*args, **o)
  v, o = __midi_args(args, o)
  return nil if !v.empty? && rest?(v[0]) || !__midi_on?(o)
  __midi(o, 0xD0, __midi_val(v[0], o), channels: __midi_channels(o[:channel] || o[:chan]))
end

def midi_pc(*args, **o)
  v, o = __midi_args(args, o)
  return nil if v[0].nil? || !__midi_on?(o)
  __midi(o, 0xC0, __midi7(v[0]), channels: __midi_channels(o[:channel] || o[:chan]))
end
alias midi_program_change midi_pc

# midi_pitch_bend takes 0 to 1, where 0.5 is no bend, or delta_midi: 0 to 16383
def midi_pitch_bend(*args, **o)
  v, o = __midi_args(args, o)
  return nil if !v.empty? && rest?(v[0]) || !__midi_on?(o)
  d = o[:delta_midi]&.round || ((o[:delta] || o[:val_f] || v[0] || 0.5).to_f.clamp(0.0, 1.0) * 16383).round
  d = d.clamp(0, 16383)
  __midi(o, 0xE0, d & 0x7F, d >> 7, channels: __midi_channels(o[:channel] || o[:chan]))
end

# These go to every channel, unless the call itself names one.
def __midi_clear(control, value, o, call)
  __midi(o, 0xB0, control, value, channels: __midi_channels(call[:channel] || call[:chan] || "*")) if __midi_on?(o)
end
def midi_sound_off(*args, **o) = __midi_args(args, o).then { |_, all, call| __midi_clear(120, 0, all, call) }
def midi_all_notes_off(*args, **o) = __midi_args(args, o).then { |_, all, call| __midi_clear(123, 0, all, call) }
def midi_reset(*args, **o)
  v, all, call = __midi_args(args, o)
  __midi_clear(121, __midi7(all[:value] || all[:val] || v[0] || 0), all, call)
end

def __midi_control(control, value, o)
  __midi(o, 0xB0, control, value, channels: __midi_channels(o[:channel] || o[:chan])) if __midi_on?(o)
end
def midi_local_control_off(*args, **o) = __midi_control(122, 0, __midi_args(args, o)[1])
def midi_local_control_on(*args, **o) = __midi_control(122, 127, __midi_args(args, o)[1])
def midi_mode(*args, **o)
  v, o = __midi_args(args, o)
  mode = o[:mode] || v[0] || :omni_off
  control = { omni_off: 124, omni_on: 125, mono: 126, poly: 127 }[mode] or
    raise "Unknown special mode for midi_mode: #{mode.inspect}. Expected one of: :omni_off, :omni_on, :mono or :poly."
  __midi_control(control, mode == :mono ? (o[:num_chans] || 16).to_i.clamp(0, 127) : 0, o)
end

def __midi_time(status, args, o)
  o = __midi_args(args, o)[1]
  __midi(o, status) if __midi_on?(o)
end
def midi_clock_tick(*args, **o) = __midi_time(0xF8, args, o)
def midi_start(*args, **o) = __midi_time(0xFA, args, o)
def midi_continue(*args, **o) = __midi_time(0xFB, args, o)
def midi_stop(*args, **o) = __midi_time(0xFC, args, o)

# midi_clock_beat is the 24 ticks of a beat, or of so many beats, evenly over it.
def midi_clock_beat(*args, **o)
  v, o = __midi_args(args, o)
  return nil unless __midi_on?(o)
  th = __need_thread("midi_clock_beat")
  long = (o[:duration] || v[0] || 1).to_f * 60.0 / th.ctx[:bpm]
  24.times { |i| __midi(o, 0xF8, delay: long * i / 24) }
  nil
end

# midi_raw is a message as its numbers. susynth looks at them, and sends one whole message.
def midi_raw(*args, **o)
  v, o = __midi_args(args, o)
  __emit("m", "midi", { bytes: v.first(4).map { |x| x.to_f.round }, port: __midi_port(o) }) if __midi_on?(o)
  nil
end
def midi_sysex(*_args, **_o)
  __undone("sysex", "midi_sysex is not sent: it can change what an instrument has stored")
  nil
end

def use_midi_defaults(*args, **o) = __top_set(:middef, __midi_args(args, o)[2])
def use_merged_midi_defaults(*args, **o) = __top_set(:middef, __midi_args(args, o)[1])
def with_midi_defaults(*args, **o, &blk) = __with(:middef, __midi_args(args, o)[2], &blk)
def with_merged_midi_defaults(*args, **o, &blk) = __with(:middef, __midi_args(args, o)[1], &blk)
def current_midi_defaults = (__ctx[:middef] || {}).dup
%i[midi_devices midi_ports].each { |m| define_method(m) { |*_a, **_o| nil } }

# ---- OSC ------------------------------------------------------------------------
# osc sends an OSC message on time, as Sonic Pi does. The sandbox has no network: the
# message goes to susynth, which sends it at its moment, to this computer or to
# the one address that the person allows. use_osc / with_osc say where to. Sonic Pi's default is
# its own port, 4560 on this computer, where the message comes back to the set as a cue
# ("/osc:127.0.0.1:4560/trigger/kick"): here too, and nothing is sent for that.
OSC_OWN = ["localhost", 4560].freeze
def __osc_own?(host, port) = port == OSC_OWN[1] && %w[localhost 127.0.0.1 ::1].include?(host)

def __osc_to(host, port)
  h = host.to_s.strip
  if h.count(":") == 1 || h.include?("]:") # host:port
    h, _, port = h.rpartition(":")
  end
  h = h[1..-2] if h.start_with?("[") && h.end_with?("]")
  p = port.to_i
  raise ArgumentError, "OSC port #{port.inspect} is not a port number" unless p.between?(1, 65535)
  raise ArgumentError, "OSC host #{host.inspect} is not a host name" unless h.match?(/\A[A-Za-z0-9.\-:]+\z/)
  [h, p]
end

def __osc_values(args)
  args.map do |x|
    case x
    when Integer then { "type" => "int", "number" => x }
    when Float, Rational
      raise ArgumentError, "OSC cannot send #{x}" unless x.to_f.finite?
      { "number" => x.to_f }
    when String, Symbol then { "type" => "text", "text" => x.to_s.scrub }
    when true, false then { "type" => x.to_s }
    else raise ArgumentError, "OSC takes numbers, texts, true and false, and not #{x.inspect[0, 40]}"
    end
  end
end

def __osc_send(host, port, path, args)
  th = __need_thread("osc")
  path = path.to_s
  raise ArgumentError, "an OSC address starts with /, like \"/trigger/kick\"" unless path.start_with?("/")
  values = __osc_values(args)
  return nil if __silent?(th)
  if __osc_own?(host, port)
    $__work += 1
    __ext_cue("/osc:127.0.0.1:#{port}#{path}", th.time, args)
    return nil
  end
  __emit("osc", path, { values: values, port: host.include?(":") ? "[#{host}]:#{port}" : "#{host}:#{port}" })
  nil
end

def use_osc(host, port = 4560, &blk)
  raise ArgumentError, "use_osc does not take a block, use with_osc" if blk
  __top_set(:osc, __osc_to(host, port))
end

def with_osc(host, port = 4560, &blk) = __with(:osc, __osc_to(host, port), &blk)
def current_osc = (__ctx[:osc] || OSC_OWN).dup

def osc(path, *args)
  h, p = __ctx[:osc] || OSC_OWN
  __osc_send(h, p, path, args)
end

def osc_send(host, port, path, *args) = __osc_send(*__osc_to(host, port), path, args)

# Incoming OSC and MIDI become cues, as in Sonic Pi: susynth-sonicpi hands each one
# over with the time it should be heard, and it wakes the threads that sync
# on its path, also by pattern (sync "/osc*/trigger/kick"). get reads the
# last value of a path the same way.

def __ext_cue(path, t, val)
  path = path.to_s
  # the section keys: /susynth/section/<name>/<end|bar>/<hold|go>
  if path.start_with?("/susynth/section/")
    _, _, _, name, at, hold = path.split("/")
    begin
      if name == "hold" # hold or let go of the section playing
        if (s = $__song)
          s[:hold] = !s[:hold]
          s[:goto] = nil
        end
      else
        goto_section(name, at: at || "end", hold: hold == "hold")
      end
    rescue ArgumentError => e
      __said(e.message)
    end
    return
  end
  # two at one time are in the order they came
  __tell_event(path, SusynthTold.new([(t * 1e9).round, 0, OUTSIDE, $__came_in = ($__came_in || 0) + 1], t, val, __grid_beat(t), :link))
end

%i[use_debug use_timing_guarantees use_real_time use_sched_ahead_time
   set_sched_ahead_time! set_audio_latency!].each do |m|
  define_method(m) { |*_a, **_o| nil }
end

def use_cue_logging(on = true, &blk)
  return ($__cue_log = !!on) && nil unless blk
  old = $__cue_log
  $__cue_log = !!on
  begin
    blk.call
  ensure
    $__cue_log = old
  end
  nil
end

def set(k, v)
  th = __need_thread("set")
  path = __cue_path(k, "set")
  if __silent?(th) then __put_event(path, SusynthTold.new(__place(th), th.time, v, th.beat, th.ctx[:bpm]))
  else __cue(path, v, 0)
  end
  th.told += 1
  v
end

# get is the last that was told up to where the thread is; get[:a] is get(:a).
def get(*args, default: nil)
  return SusynthGet if args.empty?
  e = get_event(args[0])
  e ? e.val : args.fetch(1, default)
end

def get_event(name, *_a)
  here = $__cur ? __place($__cur) : [Float::INFINITY]
  __lists(__paths(name)).filter_map { |l| (i = l.bsearch_index { |x| (x.at <=> here).positive? } || l.size).positive? && l[i - 1] }.max_by(&:at)
end
SusynthGet = Object.new
def SusynthGet.[](*a) = Object.send(:get, *a)

def define(name, &blk)
  raise ArgumentError, "define needs a name and a do ... end block" unless blk
  Object.send(:define_method, name.to_sym, &blk)
  Object.send(:private, name.to_sym)
  nil
end

def puts(*a)
  return nil if __silent?($__cur)
  __said(a.map(&:inspect).join(" "))
  nil
end

def print(*a) = puts(*a)

def p(*a)
  __said(a.map(&:inspect).join(" ")) unless __silent?($__cur)
  a.size <= 1 ? a.first : a
end

# ---- the rest of Sonic Pi's language ---------------------------------------------
#
# Sonic Pi adds a few methods to Ruby's own classes, and has many functions
# that only matter with its own app (MIDI devices, recording, Ableton Link).
# Those run here as harmless no-ops, so code written for Sonic Pi carries on.

class String
  def ring = Ring.new(chars)
  def tick(*a, **o) = ring.tick(*a, **o)
  def look(*a, **o) = ring.look(*a, **o)
  def shuffle = chars.shuffle.join
end

class Symbol
  def ring = to_s.ring
  def shuffle = to_s.shuffle.to_sym
  def +(o) = rest? ? self : note(self) + (o.is_a?(Symbol) ? note(o) : o)
  def -(o) = rest? ? self : note(self) - (o.is_a?(Symbol) ? note(o) : o)
  def to_f = rest? ? 0.0 : note(self).to_f
  def to_i = to_f.to_i
  def rest? = self == :r || self == :rest
end

class NilClass
  def +(_o) = nil
  def -(_o) = nil
end

class Float
  def times(&blk)
    return to_enum(:times) unless blk
    to_i.times { |i| blk.call(i.to_f) }
    self
  end
end

class Numeric
  # Sonic Pi's max and min bound a number; Ruby has no Numeric#max.
  def max(o) = self <= o ? self : o
  def min(o) = self >= o ? self : o
end

class Array
  def pick(n = nil, *opts)
    n, opts = nil, [n] unless n.nil? || n.is_a?(Numeric)
    skip = opts.first.is_a?(Hash) ? opts.first[:skip].to_i : 0
    skip.times { choose }
    Array.new((n || 1).to_i) { choose }
  end
  # inside running code, shuffle and sample use the thread's own random
  # numbers, so every run of the same code sounds the same
  alias_method :__orig_shuffle, :shuffle
  alias_method :__orig_sample, :sample
  def shuffle(*a, **o) = $__cur && a.empty? && o.empty? ? __ctx[:rng].shuffle(self) : __orig_shuffle(*a, **o)
  def sample(*a, **o) = $__cur && a.empty? && o.empty? ? self[__ctx[:rng].rand!(size).to_i] : __orig_sample(*a, **o)
end

class Ring
  def ramp = Ramp.new(to_a)
  def pick(n = nil, *opts) = Ring.new(to_a.pick(n, *opts))
  def notes = like(to_a.map { |x| note(x) })
end

# A tune upside down, about a note.
module Enumerable
  def invert_around(n)
    about = note(n) or raise ArgumentError, "invert_around needs a note, and not a rest"
    Ring.new(to_a.map { |x| (x = note(x)) && 2 * about - x })
  end
end

# A ramp is a ring that stops at its last value instead of wrapping round.
class Ramp < Ring
  def at(i) = i.to_i.clamp(0, size - 1)
  def word = "ramp"
end

def ramp(*a) = Ramp.new(a)
def vector(*a) = a.freeze
def map(*a, **kw) = (a.first.is_a?(Hash) ? a.first : {}).merge(kw)
def rest?(n) = n.nil? || n == :r || n == :rest
def inc(n) = n + 1
def dec(n) = n - 1
# below 0, the one is the other: doubles(4, -3) halves
def doubles(start, num = 1) = num.negative? ? halves(start, -num) : Ring.new(Array.new(num.to_i) { |i| start * 2.0**i })
def halves(start, num = 1) = num.negative? ? doubles(start, -num) : Ring.new(Array.new(num.to_i) { |i| start / 2.0**i })
def octs(start, num_octaves = 1) = Ring.new(Array.new(num_octaves.to_i) { |i| note(start) + 12 * i })
def note_range(low, high, pitches: nil, **_o)
  lo, hi = note(low), note(high)
  lo, hi = hi, lo if lo > hi
  pcs = pitches && pitches.to_a.map { |x| note(x) % 12 }
  Ring.new((lo.ceil..hi.floor).select { |x| pcs.nil? || pcs.include?(x % 12) })
end
def math_scale(v, lo, hi, nlo, nhi) = nlo + (v - lo).to_f * (nhi - nlo) / (hi - lo)
def pitch_to_ratio(m) = 2.0**(m.to_f / 12)
def ratio_to_pitch(r) = 12 * Math.log2(r.to_f)
def rdist(width, centre = 0, **_o) = centre + rrand(-width, width)
def rand_back(n = 1) = (__ctx[:rng].idx -= n) && __ctx[:rng].peek
def rand_i_look(*a) = (r = rand_i(*a)) && rand_back && r
# tuplets plays each of a list, one a beat (duration:), and a list in it in the time of one beat for each of its own.
def tuplets(list, duration: 1, swing: 0, swing_pulse: 2, swing_offset: 0, **_o, &blk)
  raise ArgumentError, "tuplets needs a do ... end block" unless blk
  list.to_a.each do |el|
    if el.is_a?(Array) || el.is_a?(Ring)
      els = el.to_a
      __denser(els.size) do
        els.each_with_index do |x, i|
          swung = (els.size % swing_pulse).zero? && ((i + swing_offset + 1) % swing_pulse).zero?
          time_warp(swung ? swing * els.size : 0) { blk.call(x) }
          sleep duration
        end
      end
    else
      time_warp { blk.call(el) }
      sleep duration
    end
  end
  nil
end

# time_warp plays its block a little earlier or later (in beats) without
# moving the thread's own time.
def time_warp(times = 0, params = nil, &blk)
  raise ArgumentError, "time_warp needs a do ... end block" unless blk
  th = __need_thread("time_warp")
  had = params
  times = [times] if times.is_a?(Numeric)
  params ||= times
  ps = params.to_a
  base, beat, old, deltas, synced = th.time, th.beat, th.ctx[:warp], th.deltas, th.synced
  th.ctx[:warp] = true
  times.to_a.each_with_index do |d, i|
    __later(th, d.to_f)
    th.synced = nil
    case blk.arity
    when 0 then blk.call
    when 1 then blk.call(ps[i % ps.size])
    when 3 then blk.call(d, ps[i % ps.size], i)
    else blk.call(d, had ? ps[i % ps.size] : i)
    end
    th.time, th.beat = base, beat
  end
  nil
ensure
  if th
    th.time, th.beat, th.deltas, th.synced = base, beat, deltas, synced
    th.ctx[:warp] = old
  end
end

def with_swing(*args, shift: 0.1, pulse: 4, tick: :swing, offset: 0, **_o, &blk)
  raise ArgumentError, "with_swing needs a do ... end block" unless blk
  shift, pulse, tick, offset = [shift, pulse, tick, offset].each_with_index.map { |v, i| args[i] || v }
  raise ArgumentError, "with_swing needs a shift: that is a number, and a pulse: above 0" unless shift.is_a?(Numeric) && pulse.is_a?(Numeric) && pulse.positive?
  if ((tick_counter_advance(tick.to_sym) + offset.round) % pulse).zero?
    time_warp(shift) { blk.call }
  else
    blk.call
  end
  nil
end

# These go on top of the tempo, whatever it is set to then, as density does.
def use_bpm_mul(m)
  __above_0("use_bpm_mul", m)
  __density(c = __ctx, c[:density] * m)
  __tempo(c[:bpm]) if $__cur&.kind == :run
  nil
end

def with_bpm_mul(m, &blk)
  __above_0("with_bpm_mul", m)
  raise ArgumentError, "with_bpm_mul needs a do ... end block" unless blk
  __denser(m, &blk)
end

def __above_0(word, m)
  raise ArgumentError, "#{word} needs a number above 0" unless m.is_a?(Numeric) && m.positive?
end

def __sample_bpm(name, beats)
  name = __sample_file(name) if name.is_a?(String) && __sample_path?(name)
  (d = name && __sample_seconds(name)) ? beats.to_f * 60.0 / d : current_bpm
end
def use_sample_bpm(name, num_beats: 1, **_o) = use_bpm(__sample_bpm(name, num_beats))
def with_sample_bpm(name, num_beats: 1, **_o, &blk) = with_bpm(__sample_bpm(name, num_beats), &blk)
def with_merged_sample_defaults(**o, &blk) = __with(:smpdef, __ctx[:smpdef].merge(o), &blk)
def current_octave = __ctx[:octave]
def current_synth_defaults = __ctx[:sdef]
def current_sample_defaults = __ctx[:smpdef]
def current_beat_duration = 60.0 / current_bpm
def current_bpm_mode = __ctx[:link] || __ctx[:unset] ? :link : current_bpm
def current_random_seed = __ctx[:rng].idx + __ctx[:rng].seed
def current_random_source = __ctx[:rng].src
def current_sched_ahead_time = 0.5
def current_time = Time.at(0) + ($__cur ? $__cur.time : 0)
def current_debug = false
def current_arg_checks = __ctx[:checks] != false
def current_cent_tuning = __ctx[:cents] || 0
def current_volume = 1
def current_drive = 0
# SPVersion is what version gives: its parts, and a word for it.
SPVersion = Struct.new(:major, :minor, :patch) do
  include Comparable
  def <=>(other) = to_a <=> other.to_a
  def to_s = "v#{major}.#{minor}#{".#{patch}" unless patch.zero?}"
  alias_method :inspect, :to_s
end
def version = SPVersion.new(5, 1, 0)
def status = {}
def block_slept?(&blk) = block_duration(&blk).positive?

def block_duration(&blk) # in seconds
  th = __need_thread("block_duration")
  t0 = th.time
  blk.call
  th.time - t0
end

# __apart runs a block as a thread of its own would, with its own settings and chances, and gives what it gives.
# What it sleeps is not waited for.
def __apart(&blk)
  return blk.call unless (th = $__cur)
  ctx, time, beat = th.ctx, th.time, th.beat
  th.starts += 1
  th.ctx = __inherit(ctx, ctx[:rng].child).merge(warp: true)
  blk.call
ensure
  th.ctx, th.time, th.beat = ctx, time, beat if th
end

# defonce runs its block the first time only and keeps the answer.
$__defonce = {}
def defonce(name, override: false, &blk)
  key = name.to_sym
  $__defonce[key] = __apart(&blk) if override || !$__defonce.key?(key)
  val = $__defonce[key]
  Object.send(:define_method, key) { |*_a| val }
  Object.send(:private, key)
  nil
end
def ndefine(name, &blk) = define(name, &blk)

def comment(*_a) = nil
def uncomment(*_a, &blk) = blk&.call

RANDOM_SOURCES = %w[white pink light_pink dark_pink perlin].freeze
def __random_source(t)
  return t.to_sym if RANDOM_SOURCES.include?(t.to_s)
  raise ArgumentError, "invalid noise type '#{t}' - please use one of :white, :pink, :light_pink, :dark_pink or :perlin instead"
end
def use_random_source(t) = (__ctx[:rng].src = __random_source(t)) && nil
def with_random_source(t, &blk)
  r = __ctx[:rng]
  old = r.src
  r.src = __random_source(t)
  blk.call
ensure
  r.src = old if r
end

def kill(node = nil, **_o)
  gone = node.is_a?(SusynthNode) && node.gone
  node.gone = true if node.is_a?(SusynthNode)
  return nil if gone
  return __kill_named(node) if node.is_a?(Symbol) || node.is_a?(String)
  return nil unless node.is_a?(SusynthNode) && $__cur
  return (__fx_change(node.fx, { kill: 1 }, 60.0) unless __silent?($__cur)) if node.kind == :fx && node.unit?
  node.ids.each { |id| __emit("c", node.name, { id: id, o_kill: 1 }) }
  nil
end

# track_level, track_filter and track_mute do in code what the live keys do
# to a track (Alt+- and =, Alt+, and ., Alt+u), at the time the code reaches.
# They are susynth's own (Sonic Pi has no track mixer); Alt+w writes the
# moves played live as code that uses them.
def __track_ctl(name, op, v)
  n = name.to_s.sub(/\A:/, "")
  raise ArgumentError, "a track control needs a live_loop or thread name" if n.empty?
  __emit("t", n, { op => v.to_f })
  nil
end
# __glide takes a control to a value: at once, or, with over (in beats),
# in small steps from where it was last put. It is how over: and the
# mixer's *_slide: work, and what Alt+w writes for a knob that was swept.
$__glide_from = {}
def __glide(key, to, over, &set)
  from = $__glide_from[key]
  $__glide_from[key] = to
  raise ArgumentError, "over: is a time in beats, not #{over.inspect}" unless over.nil? || over.is_a?(Numeric)
  if over.nil? || over <= 0 || from.nil? || from == to
    set.call(to)
    return nil
  end
  steps = (over * 8).ceil.clamp(1, 512)
  in_thread do
    steps.times do |i|
      sleep over.to_f / steps
      set.call(from + (to - from) * (i + 1).to_f / steps)
    end
  end
  nil
end

# track_level "drums", 0.5 sets a loop's fader; over: 4 glides there in 4
# beats from where it was last set.
def track_level(name, level, over: nil)
  __glide([:level, name.to_s], level.to_f.clamp(0.0, 1.5), over) { |v| __track_ctl(name, :level, v) }
end

def track_filter(name, hz, over: nil)
  __glide([:filter, name.to_s], [hz.to_f, 0.0].max, over) { |v| __track_ctl(name, :filter, v) }
end
def track_mute(name, on = true) = __track_ctl(name, :mute, on ? 1 : 0)

# Plug-ins: third-party instruments (CLAP) played from code. They are
# susynth's own words; Sonic Pi does not host plug-ins.
#
#   use_plugin "Surge XT"        # play and synth-less notes now go to it
#   play :e3, sustain: 2, vel: 0.9
#   plugin_set "Cutoff", 0.4     # a control, by the name the plug-in gives it
#   play 60, cutoff: 0.4         # the same, as the note starts
#   with_plugin "Dexed" do ... end
#   use_plugin nil               # back to the built-in synths
#
# A note is held for its attack + decay + sustain + release (1 beat when
# none is given) and then let go; how it fades after that is the plug-in's
# own business. vel: is how hard the key is struck (0 to 1, 0.8 unless
# said), amp: how loud the plug-in sits in the mix. synth :name still
# plays a built-in synth. A plug-in that is not installed, or will not
# load, is played by a built-in synth so the set carries on.
PLUGIN_NOTE_OPTS = %i[note amp vel velocity attack decay sustain release on synth pan].freeze

def __plugin_name(n)
  return nil if n.nil? || n == false || n.to_s == "none"
  s = n.to_s.strip
  raise ArgumentError, "a plug-in is asked for by name, like use_plugin \"Surge XT\"" if s.empty?
  s
end

def __plugin_key(k) = k.to_s.downcase.gsub(/[^a-z0-9]/, "")

def __plugin_want(name, preset = nil)
  return unless name
  unless __cap?(:plugins)
    __warn_once("noplug", "plug-ins can't run here from code: name one in a comment line; the built-in synth plays instead")
    return
  end
  if preset
    raise ArgumentError, "preset: is a preset's name or the path of a preset file, like preset: \"Bright Pad\" or preset: \"~/sounds/keys.vstpreset\"" unless preset.is_a?(String) && !preset.strip.empty?
    name = "#{name}\x1f#{preset.strip.tr("\x1f", " ")}"
  end
  __emit("gu", name, {})
end

# __sidechain_name is the loop a sidechain: names.
def __sidechain_name(sc)
  n = sc.to_s.sub(/\A:/, "")
  raise ArgumentError, "sidechain: is the name of a live_loop to listen to, like sidechain: :kick" if n.empty? || !(sc.is_a?(Symbol) || sc.is_a?(String))
  n.tr("\x1f,\t\n", "    ")
end

# ---- send buses ---------------------------------------------------------------
# A bus is an effect that stays, which any number of loops send a share of
# their sound to: one reverb for the whole band, rather than one each.
#
#   bus :space, :reverb, room: 0.9          # a built-in effect
#   bus :hall, plugin: "Dragonfly Hall Reverb", decay: 3
#
#   live_loop :drums do
#     send :space, 0.3                       # 30% of what follows also goes to :space
#     sample :drum_snare_hard
#     sleep 1
#   end
#
# The bus plays only the effect's sound (mix: 1), at amp: (1), straight to
# the master; the loop's own sound is untouched. send :space, 0 stops
# sending, and with a block the send lasts for the block. What is sent is
# the note as its loop's fader leaves it (a muted loop sends nothing),
# before any with_fx around it. Stop ends the buses; running the set makes
# them again. bus and send are susynth's own.
$__buses = {}
def bus(name, fx = nil, plugin: nil, preset: nil, sidechain: nil, **opts)
  key = name.to_s.sub(/\A:/, "")
  raise ArgumentError, "bus needs a name, like bus :space, :reverb" if key.empty?
  b = $__buses[key]
  if plugin
    n = __plugin_name(plugin)
    unless __cap?(:plugins)
      __warn_once("noplug", "plug-ins can't run here from code: name one in a comment line; the built-in synth plays instead")
      # the bus is there, so send to it works; with no effect in it, what
      # is sent to it is not heard, as with a plug-in that is missing
      $__buses[key] ||= { id: __node_id, fx: "plugin:#{n}" }
      return key.to_sym
    end
    __emit("gf", preset ? "#{n}\x1f#{preset.to_s.strip}" : n, {})
    fxname = "plugin:#{n}"
  elsif fx
    fxname = fx.to_s.sub(/\A:/, "").sub(/\Afx_/, "")
    raise ArgumentError, "bus :#{key}: there is no effect :#{fxname} (see the Sounds page for the effects)" unless $__fxunits.include?(fxname)
  elsif b
    fxname = b[:fx]
  else
    raise ArgumentError, "bus :#{key} needs an effect the first time: bus :#{key}, :reverb or bus :#{key}, plugin: \"name\""
  end
  if b && b[:fx] != fxname # another effect under the same name: the old one goes
    b = nil
  end
  b ||= $__buses[key] = { id: __node_id, fx: fxname }
  __undone("bus", "bus and send do nothing here: a bus is made in a comment, as # bus #{key} #{fxname}, and # NAME sends 0.3 to #{key} sends a loop to it")
  key.to_sym
end

def __bus_send(key, level, &blk)
  raise ArgumentError, "send's level is 0 or more (1 sends all of it), not #{level}" if level.negative?
  c = __ctx
  was = c[:sends]
  now = (was || {}).dup
  level.zero? ? now.delete(key) : now[key] = level
  c[:sends] = now
  return nil unless blk
  begin
    blk.call
  ensure
    c[:sends] = was
  end
end

# __sends adds the thread's sends to a note's event: sd<bus id> = level.
def __sends(ev, c)
  s = c[:sends]
  return if s.nil? || s.empty?
  s.each do |key, level|
    b = $__buses[key]
    ev[:"sd#{b[:id]}"] = level if b
  end
end

# send is also Ruby's own word for calling a method by name, on every
# object. Only this one, on the top-level object code runs in, is changed,
# and only for a bus: anything else is Ruby's send as ever.
class << self
  def send(*a, **kw, &blk)
    name = a[0]
    if a.size.between?(1, 2) && kw.empty? && (name.is_a?(Symbol) || name.is_a?(String)) && (a[1].nil? || a[1].is_a?(Numeric))
      key = name.to_s
      return __bus_send(key, (a[1] || 1.0).to_f, &blk) if $__buses.key?(key)
      unless respond_to?(key, true)
        raise ArgumentError, "send :#{key}: there is no bus :#{key} yet; make it first, with bus :#{key}, :reverb"
      end
    end
    __send__(*a, **kw, &blk)
  end
end

# with_plugin_fx "Dragonfly Hall Reverb", mix: 0.4 do ... end puts the
# block's sound through an effect plug-in, as with_fx does through a
# built-in effect. mix:, amp:, pre_amp: and pre_mix: are the unit's, as on
# with_fx; kill_delay: is how many seconds its tail rings on (4); preset:
# loads one of its presets; anything else sets the plug-in's control of
# that name (decay: 3, "Dry Level": 0). plugin_set changes them later.
# A plug-in is one effect however many blocks use it: a live_loop that
# opens it on every pass keeps feeding the same reverb.
PLUGIN_FX_OPTS = %i[mix amp pre_amp pre_mix kill_delay].freeze
def with_plugin_fx(name, preset: nil, **opts, &blk)
  raise ArgumentError, "with_plugin_fx needs a block" unless blk
  n = __plugin_name(name)
  raise ArgumentError, "with_plugin_fx needs a plug-in's name, like with_plugin_fx \"Dragonfly Hall Reverb\" do ... end" unless n
  unless __cap?(:plugins)
    __warn_once("noplug", "plug-ins can't run here from code: name one in a comment line; the built-in synth plays instead")
    return blk.call(SusynthNode.new(:fx, n, nil, [], opts))
  end
  wanted = n
  if preset
    raise ArgumentError, "preset: is a preset's name or the path of a preset file" unless preset.is_a?(String) && !preset.strip.empty?
    wanted = "#{n}\x1f#{preset.strip.tr("\x1f", " ")}"
  end
  __emit("gf", wanted, {})
  num = {}
  num[:sidechain] = opts.delete(:sidechain) if opts.key?(:sidechain)
  opts.each do |k, v|
    raise ArgumentError, "with_plugin_fx's #{k}: is a number, not #{v.inspect}" unless v.is_a?(Numeric)
    num[PLUGIN_FX_OPTS.include?(k.to_sym) ? k.to_sym : :"q_#{__plugin_key(k)}"] = v.to_f
  end
  __with_fx_unit("plugin:#{n}", 1, num, &blk)
end

# sfz: turns use_plugin sfz: "~/sounds/piano.sfz" into the sfizz plug-in
# playing that SFZ instrument. Each file gets a copy of sfizz of its own
# (named "sfizz#piano" here), so several can play at once.
def __plugin_sfz(name, preset, sfz)
  return [name, preset] unless sfz
  raise ArgumentError, "sfz: is the path of an SFZ file, like sfz: \"~/sounds/piano.sfz\"" unless sfz.is_a?(String) && !sfz.strip.empty?
  raise ArgumentError, "give sfz: or preset:, not both" if preset
  name = "sfizz" if name.nil?
  name = name.to_s
  name = "#{name}##{File.basename(sfz.strip, ".*")}" unless name.include?("#")
  [name, "sfz:#{sfz.strip}"]
end

# use_plugin "Surge XT", preset: "Bright Pad" also loads a preset: one the
# plug-in lists (susynth-sonicpi plugins "Surge XT" shows them; part of a name will
# do) or a preset file (preset: "~/sounds/piano.vstpreset").
# use_plugin sfz: "~/sounds/piano.sfz" plays an SFZ instrument with sfizz.
# use_plugin "Dexed#2" is a second copy of Dexed, with a sound of its own.
def use_plugin(name = nil, preset: nil, sfz: nil, &blk)
  raise ArgumentError, "use_plugin does not take a block, use with_plugin" if blk
  name, preset = __plugin_sfz(name, preset, sfz)
  n = __plugin_name(name)
  __top_set(:plugin, n)
  __plugin_want(n, preset)
  n
end

def with_plugin(name = nil, preset: nil, sfz: nil, &blk)
  raise ArgumentError, "with_plugin needs a block" unless blk
  name, preset = __plugin_sfz(name, preset, sfz)
  n = __plugin_name(name)
  __plugin_want(n, preset)
  __with(:plugin, n, &blk)
end

def current_plugin = __ctx[:plugin]

# plugin_set "Cutoff", 0.4 changes a control of the current plug-in at the
# time the code has reached; plugin_set "Dexed", "Cutoff", 0.4 names the
# plug-in; plugin_set "Dexed", cutoff: 0.4, resonance: 0.2 changes several.
# Values are in the control's own range (susynth-sonicpi plugins "Dexed" lists
# them); one past the range is held at its edge.
def plugin_set(*a, **kw)
  sets = {}
  name = nil
  case a.length
  when 3 then name, k, v = a
              sets[k] = v
  when 2 then k, v = a
              sets[k] = v
  when 1 then name = a[0]
  when 0 then nil
  else raise ArgumentError, "plugin_set takes a plug-in, a control and a value"
  end
  over = kw.delete(:over) # glide there over this many beats
  sets.merge!(kw)
  name = __plugin_name(name) || __ctx[:plugin]
  raise ArgumentError, "plugin_set needs a plug-in: plugin_set \"Surge XT\", \"Cutoff\", 0.4, or use_plugin first" unless name
  raise ArgumentError, "plugin_set needs a control and a value" if sets.empty?
  sets.each { |k2, v2| raise ArgumentError, "plugin_set: #{k2} needs a number, not #{v2.inspect}" unless v2.is_a?(Numeric) }
  return nil unless __cap?(:plugins)
  if over
    sets.each do |k2, v2|
      __glide([:plugin, name, __plugin_key(k2)], v2.to_f, over) { |v| __emit("gs", name, { :"q_#{__plugin_key(k2)}" => v }) }
    end
    return nil
  end
  sets.each { |k2, v2| $__glide_from[[:plugin, name, __plugin_key(k2)]] = v2.to_f }
  __emit("gs", name, sets.to_h { |k2, v2| [:"q_#{__plugin_key(k2)}", v2.to_f] })
  nil
end

def __plugin_play(pl, n, o, c)
  n = 52 if n == :__none
  nn = note(o.key?(:note) ? o[:note] : n)
  return nil if nn.nil?
  nn += __moved(c)
  bpm = __arg_bpm(c)
  env = %i[attack decay sustain release]
  held = env.any? { |k| o.key?(k) } ? env.sum { |k| __beats(o, k, bpm) || 0.0 } : 60.0 / bpm
  ev = { n: nn.to_f, amp: (o[:amp] || 1).to_f, s: held, r: 0.05,
         gv: (o[:vel] || o[:velocity] || 0.8).to_f.clamp(0.0, 1.0) }
  ev[:bus] = c[:bus] if c[:bus]
  __sends(ev, c)
  o.each do |k, v|
    next if PLUGIN_NOTE_OPTS.include?(k.to_sym) || !v.is_a?(Numeric)
    ev[:"q_#{__plugin_key(k)}"] = v.to_f
  end
  id = __node_id
  ev[:id] = id
  __emit("g", pl, ev)
  th = $__cur
  SusynthNode.new(:synth, pl, th && th.time + held, __told(id))
end

# live_audio :name plays live input until live_audio :name, :stop, as in
# Sonic Pi (stereo: true for both channels, input: 2 for the right one).
$__live_audio = {}
def live_audio(name, *args, **o)
  key = name.to_s.sub(/\A:/, "").to_sym
  if args.first.to_s == "stop"
    node = $__live_audio.delete(key)
    kill(node) if node
    return nil
  end
  return $__live_audio[key] if $__live_audio[key]&.live?
  syn = o.delete(:stereo) ? :sound_in_stereo : :sound_in
  $__live_audio[key] = synth(syn, sustain: 1_000_000, release: 0.05, **o)
end

# record_input :take, 4 records the next 4 beats of live input into a
# buffer called take, and gives the buffer back: sample :take plays it
# once those beats have passed, in time, because the recording starts as
# late as the input arrives (the delay Settings shows for Audio input).
# monitor: true lets the input be heard while it records, stereo: false
# records the left input on both sides. It is susynth's own word; in Sonic
# Pi the same is with_fx :record around a sound_in.
def record_input(name, beats = 4, monitor: false, stereo: true)
  raise ArgumentError, "record_input needs a name for the recording, like record_input :take, 4" if name.nil? || name.to_s.empty?
  raise ArgumentError, "record_input records for a number of beats above 0, not #{beats.inspect}" unless beats.is_a?(Numeric) && beats.positive?
  bpm = __ctx[:bpm]
  secs = beats * 60.0 / bpm
  b = buffer(name, secs)
  unless __cap?(:sound_in)
    __warn_once("recin", "record_input needs audio input: turn it on in Settings (the recording stays silent)")
    return b
  end
  late = __input_latency
  with_fx :level, amp: (monitor ? 1 : 0) do
    with_fx :record, buffer: b, skip: late do
      synth (stereo ? :sound_in_stereo : :sound_in), sustain: beats + late * bpm / 60.0, attack: 0, release: 0
    end
  end
  b
end

# __input_latency is how late live input reaches a recording, in seconds:
# the input's own delay and the output's, since what is played along to is
# heard that much late too. Go sends it with the capabilities.
def __input_latency
  e = $__caps.find { |c| c.start_with?("input_latency=") }
  e ? e.split("=", 2)[1].to_f : 0.0
end

def assert(arg, msg = nil) = arg ? true : raise("Assert failed#{msg ? ": #{msg}" : ''}")
def assert_not(arg, msg = nil) = assert(!arg, msg)
def assert_equal(a, b, msg = nil) = assert(a == b, msg || "#{a.inspect} isn't #{b.inspect}")
def assert_not_equal(a, b, msg = nil) = assert(a != b, msg || "#{a.inspect} is #{b.inspect}")
def assert_similar(a, b, msg = nil) = assert(a == b || (a.to_f - b.to_f).abs < 1e-5, msg)
def assert_error(cls = StandardError, msg = nil)
  yield
  raise "Assert failed: expected #{cls}#{msg ? ": #{msg}" : ''}"
rescue cls
  true
end

def run_code(code, **_o)
  code = code.to_s
  armed = __arm(code)
  run = $__cur&.run_id
  if armed.nil?
    # traced now (__eval_armed), and the rest of this run from the loop's
    # next pass
    $__traced_runs[run.to_i] = true if run
    code = __arm_spins(code)
  end
  __eval_armed(armed, code, "run_code", 1, run) && nil
end

%i[run_file eval_file load_buffer load_example load_synthdef load_synthdefs].each do |m|
  define_method(m) do |*_a, **_o|
    __warn_once("file#{m}", "#{m} can't read other files from inside susynth; it is skipped")
    nil
  end
end

# spark_graph is a list of numbers as a row of bars, and spark puts it.
SPARKS = %w[▁ ▂ ▃ ▄ ▅ ▆ ▇].freeze
def spark_graph(*a)
  a = a.first.to_a if a.size == 1 && (a.first.is_a?(Ring) || a.first.is_a?(Array))
  return "" if a.empty?
  return "spark error: can't use nested arrays" if a.any? { |x| x.is_a?(Array) || x.is_a?(Ring) }
  ns = a.map { |x| x == true ? 1 : x.respond_to?(:to_f) ? x.to_f : 0 }
  low, wide = ns.min, ns.max - ns.min
  wide = 1.0 if wide.zero?
  ns.map { |x| SPARKS[((x - low) / wide.to_f * (SPARKS.size - 1)).round] }.join
end
def spark(*a) = puts(spark_graph(*a))

def sample_paths(*a) = Ring.new(a.flatten.map(&:to_s))
def sample_groups = Ring.new($__samples.map { |n| n.split("_").first }.uniq.map(&:to_sym))
def sample_info(*a) = { name: a.first, duration: __sample_seconds(a.first) }
# What a set can ask of a sample. Where its beats are is worked out from its sound, which a set has not.
ONSETS = "onset: and onset_slices are not here: where the beats of a sample are is not worked out"
SusynthSample = Struct.new(:name) do
  def duration = __sample_seconds(name) || 1.0
  def slices(n = 16, start = 0, finish = 1)
    w = (finish - start) / n.to_f
    Ring.new((0...n.to_i).map { |i| { start: start + i * w, finish: start + (i + 1) * w, index: i } })
  end
  def onset_slices = __warn_once("onsets", ONSETS) || slices(1)
  def onsets(*_a) = __warn_once("onsets", ONSETS) || Ring.new([0])
end
def sample_buffer(name, *_a) = name.is_a?(SusynthBuffer) ? name : SusynthSample.new(name)
# A buffer is a stereo recording a with_fx :record fills and sample plays.
class SusynthBuffer
  attr_reader :name, :id, :seconds
  def initialize(name, id, seconds)
    @name, @id, @seconds = name, id, seconds
  end
  def sample_name = "@rec#{@id}"
  def duration = @seconds
  def to_s = "(buffer #{@name} #{@seconds}s)"
  alias inspect to_s
end

$__buffers = {}
def buffer(name = nil, duration = 8, **_o)
  return name if name.is_a?(SusynthBuffer)
  duration ||= 8
  raise ArgumentError, "how long a buffer is has to be a number above 0" unless duration.is_a?(Numeric) && duration.positive?
  secs = bt(duration) # it is given in beats, and kept in seconds
  key = name.to_s
  b = $__buffers[key]
  return b if b && b.seconds == secs
  $__buffers[key] = SusynthBuffer.new(key, $__buffers.size + 1, secs)
end

def __buffer_of(v)
  case v
  when SusynthBuffer then v
  when Array, Ring then buffer(*v.to_a)
  when Symbol, String then buffer(v)
  when Numeric then $__buffers.values.find { |b| b.id == v.to_i }
  end
end

# Recording, Link audio and tracks need Sonic Pi's own
# app and devices; here they do nothing, and it is said, by check too (TRACKS).
TRACKS = %i[live_track use_track with_track with_send tracks current_track track_control track_midi track_midi_all_notes_off track_midi_cc track_midi_note_off
            track_midi_note_on track_midi_pitch_bend].freeze
def __needs_app(m) = "#{m} needs Sonic Pi's app or a device; #{m.start_with?("with_") ? "the block plays without it" : "it does nothing in susynth"}"

%i[recording_start recording_stop recording_save recording_delete
   link_audio live_track use_track current_track
   track_control track_midi track_midi_all_notes_off track_midi_cc track_midi_note_off
   track_midi_note_on track_midi_pitch_bend].each do |m|
  define_method(m) do |*_a, **_o|
    __warn_once("io#{m}", __needs_app(m))
    nil
  end
end
%i[with_track with_send].each do |m|
  define_method(m) do |*_a, **_o, &blk|
    __warn_once("io#{m}", __needs_app(m))
    blk&.call
  end
end
def tracks
  __warn_once("iotracks", __needs_app(:tracks))
  Ring.new([])
end

# invert_chord moves the lowest note up an octave (shift > 0) or the highest
# down one (shift < 0), shift times.
def invert_chord(notes, shift)
  a = notes.to_a
  raise ArgumentError, "invert_chord needs a list of notes" if a.empty?
  shift = shift.to_i
  shift.abs.times do
    a = shift > 0 ? a.drop(1) + [a.first + 12] : [a.last - 12] + a.take(a.size - 1)
  end
  Ring.new(a)
end

# Sample packs are folders Sonic Pi looks sample names up in. susynth-sonicpi looks in
# the samples folder in Settings instead, so these carry on with a note.
%i[use_sample_pack use_sample_pack_as].each do |m|
  define_method(m) do |*_a, **_o|
    __warn_once("pack#{m}", "#{m} isn't in susynth; put the samples in the Settings samples folder")
    nil
  end
end
%i[with_sample_pack with_sample_pack_as].each do |m|
  define_method(m) do |*_a, **_o, &blk|
    __warn_once("pack#{m}", "#{m} isn't in susynth; put the samples in the Settings samples folder")
    blk&.call
  end
end
%i[use_timing_warnings use_external_synths use_midi_ports set_mixer_global_timewarp!].each do |m|
  define_method(m) { |*_a, **_o| nil }
end
# The master mixer (internal/engine/mixer.go): the same controls as Sonic
# Pi's. Volume is the fader after the limiter; drive pushes the mix into it.
$__mixer = { volume: 1.0, drive: 0.5 }

def __mixer_set(**kv)
  th = __need_thread("play")
  return if __silent?(th)
  # the caller's caller is nearly always the code itself: one frame first
  l = caller_locations(2, 1)&.first
  line = l && l.path == "buffer" ? l.lineno : __buffer_line(caller_locations(2, 12))
  __event("x", "mixer", kv, th, line)
end

def set_volume!(vol, _now = false, _silent = false)
  vol = vol.to_f.clamp(0.0, 1.0)
  $__mixer[:volume] = vol
  __mixer_set(amp: vol)
  nil
end

def current_volume = $__mixer[:volume]

def set_drive!(amount, _now = false, _silent = false)
  amount = amount.to_f.clamp(0.0, 1.0)
  $__mixer[:drive] = amount
  __mixer_set(drive: amount)
  nil
end

def current_drive = $__mixer[:drive]

MIXER_KEYS = %i[pre_amp amp hpf lpf hpf_bypass lpf_bypass force_mono invert_stereo limiter_bypass].freeze

def set_mixer_control!(**opts)
  kv = {}
  slides = {}
  opts.each do |k, v|
    next unless MIXER_KEYS.include?(k)
    v = v ? 1 : 0 if v == true || v == false
    slide = opts[:"#{k}_slide"]
    if slide.is_a?(Numeric) && slide.positive? && $__glide_from.key?([:mixer, k])
      slides[k] = [v.to_f, slide]
    else
      $__glide_from[[:mixer, k]] = v.to_f
      kv[k] = v.to_f
    end
  end
  # amp_slide: 4 glides the master there over 4 beats, from where code last put it
  slides.each { |k, (v, slide)| __glide([:mixer, k], v, slide) { |x| __mixer_set(k => x) } }
  $__mixer[:volume] = kv[:amp].clamp(0.0, 1.0) if kv.key?(:amp)
  $__mixer[:drive] = Math.log([kv[:pre_amp], 1e-6].max / 0.25) / Math.log(16) if kv.key?(:pre_amp)
  __mixer_set(**kv) unless kv.empty?
  nil
end

def reset_mixer!
  $__mixer = { volume: 1.0, drive: 0.5 }
  __mixer_set(reset: 1)
  nil
end

def set_mixer_invert_stereo! = __mixer_set(invert_stereo: 1)
def set_mixer_standard_stereo! = __mixer_set(invert_stereo: 0, force_mono: 0)
def set_mixer_mono_mode! = __mixer_set(force_mono: 1)
def set_mixer_stereo_mode! = __mixer_set(force_mono: 0)
def with_timing_warnings(*_a, &blk) = blk&.call
def with_tempo(*a, **o, &blk) = with_bpm(*a, **o, &blk)

def midi_notes(*a) = Ring.new(a.map { |x| note(x) })
def midi_clock_sources = Ring.new([])
def midi_sync(*_a, **_o) = nil

%i[set_recording_bit_depth!
   use_midi_logging use_osc_logging scsynth_info].each do |m|
  define_method(m) { |*_a, **_o| nil }
end

# with_* settings that only matter to Sonic Pi's app: the block runs as it is.
%i[with_debug with_midi_logging with_osc_logging with_real_time with_sched_ahead_time
   with_timing_guarantees].each do |m|
  define_method(m) { |*_a, **_o, &blk| blk&.call }
end

def use_arg_bpm_scaling(on = true, &blk)
  raise ArgumentError, "use_arg_bpm_scaling does not take a block, use with_arg_bpm_scaling" if blk
  __top_set(:seconds, !on)
end
def with_arg_bpm_scaling(on = true, &blk) = __with(:seconds, !on, &blk)

def use_cent_tuning(n) = __top_set(:cents, n.to_f)
def with_cent_tuning(n, &blk) = __with(:cents, n.to_f, &blk)

def set_cent_tuning!(n) = ($__cents = n.to_f) && nil

# The tunings Sonic Pi has, each as what the twelve notes from its first one are to that.
TUNINGS = {
  just: [1, 16r/15, 9r/8, 6r/5, 5r/4, 4r/3, 45r/32, 3r/2, 8r/5, 5r/3, 9r/5, 15r/8],
  pythagorean: [1, 2187r/2048, 9r/8, 19683r/16384, 81r/64, 4r/3, 729r/512, 3r/2, 6561r/4096, 27r/16, 59049r/32768, 243r/128],
  meantone: [1, 1.0449, 1.1180, 1.1963, 1.25, 1.3375, 1.3975, 1.4953, 1.5625, 1.6719, 1.7889, 1.8692]
}.transform_values { |l| l.map { |x| 12 * Math.log2(x) } }.freeze

def __tuning(t, first)
  t = t.to_sym
  raise ArgumentError, "there is no tuning #{t.inspect}: :equal, #{TUNINGS.keys.map(&:inspect).join(", ")}" unless t == :equal || TUNINGS.key?(t)
  t == :equal ? nil : [TUNINGS[t], note(first)]
end

# __tuned is a note as the tuning in use has it. One between two is as far between them, in Hz.
def __tuned(n, c)
  return n unless c[:tuning]
  l, first = c[:tuning]
  at = ->(x) { x - (x - first) % 12 + l[(x - first) % 12] }
  low = n.floor
  return at.(low) if low == n
  a, b = [at.(low), at.(low + 1)].map { |x| 2**(x / 12.0) }
  12 * Math.log2(a + (b - a) * (n - low))
end

def use_tuning(t, first = :c) = __top_set(:tuning, __tuning(t, first))
def with_tuning(t, first = :c, &blk) = __with(:tuning, __tuning(t, first), &blk)

# clear puts back what a set begins with, and reset what the thread began with, but for its place in time and its tempo.
def clear = __back_to(__default_ctx)
def reset = __back_to($__cur&.began || __default_ctx)
def __back_to(was)
  c = __ctx
  was = was.reject { |k, _| %i[bus link lpos last bpm base unset].include?(k) }
  c.update(was, sdef: was[:sdef].dup, smpdef: was[:smpdef].dup, rng: was[:rng].dup, ticks: {})
  __density(c, was[:density]) # and the tempo is what it was, but for a density
  %i[cents tuning seconds checks sfz].each { |k| c[k] = was[k] }
  nil
end

def set_control_delta!(t = CONTROL_DELTA)
  raise ArgumentError, "set_control_delta! needs a number of seconds, from 0" unless t.is_a?(Numeric) && !t.negative?
  $__control_delta = t.to_f
  nil
end

def with_cue_logging(on = true, &blk) = use_cue_logging(on, &blk)

# ---- evaluation ---------------------------------------------------------------------

# Sonic Pi rewrites Lisp-style calls such as (ring 1, 2, 3) or
# (chord :e3, :minor) into ring(1, 2, 3) before running the code. The
# rewrite keeps every character's position, so line numbers stay right.
VEC_FNS = %w[bools chord chord_degree chord_invert doubles halves knit line midi_notes note_range octs
             ramp range ring sample_names sample_paths scale spread stretch tracks vector].freeze
STRING_OR_COMMENT = /'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|#[^\n]*/m

VEC_CALL = /\((\s*)(#{VEC_FNS.join("|")})([,\s]+)/n

def __preparse(code)
  # what is in a text or a comment is not looked at. All of it is by the byte: a place in a long text
  # with letters of more than one is slow to find
  # a comment is as blank as a space, and a text is not: it may be what a ring begins with
  masked = code.gsub(STRING_OR_COMMENT) { |m| m.b.gsub(/[^\n]/n, m.start_with?("#") ? " " : "\x01") }.b
  src, out, from = code.b, "".b, 0
  masked.scan(VEC_CALL) do
    m = $~
    gap = m[3].gsub(/[^\n]/n, " ")
    out << src.byteslice(from, m.begin(0) - from)
    # the bracket goes behind the name, and a line that ends there still does. A space stands where it
    # was, or what is before it and the name would be one word: play(ring
    # A line that ends at the bracket ends behind the name too, or what is before it would end there
    before, after = m[1].include?("\n") ? ["", m[1] + gap] : [m[1], gap.start_with?("\n") ? gap : gap[1..]]
    out << " #{before}#{m[2]}(#{after}"
    from = m.end(0)
  end
  (out << src.byteslice(from, src.bytesize - from)).force_encoding(code.encoding)
end

def __syntax_line(e)
  m = e.message.match(/buffer:(\d+)/)
  m ? m[1].to_i : 0
end

def __syntax_msg(e)
  msgs = e.message.lines.filter_map { |l| (m = l.match(/\^[~^]*\s+(\S.*)$/)) && m[1].strip }
  return "a do, if or def is missing its end" if msgs.any? { |m| m =~ /expected an? `end'|expected an? `end`|end-of-input/ }
  msgs.find { |m| m.include?("expected") } || msgs.first ||
    e.message.lines.first.to_s.sub(/\Abuffer:\d+:\s*/, "").strip
end

# __parse checks the whole buffer with Ruby's compiler (for good messages with
# line numbers), then returns its syntax tree.
def __parse(code)
  RubyVM::InstructionSequence.compile(code, "buffer", "buffer", 1)
  RubyVM::AbstractSyntaxTree.parse(code)
end
