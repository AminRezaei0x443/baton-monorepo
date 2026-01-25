# Benchmarking

This documents the evaluations that need to be performed on Baton.

## Optimal Route Discovery
---

### Purpose
How often does link state routing on Baton determine the optimal route?

### Setup
We need to emulate connections going up and down. Connection creation is straightforward. IBC does not allow connections to be closed in practice. However if the client associated with a given connection does not receive headers in time, that client will freeze. Therefore, we can emulate closing a connection by freezing the client associated with that connection. In order to keep connections isolated, we should have a 1-to-1 mapping between clients and connections.

1. Establish topology
2. Have chains periodically flood LSAs (randomly at a given time interval like every 60-90 seconds).
3. Randomly choose source and destination chain at random. Send a packet between src and dst using baton. 
4. Simultaneously compute shortest path (hop count) from src to destination (done off chain using deployment software).
5. Compare route taken with optimal route.

### Variables
- Flood frequency
- Message send frequency
- Topology density

### Metrics
- Cost of flooding
- Difference in optimal and chosen path length
- Total fees across chains
- Distribution of fees between relayer and user

## Single Hop vs Multi Hop
---

## Purpose
How does Baton compare to manually sending packets one hop at a time?

### Setup
Same as **Optimal Route Discovery**.

1. Establish topology
2. Have chains periodically flood LSAs (randomly at a given time interval like every 60-90 seconds).
3. Randomly choose source and destination chain at random. Send a packet between src and dst using baton. 
4. Send packet along same route one hop at a time (manually calling send packet on each chain).

### Variables
Same as **Optimal Route Discovery**.

### Metrics
- Total fees across chains
- Distribution of fees between relayer and user

## Relayer Bottlenecks
- Submit once per block (sequence number associated with relayer account)
- Limited by number of messages allowed per block
- Limited on setting for number of messages to broadcast per sequence number
- Limited by the amount of time to check the transaction (if there are 10 messages, must wait for node to check every transaction)

## Unstructured Notes
---

Bernard's points: Showcase
 
1. we can find a good path, (determine optimal path ) should be all the time, link state may not always give optimal, find deviations. How good is router? What are metrics for determining good route? sec? num. of variables. Always pick the optimal path => verify that
 
2. In a non static network (slow propagation), manual trigger. Harms perfect route. How does periodic change, impact the system and correct route. 1 percent of IBC channels change everyday, if we only update every hour how often is that gonna lead us to non-optimal route for cross chain transactions. Link state is sufficient or not? => should show yes. What is the cost of running every hour, fee perspective, how much to maintain these links (relayers are paying). Algorithmic way of finding the optimal update period. Every link change propagates?
 
3. Compare to single-hop? Competing system, how many hops does it take. Measure the cost, fees are important is it cheaper?? vs. manually selecting the hops. minimize the fees vs. path that is not taken into account for fees. If the path is same, we're different, block is shared. underlying cost single-mulit-hop and multi-hop.
 
4. Scalability? imporatnance of pruning and right toplogy vs. traversal of current topology
Section on topology changes and suggestions. Links state + Workload info => figure out a topology.Summarize the traffic, give me statistics. Collectively pruning, in such of a way => no islands though. Strategy maintain connectivity , centrally easy and decentralization hard
 
Fee difference.
 
5. Latency? we could discuss it, and compare with manual single hop.
 
6. Instead of throughput => number of messages and transactions. Keep track of overhead, only one commited on A, one on B, just updating the consensus state. Size of tx, we will be lower, even for same routes (we don't write on immediate). But link state propagation is more.
 
7. Topology like Axelar (2-hop), measure the load balance. Increate thhe load => max transaction rate on axelar. hotspots?! propagating. local fixing and detours. Centralized network map topology for reducing route.
 
8. axelar's stake. Taking control of bridge. perform malcious assets, compare that to axelar
how much is each validator is securing, and how much system , does that it limit security of assets. How much can it secure. Axelar is not really decentralization. We can't beat latency, seurity and decentralization. dApps, liquidity.
 
push-pull gossip (suggested)
push gossip (I think you don't have), pull gossip (give me missing)