docker exec -it relayer1 make -C ./relayer/ install

docker cp ./setup_demo_1.sh relayer1:/go/baton/external/setup_demo_1.sh
docker cp ./setup_demo_2.sh relayer1:/go/baton/external/setup_demo_2.sh

docker exec -it relayer1 ./setup_demo_1.sh
echo "Transfering funds..."
docker container exec -it chain0 batond tx bank send alice cosmos1m873lan7tvuvzahndzyl9lg9932azmelgz9yjv 10000000stake -y
docker container exec -it chain1 batond tx bank send alice cosmos1xk5nnhhq6842rnpqx80hjteq2ydkxyfjc884xg 10000000stake -y
docker container exec -it chain2 batond tx bank send alice cosmos1unh6ecqlkaa09t65dt5wyxt7yrv9ffkq9z7nnd 10000000stake -y
docker container exec -it chain3 batond tx bank send alice cosmos187s6zk3plldmwtypj6x5v30a2y4pjp40yqsvxj 10000000stake -y

sleep 3

docker container exec -it chain0 batond tx baton give-id baton-0 --from alice --gas auto -y
docker container exec -it chain1 batond tx baton give-id baton-1 --from alice --gas auto -y
docker container exec -it chain2 batond tx baton give-id baton-2 --from alice --gas auto -y
docker container exec -it chain3 batond tx baton give-id baton-3 --from alice --gas auto -y


echo "Setting up multihop channel baton-0 <--> baton-1 <--> baton-2"
docker exec -it relayer1 ./setup_demo_2.sh

# echo "Starting the relayer"
# docker exec -it relayer1 rly start
