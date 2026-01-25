# Init Relayer
./rly config init

# Add Chains
./rly chains add --file ./configs/chain0-config.json baton-0
./rly chains add --file ./configs/chain1-config.json baton-1
./rly chains add --file ./configs/chain2-config.json baton-2

# Restore Keys
./rly keys restore baton-0 k0 "question earth fence speak remain broken govern grant ribbon blossom ankle ribbon shed iron position vault staff noble volcano heart domain enlist couch card"
./rly keys restore baton-1 k1 "question earth fence speak remain broken govern grant ribbon blossom ankle ribbon shed iron position vault staff noble volcano heart domain enlist couch card"
./rly keys restore baton-2 k2 "question earth fence speak remain broken govern grant ribbon blossom ankle ribbon shed iron position vault staff noble volcano heart domain enlist couch card"

# Fund Relayer
docker container exec -it chain0 batond tx bank send alice cosmos1m873lan7tvuvzahndzyl9lg9932azmelgz9yjv 10000000stake -y
docker container exec -it chain1 batond tx bank send alice cosmos1m873lan7tvuvzahndzyl9lg9932azmelgz9yjv 10000000stake -y
docker container exec -it chain2 batond tx bank send alice cosmos1m873lan7tvuvzahndzyl9lg9932azmelgz9yjv 10000000stake -y

# Setup Channel

./rly keys use baton-0 k0 && ./rly keys use baton-1 k1 && ./rly keys use baton-2 k2

./rly paths new baton-0 baton-1 path1
sleep 1
./rly tx clients path1
sleep 4
./rly tx connection path1
sleep 10

./rly paths new baton-1 baton-2 path2
sleep 1
./rly tx clients path2
sleep 4
./rly tx connection path2
sleep 10

./rly paths new baton-0 baton-2 path3 baton-1
sleep 1
./rly tx channel path3 --src-port transfer --dst-port transfer --order unordered --version "ics20-1/validators:1" --override
