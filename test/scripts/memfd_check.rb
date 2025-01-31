if ENV['DD_INJECTION_ENABLED'] != 'tracer' then
  puts "missing-env"
  exit
end

pid = Process.pid
Dir.glob("/proc/#{pid}/fd/*").each do |f|
  if !File.symlink?(f) then
    return
  end
  if !File.readlink(f).include?("memfd:dd_language_detected") then
    return
  end
  puts File.read(f)
end

puts "memfd-file-not-found"
