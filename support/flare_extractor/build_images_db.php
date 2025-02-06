#!/usr/bin/env php
<?php

require_once __DIR__.'/common.php';

$MAX_PAGES = 5;
$URL_TPL = 'https://registry.hub.docker.com/v2/repositories/datadog/%s/tags?page_size=100';

$db = [];
foreach ($DOCKER_IMAGES as $image) {
    $i = 0;
    $done = false;
    while (!$done && ++$i <= $MAX_PAGES) {
        $content = file_get_contents(sprintf($URL_TPL, $image));
        if ($content === false) {
            err('Cannot call the Docker hub API');
        }
        $response = json_decode($content, true);
        if ($response === null) {
            err('Cannot decode the json response');
        }

        foreach ($response['results'] as $res) {
            $db[$image][$res['digest']][$res['name']] = $res;
            foreach ($res['images'] as $img) {
                $db[$image][$img['digest']][$res['name']] = $res;
            }
        }
        $done = ($response['next'] === null);
    }
}

file_put_contents($DB_PATH, json_encode($db, JSON_PRETTY_PRINT));
