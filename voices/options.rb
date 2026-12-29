# options.rb writes testdata/sonicpi-options.txt: the options that Sonic Pi lets control change on each synth that is here, by its own
# list (app/server/ruby/lib/sonicpi/synths/synthinfo.rb). Those of a slide (_slide, _slide_shape, _slide_curve) are left out.
#
#   ruby voices/options.rb SONIC-PI > voices/testdata/sonicpi-options.txt
#
# SONIC-PI is a checkout of the commit that language/names.sh names. It is run again only when another is to be followed.
lib = File.join(ARGV.fetch(0), "app", "server", "ruby")
$LOAD_PATH.unshift(lib, File.join(lib, "lib"))
Dir[File.join(lib, "vendor", "*", "lib")].each { |d| $LOAD_PATH << d }
require "core"
require "sonicpi/synths/synthinfo"

here = File.read(File.join(__dir__, "synths.go")).scan(/^\t"(\w+)": /).flatten
SonicPi::Synths::SynthInfo.get_all.sort.each do |key, info|
  next unless here.include?(key.to_s)
  may = info.arg_info.select { |arg, about| about[:modulatable] && arg !~ /_slide(_shape|_curve)?\z/ }.keys
  puts "#{key} #{may.sort.join(" ")}"
end
