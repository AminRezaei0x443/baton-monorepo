# Running Demos

Demo scripts for the Baton chain and multihop routing experiments.

## Creating the Blockchains

From the root directory, run the command

```bash
docker compose up -d
```

This will create 4 blockchain containers and 1 relayer container.

## Starting the Blockchains

Run the script

```bash
./redeploy.sh
```

This script is for demo purposes. It will configure and start each of the blockchains.

## Running a demo

Change directory to */scripts/\<demo\>* and run the command

```bash
./run_demo.sh
```

This will create all the necessary IBC connections and channels for that particular demo. For more instruction for how to interact with a particular demo, please refer to the documentation in that directory.
