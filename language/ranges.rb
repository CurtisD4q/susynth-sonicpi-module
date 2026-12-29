# ranges.rb writes ranges.txt: what Sonic Pi lets each option of its synths, its sample players and its
# effects be, from its own list (app/server/ruby/lib/sonicpi/synths/synthinfo.rb).
#
#   ruby language/ranges.rb SONIC-PI > language/ranges.txt
#
# SONIC-PI is a checkout of the commit that names.sh names. It is run again only when another is to be followed.
lib = File.join(ARGV.fetch(0), "app", "server", "ruby")
$LOAD_PATH.unshift(lib, File.join(lib, "lib"))
Dir[File.join(lib, "vendor", "*", "lib")].each { |d| $LOAD_PATH << d }
require "core"
require "sonicpi/synths/synthinfo"

def said(rule)
  n = ->(x) { x.is_a?(Numeric) && x == x.to_i ? x.to_i : x }
  case rule[:kind]
  when :positive, :min then "#{rule[:incl] ? ">=" : ">"}#{n.(rule[:min])}"
  when :max then "#{rule[:incl] ? "<=" : "<"}#{n.(rule[:max])}"
  when :between then rule[:incl] ? "#{n.(rule[:min])}..#{n.(rule[:max])}" : "#{n.(rule[:min])}<>#{n.(rule[:max])}"
  when :one_of then "one #{rule[:options].map { |x| n.(x) }.join(" ")}"
  when :not then "not #{rule[:value]}"
  when :positive_or then "or #{rule[:other]}"
  when :sum_max then "with #{rule[:other]} <=#{n.(rule[:max])}"
  end
end

rows = Hash.new { |h, k| h[k] = [] }
SonicPi::Synths::SynthInfo.get_all.each do |key, info|
  info.arg_info.each do |arg, about|
    info.arg_validations(arg).each { |v| (r = said(v[3])) && rows[[arg.to_s, r]] << key.to_s }
    rows[[arg.to_s, "fixed"]] << key.to_s unless about[:modulatable]
  end
end
puts "# What Sonic Pi lets an option be, and which have it so. Written by language/ranges.rb: do not change by hand.",
     "# fixed: control does not change it. or -1: that, or 0 and above. with a <=1: added to a no more than 1."
rows.sort.each { |(arg, rule), of| puts [arg, rule, of.uniq.sort.join(",")].join("\t") }
