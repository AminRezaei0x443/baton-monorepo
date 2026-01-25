#!/bin/bash

rly keys use baton-0 k0 && rly keys use baton-1 k1 && rly keys use baton-2 k2 && rly keys use baton-3 k3

rly paths new baton-0 baton-1 path1
sleep 1
rly tx clients path1
sleep 4
rly tx connection path1
sleep 10
rly tx channel path1 --src-port router --dst-port router --order unordered --version "router-1"
sleep 10

rly paths new baton-1 baton-2 path2
sleep 1
rly tx clients path2
sleep 4
rly tx connection path2
sleep 10
rly tx channel path2 --src-port router --dst-port router --order unordered --version "router-1"
sleep 10

rly paths new baton-2 baton-3 path3
sleep 1
rly tx clients path3
sleep 4
rly tx connection path3
sleep 10
rly tx channel path3 --src-port router --dst-port router --order unordered --version "router-1"

# rly paths new baton-3 baton-0 path4
# sleep 1
# rly tx clients path4
# sleep 4
# rly tx connection path4
# sleep 10
# rly tx channel path4 --src-port router --dst-port router --order unordered --version "router-1"