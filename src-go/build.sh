#!/bin/sh

go build -buildmode c-shared -o libmyexec.so
env LD_PRELOAD=./libmyexec.so /bin/sh
