# What susynth asks a language that gives its notes ahead of time, answered by
# the runtime (runtime.rb): describe, read, mistakes, hints and aimless of a
# set, and run, until, came and stop of the set that plays. kit/lang/ahead.go
# in susynth says what each is to do, and kit/modwire how it crosses.
#
# shim.wat calls __ask with a question, a line of JSON, and gives susynth what
# it returns.

# ---- JSON ----------------------------------------------------------------------

module SusynthJSON
  STRING = /\G"((?:[^"\\]++|\\.)*+)"/m
  NUMBER = /\G-?\d+(\.\d+)?([eE][-+]?\d+)?/
  SPACE = /\G[ \t\r\n]*/
  ESCAPE = /\\(?:u[dD][89abAB]\h\h\\u[dD][c-fC-F]\h\h|u\h{4}|.)/m
  # what each stands for: a set is one long text with one at every end of a line, and a
  # look at a table is quicker for each than Ruby of ours
  LETTER = Hash.new do |_, e|
    if e.size == 12 then (0x10000 + ((e[2, 4].hex & 0x3ff) << 10) + (e[8, 4].hex & 0x3ff)).chr("UTF-8")
    elsif e.size == 6 then (n = e[2, 4].hex).between?(0xd800, 0xdfff) ? "\ufffd" : n.chr("UTF-8")
    else e[1..]
    end
  end
  LETTER.merge!("\\n" => "\n", "\\t" => "\t", "\\r" => "\r", "\\b" => "\b", "\\f" => "\f", "\\\"" => "\"", "\\\\" => "\\", "\\/" => "/")

  def self.read(text)
    @s, @i = text, 0
    v = value
    raise "a question that is not JSON" unless @i == @s.bytesize
    v
  end

  def self.match(re)
    m = @s.byteindex(re, @i) or return nil
    raise "a question that is not JSON" unless m == @i
    @i += $~[0].bytesize
    $~
  end

  def self.take(c)
    return false unless @s.getbyte(@i) == c
    @i += 1
    space
    true
  end

  def self.space = match(SPACE)

  def self.value
    space
    v = case @s.getbyte(@i)
        when 0x7b then object
        when 0x5b then array
        when 0x22 then string
        when 0x74 then word("true", true)
        when 0x66 then word("false", false)
        when 0x6e then word("null", nil)
        else number
        end
    space
    v
  end

  def self.word(w, v)
    raise "a question that is not JSON" unless @s.byteslice(@i, w.size) == w
    @i += w.size
    v
  end

  def self.number
    m = match(NUMBER) or raise "a question that is not JSON"
    m[1] || m[2] ? m[0].to_f : m[0].to_i
  end

  def self.string
    m = match(STRING) or raise "a question that is not JSON"
    t = m[1]
    return t unless t.include?("\\")
    t.gsub(ESCAPE, LETTER)
  end

  def self.object
    h = {}
    take(0x7b)
    return h if take(0x7d)
    loop do
      k = string
      space
      raise "a question that is not JSON" unless take(0x3a)
      h[k] = value
      break if take(0x7d)
      raise "a question that is not JSON" unless take(0x2c)
    end
    h
  end

  def self.array
    a = []
    take(0x5b)
    return a if take(0x5d)
    loop do
      a << value
      break if take(0x5d)
      raise "a question that is not JSON" unless take(0x2c)
    end
    a
  end

  PLAIN = /\A[^"\\\x00-\x1f]*\z/
  def self.text(s)
    s = s.to_s
    s = s.encoding == Encoding::UTF_8 || s.ascii_only? ? s : s.dup.force_encoding("UTF-8")
    s = s.scrub("\ufffd") unless s.valid_encoding?
    return "\"#{s}\"" if s.match?(PLAIN)
    '"' + s.gsub(/["\\\x00-\x1f]/) { |c| c == '"' || c == "\\" ? "\\#{c}" : format("\\u%04x", c.ord) } + '"'
  end

  def self.write(v)
    case v
    when Hash then "{" + v.map { |k, x| "#{text(k)}:#{write(x)}" }.join(",") + "}"
    when Array then "[" + v.map { |x| write(x) }.join(",") + "]"
    when Integer, true, false then v.to_s
    when Float then v.finite? ? v.to_s : "0"
    when nil then "null"
    else text(v)
    end
  end
end

# ---- what plays ------------------------------------------------------------------

$__taken = false # a set has been run
$__asked = 0.0   # the furthest time asked for
$__now = 0.0     # the time the scheduler has got to: it only goes on, but for a set run afresh
$__told = []     # what is to happen: [time, what to do], in order
$__back = 0.0    # how much further than it gives the scheduler works (BACK, or nothing)
$__settled = 0.0 # the time before which every event has been given, or may have been
$__queue = []    # events not given yet: [time, number, event], in order
$__events = 0
$__stopped = {}  # the parts that were stopped, until a set is run
$__parts = {}    # the parts of the set, as it reads
$__retiring = [] # loops that a new version takes over from
$__names = nil   # the synths and samples that are Sonic Pi's (names.txt)

# The events of an answer, when it is not said how many it may have, and the
# steps of the set it may take to work them out: past either it stops short and
# is asked again.
MOST_EVENTS = 1000
MOST_STEPS = 500
# How often a thread may go on with its time standing still (sleep 0, or two
# loops that wake each other).
MOST_STILL = 48
# How much a set may ask to be worked out in any two seconds of its time, all its
# loops together. It is counted in sleeps: a sleep or a wait is 1, a note or a thread
# that starts 4, a line that is printed 1, as they cost. This computer (2.3 GHz) works
# out some 24,000 in two seconds. With no bound one loop with a very short sleep takes
# all the time there is, and the whole set is late, and so silent. What is counted is
# what was done, and nothing is judged by how a loop began: a set that has much to do
# at one moment and little after it is left alone. It goes by the set's own time and
# never by a clock, so that a set plays the same on every computer. (The busiest of
# Sonic Pi's examples comes to some 600.)
MOST_WORK = 20_000
WORK_OVER = 40    # those two seconds, in slots of a twentieth
NOTE_WORK = 4
$__work = 0       # what has been done, ever
$__slots = []     # [slot, what each did in it], the oldest first
$__done = 0       # the sum of them all

# How many threads may play at once. Each holds a stack, and Ruby has a fixed
# amount of memory: with no bound a set that starts one a millisecond and ends
# none takes all of it, and the language with it.
MOST_THREADS = 300

# A set can go back in time: sleep -0.04, or a time_warp below 0. What it plays
# then is before the time the scheduler has got to, and must not have been given
# yet. So for such a set the scheduler works this many seconds further than it
# gives, and a sound can be asked for that far back. What is told of a time (a
# set that is run, a cue) then happens that much later, as the set has been worked
# out up to there; not so a stop, or a set run afresh, which take away what was
# worked out. For any other set nothing is held back.
#
# Most go back by a few hundredths. A set that goes further has the room Sonic Pi
# gives: it works half a second ahead, and leaves out what is further back.
BACK = 0.25
FAR_BACK = 0.5
GOES_BACK = %i[sleep wait time_warp with_swing].freeze
MINUS = %i[INTEGER FLOAT RATIONAL LIT OPCALL CALL].to_h { |t| [t, true] }.freeze # what has a minus

# __goes_back is the room a set needs that says in so many words that it goes back: one of
# those words with a minus in what it is given (sleep -t). 0 for one that says nothing of it. Where
# it gives the number of beats, that says whether it is far.
def __goes_back(calls, tempo)
  far = BACK * (tempo.positive? ? tempo : BPM) / 60.0 # in beats
  calls.map do |word, args, _|
    next 0.0 unless GOES_BACK.include?(word)
    found = 0.0
    args.each do |a|
      next unless a.is_a?(SusynthNode_)
      __walk(a, nil, MINUS, lambda do |node, _, _, kids|
        v = kids.nil? && __literal(node)
        found = [found, BACK].max if kids&.include?(:-@) || (v.is_a?(Numeric) && v.negative?)
        found = FAR_BACK if v.is_a?(Numeric) && v < -far
      end)
    end
    found
  end.max || 0.0
end

# __settle is the time before which no more events can come. It only goes on.
def __settle
  at = $__now - $__back
  $__settled = at if at > $__settled
  $__settled
end

# __tell keeps what is to happen until its time, after what was told of the same
# time before it.
def __tell(at, &what)
  at = [at.to_f, $__asked].max
  i = $__told.index { |t| t[0] > at } || $__told.size
  $__told.insert(i, [at, what])
end

# __push adds an event. What the code asks for before what is settled happens
# there: what was before it has been given.
def __push(at, event)
  at = $__settled if at < __settle
  n = ($__events += 1)
  q = $__queue
  if q.empty? || q.last[0] <= at
    q << [at, n, event]
  else
    q.insert(q.bsearch_index { |x| x[0] > at }, [at, n, event])
  end
end

def __room_for_a_thread
  raise ThreadError, "more than #{MOST_THREADS} threads play at once: end some of them" if __threads.size >= MOST_THREADS
end

# __part_of is the part a thread plays as. A live_loop or a named in_thread is a
# part of its own where the set says its name in so many words; anything else is
# of the part that started it, and of :main at the top.
def __part_of(name, kind, parent)
  return "main" if kind == :run
  n = name.to_s
  return n if $__parts.key?(n) && (kind == :loop || name != :thread)
  parent ? parent.part : "main"
end

def __said(text)
  $__work += 1
  th = $__cur
  line = th ? __buffer_line(caller_locations(2, 8)) : 0
  __push(th ? th.time : $__now, { kind: "said", part: th ? th.part : "", line: line, text: text })
  nil
end

def __wrong(line, th, text)
  __push(th.time, { kind: "mistake", part: th.part, line: line, text: text })
end

def __tempo(bpm)
  at = $__cur.time
  # two at once (a set's own, over the one it starts at) are one
  $__queue.pop if (q = $__queue.last) && q[2][:kind] == "tempo" && q[0] == at
  __push(at, { kind: "tempo", tempo: bpm.to_f })
end

# __undone says once in a run that something the code asks for is not heard.
def __undone(key, text) = __warn_once(key, text)

# What the runtime calls a sound's options, by the names Sonic Pi has for them.
# The times are in seconds.
OPTION_NAMES = {
  amp: "amp", pan: "pan", a: "attack", d: "decay", s: "sustain", r: "release",
  al: "attack_level", dl: "decay_level", sl: "sustain_level",
  ca: "cutoff_attack", cd: "cutoff_decay", cs: "cutoff_sustain", cr: "cutoff_release",
  cal: "cutoff_attack_level", cdl: "cutoff_decay_level", csl: "cutoff_sustain_level", cmin: "cutoff_min",
  ec: "env_curve", cutoff: "cutoff", res: "res", hpf: "hpf",
  nsl: "note_slide", asl: "amp_slide", psl: "pan_slide", cusl: "cutoff_slide", rsl: "rate_slide",
  rate: "rate", st: "start", fi: "finish", i: "index", stk: "stretch", stm: "stretch_mode", x0a: "pitch",
  det: "detune", div: "divisor", dep: "depth", vel: "vel", vr: "vibrato_rate", vd: "vibrato_depth",
  vdl: "vibrato_delay", von: "vibrato_onset", pw: "pulse_width", dpw: "dpulse_width",
  mr: "mod_range", mp: "mod_phase", mw: "mod_wave", mpw: "mod_pulse_width", moff: "mod_phase_offset", minv: "mod_invert_wave"
}.freeze
$__oname = {} # :o_cutoff's "cutoff", worked out once

def __options(o)
  out = {}
  o.each { |k, v| out[OPTION_NAMES[k]] = v.to_f if OPTION_NAMES.key?(k) && v.is_a?(Numeric) }
  # and what the code gave a synth by Sonic Pi's own names, where it is not
  # there already
  o.each do |k, v|
    next unless v.is_a?(Numeric)
    n = ($__oname[k] ||= k.start_with?("o_") ? k.name[2..] : "")
    next if n.empty? || out.key?(n)
    out[n] = v.to_f
  end
  out
end

# The least a note is played at: 0 would be a note that does not say. What the
# code says is in its amp.
SOFTEST = 0.001

# __event is what the runtime calls for each thing the code does at a time.
def __event(kind, name, o, th, line, delay = 0.0)
  case kind
  when "p", "s"
    $__work += NOTE_WORK
    e = { kind: "note", part: th.part, line: line, voice: name.to_s }
    held = (o[:a] || 0) + (o[:d] || 0) + (o[:s] || 0) + (o[:r] || 0)
    if kind == "p"
      e[:pitch], e[:length] = o[:n], held
    else
      e[:drum], e[:pitch] = e[:voice], 60.0
      e[:length] = held if o[:s] # else it plays to its end
    end
    amp = o[:amp].to_f
    amp = 0.0 unless amp.finite?
    e[:level] = amp.clamp(SOFTEST, 1.0)
    e[:length] = 0.0 if e[:length] && !(e[:length].finite? && e[:length].positive?)
    unless e[:pitch].to_f.finite?
      return __wrong(line, th, "a note with no pitch")
    end
    e[:options] = __options(o)
    e[:id] = o[:id] if o[:id]
    if (fx = o[:bus])
      __fx_give(fx, th)
      e[:into] = fx.id
      __fx_shared(fx, th.part) unless fx.sounds == th.part || fx.sounds == true
    end
    if (late = __settle - th.time - delay) > 0.001
      __undone("back", "a sound is asked for #{(late * 1000).round} ms before the time that has been played (a sleep or a time_warp below 0): it plays now")
      # the set goes back, or further than its text says: from here on there is room
      $__back = late + $__back > BACK + 0.001 ? FAR_BACK : BACK
    end
    __push(th.time + delay, e)
    __fx_plays(fx, th.time + delay) if fx
  when "c"
    # susynth's own voices take no change of a note
    __undone("control", "control is not heard with susynth's own voice: the sound plays on as it began") if $__voices.empty?
    opts = __options(o)
    opts["note"] = o[:n] if o[:n]
    __push(__change_at(th, o[:id]), { kind: "change", part: th.part, line: line, id: o[:id], options: opts }) unless opts.empty?
  when "m", "osc" # susynth sends it, or says why not
    $__work += NOTE_WORK
    e = { kind: kind == "m" ? "midi" : "osc", part: th.part, line: line, **o }
    e[:text] = name if kind == "osc"
    __push(th.time + delay, e)
  when "x" then __undone("mixer", "the mixer's words (set_volume! and the like) do nothing here: a # mix line in the set does")
  when "t" then __undone("track", "track_level and the like do nothing here: a # mix line in the set does")
  end
  nil
end

# __change_at is when a change of a sound is heard: as in Sonic Pi 5 ms after it is asked for, and each
# further one of the same sound, before the thread sleeps, 5 ms after the one before. So
# one that jumps and then one that slides are two.
CONTROL_DELTA = 0.005
$__control_delta = CONTROL_DELTA
def __change_at(th, id)
  n = (th.deltas ||= {})[id] = (th.deltas[id] || 0) + 1
  th.time + n * $__control_delta
end

# __fx_give tells susynth of an effect that something is to play into, and of those
# round it first, where it has not been told.
def __fx_give(fx, th)
  return if fx.nil?
  return __fx_sooner(fx, th.time) if fx.given
  __fx_give(fx.into, th)
  $__work += NOTE_WORK
  __undone("fx#{fx.name}", "with_fx :#{fx.name} is not heard with susynth's own voice: its block plays without it") if $__voices.empty?
  fx.given = true
  e = { kind: "effect", part: fx.part, line: fx.line, voice: fx.name, id: fx.id, options: fx.opts.dup, fx: fx }
  e[:into] = fx.into.id if fx.into
  fx.at = th.time
  __push(th.time, e)
end

# __fx_sooner has an effect open by a time, and those round it: a thread that goes back (sleep -0.1) has a
# sound play into one that it opened later than that, and what plays into one that is not open is not heard through it.
def __fx_sooner(fx, at)
  at = [at, __settle].max # nothing comes before that, and what is there at that time keeps its order
  return if fx.nil? || fx.at <= at
  __fx_sooner(fx.into, at)
  i = $__queue.index { |x| x[2][:fx].equal?(fx) && x[2][:kind] == "effect" } or return
  e = $__queue.delete_at(i)[2]
  fx.at = at
  __push(at, e)
end

# The effects that go by how loud a sound is: two loops in one are not the two in one
# each. In susynth each part has an effect of its own, as it has a track of its own.
BY_LEVEL = %w[autotuner bitcrusher compressor distortion krush normaliser octaver tanh].to_h { |n| [n, true] }.freeze

# __fx_shared says so, once in a run, where a second part plays into one of these.
def __fx_shared(fx, part)
  while fx
    if fx.sounds.nil?
      fx.sounds = part
    elsif fx.sounds != true && fx.sounds != part
      if BY_LEVEL.key?(fx.name)
        text = "with_fx :#{fx.name} is each loop's own here: :#{fx.sounds} and :#{part} go through one each, and not through one together as in Sonic Pi"
        key = "shared#{fx.name}#{fx.line}"
        unless $__warned[key]
          $__warned[key] = true
          __push($__cur.time, { kind: "said", part: fx.part, line: fx.line, text: text })
        end
      end
      fx.sounds = true
    end
    fx = fx.into
  end
end

# __fx_plays is that an effect, and those round it, have something to play at a time: none is to end before it.
def __fx_plays(fx, at)
  while fx
    fx.last = at if fx.last.nil? || at > fx.last
    fx = fx.into
  end
end

# __fx_ended is of an effect that nothing plays into any more: at the time of the
# thread that runs, or the scheduler's where a thread is ended from outside; or at that of
# the last sound in it, where that is still to come (a time_warp ahead).
def __fx_ended(fx)
  at = $__cur ? $__cur.time : $__now
  __push(fx.last && fx.last > at ? fx.last : at, { kind: "effect-end", part: fx.part, id: fx.id, fx: fx })
end

def __fx_change(fx, num, bpm)
  fx = fx.again while fx.ended && fx.again
  opts = __fx_opts(fx.name, num, bpm, change: true)
  fx.opts.merge!(opts.except("kill"))
  return if opts.empty? || !fx.given
  __push(__change_at($__cur, fx.id), { kind: "change", part: $__cur.part, line: __buffer_line(caller_locations(2, 8)), id: fx.id, options: opts })
end

# ---- run, until, came, stop --------------------------------------------------------

# What a language just opened has, for a set that is run afresh.
def __born = { methods: Object.private_instance_methods(false) + Object.instance_methods(false), constants: Object.constants }
$__born = nil # taken last, when all is loaded (language.go)

def __forget
  __stop_all
  $__run.clear
  # nothing plays, so what was worked out past the moment it is told of can go
  $__now = $__settled
  $__queue.reject! { |e| e[0] >= $__settled }
  ((Object.private_instance_methods(false) + Object.instance_methods(false)) - $__born[:methods]).each { |m| Object.send(:remove_method, m) }
  (Object.constants - $__born[:constants]).each { |c| Object.send(:remove_const, c) unless c == :Set }
  [$__told_of, $__defonce, $__buffers, $__glide_from, $__sfz, $__traced_runs, $__warned, $__loaded].each(&:clear)
  $__stdlib_done.clear
  $__node_id = 0
  $__slots.clear
  $__done = 0
  $__gone.clear
  $__mixer = { volume: 1.0, drive: 0.5 }
  $__song = $__sections = $__section_loops = nil
  $__cue_log = false
  $__tables_said = false
end

# __take has a set play from now on, in place of what plays. A loop, or a thread with a name, that is in
# both goes on (live_loop, in_thread); what is not in the new set, and what plays outside of them, ends once the new
# set has had its first moment.
def __take(code, tree, armed, parts, samples, afresh, warned, tempo)
  __forget if afresh
  $__taken_runs = ($__taken_runs || 0) + 1
  id = $__taken_runs
  $__warned = warned # each run says once what it cannot play
  $__stopped = {}
  $__control_delta = CONTROL_DELTA
  $__cents = 0
  $__parts = parts
  $__samples = samples
  $__sampleset = samples.to_h { |n| [n, true] }
  $__main_ctx = __default_ctx.merge(bpm: tempo, base: tempo)
  __threads.each { |th| th.old = true }
  if armed.nil?
    $__traced_runs[id] = true
    code = __arm_spins(code)
  end
  th = __spawn(:run, :main, nil, $__now) do
    __tempo(tempo) # until the code's own use_bpm
    b = TOPLEVEL_BINDING.dup
    __eval_armed(armed, code, "buffer", 1, id, b)
  end
  th.run_id = id
  th.old = :first # its first moment is to come
end

# __tempo_of is the tempo that a set begins at whose text names none: the program's, which has it from a line of its own (# bpm 90), or Sonic Pi's.
def __tempo_of(run) = (t = run["tempo"].to_f).between?(MIN_TEMPO, MAX_TEMPO) ? t : BPM

# __cull ends what the set before left playing: all of it, but for the loops that the new set has too.
def __cull
  gone = []
  __threads.each do |th|
    next unless th.old == true
    next if th.retire_at # a new version takes over from it
    next if __stays?(th)
    gone << th.name if th.kind == :loop
    __finish(th)
  end
  gone.reject! { |n| $__loops.any? { |(_, name), _| name == n } }
  __loops_freed(gone) unless gone.empty?
end

# __stays? is whether a thread of the set before plays on: it, or one that started it, is a loop or a named thread that the
# new set has.
def __stays?(th)
  while th && th.kind != :run
    return true if th.old != true || (th.part == th.name.to_s && $__parts.key?(th.part))
    return false if th.kind == :loop
    th = th.by
  end
  false
end

# __next_thread is the one furthest behind; of those at one time a run, and then the
# one that comes first in the order of what they tell (runtime.rb, SusynthTold). It is asked at every step, and there may be 300.
def __next_thread
  first = at = nil
  $__run.each do |t|
    time = t.time
    next if first && (time > at || (time == at && __before?(first, t)))
    first, at = t, time
  end
  first
end

def __before?(a, b)
  return a.kind == :run if (a.kind == :run) != (b.kind == :run)
  c = a.path <=> b.path
  c.zero? ? a.seq < b.seq : c.negative?
end

# SusynthDoer is a thread as what it did is counted: what it did is still of the last
# two seconds when it has ended, and is then of the one that started it, or of those of
# its part that are gone. th is nil then, and to is whose it is; nobody's where a set
# or a loop was taken away. ended is how many have ended into it.
SusynthDoer = Struct.new(:th, :to, :ended, :part)
$__gone = {} # by part, the threads that have ended with none left that started them

def __doer(d)
  d = d.to while d.to
  d
end

# __count counts what a thread did in a step that began at a time.
def __count(th, began, did)
  if !th.mute_until.nil? && began < th.mute_until - 1e-9
    # a new version that catches up with the old one: nothing waits for it, but it is
    # not to have no end
    th.quiet = [began, 0] if th.quiet.nil? || began > th.quiet[0] + 2.0
    __too_much(th) if (th.quiet[1] += did) > MOST_WORK
    return
  end
  slot = ($__now * WORK_OVER / 2).floor
  if $__slots.empty? || $__slots.last[0] != slot
    $__slots << [slot, {}.compare_by_identity]
    $__done -= $__slots.shift[1].values.sum while $__slots.first[0] <= slot - WORK_OVER
  end
  h = $__slots.last[1]
  h[th.doer] = (h[th.doer] || 0) + did
  $__done += did
  __relieve if $__done > MOST_WORK
end

# __relieve stops what did the most, and what did half as much as that, until the
# rest is within the bound. A thread stands with the one that started it, for as long
# as that plays: a loop that starts many short threads is what is stopped.
def __relieve
  loop do
    did = Hash.new(0).compare_by_identity
    $__slots.each { |_, h| h.each { |d, n| did[__doer(d)] += n } }
    did.reject! { |d, _| d.th.nil? && d.ended.nil? } # taken away
    $__done = did.values.sum
    return if $__done <= MOST_WORK
    kin = did.keys.group_by { |d| d.th ? __started_by(d.th).doer : d }
    all = kin.map { |root, ds| [root, ds, ds.sum { |d| did[d] }] }
    most = all.map(&:last).max
    all.each do |root, ds, n|
      next if n * 2 < most
      d = root
      d = ds.max_by { |x| did[x] } if root.th && did[root] * 2 < n
      th = d.th
      # threads that each start the next, and end: the last goes. What one that has
      # ended did by itself is over, and stops nothing
      th = __threads.select { |t| t.part == d.part }.max_by(&:seq) if th.nil? && d.ended > 20
      if d.th.nil?
        $__gone.delete($__gone.key(d))
        d.ended = nil
      end
      __too_much(th) if th&.alive
    end
  end
end

# __started_by is the first thread there was, of those that play, on the way to one.
def __started_by(th)
  while th.by
    th.by = th.by.by while th.by && !th.by.alive # what has ended is let go
    break unless th.by
    th = th.by
  end
  th
end

# __ended has what a thread did be of the one that started it, as it ends: or of
# nobody, where it was stopped, or is of a set that another took the place of.
def __ended(th)
  d = th.doer
  d.th = nil
  return if th.old || th.retire_at || th.stopped
  th.by = th.by.by while th.by && !th.by.alive
  if th.by
    d.to = th.by.doer
  else
    d.to = ($__gone[th.part] ||= SusynthDoer.new(nil, nil, 0, th.part))
    d.to.ended += 1
  end
end

def __too_much(th)
  line = th.kind == :loop ? 0 : __buffer_line(th.fiber.backtrace_locations) # a thread's, where it sleeps
  loc = th.block&.source_location
  line = loc[1] if line.zero? && loc && loc[0] == "buffer"
  what = th.kind == :loop ? "live_loop :#{th.name}: " : ""
  text = "#{what}it plays and sleeps more often than there is time to work out, so it is stopped: make its sleeps longer"
  unless $__warned[key = [:much, line, what]] # fifty threads of one line are said once
    $__warned[key] = true
    __push($__now, { kind: "mistake", part: th.part, line: line, text: text })
  end
  th.stopped = true # what it did is not the doing of what started it
  __loop_fallback(th) if th.kind == :loop
  __finish(th)
end

def __go_on(th)
  before, work = th.time, $__work
  __step(th)
  __count(th, before, 1 + $__work - work)
  if th.old == :first || (th.kind == :run && !th.alive)
    th.old = nil if th.old == :first
    __cull
  end
  return unless th.alive
  # sleep 0 gives way, so the guard on what runs on never sees it
  if th.time > before + 1e-9 || before > th.still_at + 1e-9
    th.still, th.still_at = 0, [th.time, before].max
  elsif (th.still += 1) >= MOST_STILL
    __nosleep_finish(th)
  end
end

def __until(to, most)
  raise "no set has been run" unless $__taken
  to = to.to_f
  most = MOST_EVENTS if most <= 0 || most > MOST_EVENTS
  $__asked = to if to > $__asked
  steps = 0
  began = nil
  loop do
    th = __next_thread
    now = th ? [th.time, $__now].max : Float::INFINITY
    if (told = $__told.first) && (at = [told[0] + $__back, $__now].max) <= now
      now, th = at, nil
    end
    break if now >= to + $__back
    safe = [now - $__back, $__settled].max
    began ||= safe
    ready = $__queue.empty? || $__queue.first[0] > safe ? 0 : ($__queue.bsearch_index { |e| e[0] > safe } || $__queue.size)
    return __given(most, safe) if ready >= most || (steps >= MOST_STEPS && (ready.positive? || safe > began))
    steps += 1
    $__now = now
    __settle
    unless $__retiring.empty?
      # an old version waiting for a cue ends when the new one has taken over
      $__retiring.reject! { |w| !w.alive || w.retire_at.nil? || (w.retire_at < now && (__finish(w) || true)) }
    end
    if th
      __go_on(th)
    else
      $__told.shift[1].call
    end
  end
  ready = $__queue.bsearch_index { |e| e[0] >= to } || $__queue.size
  __given([most, ready].min, to)
end

# __given is an answer of the first n events there are, complete up to a time
# unless there are more of them before it.
def __given(n, upto)
  es = $__queue.shift(n)
  upto = $__queue.first[0] if !$__queue.empty? && $__queue.first[0] < upto
  out = es.map { |at, _, e| __written(at, e) }.join(",")
  "{\"given\":{\"events\":[#{out}],\"up_to\":#{upto}}}"
end

def __written(at, e)
  s = +"{\"at\":#{at},\"kind\":\"#{e[:kind]}\""
  e.each do |k, v|
    case k
    when :kind then next
    when :options
      next if v.empty?
      s << ",\"options\":[" << v.map { |n, x| "{\"name\":#{SusynthJSON.text(n)},\"value\":#{x.finite? ? x : 0}}" }.join(",") << "]"
    when :pair then v[0] = true
    when :fx, :off then next
    when :line then s << ",\"line\":#{v}" unless v.zero?
    else s << ",\"#{k}\":#{SusynthJSON.write(v)}" unless v == ""
    end
  end
  s << "}"
end

def __run_set(code, run)
  source, tree, got, armed = __unswept(code) do
    source = __preparse(code)
    tree = __parse(source)
    got = __reading(code, source, tree)
    [source, tree, got, __arm(source, got[:plants])]
  rescue SyntaxError => e
    return [{ "Line" => __syntax_line(e), "Text" => __syntax_msg(e) }]
  end
  parts = got[:parts].to_h { |p| [p["Name"], true] }
  own = $__names[:samples].keys
  samples = own + (run["samples"] || []).reject { |n| $__names[:samples].key?(n) }
  $__silent = __silences(run)
  $__voices = (run["voices"] || []).to_h { |n| [n, true] }
  unheard = __unheard(got)
  back = __goes_back(got[:calls], got[:tempo])
  # what is said now, at its line, is not said again as it plays
  warned = unheard.to_h { |kind, n, _| ["silent #{kind} #{n}", true] }
  got[:synths].each { |n, _| warned["synth #{n}"] = true }
  got[:samples].each { |n, _| warned["smp#{n}"] = true }
  __tell(run["at"] || 0) do
    $__own_sdur = (run["lengths"] || []).each_with_index.to_h { |d, i| [(run["samples"] || [])[i].to_s, d.to_f] }
    __take(source, tree, armed, parts, samples, run["afresh"], warned, got[:tempo].zero? ? __tempo_of(run) : BPM) # one that the code names is the code's to set, where it stands
    $__back = back
  end
  $__taken = true
  __unknown(got, run["samples"] || [], run["voices"] || []) +
    unheard.map { |kind, n, line| { "Line" => line, "Text" => __silent_words(kind, n), "Warning" => true, "Absent" => true } }
end

# __silences are Sonic Pi's synths and samples that are not among what susynth
# says it can play. Where it names no synths it plays none of the module's
# sounds, and its own voice stands for them all.
def __silences(run)
  voices, samples = run["voices"] || [], run["samples"] || []
  return {} if voices.empty?
  (($__synths - voices - SOUND_IN).map { |n| "synth #{n}" } + ($__names[:samples].keys - samples).map { |n| "sample #{n}" }).to_h { |n| [n, true] }
end

# __unheard is which of those a set names, and where: that is said as it is
# taken, before their moment comes, and not once more then.
def __unheard(got)
  { "synth" => got[:synths], "sample" => got[:samples] }.flat_map do |kind, names|
    names.uniq(&:first).select { |n, _| $__silent.key?("#{kind} #{n}") }.map { |n, line| [kind, n, line] }
  end
end

# __came is something that came in, as the cue Sonic Pi has for it.
def __came(c)
  at = c["at"] || 0
  device = c["name"].to_s.downcase.gsub(/[^a-z0-9_\-]+/, "_")
  midi = "/midi:#{device}:#{c["channel"] || 1}/"
  level = (((c["level"] || 0) * 127).round).clamp(0, 127)
  case c["kind"]
  when "cue"
    path = c["name"].to_s
    values = (c["values"] || []).map { |v| (t = v["text"]) && !t.empty? ? t : (v["number"] || 0) }
  when "note"
    path = midi + (level.zero? ? "note_off" : "note_on")
    values = [c["number"] || 0, level]
  when "control"
    path = midi + "control_change"
    values = [c["number"] || 0, level]
  else return
  end
  __tell(at) { __ext_cue(path, $__now, values) }
end

def __stop_part(at, part)
  __tell(at) do
    $__stopped[part] = true
    $__queue.reject! do |at, _, e|
      next false unless at >= $__settled && (part.empty? || e[:part] == part)
      next !e[:fx].given if e[:kind] == "effect-end" # one that was told of is to end
      next !e[:pair][0] if e[:off] # nor is a note that was given left to sound
      e[:fx].given = false if e[:kind] == "effect"
      true
    end
    list = part.empty? ? __threads : __threads.select { |th| th.part == part }
    list.each { |th| __finish(th) }
  end
end

# ---- reading -------------------------------------------------------------------------

# A set is read from Ruby's own syntax tree of it.
SusynthNode_ = RubyVM::AbstractSyntaxTree::Node

# __literal is what a node says in so many words: a symbol, a text or a number.
def __literal(node)
  return nil unless node.is_a?(SusynthNode_)
  case node.type
  when :SYM, :STR, :INTEGER, :FLOAT, :LIT then node.children[0]
  end
end

# __call_of is the name and the arguments of a call of a word (play 60).
def __call_of(node, type = node.type, kids = node.children)
  case type
  when :FCALL
    args = kids[1]
    of = args.is_a?(SusynthNode_) && args.type
    args = args.children.find { |c| c.is_a?(SusynthNode_) && c.type == :LIST } if %i[BLOCK_PASS ARGSPUSH ARGSCAT].include?(of)
    [kids[0], args.is_a?(SusynthNode_) && (of == :LIST || args.type == :LIST) ? args.children.compact : []]
  when :VCALL then [kids[0], []]
  end
end

def __option(args, key)
  h = args.last
  return nil unless h.is_a?(SusynthNode_) && h.type == :HASH && h.children[0].is_a?(SusynthNode_)
  h.children[0].children.each_slice(2) { |k, v| return v if __literal(k) == key }
  nil
end

# The words that play nothing by themselves: a set with none but these at its
# top has no part called main.
QUIET = %i[use_bpm use_synth use_synth_defaults use_sample_defaults use_merged_synth_defaults use_merged_sample_defaults
           use_random_seed use_random_source use_transpose use_octave use_debug use_cue_logging use_osc use_real_time
           use_sched_ahead_time use_arg_checks use_timing_guarantees use_midi_defaults use_bpm_mul use_sample_bpm
           load_sample load_samples set get define defonce ndefine comment puts print p require ring scale chord knit
           range spread bools line note rand rand_i rrand rrand_i dice one_in choose shuffle set_volume! sleep wait sync cue
           with_fx with_bpm with_synth with_synth_defaults with_sample_defaults with_transpose with_octave with_random_seed
           with_random_source control density].freeze

# __inside_texts finds the lines of here-documents (<<~TEXT), which Ruby's tree
# does not place.
def __inside_texts(lines)
  text = {}
  ends = []
  lines.each_with_index do |l, i|
    if ends.empty?
      l.sub(/(\A|\s)#.*/, "").scan(/<<[~-]?(["'`]?)([A-Za-z_]\w*)\1/) { ends << $2 }
    else
      text[i + 1] = true
      ends.shift if l.strip == ends.first
    end
  end
  text
end

# What begins a set's time, what has a thread or a tempo of its own, and what has its block done once, there and then.
BEGINS = %i[play play_chord play_pattern play_pattern_timed play_tuned synth sample sleep wait sync sync_bpm live_loop in_thread at time_warp live_audio].to_h { |w| [w, true] }.freeze
APART = %i[live_loop in_thread at time_warp with_bpm comment].to_h { |w| [w, true] }.freeze
ONCE = %i[with_fx with_synth with_synth_defaults with_sample_defaults with_merged_synth_defaults with_merged_sample_defaults with_transpose with_octave
          with_cent_tuning with_tuning with_random_seed with_random_source uncomment].to_h { |w| [w, true] }.freeze
MAYBE = %i[IF UNLESS CASE CASE2 CASE3 WHILE UNTIL FOR AND OR RESCUE LAMBDA].to_h { |t| [t, true] }.freeze
CALLS = { FCALL: true, VCALL: true }.freeze

# __tempo_read is the tempo a set's text says it is in, which the bars are counted at, and 0 where it says none: the last
# use_bpm with a number before anything sounds or sleeps, or else the first after. One that a condition or a number of times decides about, or
# that is in a function, is not counted, and one in a thread of its own is that thread's. With it comes the line that makes the bars
# and the notes part, if one does, and whether that is a number: [60.0, [12, true]].
def __tempo_read(tree)
  tempo, unsteady, begun, defs = 0.0, nil, false, {}
  has = lambda do |node, words|
    found = false
    __walk(node, nil, CALLS, ->(n, _, type, kids) { found ||= words.key?(__call_of(n, type, kids || n.children)[0]) }) if node.is_a?(SusynthNode_)
    found
  end
  define = ->(name, body) { defs[name] = [has.(body, { use_bpm: true }), has.(body, BEGINS)] }
  look = lambda do |node, sure|
    return node.each { |n| look.(n, sure) } if node.is_a?(Array)
    return unless node.is_a?(SusynthNode_)
    type, kids = node.type, node.children
    case type
    when :DEFN then return define.(kids[0], kids[1])
    when :ITER
      word, args = kids[0].is_a?(SusynthNode_) ? __call_of(kids[0]) : nil
      if %i[define defonce ndefine].include?(word)
        define.(__literal(args[0]), kids[1])
      elsif APART.key?(word)
        begun ||= word != :comment && (word != :with_bpm || has.(kids[1], BEGINS))
      else
        look.(kids[0], sure)
        look.(kids[1], sure && ONCE.key?(word))
      end
      return
    when :FCALL, :VCALL
      word, args = __call_of(node, type, kids)
      look.(args, sure)
      if word == :use_bpm
        v = __literal(args[0])
        if !v.is_a?(Numeric) || !sure
          unsteady ||= [node.first_lineno, false] unless v.is_a?(Symbol)
        elsif !begun
          tempo, unsteady = v.to_f, nil
        elsif v.to_f != tempo
          unsteady ||= [node.first_lineno, true]
          tempo = v.to_f if tempo.zero?
        end
      elsif (d = defs[word])
        unsteady ||= [node.first_lineno, false] if d[0]
        begun ||= d[1]
      end
      begun ||= BEGINS.key?(word)
      return
    end
    kids.each { |k| look.(k, sure && !MAYBE.key?(type)) }
  end
  look.(tree, true)
  [tempo, unsteady]
end

# __unsteady is what is said of a tempo that the bars can't go by.
def __unsteady(got)
  line, number = got[:unsteady]
  return [] unless line
  at = got[:tempo].zero? ? "#{BPM.to_i}, or at what a # bpm line says" : got[:tempo].to_s.delete_suffix(".0")
  why = number ? "the tempo changes as the set plays" : "the tempo is worked out as the set runs"
  [{ "Line" => line, "Text" => "#{why}: the notes go by it, and the bars are counted at #{at}", "Warning" => true }]
end

# READ are the nodes that __reading looks at.
READ = PLANTED.merge(%i[STR DSTR XSTR DXSTR DREGX FCALL VCALL].to_h { |t| [t, true] }).freeze

# __reading is what a set's text says. source is code as Ruby reads it, and tree
# its syntax tree; none, for a set Ruby cannot read.
def __reading(code, source, tree)
  got = { parts: [], comments: [], samples: [], synths: [], calls: [], plants: [], tempo: 0.0, input: false }
  lines = code.split("\n", -1)
  lines = [""] if lines.empty?
  text = __inside_texts(lines) # the lines that go on with a text begun on another: no comment starts there
  loops = [] # [name, first, last], as they stand
  main = []
  if tree
    __walk(tree, nil, READ, lambda do |node, inside, type, kids|
      case type
      when :STR, :DSTR, :XSTR, :DXSTR, :DREGX
        first, last = node.first_lineno, node.last_lineno
        (first + 1..last).each { |n| text[n] = true } if last > first
        next inside
      when :ITER, :FCALL, :VCALL then nil
      else
        got[:plants] << [node, type, kids]
        next inside
      end
      got[:plants] << [node, type, kids] if type == :ITER
      name, args = type == :ITER && kids[0].is_a?(SusynthNode_) ? __call_of(kids[0]) : nil
      if name == :live_loop && (n = __literal(args[0])).to_s != ""
        loops << [n.to_s, node.first_lineno, node.last_lineno]
        inside = n.to_s
      elsif name == :in_thread && (n = __literal(__option(args, :name))).to_s != ""
        loops << [n.to_s, node.first_lineno, node.last_lineno]
        inside = n.to_s
      end
      word, args = __call_of(node, type, kids) unless type == :ITER
      if word
        got[:calls] << [word, args, node.first_lineno]
        case word
        when :sample
          got[:samples] << [args[0].children[0].to_s, node.first_lineno] if args[0].is_a?(SusynthNode_) && __literal(args[0]).is_a?(Symbol)
        when :use_synth, :with_synth, :synth
          got[:synths] << [args[0].children[0].to_s, node.first_lineno] if __literal(args[0]).is_a?(Symbol)
          got[:input] ||= SOUND_IN.include?(__literal(args[0]).to_s)
        when :live_audio then got[:input] = true
        end
        main << node.first_lineno if inside.nil? && !QUIET.include?(word) && !(%i[live_loop in_thread].include?(word) && loops.any? { |l| l[1] == node.first_lineno })
      end
      inside
    end)
    got[:tempo], got[:unsteady] = __tempo_read(tree) if got[:calls].any? { |w, _, _| w == :use_bpm }
  else
    lines.each_with_index do |l, i|
      if (m = l.match(/\A\s*live_loop[ (]\s*:([A-Za-z_]\w*)/))
        loops << [m[1], i + 1, i + 1]
      elsif loops.any? && !l.strip.empty? && l.match?(/\A\s/)
        loops.last[2] = i + 1
      elsif (m = l.match(/\A\s*use_bpm[ (]\s*(\d+(\.\d+)?)/))
        got[:tempo] = m[1].to_f if got[:tempo].zero?
      end
    end
  end
  got[:tempo] = 0.0 unless got[:tempo].between?(MIN_TEMPO, MAX_TEMPO)
  lines.each_with_index do |l, i|
    body = l.strip
    got[:comments] << { "Line" => i + 1, "Text" => body[1..].strip } if body.start_with?("#") && !text[i + 1]
  end
  got[:parts] = __parts_of(loops, main, lines.size)
  got
end

# __parts_of has the parts in order and apart, each name once: of two loops of a
# name the last, which is the one that plays, and of a loop inside another the
# lines of its own.
def __parts_of(loops, main, count)
  last = {}
  loops.each { |l| last[l[0]] = l }
  spans = last.values.sort_by { |l| [l[1], -l[2]] }
  out = []
  spans.each do |name, a, b|
    if (o = out.last) && a <= o["Last"]
      next if a <= o["First"] # on one line with the loop it is in: played as that
      o["Last"] = a - 1
    end
    out << { "Name" => name, "First" => a, "Last" => b, "Heard" => true }
  end
  unless main.empty? || last.key?("main")
    n = main.min
    n += 1 while n <= count && out.any? { |p| n.between?(p["First"], p["Last"]) }
    if n <= count
      stop = out.map { |p| p["First"] }.select { |f| f > n }.min || count + 1
      ends = main.select { |x| x.between?(n, stop - 1) }.max || n
      out << { "Name" => "main", "First" => n, "Last" => ends, "Heard" => true }
      out.sort_by! { |p| p["First"] }
    end
  end
  out
end

# __unknown is a set's names that nothing here or in susynth has.
def __unknown(got, samples, voices)
  out = []
  got[:samples].uniq.each do |n, line|
    # which samples of the person's own there are is told as a set is run, and not before
    next if samples.nil? || $__names[:samples].key?(n) || samples.include?(n)
    out << { "Line" => line, "Text" => "there is no sample :#{n}", "Warning" => true }
  end
  got[:synths].uniq.each do |n, line|
    next if __synth?(n) || voices.include?(n) || n == "sfz"
    out << { "Line" => line, "Text" => __no_synth(n), "Warning" => true }
  end
  out
end

# What a set may say that this module does not do yet, or does not do here.
NOT_DONE = {
  live_audio: LIVE_IN, **TRACKS.to_h { |w| [w, __needs_app(w)] },
  midi_sysex: "midi_sysex is not sent: it can change what an instrument has stored",
  run_file: "run_file cannot read a file from here", eval_file: "eval_file cannot read a file from here",
  load_buffer: "load_buffer cannot read a file from here"
}.freeze

GAMEPAD = "nothing comes in from a gamepad here: this waits for ever"

# __not_done is what a call asks for that is not here, by its word or by what it is given.
def __not_done(word, args)
  return NOT_DONE[word] if NOT_DONE.key?(word)
  of = __literal(args[0])
  case word
  when :osc_send, :use_osc, :with_osc then __osc_off(args)
  when :sync, :sync_bpm, :get then GAMEPAD if of.to_s.start_with?("/gamepad")
  when :synth, :use_synth, :with_synth then LIVE_IN if SOUND_IN.include?(of.to_s)
  when :use_bpm, :with_bpm then MIDI_CLOCK if of == :midi
  when :sample, :use_sample_bpm, :with_sample_bpm, :sample_duration
    if of.is_a?(String) && __sample_path?(of) then __no_file(of)
    elsif __option(args, :onset) then "#{ONSETS}; the whole sample plays"
    end
  end
end

# __out_of_range are the options of a set that its text shows to be so. Which synth a play has is not always to be seen
# there: it is told where it is wrong for any that has the option.
PLAYS = %i[play play_chord play_pattern play_pattern_timed use_synth_defaults use_merged_synth_defaults with_synth_defaults with_merged_synth_defaults].freeze
SAMPLE_DEFAULTS = %i[use_sample_defaults use_merged_sample_defaults with_sample_defaults].freeze
def __out_of_range(word, args, line)
  h = args.last
  return [] unless h.is_a?(SusynthNode_) && h.type == :HASH && h.children[0].is_a?(SusynthNode_)
  of = __literal(args[0])
  o = h.children[0].children.each_slice(2).filter_map { |k, v| (k = __literal(k)) && [k.to_sym, __literal(v)] }.to_h
  names, called = case word
                  when :synth then [[of.to_s], ":#{of}"]
                  when :sample then [[__player_of(o)], "a sample"]
                  when *SAMPLE_DEFAULTS then [["stereo_player"], "a sample"]
                  when :with_fx then [["fx_#{of}"], "the effect :#{of}"]
                  when *PLAYS then [$__ranges.keys.reject { |k| k.start_with?("fx_", "main_") || k.end_with?("_player") }, "a note"]
                  when :control then [$__ranges.keys, "a sound"]
                  end
  return [] unless names
  o = o.select { |_, v| v.is_a?(Numeric) }
  o.filter_map do |k, v|
    have = names.select { |n| __rules(n, k) || __fault(n, k, v, o) }
    faults = have.map { |n| __fault(n, k, v, o) }
    next if have.empty? || !faults.all?
    { "Line" => line, "Text" => "#{__faulty(k, v, called, faults.first)}. #{PLAYS_ON}", "Warning" => true }
  end
end

def __no_file(path)
  return "sample #{path.inspect}: a set reads no folders. Put the files in susynth's samples folder, and name the one that is to play" unless path.match?(SAMPLE_EXT)
  n = __file_name(path)
  return "sample #{path.inspect}: a set reads no files, and susynth can give no sample this name: put it in the samples folder#{__to_rename(n)}, and play :#{__nameable(n)}" unless __nameable(n) == n
  "sample #{path.inspect}: a set reads no files. This plays the one named #{n} in susynth's samples folder, and is silent where there is none"
end

# __nobodys are the words of a set that nothing knows: neither Ruby, nor Sonic Pi, nor the set, which
# may make its own. They are looked for only where all of them can be seen: a set that makes classes, or runs
# text as code, may have others.
UNSEEN = /\b(class|module|eval|instance_eval|instance_exec|class_eval|run_code|Struct|method_missing|define_method|attr_\w+|refine|include|extend|DelegateClass)\b/
def __nobodys(got, code)
  return [] if code.match?(UNSEEN)
  own = code.scan(/\b(?:def\s+(?:self\.)?|(?:define|ndefine|defonce)[\s(]*:?["']?)([A-Za-z_]\w*[?!=]?)/).flatten.to_h { |n| [n.to_sym, true] }
  got[:calls].filter_map do |word, _, line|
    next if own.key?(word) || word == :it || respond_to?(word, true)
    { "Line" => line, "Text" => "there is no word #{word} here: what comes to it ends with a mistake", "Warning" => true }
  end
end

# __osc_off is said where a set sends OSC to a program: whether it goes is the person's to say, and
# a set cannot know. What goes to Sonic Pi's own port stays in the set as a cue, and an osc with no
# use_osc is such a one. An address that is not written out is taken for another.
def __osc_off(args)
  host, port = __literal(args[0]), args[1] ? __literal(args[1]) : OSC_OWN[1]
  to = host && port && begin
    __osc_to(host, port)
  rescue ArgumentError
    nil # said as the set runs
  end
  "OSC goes out only where OSC from sets is on, in susynth's Settings. It is off until you turn it on" unless to && __osc_own?(*to)
end

# __read_set reads a set. susynth asks several things of one text, one after
# another (read, hints, mistakes): it is read once for all of them.
$__read_last = nil
def __read_set(code)
  return $__read_last[1] if $__read_last && $__read_last[0] == code
  $__read_last = nil # not both at once in memory
  $__read_last = [code, __read_anew(code)]
  $__read_last[1]
end

# __unswept has a text read without looking for what can be let go meanwhile: that is a quarter of the time,
# and there is little to find. A long text would fill the memory so.
UNSWEPT = 300_000
def __unswept(code)
  return yield if code.bytesize > UNSWEPT || GC.disable
  begin
    yield
  ensure
    GC.enable
  end
end

def __read_anew(code) = __unswept(code) { __read_text(code) }

def __read_text(code)
  source = __preparse(code)
  tree = __parse(source)
  [__reading(code, source, tree), []]
rescue SyntaxError => e
  line = __syntax_line(e).clamp(0, code.count("\n") + 1)
  [__reading(code, source, nil), [{ "Line" => line, "Text" => __syntax_msg(e) }]]
end

def __read(code)
  got, wrong = __read_set(code)
  { "Parts" => got[:parts], "Comments" => got[:comments], "Tempo" => got[:tempo],
    "Samples" => got[:samples].map(&:first).uniq, "Input" => got[:input], "Mistakes" => wrong }
end

def __hints(code)
  got, wrong = __read_set(code)
  return [] unless wrong.empty?
  said = got[:calls].filter_map { |w, args, line| (why = __not_done(w, args)) && { "Line" => line, "Text" => why, "Warning" => true } }
  unless code.match?(/\b(use|with)_arg_checks\b/) # which says otherwise
    said += got[:calls].flat_map { |w, args, line| __out_of_range(w, args, line) }
  end
  (said + __unsteady(got) + __nobodys(got, code)).uniq.sort_by { |m| m["Line"] }
end

MIN_TEMPO = 10
MAX_TEMPO = 999

def __description
  words = lambda do |group, list|
    list.map { |w, about| { "Text" => w, "Group" => group, "About" => about } }
  end
  { "Name" => "sonicpi", "Title" => "Sonic Pi", "Kind" => "notes", "Version" => "0.2.0", "Versions" => [],
    "Extensions" => [".rb"], "CommentMark" => "#", "PartWord" => "loop", "NotesWord" => "play",
    "MinTempo" => MIN_TEMPO, "MaxTempo" => MAX_TEMPO, "start_tempo" => BPM,
    "Groups" => [{ "Name" => "play", "About" => "what makes a sound" }, { "Name" => "time", "About" => "when it is made" },
                 { "Name" => "notes", "About" => "notes, scales and lists" }, { "Name" => "chance", "About" => "by chance, the same each time" }],
    "Words" => words.("play", {
      "play" => "play 60: a note, by its number or its name (:c4)",
      "sample" => "sample :bd_haus: a sample",
      "synth" => "synth :tb303, note: 40: a note on a synth",
      "use_synth" => "use_synth :saw: the synth that plays from here on",
      "with_fx" => "with_fx :reverb do ... end: an effect round what is in it"
    }) + words.("time", {
      "live_loop" => "live_loop :drums do ... end: plays round and round, and can be changed as it does",
      "sleep" => "sleep 1: wait a beat",
      "use_bpm" => "use_bpm 120: beats a minute",
      "sync" => "sync :drums: wait for a cue",
      "cue" => "cue :go: wake what waits for it",
      "in_thread" => "in_thread do ... end: play beside what follows",
      "at" => "at [0, 1, 3] do ... end: at each of these beats from now",
      "stop" => "stop: end this loop"
    }) + words.("notes", {
      "chord" => "chord :e3, :minor: a chord's notes",
      "scale" => "scale :c4, :major: a scale's notes",
      "ring" => "ring 1, 2, 3: a list that goes round",
      "tick" => ".tick: the next of a list, each time",
      "look" => ".look: where tick has got to",
      "spread" => "spread 3, 8: 3 hits spread over 8 steps"
    }) + words.("chance", {
      "rrand" => "rrand 60, 100: a number between two",
      "choose" => "choose [60, 64, 67]: one of a list",
      "one_in" => "one_in 3: true one time in three",
      "use_random_seed" => "use_random_seed 42: other chances, the same each time"
    }),
    "Cannot" => ["read a file of yours: susynth finds the samples"] +
                ($__tables == "sonic-pi" ? [] : ["choose by chance as Sonic Pi does without Sonic Pi's tables of random numbers, which it finds where Sonic Pi is installed, or in the folder sonicpi-tables"]) }
end

# The effects of this module, by which a set's comments can put a part, or a bus,
# through one (# drums through echo phase 0.25). They are not this code's own: a
# test holds the list to effects/. What other modules bring susynth says with its
# question.
EFFECTS = %w[
  autotuner band_eq bitcrusher bpf compressor distortion echo eq filter flanger gverb hpf ixi_techno krush level lpf
  mono nbpf nhpf nlpf normaliser nrbpf nrhpf nrlpf octaver pan panslicer ping_pong pitch_shift rbpf reverb rhpf
  ring_mod rlpf slicer tanh tremolo vowel whammy wobble
].freeze

# ---- the answer ----------------------------------------------------------------------

# A person's own tables of random numbers (chance/put.go): the helper puts them in the
# place of this module's in a new copy's memory (shut/shut.go), and says here whose they
# are, before anything else is asked: tables, a tab, and one of these.
$__tables = nil # whose they are; nil: this module's
TABLES_SAY = {
  nil => "what is left to chance is not as in Sonic Pi: this module's own tables of random numbers play. Its page says how to have Sonic Pi's",
  "sonic-pi" => "what is left to chance is as in Sonic Pi: its own tables of random numbers play",
  "others" => "what is left to chance is by the tables of random numbers in the folder sonicpi-tables, which are not Sonic Pi's",
  "faulty" => "the folder sonicpi-tables has no tables of random numbers that can be read: this module's own play, and other notes than in Sonic Pi"
}.freeze

def __take_tables(question)
  raise "a set has been run" if $__taken
  whose = question.chomp.delete_prefix("tables\t")
  raise "tables of nobody" unless TABLES_SAY.key?(whose)
  $__tables = whose
  "{}"
end

# __say_tables says once which tables play, as a set first leaves something to chance.
def __say_tables
  return unless $__cur
  $__tables_said = true
  __said(TABLES_SAY[$__tables])
end

def __ask(question)
  return __take_tables(question) if question.start_with?("tables\t")
  q = SusynthJSON.read(question)
  play = q["play"] || {}
  code = (q["code"] || "").dup
  code.scrub!("\ufffd")
  case q["ask"]
  when "until" then __until(play["to"] || 0, play["most"] || 0)
  when "describe" then SusynthJSON.write({ "wire" => 1, "can" => %w[check play fx-names], "description" => __description })
  when "read" then SusynthJSON.write({ "reading" => __read(code) })
  when "mistakes" then SusynthJSON.write({ "mistakes" => __unknown(__read_set(code)[0], nil, []) })
  when "hints" then SusynthJSON.write({ "mistakes" => __hints(code) })
  when "aimless" then "{}"
  when "fx-names" then SusynthJSON.write({ "names" => (EFFECTS + (q["effects"] || []).map(&:to_s)).uniq.sort })
  when "run" then SusynthJSON.write({ "mistakes" => __run_set(code, play["run"] || {}) })
  when "came"
    raise "nothing is said to have come in" unless play["came"]
    __came(play["came"])
    "{}"
  when "stop"
    __stop_part(play["at"] || 0, q["part"].to_s)
    "{}"
  else raise "this reader does not answer #{q["ask"].inspect}"
  end
rescue Exception => e
  # in the set's own words where it can be, and never without an answer
  SusynthJSON.write({ "error" => e.message.to_s.lines.first.to_s.strip })
end

# __names takes names.txt: the synths, what each has by default, which options go by the tempo, and the samples
# with their lengths.
# __take_ranges takes ranges.txt: an option, what it may be, and what has it so.
def __take_ranges(text)
  n = ->(x) { x.to_f == x.to_i ? x.to_i : x.to_f }
  text.lines.reject { |l| l.start_with?("#") }.each do |l|
    arg, rule, of = l.chomp.split("\t")
    rule = case rule
           when "fixed" then ["fixed"]
           when /\Aone (.*)/ then ["one", $1.split.map(&n)]
           when /\A(not|or) (.*)/ then [$1, n.($2)]
           when /\Awith (\w+) <=(.*)/ then ["with", $1, n.($2)]
           when /\A(>=?)(.*)/ then [$1, n.($2)]
           when /\A(<=?)(.*)/ then [$1, nil, n.($2)]
           when /\A(.*)(\.\.|<>)(.*)\z/ then [$2, n.($1), n.($3)]
           else raise "ranges.txt: #{rule}"
           end.freeze
    of.split(",").each { |s| (($__ranges[s] ||= {})[arg.to_sym] ||= []) << rule }
  end
end

def __take_names(text)
  synths, catalogue, tempo, samples = text.lines.reject { |l| l.start_with?("#") }.map(&:chomp)
  $__synths = synths.split(",")
  $__synthset = $__synths.to_h { |n| [n, true] }
  ents, _, units = catalogue.split("~", 3)
  ents.split(",").each do |e|
    n, note, kv = e.split("|", 3)
    $__nat[n] = true
    $__nnote[n] = note.to_f unless note.to_s.empty?
    $__ndef[n] = kv.split(";").to_h { |x| k, v = x.split("=", 2); [k.to_sym, v.to_f] } unless kv.to_s.empty?
  end
  $__tempo = tempo.split(",").to_h { |x| x.split(":", 2) }
  $__fxunits = units.split(",")
  $__fxunitset = $__fxunits.to_h { |u| [u, true] }
  $__sdur = samples.split(",").to_h { |x| n, d = x.split("=", 2); [n, d.to_f] }
  $__samples = $__sdur.keys
  $__sampleset = $__samples.to_h { |n| [n, true] }
  $__names = { samples: $__sdur.dup.freeze }
end
