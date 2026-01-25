# docker compose down && docker run -it -v ${PWD}:/baton baton-bin:latest && docker compose up -d --build chain0 chain1 chain2 relayer1 relayer2
# docker compose down && ignite chain build && docker compose up -d --build chain0 chain1 chain2 relayer1

# docker compose -f only-chains.yml down && docker compose  -f only-chains.yml up -d --build

# Stop the chain, copy in the changes, restart the chain
# echo '#!/bin/bash' > rd_tmp.sh
# echo 'kill -SIGKILL $(ps aux | egrep batond | egrep -v grep | awk '"'"'{ print $2 }'"'"')' >> rd_tmp.sh
# echo 'kill -SIGKILL $(ps aux | egrep ignite | egrep -v grep | awk '"'"'{ print $2 }'"'"')' >> rd_tmp.sh
# sudo chmod 777 rd_tmp.sh

# docker cp ./rd_tmp.sh chain0:/go/rd_tmp.sh
# docker cp ./rd_tmp.sh chain1:/go/rd_tmp.sh
# docker cp ./rd_tmp.sh chain2:/go/rd_tmp.sh
# docker cp ./rd_tmp.sh chain3:/go/rd_tmp.sh

# Build proto
# cd ./x/router
# ./resolve_imports.sh
# cd -
# ./bin/ignite generate proto-go -y
# ./bin/ignite chain build --skip-proto -y

# docker container exec -it chain0 /go/rd_tmp.sh
docker exec -it chain0 rm -rf /go/baton/ 
docker cp ../baton/. chain0:/go/baton/

# docker container exec -it chain1 /go/rd_tmp.sh
docker exec -it chain1 rm -rf /go/baton/ 
docker cp ../baton/. chain1:/go/baton/
docker exec -it chain1 bash -c "sed -i 's/baton-0/baton-1/g' /go/baton/config.yml"

# docker container exec -it chain2 /go/rd_tmp.sh
docker exec -it chain2 rm -rf /go/baton/ 
docker cp ../baton/. chain2:/go/baton/
docker exec -it chain2 bash -c "sed -i 's/baton-0/baton-2/g' /go/baton/config.yml"

# docker container exec -it chain3 /go/rd_tmp.sh
# docker exec -it chain3 rm -rf /go/baton/ 
# docker cp ../baton/. chain3:/go/baton/
# docker exec -it chain3 bash -c "sed -i 's/baton-0/baton-3/g' /go/baton/config.yml"

docker container exec -idt chain0 bash -c "ignite chain serve -v --reset-once --skip-proto -y > /go/logs/chain0.txt"
docker container exec -idt chain1 bash -c "ignite chain serve -v --reset-once --skip-proto -y > /go/logs/chain1.txt"
docker container exec -idt chain2 bash -c "ignite chain serve -v --reset-once --skip-proto -y > /go/logs/chain2.txt"
# docker container exec -idt chain3 bash -c "ignite chain serve -v --reset-once --skip-proto -y > /go/logs/chain3.txt"

# docker container stop relayer1 && docker container rm relayer1
# docker compose up -d relayer1

# rm rd_tmp.sh

