# Router Demo
The scripts in this file allow you to demo Baton's link state routing. This demo requires having four blockchains and one relayer (please see the readme in the root directory).

## Running the Demo

First run './configure.sh'. Link state advertisements also carry a multihop proof. That said, the light clients for adjacent blockchains need to be updated to include to construct these proofs. This script will tell each blockchain to send an initial message to its neighbours that will ready the light clients.

Next, run './flood_table.sh'. This script floods the LSAs, waits for a few seconds then computes the shortest path trees. Since it takes time for the flood messages to propagate, you may need to run this command twice.

Once the sortest path trees have been computed, you can check that each blockchain knows the next hop to any other chain in the network. For example, use the following command to compute the next hop from chain 1 to chain 3.

```bash
docker exec -it chain1 batond query router next-hop baton-3
```

Finally, you can use the relayer to compute a channel. To create the same channel from the three hop demo (readme in the root directory), enter the following command.

```bash
docker exec -it relayer1 rly tx route baton-0 baton-2 transfer transfer unordered
```
