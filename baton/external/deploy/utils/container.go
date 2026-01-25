package utils

import (
	"RelayerDeploy/config"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	deployctx "RelayerDeploy/context"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/swarm"
	"github.com/docker/docker/client"
)

var WithContainerLock sync.Mutex

// Removes baton service
func RemoveBaton(ctx context.Context) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()

	return cli.ServiceRemove(ctx, "baton")
}

// Starts baton service
func StartBaton(ctx context.Context, replicas uint64, baton_dir string) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()

	networks := make([]swarm.NetworkAttachmentConfig, 1)
	networks[0] = swarm.NetworkAttachmentConfig{
		Target: "baton-network",
	}

	mounts := make([]mount.Mount, 0)
	mounts = append(mounts, mount.Mount{
		Source: baton_dir,
		Target: "/go/baton",
	})

	_, err = cli.ServiceCreate(ctx, swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name: "baton-leader",
		},
		TaskTemplate: swarm.TaskSpec{
			ContainerSpec: &swarm.ContainerSpec{
				Image:         os.Getenv("BATON_IMAGE"),
				TTY:           true,
				Mounts:        mounts,
				CapabilityAdd: []string{"ALL"},
			},
			Networks: networks,
			// Placement: &swarm.Placement{
			// 	Constraints: []string{"node.role==manager"},
			// },
		},
		Mode: swarm.ServiceMode{
			Replicated: &swarm.ReplicatedService{
				Replicas: &replicas,
			},
		},
	}, types.ServiceCreateOptions{})

	return err
}

// Starts baton services for blockchain nodes that will peer with leader nodes. The peers
// argument specifies how many additional nodes to create per chain (per replica).
func StartBatonPeers(ctx context.Context, replicas uint64, peers uint64, baton_dir string) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()

	total := replicas * peers

	networks := make([]swarm.NetworkAttachmentConfig, 1)
	networks[0] = swarm.NetworkAttachmentConfig{
		Target: "baton-network",
	}

	mounts := make([]mount.Mount, 0)
	mounts = append(mounts, mount.Mount{
		Source: baton_dir,
		Target: "/go/baton",
	})

	_, err = cli.ServiceCreate(ctx, swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name: "baton-peer",
		},
		TaskTemplate: swarm.TaskSpec{
			ContainerSpec: &swarm.ContainerSpec{
				Image:         os.Getenv("BATON_IMAGE"),
				TTY:           true,
				Mounts:        mounts,
				CapabilityAdd: []string{"ALL"},
			},
			Networks: networks,
			// Placement: &swarm.Placement{
			// 	Constraints: []string{"node.role==manager"},
			// },
		},
		Mode: swarm.ServiceMode{
			Replicated: &swarm.ReplicatedService{
				Replicas: &total,
			},
		},
	}, types.ServiceCreateOptions{})

	return err
}

// Creates overlay network for baton blockchains and relayers
func CreateOverlayNetwork(ctx context.Context) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()

	_, err = cli.NetworkCreate(ctx, "baton-network", types.NetworkCreate{
		Driver: "overlay",
	})

	if err != nil {
		// It is possible that the network already exists
		_, check_err := cli.NetworkInspect(ctx, "baton-network", types.NetworkInspectOptions{})
		if check_err == nil {
			return nil
		}
	}

	return err
}

// Creates the baton relayer service
func StartRelayer(ctx context.Context, replicas uint64, rly_dir string, baton_dir string) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()

	networks := make([]swarm.NetworkAttachmentConfig, 1)
	networks[0] = swarm.NetworkAttachmentConfig{
		Target: "baton-network",
	}

	mounts := make([]mount.Mount, 0)
	mounts = append(mounts, mount.Mount{
		Source: rly_dir,
		Target: "/go/baton/external/relayer",
	})
	mounts = append(mounts, mount.Mount{
		Source: fmt.Sprintf("%s/%s", baton_dir, "x"),
		Target: "/go/baton/x",
	})

	_, err = cli.ServiceCreate(ctx, swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name: "relayer",
		},
		TaskTemplate: swarm.TaskSpec{
			ContainerSpec: &swarm.ContainerSpec{
				Image:         os.Getenv("RELAYER_IMAGE"),
				TTY:           true,
				Mounts:        mounts,
				CapabilityAdd: []string{"ALL"},
			},
			Networks: networks,
			// Placement: &swarm.Placement{
			// 	Constraints: []string{"node.role==manager"},
			// },
		},
		Mode: swarm.ServiceMode{
			Replicated: &swarm.ReplicatedService{
				Replicas: &replicas,
			},
		},
	}, types.ServiceCreateOptions{})

	return err
}

// Executes a command on a given container. Optionally returns output as a byte slice.
func ContainerExec(ctx context.Context, cli *client.Client, con *types.Container, cmd []string, detach bool,
	display_output bool) ([]byte, error) {
	var output []byte

	resp, err := cli.ContainerExecCreate(ctx, con.ID, types.ExecConfig{
		User:         "root",
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          cmd,
		Tty:          true,
		Detach:       detach,
	})
	if err != nil {
		fmt.Printf("Error exec create: %s\n", err.Error())
		return []byte{}, err
	}

	if display_output {
		exec_res, err := cli.ContainerExecAttach(ctx, resp.ID, types.ExecStartCheck{Detach: detach, Tty: true})
		if err != nil {
			fmt.Printf("Error exec attach: %s\n", err.Error())
			return []byte{}, err
		}

		// Read in output
		output = make([]byte, 0)
		for {
			b, err := exec_res.Reader.ReadByte()
			if err != nil {
				break
			}

			output = append(output, b)
		}
	} else {
		err := cli.ContainerExecStart(ctx, resp.ID, types.ExecStartCheck{Detach: detach, Tty: true})
		if err != nil {
			fmt.Printf("Error exec start: %s\n", err.Error())
			return []byte{}, err
		}
	}

	return output, nil
}

func GetContextAndCli() (context.Context, *client.Client) {
	ctx := config.WithConfigContext(context.Background())
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	return ctx, cli
}

// Iterates over containers and uses service_name as a name filter.
func IterateContainers(service_name string, processor func(context.Context, *client.Client, *types.Container, interface{}) error, acc interface{}) error {
	os.Setenv("DOCKER_HOST", "")
	ctx := config.WithConfigContext(context.Background())
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()
	defer os.Setenv("DOCKER_HOST", "")

	nodes, err := cli.NodeList(ctx, types.NodeListOptions{})
	if err != nil {
		panic(err)
	}

	// Iterate through every node
	for _, n := range nodes {
		host := fmt.Sprintf("tcp://%s:7945", n.Description.Hostname)
		os.Setenv("DOCKER_HOST", host)
		ctx = context.WithValue(ctx, deployctx.GetCtxKey("DOCKER_HOST"), host)

		// Get client
		h_cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if err != nil {
			return err
		}
		defer h_cli.Close()

		if err != nil {
			panic(err)
		}

		containers, err := h_cli.ContainerList(ctx, container.ListOptions{
			Filters: filters.NewArgs(filters.KeyValuePair{
				Key:   "name",
				Value: service_name,
			}),
		})
		if err != nil {
			panic(err)
		}

		for _, container := range containers {
			err = processor(ctx, h_cli, &container, acc)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func GetChainID(con *types.Container) string {
	id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)

	// distinguish between leaders and peers
	t := strings.Split(strings.Split(con.Names[0], ".")[0], "-")
	if len(t) < 2 || t[1] != SERVICE_LEADER {
		return ""
	}

	return fmt.Sprintf("baton-%d", id)
}

func GetPeerChainID(con *types.Container, num_peers int) string {
	id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)
	return fmt.Sprintf("baton-%d", (int(id-1)/num_peers)+1)
}

// GetContainerID returns unique ID for a container. Can be either
// leader-#, peer-# or relayer-#.
func GetContainerID(con *types.Container) string {
	id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)

	// distinguish between leaders and peers
	t := strings.Split(strings.Split(con.Names[0], ".")[0], "-")
	if len(t) < 2 {
		return fmt.Sprintf("%s-%d", t[0][1:], id)
	}

	return fmt.Sprintf("%s-%d", t[1], id)
}

func GetContainerIndex(con *types.Container) int64 {
	id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)
	return id - 1
}

func GetPeersIndex(con *types.Container, num_peers int) int64 {
	id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)
	return int64(int(id-1) % num_peers)
}

func GetBatonIndexForPeer(con *types.Container, num_peers int) int64 {
	id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)
	return int64(int(id-1) / num_peers)
}

// Get all containers with given name filter.
// TODO: Fix this. Have distinct for baton and relayers
func GetContainers(name_filter string) map[string]HostContainer {
	containers := make(map[string]HostContainer)
	get_containers := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
		chain_id := GetChainID(con)
		cons := acc.(*map[string]HostContainer)
		(*cons)[chain_id] = HostContainer{
			Container: *con,
			Host:      ctx.Value(deployctx.GetCtxKey("DOCKER_HOST")).(string),
		}
		return nil
	}

	IterateContainers(name_filter, get_containers, &containers)

	return containers
}

func GetRelayerContainers() map[string]HostContainer {
	containers := make(map[string]HostContainer)
	get_containers := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
		con_id := GetContainerID(con)
		cons := acc.(*map[string]HostContainer)
		(*cons)[con_id] = HostContainer{
			Container: *con,
			Host:      ctx.Value(deployctx.GetCtxKey("DOCKER_HOST")).(string),
		}
		return nil
	}

	IterateContainers(SERVICE_RELAYER, get_containers, &containers)

	return containers
}

func GetRelayer(rly_name string) (HostContainer, error) {
	rlys := GetRelayerContainers()
	if rly, ok := rlys[rly_name]; !ok {
		return HostContainer{}, errors.New("cannot find relayer")
	} else {
		return rly, nil
	}
}

func WithContainer(ctx context.Context, con *HostContainer, f func(context.Context, *client.Client, *types.Container, interface{}) error, acc interface{}) error {
	WithContainerLock.Lock()
	defer WithContainerLock.Unlock()

	os.Setenv("DOCKER_HOST", con.Host)
	h_cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		os.Setenv("DOCKER_HOST", "")
		return err
	}
	err = f(ctx, h_cli, &con.Container, acc)
	h_cli.Close()
	os.Setenv("DOCKER_HOST", "")
	return err
}

func GetChainProcessors() (ChainProcessors, error) {
	os.Setenv("DOCKER_HOST", "")
	ctx := config.WithConfigContext(context.Background())
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()
	defer os.Setenv("DOCKER_HOST", "")

	nodes, err := cli.NodeList(ctx, types.NodeListOptions{})
	if err != nil {
		panic(err)
	}

	processors := make(ChainProcessors)

	// Iterate through every node
	for _, n := range nodes {
		host := fmt.Sprintf("tcp://%s:7945", n.Description.Hostname)
		os.Setenv("DOCKER_HOST", host)
		ctx = context.WithValue(ctx, deployctx.GetCtxKey("DOCKER_HOST"), host)

		// Get client
		h_cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if err != nil {
			return nil, err
		}

		containers, err := h_cli.ContainerList(ctx, container.ListOptions{
			Filters: filters.NewArgs(filters.KeyValuePair{
				Key:   "name",
				Value: SERVICE_LEADER,
			}),
		})
		if err != nil {
			return nil, err
		}

		for _, container := range containers {
			cid := GetChainID(&container)
			processors[cid] = ChainProcessor{
				ChainID:   cid,
				Container: container,
				Cli:       h_cli,
			}
		}
	}
	return processors, nil
}

func GetRelayerProcessors() (RelayerProcessors, error) {
	os.Setenv("DOCKER_HOST", "")
	ctx := config.WithConfigContext(context.Background())
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	defer cli.Close()
	defer os.Setenv("DOCKER_HOST", "")

	nodes, err := cli.NodeList(ctx, types.NodeListOptions{})
	if err != nil {
		panic(err)
	}

	processors := make(RelayerProcessors)

	// Iterate through every node
	for _, n := range nodes {
		host := fmt.Sprintf("tcp://%s:7945", n.Description.Hostname)
		os.Setenv("DOCKER_HOST", host)
		ctx = context.WithValue(ctx, deployctx.GetCtxKey("DOCKER_HOST"), host)

		// Get client
		h_cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if err != nil {
			return nil, err
		}

		containers, err := h_cli.ContainerList(ctx, container.ListOptions{
			Filters: filters.NewArgs(filters.KeyValuePair{
				Key:   "name",
				Value: SERVICE_RELAYER,
			}),
		})
		if err != nil {
			return nil, err
		}

		for _, container := range containers {
			cid := GetContainerID(&container)
			processors[cid] = RelayerProcessor{
				ID:        cid,
				Container: container,
				Cli:       h_cli,
			}
		}
	}
	return processors, nil
}

func GetChainKeys(chain_id string) ([]string, error) {
	type KeyItem struct {
		Name string `json:"name"`
	}
	key_list := make([]KeyItem, 0)
	keys := make([]string, 0)

	get_keys := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
		o, err_i := ContainerExec(ctx, cli, con, []string{"batond", "keys", "list", "--output", "json"}, false, true)
		if err_i != nil {
			return err_i
		}

		if err_i = json.Unmarshal(o, &key_list); err_i != nil {
			return err_i
		}

		for _, k := range key_list {
			keys = append(keys, k.Name)
		}
		return nil
	}

	chains := GetContainers(SERVICE_LEADER)
	baton_chain, ok := chains[chain_id]
	if !ok {
		return nil, fmt.Errorf("chain %s not found", chain_id)
	}

	deploy_context := config.WithConfigContext(context.Background())
	if err := WithContainer(deploy_context, &baton_chain, get_keys, nil); err != nil {
		return nil, err
	}

	return keys, nil
}
