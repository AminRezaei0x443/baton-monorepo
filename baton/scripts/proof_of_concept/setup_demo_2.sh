#!/bin/bash

rly keys use baton-0 k0 && rly keys use baton-1 k1 && rly keys use baton-2 k2 && rly keys use baton-3 k3

rly paths new baton-0 baton-1 path1
sleep 1
rly tx clients path1
sleep 4
rly tx connection path1
sleep 10

rly paths new baton-1 baton-2 path2
sleep 1
rly tx clients path2
sleep 4
rly tx connection path2
sleep 10

rly paths new baton-0 baton-3 path3
sleep 1
rly tx clients path3
sleep 4
rly tx connection path3
sleep 10

rly paths new baton-3 baton-2 path4
sleep 1
rly tx clients path4
sleep 4
rly tx connection path4
sleep 10

rly paths new baton-3 baton-1 path7
sleep 1
rly tx clients path7
sleep 4
rly tx connection path7
sleep 10

rly paths new baton-0 baton-2 path5 baton-1
sleep 1
rly tx channel path5 --src-port transfer --dst-port transfer --order unordered --version "ics20-1/validators:1" --override

rly paths new baton-0 baton-2 path6 baton-3
sleep 1
rly tx channel path6 --src-port transfer --dst-port transfer --order unordered --version "ics20-1/validators:1" --override

rly paths new baton-0 baton-1 path8 baton-3
sleep 1
rly tx channel path8 --src-port transfer --dst-port transfer --order unordered --version "ics20-1/validators:1" --override


# Network Topology
#
#
#    ---- 1 ---- 2
#  /      |    /
# 0 ----- 3 --
#
# Channels
# 0 - 1 - 2
# 0 - 3 - 2
# 0 - 3 - 1
