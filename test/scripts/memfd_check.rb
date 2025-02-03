if ENV['DD_INJECTION_ENABLED'] != 'tracer'
  puts "missing-env"
  exit
end

pid = Process.pid
Dir.glob("/proc/#{pid}/fd/*").each do |f|
  next if !File.symlink?(f)
  next if !File.readlink(f).start_with?(ENV['MEMFD_LANGUAGE_DETECT_FILENAME'])
  puts File.read(f)
  exit
end

puts "memfd-file-not-found"
