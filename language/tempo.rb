# tempo.rb prints which options of Sonic Pi's synths and effects go by the tempo, by its own
# list (app/server/ruby/lib/sonicpi/synths/synthinfo.rb, bpm_scale). All others are in seconds
# at any tempo. names.sh writes what it prints into names.txt, on one line.
#
#   ruby -E UTF-8 language/tempo.rb SONIC-PI/app/server/ruby/lib
#
# A sound is NAME:option;option=2;... and an effect's name begins with fx_. After = is what the
# option is, in beats, where a set gives none: at another tempo than 60 it is told. What a
# synth's envelope is where a set gives none is on the line before.
$LOAD_PATH.unshift ARGV.fetch(0)
require "sonicpi/synths/synthinfo"

ENVELOPE = %i[attack decay sustain release].freeze
sounds = SonicPi::Synths::SynthInfo.get_all.reject { |name, _| name.start_with?("fx_replace_") }
puts(sounds.sort.map do |name, info|
  options = info.bpm_scale_args.map do |o|
    is = info.arg_defaults[o]
    told = is.is_a?(Numeric) && !is.zero? && (name.start_with?("fx_") || !ENVELOPE.include?(o))
    told ? "#{o}=#{is}" : o
  end
  "#{name}:#{options.join(";")}"
end.join(","))
