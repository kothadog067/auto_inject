<?php

if ($_ENV["DD_INJECTION_ENABLED"] != "tracer") {
    echo "missing-env\n";
    exit;
}

$pid = getmypid();
$files = glob("/proc/{$pid}/fd/*");
foreach ($files as $file) {
    if (!is_link($file)) {
        continue;
    }

    $name = readlink($file);
    if (strpos($name, $_ENV["MEMFD_FILENAME"]) !== 0) {
        continue;
    }

    echo shell_exec("cat $file");
    exit;
}

echo "memfd-file-not-found\n";
