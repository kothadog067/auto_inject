#!/bin/bash

# build preload library
cd ld_preload || exit
gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl

cd ..

mkdir -p ddog

# copy over preload library
cp ld_preload/launcher.preload.so ddog

cd ddog || exit

# download java tracer
wget -O dd-java-agent.jar https://dtdg.co/latest-java-tracer

# download node tracer
npm init -y
npm install dd-trace
