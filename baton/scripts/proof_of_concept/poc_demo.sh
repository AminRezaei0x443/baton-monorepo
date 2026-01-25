#!/bin/bash

# Assign a mapping to channel-0 & channel-2
docker exec -it chain0 batond tx baton submit-mapping channel-0 transfer baton-0 baton-1 baton-2 --from alice --gas auto -y
sleep 8
docker exec -it chain0 batond tx baton submit-mapping channel-2 transfer baton-0 baton-3 baton-1 --from alice --gas auto -y
sleep 8

# Send tokens on both channels. This will update the light clients along both routes such that the multi-path handshake can be performed
docker exec -it chain0 batond tx ibc-transfer transfer transfer channel-0 cosmos1unh6ecqlkaa09t65dt5wyxt7yrv9ffkq9z7nnd 100000stake --from alice --gas auto --packet-timeout-height 0-0 -y
sleep 10
docker exec -it chain0 batond tx ibc-transfer transfer transfer channel-1 cosmos1unh6ecqlkaa09t65dt5wyxt7yrv9ffkq9z7nnd 100000stake --from alice --gas auto --packet-timeout-height 0-0 -y
sleep 10
docker exec -it chain0 batond tx ibc-transfer transfer transfer channel-2 cosmos1unh6ecqlkaa09t65dt5wyxt7yrv9ffkq9z7nnd 100000stake --from alice --gas auto --packet-timeout-height 0-0 -y
sleep 25

# Run the multi-path handshake to reconcile channel-0 and channel-1 as connecting the same endpoints.
# IMPORTANT: This requires that messages have already been sent along both channels. This allows the source and destination
# to compare consensus states. Please run again if it did not work the first time.
echo "Waiting to perform multi-path handshake"
docker exec -it chain0 batond tx splitter check-endpoint channel-0 transfer channel-1 transfer --from alice --gas auto -y
sleep 25

# Prove intermediate blockchains
echo "Proving intermediate chain IDs"
docker exec -it relayer1 rly tx prove-mapping path8 path6 channel-0 channel-1 transfer baton-3 baton-0 channel-2 channel-1
sleep 20

# Print both mappings
echo "Printing both mappings..."
docker exec -it chain0 batond query baton get-mapping channel-0 transfer
docker exec -it chain0 batond query baton get-mapping channel-1 transfer
docker exec -it chain0 batond query baton get-mapping channel-2 transfer

# batond tx ibc-transfer transfer transfer channel-0 cosmos1unh6ecqlkaa09t65dt5wyxt7yrv9ffkq9z7nnd 100000stake --from alice --generate-only

