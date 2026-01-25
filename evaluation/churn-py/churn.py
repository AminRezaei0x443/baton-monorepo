import requests
from datetime import datetime
import json
import time

RPC_DICT = {
    "cosmos": "http://31.172.68.99:26657",
    "osmosis": "http://178.63.142.152:26657",
    # one can add more rpcs, historical ones work best.
}


def parse_cosmos_time(time_str):
    cleaned = time_str.rstrip("Z")
    if "." in cleaned:
        main_part, fractional = cleaned.split(".", 1)
        fractional = fractional[:6].ljust(6, "0")  # Pad if <6 digits
        return datetime.fromisoformat(f"{main_part}.{fractional}")
    else:
        return datetime.fromisoformat(cleaned)


def get_current_block(rpc_url):
    """Fetch the current block height and time."""
    try:
        response = requests.get(f"{rpc_url}/block")
        if response.status_code == 200:
            data = response.json()
            block = data["result"]["block"]
            height = int(block["header"]["height"])
            time = parse_cosmos_time(block["header"]["time"])
            return height, time
    except Exception as e:
        print(f"Error fetching current block from {rpc_url}: {e}")
    return None, None


def fetch_with_retry(url, timeout=60, max_retries=3, retry_delay=5):
    """
    Fetch URL with retry logic
    Args:
        url: Target URL
        timeout: Request timeout in seconds
        max_retries: Maximum number of retry attempts
        retry_delay: Delay between retries in seconds
    Returns:
        Response object if successful, None otherwise
    """
    for attempt in range(max_retries + 1):  # +1 for initial attempt
        try:
            response = requests.get(url, timeout=timeout)
            if response.status_code == 200:
                return response
            print(
                f"Attempt {attempt+1}/{max_retries+1} failed - Status {response.status_code}"
            )
        except Exception as e:
            print(f"Attempt {attempt+1}/{max_retries+1} error: {str(e)}")

        if attempt < max_retries:
            print(f"Retrying in {retry_delay}s...")
            time.sleep(retry_delay)

    print(f"Max retries ({max_retries}) exceeded for {url}")
    return None


def query_ibc_events(rpc_url, start_height, end_height, action: str):
    """Query IBC connection events (open/close confirm) between block heights."""
    events = []
    all_results = []
    page = 1
    per_page = 100  # Conservative to avoid overloading

    base_query = (
        # "message.module='ibc_connection' AND "
        f"message.action='{action}' AND "
        f"tx.height >= {start_height} AND tx.height <= {end_height}"
    )

    encoded_query = base_query

    while True:
        url = f'{rpc_url}/tx_search?query="{encoded_query}"&page={page}&per_page={per_page}'
        print(url)
        try:
            response = fetch_with_retry(url)
            # requests.get(url, timeout=60)
            if response is None or response.status_code != 200:
                print("huh?", response.text)
                break
            dx = response.json()
            data = dx.get("result", {})
            # Store results
            all_results.append(data)

            txs = data.get("txs", [])

            if not txs:
                break
            for tx in txs:
                events.extend(tx["tx_result"]["events"])
            # Check if all pages are processed
            total_items = data.get("total_count", 0)
            print(
                "got page",
                page,
                "total items: ",
                total_items,
                "max-pg: ",
                int(total_items) // per_page,
            )
            if page * per_page >= int(total_items):
                break
            page += 1
        except Exception as e:
            print(f"Query error on {rpc_url}: {e}")
            break
    return events, all_results


def count_connection_changes(events):
    """Count open_confirm and close_confirm events from the event data."""
    changes = 0
    for event in events:
        if event["type"] == "connection_open_confirm":
            changes += 1
        elif event["type"] == "connection_close_confirm":
            changes += 1
    return changes


def main():
    total_changes = 0

    action_list = {
        "conn-open": "/ibc.core.connection.v1.MsgConnectionOpenConfirm",
        "chan-open": "/ibc.core.channel.v1.MsgChannelOpenConfirm",
        "chan-close": "/ibc.core.channel.v1.MsgChannelCloseConfirm",
        "chan-open-ack": "/ibc.core.channel.v1.MsgChannelOpenAck",
        "chan-close-init": "/ibc.core.channel.v1.MsgChannelCloseInit",
        "chan-open-init": "/ibc.core.channel.v1.MsgChannelOpenInit",
    }

    for chain, rpc in RPC_DICT.items():
        print(f"Processing {chain} with RPC: {rpc} ...")
        current_height, current_time = get_current_block(rpc)
        if not current_height or not current_time:
            continue

        # start_height = estimate_start_height(current_height, current_time)
        start_height = 1
        print(f"- Querying blocks {start_height} to {current_height}...")

        for act, code in action_list.items():
            events, ar = query_ibc_events(rpc, start_height, current_height, code)

            with open(f"final/hist-{chain}-{act}.json", "w") as f:
                json.dump(ar, f)

            changes = count_connection_changes(events)
            total_changes += changes
            print(f"- Found {changes} connection changes")

    # Calculate churn rate
    # churn_per_sec = total_changes / SECONDS_PER_YEAR
    churn_per_day = total_changes / 365
    print(f"\nTotal connection changes across all chains: {total_changes}")
    print(f"Churn rate: {0:.2e} changes/sec | {churn_per_day:.2f} changes/day")


if __name__ == "__main__":
    main()
