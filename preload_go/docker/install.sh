#!/bin/sh

make
sudo cp auto_inject_runc /usr/local/bin
sudo cp daemon.json /etc/docker
sudo systemctl reload docker