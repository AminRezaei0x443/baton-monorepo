# Fresh Start
rm -rf ~/.relayer-c1

# Init Relayer
./rly config --home=$HOME/.relayer-c1 init --op-mode cooperative --coi baton-1

# Add Chain
#./rly chains --home=$HOME/.relayer-c1 add --file ./configs/chain0-config.json baton-0
./rly chains --home=$HOME/.relayer-c1 add --file ./configs/chain1-config.json baton-1
#./rly chains --home=$HOME/.relayer-c1 add --file ./configs/chain2-config.json baton-2

# Configure Paths
python3 set_path.py $HOME/.relayer-c1/config/config.yaml $HOME/.relayer/config/config.yaml

# Restore Keys
./rly keys --home=$HOME/.relayer-c1 restore baton-0 k0 "fatigue cup bacon maze noodle bike topic fitness local mail frozen enjoy hip remove recycle urge near into member upset invest noodle define avoid"
./rly keys --home=$HOME/.relayer-c1 restore baton-1 k1 "fatigue cup bacon maze noodle bike topic fitness local mail frozen enjoy hip remove recycle urge near into member upset invest noodle define avoid"
./rly keys --home=$HOME/.relayer-c1 restore baton-2 k2 "fatigue cup bacon maze noodle bike topic fitness local mail frozen enjoy hip remove recycle urge near into member upset invest noodle define avoid"

# Fund Relayer
docker container exec -it chain1 batond tx bank send alice cosmos1xk5nnhhq6842rnpqx80hjteq2ydkxyfjc884xg 10000000stake -y
# Load Key and Start

#./rly keys --home=$HOME/.relayer-c1 use baton-0 k0
./rly keys --home=$HOME/.relayer-c1 use baton-1 k1
#./rly keys --home=$HOME/.relayer-c1 use baton-2 k2
# && ./rly keys use baton-1 k1 && ./rly keys use baton-2 k2

./rly tx update-client path1 baton-1
./rly tx update-client path2 baton-1