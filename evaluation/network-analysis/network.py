import networkx as nx


class Network:
    def __init__(self):
        """Initialize an empty undirected network."""
        self.graph = nx.Graph()

    def add(self, u, v):
        """
        Add an undirected edge between two nodes u and v.

        Parameters:
        - edge: A list [u, v] representing an edge between nodes u and v.
        """
        self.graph.add_edge(u, v)

    def distance(self, u, v):
        """
        Calculate the shortest distance between two nodes u and v.

        Parameters:
        - nodes: A list [u, v] where u and v are the nodes.

        Returns:
        - The shortest distance (int) between u and v.
        - Returns -1 if u and v are not connected.
        """
        try:
            return nx.shortest_path_length(self.graph, source=u, target=v)
        except (nx.NetworkXNoPath, nx.NodeNotFound):
            return -1

    def remove_node(self, u):
        """
        Remove a node u and all its associated edges from the network.

        Parameters:
        - node_list: A list [u] where u is the node to remove.
        """
        if self.graph.has_node(u):
            self.graph.remove_node(u)

    def remove_path(self, u, v):
        """
        Remove the edge between two nodes u and v.

        Parameters:
        - edge: A list [u, v] representing the edge to remove.
        """
        if self.graph.has_edge(u, v):
            self.graph.remove_edge(u, v)

    def clone(self):
        """
        Create a deep copy of the network.

        Returns:
        - A new Network instance with the same nodes and edges.
        """
        new_network = Network()
        new_network.graph = self.graph.copy()
        return new_network

    def connectivity(self, n):
        """
        Calculate the percentage of node pairs that are connected within n hops.

        Parameters:
        - n: The maximum number of hops allowed.

        Returns:
        - The connectivity percentage (float) between 0 and 100.
        """
        nodes = list(self.graph.nodes)
        total_pairs = len(nodes) * (len(nodes) - 1) // 2
        if total_pairs == 0:
            return 100.0  # Fully connected by default if there are 0 or 1 nodes

        from itertools import combinations

        connected_pairs = 0
        for u, v in combinations(nodes, 2):
            length = self.distance(u, v)
            if 0 < length <= n:
                connected_pairs += 1

        connectivity_percentage = (connected_pairs / total_pairs) * 100
        return connectivity_percentage
