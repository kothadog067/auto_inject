if ENV['DD_INJECTION_ENABLED'] != 'tracer'
  puts "missing-env"
  exit
end

pid = Process.pid
Dir.glob("/proc/#{pid}/fd/*").each do |f|
  next if !File.symlink?(f)
  next if !File.readlink(f).include?("memfd:dd_language_detected")
  puts File.read(f)
  exit
end

puts "memfd-file-not-found"
