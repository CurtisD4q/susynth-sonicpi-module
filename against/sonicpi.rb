# sonicpi.rb runs Sonic Pi's own language, by the Ruby of a checkout of it, and writes down what each of its examples asks
# for: each note, sample, effect and change, with its time, and each thing it prints. No sound is made: what would send
# to its server is stood in for here, and its clock goes on as soon as nobody has anything to do.
#
#   ruby against/sonicpi.rb SONIC-PI language/names.txt SECONDS OUT.json
#
# `go run ./against examples` runs it (Ruby 3.3 was used) and holds the language here to it. The lengths of the samples are those of names.txt.
require 'json'; require 'set'; require 'monitor'; require 'timeout'; require 'fileutils'
require 'tmpdir'
ROOT = File.join(File.expand_path(ARGV.fetch(0)), "")
ENV["HOME"] = HOME = Dir.mktmpdir("sonicpi") # Sonic Pi keeps a folder at home
MAIN = Process.pid
at_exit { FileUtils.rm_rf(HOME) if Process.pid == MAIN }
module Real
  NOW = Time.method(:now).unbind; SLEEP = Kernel.method(:sleep).unbind
  def self.sleep(s) = SLEEP.bind_call(Kernel, s)
end
# ---- the clock: it goes on when nobody runs
module Clock
  BASE = 1_800_000_000.0
  @m = Mutex.new; @now = 0.0; @wait = []; @n = 0; @on = false
  class << self
    attr_accessor :on, :now, :limit
    def at(t, th = nil, &blk)
      @m.synchronize { @n += 1; e = [t, @n, th, blk]; i = @wait.bsearch_index { |x| (x[0] <=> t) == 1 } || @wait.size; @wait.insert(i, e); e }
    end
    def sleep(s)
      return Real.sleep(s) unless @on
      q = Queue.new
      at(@now + [s.to_f, 0].max) { q << 1 }
      q.pop
    end
    def quiet?
      me = Thread.current
      Thread.list.all? { |t| t == me || t.status == "sleep" || !t.status }
    end
    # at_work? is whether a thread is in the set's own code, and in no sync, which can wait for good.
    def at_work?
      Thread.list.any? do |t|
        next if t == Thread.current
        b = t.backtrace || []
        b.any? { |l| l.start_with?("eval:") } && b.none? { |l| l.match?(/\bsync'\z/) }
      end
    end
    def run(limit, wall)
      since = nil
      ended = Process.clock_gettime(Process::CLOCK_MONOTONIC) + wall
      loop do
        ok = 0
        while ok < 8
          Real.sleep(0.0001); ok = quiet? ? ok + 1 : 0
          return :wall if Process.clock_gettime(Process::CLOCK_MONOTONIC) > ended
        end
        e = @m.synchronize { @wait.shift }
        unless e # nobody waits for a time: it is over, if it stays so
          still = (1..40).all? { Real.sleep(0.001); quiet? && @wait.empty? }
          next unless still
          return :idle unless at_work?
          # a busy computer can have one of a set's threads look asleep that is about to go on
          since ||= Process.clock_gettime(Process::CLOCK_MONOTONIC)
          return "stopped early" if Process.clock_gettime(Process::CLOCK_MONOTONIC) - since > 20
          Real.sleep(0.05)
          next
        end
        since = nil
        return :limit if e[0] > limit
        @now = e[0] if e[0] > @now
        e[3].call
      end
    end
  end
end
class Time
  class << self
    alias_method :real_now, :now
    def now(*a, **k) = Clock.on ? at(Clock::BASE + Clock.now) : real_now(*a, **k)
  end
end
module Kernel
  alias_method :real_sleep, :sleep
  def sleep(s = nil) = Clock.on && s ? Clock.sleep(s) : (s ? real_sleep(s) : real_sleep)
  def self.sleep(s = nil) = Clock.on && s ? Clock.sleep(s) : (s ? Real.sleep(s) : real_sleep)
end
$stdout.reopen(File::NULL)
require ROOT + "app/server/ruby/core"
%w[runtime lang/core lang/midi event_history thread_id lang/western_theory lang/sound].each { |f| require ROOT + "app/server/ruby/lib/sonicpi/" + f }
include SonicPi::Util
DUR = File.read(ARGV.fetch(1)).lines.last.chomp.split(",").to_h { |x| n, d = x.split("="); [n, Float(d)] } # the samples and their lengths
$ev = []; $evm = Mutex.new
def rec(t, h) = $evm.synchronize { $ev << { t: (t.to_f - Clock::BASE).round(5) }.merge(h) }
module SonicPi
  class FakeBuf
    attr_reader :id, :path, :name
    def initialize(id, path, name, dur = nil) = (@id, @path, @name, @dur, @slices, @sem = id, path, name, dur, {}, Mutex.new)
    def to_i = @id
    def to_f = @id.to_f
    def duration = @dur || DUR.fetch(@name)
    def num_chans = 2
    def num_frames = (duration * 44100).to_i
    def sample_rate = 44100
    def sp_thread_safe? = true
    def free = nil
    def state = :live
    def wait_for_allocation = nil
    def slices(num = 16, start = 0, finish = 1)
      @sem.synchronize do
        step = (finish - start) / num.to_f
        @slices[[num, start, finish]] ||= Array.new(num.to_i) { |n| { start: start + n * step, finish: start + (n + 1) * step, index: n } }.ring
      end
    end
    def onset_slices = raise("stand-in: no onsets")
    def onsets(*) = raise("stand-in: no onsets")
    def to_s = "#<Buffer #{@name}>"
    alias inspect to_s
  end
  class FakeBus
    attr_reader :id
    def initialize(id) = @id = id
    def to_i = @id
    def to_f = @id.to_f
    def free = nil
    def sp_thread_safe? = true
  end
  class FakeStudio
    include Util
    attr_accessor :control_delta, :cent_tuning, :bit_depth, :mixer_group, :rebooting
    attr_reader :server
    def initialize(lang)
      @lang, @id, @m, @ends, @bufs, @control_delta, @cent_tuning = lang, 10, Mutex.new, {}, {}, default_control_delta, 0
      @fxbus = {}; @server = self; @mixer_group = Group.new(1, self, "M"); @vol = 1.0; @drive = 1.0; @bufn = {}; @kids = {}
      @mixer_group.send(:handle_n_go, nil)
    end
    def next = @m.synchronize { @id += 1 }
    # what a node asks of its server
    def async_add_event_handlers(*) = nil
    def add_event_handler(*) = nil
    def async_event(*) = nil
    def wait_for_reply(p, *) = p.get
    def mixer_bus = FakeBus.new(0)
    def rand_buf_id = 9999
    def new_fx_bus = FakeBus.new(self.next)
    def new_group(pos, target, name = "") = (g = Group.new(self.next, self, name); (@kids[target.to_i] ||= []) << g; g.send(:handle_n_go, nil); g)
    def new_synth_group(id = -1) = new_group(:tail, @mixer_group, "run")
    def now_t = @lang.__get_spider_time || Time.now
    def delta(id)
      d = __system_thread_locals.get(:sonic_pi_local_control_deltas) or return 0
      x = (d[id] ||= @control_delta); d[id] += @control_delta; x
    end
    def trigger_synth(name, group, args, info, now = false, tm = false, pos = :tail)
      id = self.next
      n = SynthNode.new(id, group, self, name.to_s, args, info)
      group.subnode_add(n); (@kids[group.to_i] ||= []) << n
      n.send(:handle_n_go, nil)
      a = {}; args.each { |k, v| a[k.to_s] = v }
      fx = name.to_s.start_with?("sonic-pi-fx_")
      return n if name.to_s =~ /basic_mixer|mixer$/ && now
      inb, outb = a.delete("in_bus"), a.delete("out_bus"); a.delete("rand_buf")
      buf = a["buf"]; h = {}
      d = info ? info.arg_defaults : {}
      if fx
        @fxbus[inb.to_i] = [name.to_s.sub("sonic-pi-fx_", ""), outb.to_i]
        h = { k: "fx", v: name.to_s.sub("sonic-pi-fx_", "") }
        a["buffer"] = nil if a.key?("buffer")
      elsif buf && @bufs.values.find { |b| b.to_i == buf.to_i } && name.to_s =~ /player|sampler/
        b = @bufs.values.find { |x| x.to_i == buf.to_i }
        a.delete("buf"); h = { k: "sample", v: b.name }
        life = b.duration * (((a["finish"] || 1).to_f - (a["start"] || 0).to_f).abs) / [(a["rate"] || 1).to_f.abs, 1e-6].max
        s = a["sustain"]; life = [life, (a["attack"].to_f + a["decay"].to_f + s.to_f + a["release"].to_f)].min if s && s.to_f >= 0
        Clock.at(Clock.now + life + 0.5) { Thread.new { finish(n) } }
      else
        h = { k: "note", v: name.to_s.sub("sonic-pi-", "") }
        g = ->(k) { v = a[k]; v = d[k.to_sym] if v.nil?; v = d[v] if v.is_a?(Symbol); v.to_f }
        Clock.at(Clock.now + g["attack"] + g["decay"] + g["sustain"] + g["release"] + 0.5) { Thread.new { finish(n) } }
      end
      return n if h[:v] == "scope_out" # what its window draws: it is not heard
      h[:into] = path(outb.to_i) - ["scope_out"]
      h[:o] = a.reject { |_, v| v.nil? }.transform_values { |v| v.respond_to?(:to_f) ? v.to_f.round(5) : v.to_s }
      h[:id] = id
      rec(now_t, h)
      n
    end
    def path(bus) = (f = @fxbus[bus]) ? (path(f[1]) + [f[0]]) : []
    def finish(n) = (n.send(:handle_n_end, nil) rescue nil)
    def deep(n) = ((@kids.delete(n.to_i) || []).each { |x| deep(x) }; finish(n))
    def node_ctl(node, args, now = false)
      h = resolve_synth_opts_hash_or_array(args)
      rec(now_t + delta(node.to_i), { k: "control", id: node.to_i, o: h.to_h { |k, v| [k.to_s, v.to_f.round(5)] } }) unless now
    end
    def kill_node(id, now = false)
      n = id
      t = now_t + (now ? 0 : delta(id.to_i))
      rec(t, { k: "control", id: id.to_i, o: { "kill" => 1.0 } }) unless now || id.is_a?(Group)
      Clock.at([t.to_f - Clock::BASE, Clock.now].max) { Thread.new { deep(n) } }
    end
    def node_pause(n, *) = rec(now_t + delta(n.to_i), { k: "control", id: n.to_i, o: { "pause" => 1.0 } })
    def node_run(n, *) = rec(now_t + delta(n.to_i), { k: "control", id: n.to_i, o: { "run" => 1.0 } })
    def node_map(*) = nil
    def node_move(node, *a) = nil
    def group_clear(*) = nil
    def load_sample(path)
      return [@bufs[path], true] if @bufs[path]
      raise "No sample exists with path:\n  #{path}" unless File.exist?(path)
      [@m.synchronize { @bufs[path] ||= FakeBuf.new(20000 + @bufs.size, path, File.basename(path, ".*")) }, false]
    end
    def sample_loaded?(p) = @bufs.key?(p)
    def free_sample(*) = nil
    def free_all_samples = nil
    def allocate_buffer(name, dur) = @bufn[[name, dur]] ? [@bufn[[name, dur]], true] : [(b = FakeBuf.new(30000 + @bufn.size, "@#{name}", "@#{name}", dur); @bufs["@#{name}"] = @bufn[[name, dur]] = b), false]
    def set_volume(v, *) = (@vol = [[v, 0].max, 1].min; rec(now_t, { k: "mixer", o: { "amp" => v.to_f } }))
    def volume = @vol
    def set_drive(v, *) = (@drive = v; rec(now_t, { k: "mixer", o: { "pre_amp" => v.to_f.round(5) } }))
    def drive = @drive
    def mixer_control(o) = rec(now_t, { k: "mixer", o: o.to_h { |k, v| [k.to_s, v.to_f] } })
    def mixer_reset = nil
    def mixer_invert_stereo(*) = nil
    def mixer_stereo_mode = nil
    def mixer_mono_mode = nil
    def recording? = false
    def wait_for_reboot_complete(*) = true
    def track_info(*) = nil
    def track_names = []
    def kill_live_synth(*) = nil
    def scsynth_info = { sample_rate: 44100.0 }
    def last_cold_swap_completed_at = nil
    def set_global_timewarp!(*) = nil
    def set_audio_latency!(*) = nil
    def trigger_live_synth(id, name, group, args, info, now, tm, pos, *b) = trigger_synth(name, group, args, info, now, tm, pos)
    def method_missing(m, *a) = raise(NotImplementedError, "stand-in: the server has no #{m}")
    def respond_to_missing?(*) = false
  end
  class FakeLink
    BPM = 120.0
    attr_accessor :bpm
    def link_tempo(*, **) = @bpm || BPM
    def link_is_playing?(*, **) = true
    def link_transport_state(*, **) = { playing: true, anchored: true }
    def link_set_bpm!(b, *) = raise(NotImplementedError, "stand-in: set_link_bpm!")
    def link_sleep(s) = Kernel.sleep(s)
    def link_get_beat_at_clock_time(t, *, **) = (t.to_f - Clock::BASE - 0.5) * link_tempo / 60.0
    def link_get_clock_time_at_beat(b, *, **) = Clock::BASE + 0.5 + b * 60.0 / link_tempo
    def link_get_next_beat_and_clock_time_at_phase(phase, q, safety, **)
      now = (Time.now.to_f - Clock::BASE - 0.5) * link_tempo / 60.0
      b = (now / q).floor * q + q + phase
      b += q if link_get_clock_time_at_beat(b) - Time.now.to_f < safety
      [b, link_get_clock_time_at_beat(b)]
    end
    def clock_timelines(*) = []
    def link_audio_channels(*) = []
    def method_missing(m, *a, **k) = raise(NotImplementedError, "stand-in: Link has no #{m}")
  end
  class FakeOut
    def initialize(k) = @k = k
    def osc_flush!(*) = nil
    def send_osc_at(t, h, p, path, *a) = rec(t.to_f - 0.5, { k: "osc", v: path, o: {} })
    def midi_send_at(t, path, *a) = rec(t.to_f - 0.5, { k: "midi", v: path, a: a.map(&:to_s), o: {} })
    def method_missing(*) = nil
  end
  class CmpLang
    attr_accessor :mod_sound_studio
    include SonicPi::RuntimeMethods
    include SonicPi::Lang::Core
    include SonicPi::Lang::WesternTheory
    include SonicPi::Lang::Sound
    include SonicPi::Lang::Midi
    def initialize
      @msg_queue = Queue.new; __set_default_user_thread_locals!
      @system_init_thread_id = ThreadId.new(-1); @system_cue_stamper = CueStamper.new
      @settings = Config::Settings.new("/bogus/x.txt"); @version = @server_version = Version.new(5, 1, 0, "final")
      @life_hooks = LifeCycleHooks.new; @cue_events = IncomingEvents.new; @job_counter = Counter.new(-1)
      @job_subthreads = {}; @job_main_threads = {}; @named_subthreads = {}; @job_subthread_mutex = Mutex.new; @osc_cue_server_mutex = Mutex.new
      @user_methods = Module.new; singleton_class.include(@user_methods)
      @live_loop_scope_slots = {}; @live_loop_scope_slots_mutex = Mutex.new; @block_end_lines = {}; @block_end_lines_mutex = Mutex.new
      @user_jobs = Jobs.new; @session_id = "x"; @snippets = {}
      @system_state = EventHistory.new; @user_state = EventHistory.new; @event_history = EventHistory.new
      @gui_cue_log_idxs = Counter.new; @gui_heartbeats = {}; @gui_last_heartbeat = nil; @save_queue = SizedQueue.new(20)
      @register_cue_event_lambda = lambda do |t, p, i, d, b, m, address, args, sat = 0|
        address = address[0] if address.is_a?(Array)
        args = args.__sp_make_thread_safe
        @event_history.set(t.to_r, p, i, d, b, m, address.to_s.freeze, args)
        rec(t, { k: "cue", v: address.to_s, o: {} }) unless address.to_s.start_with?("/set")
      end
      @link_api = FakeLink.new; @osc_api = FakeOut.new("osc"); @midi_api = FakeOut.new("midi")
      @system_state.sched_ahead_time = default_sched_ahead_time
      # what sound.rb sets as it begins
      @simple_sampler_args = [:amp, :amp_slide, :amp_slide_shape, :amp_slide_curve, :pan, :pan_slide, :pan_slide_shape, :pan_slide_curve, :cutoff, :cutoff_slide, :cutoff_slide_shape, :cutoff_slide_curve, :lpf, :lpf_slide, :lpf_slide_shape, :lpf_slide_curve, :hpf, :hpf_slide, :hpf_slide_shape, :hpf_slide_curve, :rate, :slide, :beat_stretch, :rpitch, :attack, :decay, :sustain, :release, :attack_level, :decay_level, :sustain_level, :env_curve]
      init_tuning; @sample_paths_cache = {}; @sample_loader = SampleLoader.new("#{Paths.samples_path}/**")
      @job_groups = {}; @job_group_mutex = Mutex.new; @job_mixers = {}; @job_mixers_mutex = Mutex.new; @job_busses = {}; @job_busses_mutex = Mutex.new
      @cold_swap_generation = Concurrent::AtomicFixnum.new(0)
      @mod_sound_studio = FakeStudio.new(self)
      lk = lambda { |name, duration = nil| @mod_sound_studio.allocate_buffer(name.to_sym, (duration || 8) * (__get_spider_sleep_mul || 1))[0] }
      @buffer_lookup_w_hash_syntax = SonicPi::Lang::Sound.const_defined?(:BufferLookup) ? SonicPi::Lang::Sound::BufferLookup.new(lk) : nil
    end
    def __delayed_user_message(s) = rec(__get_spider_time, { k: "said", v: (s.is_a?(String) ? s : s.inspect), o: {} })
    def __schedule_delayed_blocks_and_messages!(*) = (__system_thread_locals.set_local(:sonic_pi_local_spider_delayed_messages, []); __system_thread_locals.set_local(:sonic_pi_local_spider_delayed_blocks, []); nil)
    def __ensure_audio_studio_ready! = nil
    def job_bus(id) = (@jb ||= FakeBus.new(5))
    def __error(e, m = nil)
      l = (e.backtrace || []).find { |x| x.start_with?("eval:") }
      rec((__get_spider_time || Time.now), { k: "mistake", v: "#{e.class}: #{e.message.to_s.lines.first.to_s.strip[0, 160]}", line: l ? l[/eval:(\d+)/, 1].to_i : 0, o: {} })
    end
    def __syntax_error(e, m = nil) = rec(Time.now, { k: "mistake", v: "SyntaxError: #{e.message.to_s.lines.first.to_s[0, 120]}", o: {} })
  end
end
WARM = SonicPi::CmpLang.new # the names of the samples are read once, before any set
WARM.instance_eval { sample_find_candidates([:bd_haus]) }
# what a design has where a set names nothing: a number, or the name of another option
DEFAULTS = SonicPi::Synths::SynthInfo.get_all.to_h do |key, info|
  [key.to_s, info.arg_defaults.to_h { |k, v| [k.to_s, v.is_a?(Symbol) ? v.to_s : v.to_f] }]
end

def one(code, secs)
  r, w = IO.pipe
  pid = fork do
    r.close
    begin
      Clock.on = true
      l = SonicPi::CmpLang.new; l.instance_variable_set(:@sample_loader, WARM.instance_variable_get(:@sample_loader))
      l.__spider_eval(code)
      how = Clock.run(secs + 0.0001, 600)
      w.write JSON.dump({ how: how, at: Clock.now, events: $evm.synchronize { $ev.select { |e| e[:t] <= secs } } })
    rescue Exception => e
      w.write JSON.dump({ how: "#{e.class} #{e.message[0, 200]}", events: [] })
    end
    w.close; exit!(0)
  end
  w.close; s = r.read; Process.wait(pid)
  JSON.parse(s)
end
root = File.join(ROOT, "etc", "examples")
sets = Dir[File.join(root, "*", "*.rb")].sort.to_h { |f| [f.delete_prefix(root + "/").delete_suffix(".rb"), one(File.read(f), ARGV.fetch(2).to_f)] }
File.write(ARGV.fetch(3), JSON.dump({ defaults: DEFAULTS, sets: sets }))
