#!/bin/bash

# This is a script for deploying baton on containers launched
# using docker swarm.

# Usage: ./deploy.sh

usage() {
    echo "Usage: $0"
}

is_number() {
    re='^[0-9]+$'
    if ! [[ $1 =~ $re ]] ; then
        echo "error: Replicas argument is not a number" >&2
        exit 1
    fi
}

# Stop the chain, copy in the changes, restart the chain
echo '#!/bin/bash' > rd_tmp.sh
echo 'kill -SIGKILL $(ps aux | egrep ignite | egrep -v grep | awk '"'"'{ print $2 }'"'"')' >> rd_tmp.sh
sudo chmod 777 rd_tmp.sh

CONTAINER_IDS=$(docker container list -q)
CONTAINER_ARR=()
while IFS=';' read -ra ADDR; do
  for i in "${ADDR[@]}"; do
    CONTAINER_ARR+=($i)
  done
done <<< "$CONTAINER_IDS"

# STOP
for i in ${!CONTAINER_ARR[@]}; do
    echo "Configuring chain $i -> ${CONTAINER_ARR[$i]}"
    docker cp ./rd_tmp.sh ${CONTAINER_ARR[$i]}:/go/rd_tmp.sh
    docker container exec -it ${CONTAINER_ARR[$i]} /go/rd_tmp.sh
    docker cp ../baton/. ${CONTAINER_ARR[$i]}:/go/baton/
    docker exec -it ${CONTAINER_ARR[$i]} bash -c "sed -i 's/baton-0/baton-$i/g' /go/baton/config.yml"
done

# START
for i in ${!CONTAINER_ARR[@]}; do
    echo "Starting chain $i -> ${CONTAINER_ARR[$i]}"
    docker container exec -it ${CONTAINER_ARR[$i]} mkdir -p /go/logs
    docker container exec -idt ${CONTAINER_ARR[$i]} bash -c "ignite chain build && ignite chain serve -v --reset-once > /go/logs/chain.txt"
done
