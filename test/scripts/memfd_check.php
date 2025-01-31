<?php

if ($_ENV["DD_INJECTION_ENABLED"] != "tracer") {
    echo "missing-env\n";
    exit;
}


$pid = getmypid();
$files = glob("/proc/{$pid}/fd/*");
foreach ($files as $file) {
    if (is_link($file)) {
        $name = readlink($file);
        if (!strpos($name, "memfd:dd_language_detected") !== false) {
            continue;
        }

        echo exec("cat $file");
        exit;
    }
}

echo "memfd-file-not-found\n";
