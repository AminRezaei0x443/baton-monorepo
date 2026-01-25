#!/bin/bash
# At this point, we have two channels originating from baton-0. Channel channel-0 spans chains baton-0 <-> baton-1 <-> baton-2 <-> baton-3,
# and channel-1 spans baton-0 <-> baton-1 <-> baton-2.

# We assume channel-0 is an honest channel. We identify each blockchain channel-0 spans. This is to be done by governance voting or some other
# method involving stakeholder participation. For simplicity, we submit a transaction that accomplishes this.
echo "Registering channel-0: baton-0 <-> baton-1 <-> baton-2 <-> baton-3"
docker exec -it chain0 batond tx baton submit-mapping channel-0 transfer baton-0 baton-1 baton-2 baton-3 --from alice --gas auto -y
sleep 5
docker exec -it chain0 batond query baton get-mapping channel-0 transfer

# We want to prove that the second hop of channel-1 is baton-1 by comparing it with channel-0
echo "Comparing channel-1:baton-0 <-> baton-1 <-> baton-2 to base channel channel-0:baton-0 <-> baton-1 <-> baton-2 <-> baton-3"
docker exec -it relayer1 rly tx prove-mapping path4 path5 channel-0 channel-1 transfer baton-1 baton-0 channel-0 channel-1
sleep 5
docker exec -it chain0 batond query baton get-mapping channel-1 transfer