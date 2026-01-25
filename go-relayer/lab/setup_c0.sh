# Fresh Start
rm -rf ~/.relayer-c0

# Init Relayer
./rly config --home=$HOME/.relayer-c0 init --op-mode cooperative --coi baton-0

# Add Chain
./rly chains --home=$HOME/.relayer-c0 add --file ./configs/chain0-config.json baton-0
./rly chains --home=$HOME/.relayer-c0 add --file ./configs/chain1-config.json baton-1
./rly chains --home=$HOME/.relayer-c0 add --file ./configs/chain2-config.json baton-2

# Configure Paths
python3 set_path.py $HOME/.relayer-c0/config/config.yaml $HOME/.relayer/config/config.yaml

# Restore Keys
./rly keys --home=$HOME/.relayer-c0 restore baton-0 k0 "copy borrow exist actor taxi mushroom grunt coffee glow foam extend often link thank grab clean vivid stamp convince acid glow settle burger problem"
./rly keys --home=$HOME/.relayer-c0 restore baton-1 k1 "copy borrow exist actor taxi mushroom grunt coffee glow foam extend often link thank grab clean vivid stamp convince acid glow settle burger problem"
./rly keys --home=$HOME/.relayer-c0 restore baton-2 k2 "copy borrow exist actor taxi mushroom grunt coffee glow foam extend often link thank grab clean vivid stamp convince acid glow settle burger problem"

# Fund Relayer
docker container exec -it chain0 batond tx bank send alice cosmos187s6zk3plldmwtypj6x5v30a2y4pjp40yqsvxj 10000000stake -y
# Load Key and Start

./rly keys --home=$HOME/.relayer-c0 use baton-0 k0
./rly keys --home=$HOME/.relayer-c0 use baton-1 k1
./rly keys --home=$HOME/.relayer-c0 use baton-2 k2
# && ./rly keys use baton-1 k1 && ./rly keys use baton-2 k2

./rly start --home=$HOME/.relayer-c0