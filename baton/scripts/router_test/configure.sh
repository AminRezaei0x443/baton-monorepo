#!/bin/bash

# CONFIGURE

docker exec -it chain1 batond tx router configure --from alice --fees 1000stake -y
docker exec -it chain0 batond tx router configure --from alice --fees 1000stake -y
docker exec -it chain2 batond tx router configure --from alice --fees 1000stake -y
docker exec -it chain3 batond tx router configure --from alice --fees 1000stake -y
