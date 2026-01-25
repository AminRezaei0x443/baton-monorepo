#!/bin/bash

# This script gets an estimate on the number of blocks between validator set changes
# Usage: blocks_per_change.sh <endpoint>

if [ $# -lt 1 ]; then
    echo "enter an endpoint"
    exit 0
fi

BPC_ENDPOINT="${1}block"

RETVAL=""
poll () {
    RETVAL=$(curl -s $BPC_ENDPOINT)
}

poll
LAST_HASH=$(echo $RETVAL | jq .result.block.header.validators_hash)
LAST_HEIGHT=$(echo $RETVAL | jq .result.block.header.height | tr -d '"')

BLOCKS=0
CHANGES=0
sleep 1

for i in {1..600}
do  
    poll
    THIS_HASH=$(echo $RETVAL | jq .result.block.header.validators_hash)
    THIS_HEIGHT=$(echo $RETVAL | jq .result.block.header.height | tr -d '"')
    if [ $THIS_HEIGHT != $LAST_HEIGHT ]; then
        BLOCKS=$((BLOCKS + 1))
        if [ $THIS_HASH != $LAST_HASH ]; then
            CHANGES=$((CHANGES + 1))

            echo "Got change ${CHANGES} after ${BLOCKS} blocks."
        fi

        LAST_HASH=$THIS_HASH
        LAST_HEIGHT=$THIS_HEIGHT
    fi
    sleep 1
done

echo "Total changes: ${CHANGES} after ${BLOCKS} blocks."
