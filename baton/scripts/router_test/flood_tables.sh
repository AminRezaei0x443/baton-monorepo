#!/bin/bash

# FLOOD

docker exec -it chain1 batond tx router flood --from alice --gas auto -y
docker exec -it chain0 batond tx router flood --from alice --gas auto -y
docker exec -it chain2 batond tx router flood --from alice --gas auto -y
docker exec -it chain3 batond tx router flood --from alice --gas auto -y
sleep 23

# UPDATE

docker exec -it chain1 batond tx router update-routing-table --from alice --gas auto -y
docker exec -it chain0 batond tx router update-routing-table --from alice --gas auto -y
docker exec -it chain2 batond tx router update-routing-table --from alice --gas auto -y
docker exec -it chain3 batond tx router update-routing-table --from alice --gas auto -y
