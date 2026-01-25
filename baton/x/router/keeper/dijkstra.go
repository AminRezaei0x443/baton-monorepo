/* IMPLEMENTS DIJKSTRA'S ALGORITHM FOR ROUTING BETWEEN CHAINS */

package keeper

import (
	"github.com/sdavidson1177/baton/x/router/types"
	"container/heap"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type DJQueue []*types.Vertex

func (q DJQueue) Len() int { return len(q) }

func (q DJQueue) Less(i, j int) bool {
	return q[i].Priority < q[j].Priority
}

func (q DJQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].Index = int32(i)
	q[j].Index = int32(j)
}

func (q *DJQueue) Push(x any) {
	n := len(*q)
	item := x.(*types.Vertex)
	item.Index = int32(n)
	*q = append(*q, item)
}

func (q *DJQueue) Pop() any {
	old := *q
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // avoid memory leak
	item.Index = -1 // for safety
	*q = old[0 : n-1]
	return item
}

func (q *DJQueue) Find(chain_id string) *types.Vertex {
	for _, v := range *q {
		if v.Value == chain_id {
			return v
		}
	}
	return nil
}

// update modifies the priority and value of an Item in the queue.
func (q *DJQueue) Update(item *types.Vertex, value string, priority int32, prev string) {
	item.Value = value
	item.Priority = priority
	item.PrevChainId = prev
	heap.Fix(q, int(item.Index))
}

// ShortestPath finds shortest path
func (k Keeper) ShortestPaths(ctx sdk.Context) types.RoutingTable {
	// Get the routing table
	rt_table := types.RoutingTable{
		Vertexes: make([]*types.VertexMin, 0),
	}

	table, _ := k.GetFloodTable(ctx)
	table_len := len(table.RouterEntries)

	pq := make(DJQueue, table_len)
	for index, rte := range table.RouterEntries {
		pq[index] = &types.Vertex{
			Value:       rte.RouterEntry.ChainId,
			Priority:    int32(table_len + 1),
			Index:       int32(index),
			PrevChainId: "",
			Neighbours:  make([]string, len(rte.NeighbourChainIds)),
		}

		copy(pq[index].Neighbours, rte.NeighbourChainIds)

		if pq[index].Value == ctx.ChainID() {
			pq[index].Priority = 0
			pq[index].PrevChainId = ctx.ChainID()
		}
	}
	heap.Init(&pq)

	// Algo
	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*types.Vertex)

		// Stop computing the routing table when we discover the network
		// is not fully connected.
		if item.Priority == int32(table_len+1) {
			break
		}

		// Create entry to add to the routing table
		routing_entry := &types.VertexMin{
			Value: item.Value,
		}
		if item.Priority <= 1 {
			// A direct neighbour of the source chain
			routing_entry.NextHop = item.Value
		} else {
			// We need to choose the same next hop as this vertexes
			// previous neighbour.
			for _, vm := range rt_table.Vertexes {
				if item.PrevChainId == vm.Value {
					// We found it. Set the next hop
					routing_entry.NextHop = vm.NextHop
				}
			}
		}

		rt_table.Vertexes = append(rt_table.Vertexes, routing_entry)

		err := k.SetRoutingEntry(ctx, routing_entry)
		if err != nil {
			k.Logger(ctx).Error("could not set routing table entry")
			return types.RoutingTable{}
		}

		// Update all other vertexes
		for _, neighbour := range item.Neighbours {
			n_vertex := pq.Find(neighbour)
			if n_vertex == nil {
				continue
			}

			alt := item.Priority + 1
			if alt < n_vertex.Priority {
				pq.Update(n_vertex, n_vertex.Value, alt, item.Value)
			}
		}
	}

	return rt_table
}
