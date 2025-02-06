<?php

$DB_PATH = __DIR__.'/docker_images_db.json';

$DOCKER_IMAGES = [
    'apm-inject',
    'dd-lib-java-init',
    'dd-lib-dotnet-init',
    'dd-lib-python-init',
    'dd-lib-php-init',
    'dd-lib-js-init',
    'dd-lib-ruby-init',
];

function err($msg) {
    echo $msg."\n";
    exit(1);
}
