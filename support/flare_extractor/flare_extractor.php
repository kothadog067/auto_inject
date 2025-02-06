#!/usr/bin/env php
<?php

require_once __DIR__.'/common.php';

if ($argc < 2) {
    err(sprintf('Usage: %s path_to_the_flare_root_directory', $argv[0]));
}

$workloadFile = rtrim($argv[1], '/').'/workload-list.log';

$fd = fopen($workloadFile, 'r');
if ($fd === false) {
    err('Cannot open workload file at '.$workloadFile);
}

if (!file_exists($DB_PATH)) {
    echo "Docker images DB not found, building it...\n";
    exec(__DIR__.'/build_images_db.php', $output, $result_code);
    if ($result_code) {
        err('Cannot build the Docker images DB. '.$output);
    }
}

$content = file_get_contents($DB_PATH);
if ($content === false) {
    err("Cannot open '$DB_PATH'");
}
$db = json_decode($content, true);
if ($db === null) {
    err("Cannot read the database");
}

$images = [];
while ($line = fgets($fd)) {
    if (!str_starts_with($line, 'Repo tags:') || !str_contains($line, 'datadog')) {
        continue;
    }

    if (preg_match('#.*/datadog(?:hq)?/[\w\-]+:(.*)]#', $line, $matches)) {
        $tag = $matches[1];

        $line = fgets($fd);
        if ($line && preg_match('#.*/datadog(?:hq)?/([\w\-]+)@(sha256:[a-f0-9]+)#', $line, $matches)) {
            $name = $matches[1];
            $hash = $matches[2];

            if (!in_array($name, $DOCKER_IMAGES)) {
                continue;
            }

            if (!isset($db[$name][$hash])) {
                echo "WARN: Hash not found for image $name ($hash). Try to rebuild the Docker images DB.\n";
                $images[$name.':'.$tag][] = 'NOT FOUND';
                continue;
            }

            foreach ($db[$name][$hash] as $t => $val) {
                $images[$name.':'.$tag][] = $t;
            }
        }
    }
}

ksort($images);
foreach ($images as $name => $tags) {
    sort($tags);

    $mostPrecise = array_reduce($tags, function ($carry, $item) {
        $dotCount = substr_count($item, '.');
        return ($dotCount > substr_count($carry, '.')) ? $item : $carry;
    }, '');

    echo sprintf("%s %s %s\n",
        str_pad($name, 30),
        str_pad(ltrim($mostPrecise, 'v'), 10),
        json_encode($tags)
    );
}
