import requests
from churn import parse_cosmos_time


def calculate_average_block_time(rpc_url, from_block=100, to_block=200):
    """
    Calculate average block time by sampling recent blocks.
    """
    current_block = requests.get(f"{rpc_url}/block?height={to_block}").json()["result"][
        "block"
    ]
    current_time = parse_cosmos_time(current_block["header"]["time"])

    # Fetch a block from the past
    past_block = requests.get(f"{rpc_url}/block?height={from_block}").json()["result"][
        "block"
    ]
    past_time = parse_cosmos_time(past_block["header"]["time"])

    # Calculate average
    time_diff = (current_time - past_time).total_seconds()
    block_diff = to_block - from_block
    return time_diff / block_diff


cblk = 28361788

current = 1
D = 500000
rpc = "http://178.63.142.152:26657"
d = {}
while True:
    if current > cblk:
        break
    avg_time = calculate_average_block_time(
        rpc, from_block=current, to_block=current + D
    )
    print(f"Empirical average block time ({current} => {current + D}): {avg_time} secs")
    current += 500000

import json

with open("osmo-times.json", "w") as f:
    json.dump(d, f, indent=4)
