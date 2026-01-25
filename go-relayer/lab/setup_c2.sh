# Fresh Start
rm -rf ~/.relayer-c2

# Init Relayer
./rly config --home=$HOME/.relayer-c2 init --op-mode cooperative --coi baton-2

# Add Chain
./rly chains --home=$HOME/.relayer-c2 add --file ./configs/chain0-config.json baton-0
./rly chains --home=$HOME/.relayer-c2 add --file ./configs/chain1-config.json baton-1
./rly chains --home=$HOME/.relayer-c2 add --file ./configs/chain2-config.json baton-2

# Configure Paths
python3 set_path.py $HOME/.relayer-c2/config/config.yaml $HOME/.relayer/config/config.yaml

# Restore Keys
./rly keys --home=$HOME/.relayer-c2 restore baton-0 k0 "rate maid wash claw exile claw song magic resist obscure credit belt syrup little helmet husband apart fury rural cross describe promote forest airport"
./rly keys --home=$HOME/.relayer-c2 restore baton-1 k1 "rate maid wash claw exile claw song magic resist obscure credit belt syrup little helmet husband apart fury rural cross describe promote forest airport"
./rly keys --home=$HOME/.relayer-c2 restore baton-2 k2 "rate maid wash claw exile claw song magic resist obscure credit belt syrup little helmet husband apart fury rural cross describe promote forest airport"

# Fund Relayer
docker container exec -it chain2 batond tx bank send alice cosmos1unh6ecqlkaa09t65dt5wyxt7yrv9ffkq9z7nnd 10000000stake -y
# Load Key and Start

./rly keys --home=$HOME/.relayer-c2 use baton-0 k0
./rly keys --home=$HOME/.relayer-c2 use baton-1 k1
./rly keys --home=$HOME/.relayer-c2 use baton-2 k2
# && ./rly keys use baton-1 k1 && ./rly keys use baton-2 k2

./rly start --home=$HOME/.relayer-c2 --debug-addr :8888