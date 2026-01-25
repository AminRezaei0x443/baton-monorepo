# Deployment

This program can be used to deploy Baton at a large scale using Docker Swarm. This deployment program should be used when benchmarking Baton.

## Requirements

Docker must be installed on the machines being used to benchmark baton. In particular, the Docker daemon must be listening on port **7945** and it must allow for unencrypted communication.

## Setup

### Swarm
Docker swarm allows multiple machines to cooperate to deploy Docker services. These services can be replicated at a large scale. Please see this [Docker Swarm](https://docs.docker.com/engine/swarm/swarm-tutorial/) tutorial for more information as well as for instructions on how to setup a swarm.

### Baton Images

There are two images that you must have installed on your machine. Dockerfiles for both images can be found in the root Baton directory. These files are called "Dockerfile" (baton blockchain) and "DockerfileRelayer" the relayer. Run Docker's image create command to create both images. You may tag them however you like. You will need to modify the source code in *utils/container.go:StartBaton()* and *utils/container.go:StartRelayer()* to use the correct images.

## Building

To build, run

``` BASH
go build
```

The output binary is *RelayerDeploy*.

## Running

Run

```bash
./RelayerDeploy launch <number of blockchains> <number of additional validators> --relayers <number of relayers>
```

to replicate and start Baton. If the "additional validators" field is 3, every chain will add 3 more validators to have a total of 4 validators. Now, you may add propagation delay between each of the blockchain nodes. This might be necessary to generate more realistic results. To add a delay of 80 milliseconds for example, run the following command.

```BASH
./RelayerDeploy build latency 80
```

Once the *baton* services are running, run

```bash
./RelayerDeploy build baton
```

to build each of the blockchains. Next, run

```bash
./RelayerDeploy serve serve
```

to start each of the blockchains. The blockchains will all be running by time this command completes. You may use the following flags to change the consensus parameters. You will need longer block times to handle network delay.

```bash
./RelayerDeploy serve serve --propose "3s" --propose-delta "500ms" --prevote "1s" --prevote-delta "500ms" --precommit "1s" --precommit-delta "500ms" --commit "5s"
```

Next run

```bash
./RelayerDeploy calibrate calibrate --relayers <number of relayers>
```

This will start the relayer services. The go relayer is configured with keys for each of the blockchain. From this point forward, you can use the relayer as normal to create clients, connections, channels and to perform queries and transactions as normal. If for some reason the relayer does not have the keys configured on it (this is possible if the relayer does not boot up in time), rerun the command. You may also additional keys for each blockchain by running the command.

```BASH
go run main.go calibrate keygen 20
```

Next you will need to start all the validators. Run the command

```Bash
go run main.go calibrate makePeersValidators
```

You now need to establish connections between the running blockchains. To do this, create a csv file where each row has the format "a,b". The values "a" and "b" should be integers that represent which blockchains to connect. If there are 10 blockchains for example, these values can range from 0 to 9. Run the following command

```Bash
go run main.go link recreateTopology <csv file>
```

For more details on how this command works, run this command with the --help flag. Next, update the relayers to reflect the most recent code changes using the command.

```Bash
./RelayerDeploy rly update
```

Finally, start the relayers using the command

```Bash
./RelayerDeploy rly start
```

You can stop the relayers by running

```Bash
./RelayerDeploy rly stop
```

You can now perform blockchain operations as normal. Since blockchains can be running on multiple docker swarm nodes, you may need to ssh into the various servers. Alternatively, you can change the DOCKER_HOST environment variable to "tcp://<node ip address>:7954.

Every blockchain has a single "leader" node and multiple "peer" nodes (one for each additional validator as specified in the launch command). Since these are all full nodes, you may submit transactions to any of them.

