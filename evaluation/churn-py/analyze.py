import json
import datetime
from churn import parse_cosmos_time
import pandas as pd
import matplotlib.pyplot as plt
import scienceplots

plt.style.use("science")
import seaborn as sns
import matplotlib
import numpy as np

data = []
chain = "cosmos"

with open(f"final/hist-{chain}-conn-open.json") as f:
    data.extend(json.load(f))

with open(f"final/hist-{chain}-chan-open.json") as f:
    data.extend(json.load(f))

with open(f"final/hist-{chain}-chan-close.json") as f:
    data.extend(json.load(f))

txs = []
for d in data:
    txs.extend(d.get("txs", []))

events = []
for tx in txs:
    h = int(tx["height"])
    events.extend([(e, h) for e in tx["tx_result"]["events"]])

indexed = []
for e, h in events:
    x = {"type": e["type"], "h": h}
    for j in e["attributes"]:
        x[j["key"]] = j["value"]
    indexed.append(x)

blocked = {}
globe = {"chan-close": 0, "chan-open": 0, "conn-open": 0}
events = []

for e in indexed:
    h = e["h"]
    b = blocked.get(h, {"chan-close": 0, "chan-open": 0, "conn-open": 0})
    # We don't care about interchain accounts
    # if e.get("port_id", "") == "icahost":
    #     continue

    if e["type"] == "channel_close_confirm":
        b["chan-close"] += 1
        globe["chan-close"] += 1
    elif e["type"] == "channel_open_confirm":
        b["chan-open"] += 1
        globe["chan-open"] += 1
    elif e["type"] == "connection_open_confirm":
        b["conn-open"] += 1
        globe["conn-open"] += 1

    blocked[h] = b

print(globe)

if chain == "osmosis":
    known_block_height = 28352579
    known_block_date = parse_cosmos_time("2025-01-25T19:42:46.264715263Z")
    block_time_seconds = 1.35
else:
    known_block_height = 24119553
    known_block_date = parse_cosmos_time("2025-01-25T09:27:41.579624124Z")
    block_time_seconds = 6.5


def block_height_to_date(block_height, known_block_height, known_block_date):
    delta_blocks = block_height - known_block_height

    delta_time = datetime.timedelta(seconds=delta_blocks * block_time_seconds)
    return known_block_date + delta_time


if chain == "osmosis":
    from height_util import height_to_date_sup

    with open("osmo-times.json") as f:
        sup = json.load(f)
    block_date_finder = lambda blk: height_to_date_sup(
        blk, known_block_height, known_block_date, sup
    )
else:
    block_date_finder = lambda blk: block_height_to_date(
        blk, known_block_height, known_block_date
    )

dates = {
    block_height: block_date_finder(block_height) for block_height in blocked.keys()
}

print(min(blocked))

df = pd.DataFrame.from_dict(blocked, orient="index")
df["date"] = pd.Series(dates)
df = df.sort_values(by="date")

df.set_index("date", inplace=True)
df_resampled = df.resample("M").sum()

cmap = matplotlib.cm.get_cmap("YlGnBu")
gradient = np.linspace(0, 1, 5)
grays = [matplotlib.colors.to_hex(cmap(i)) for i in gradient]
grays = grays[::-1]
stack = plt.stackplot(
    df_resampled.index,
    df_resampled["chan-close"],
    df_resampled["chan-open"],
    df_resampled["conn-open"],
    labels=["Chan-Close", "Chan-Open", "Conn-Open"],
    colors=grays,
    edgecolor="black",
    linewidth=0.5,
    alpha=0.8,
)

hatches = ["///", "xxx", "..."]
hatches = ["", "///", "..."]
for patch, hatch in zip(stack, hatches):
    patch.set_hatch(hatch)

plt.gca().set_facecolor("white")
plt.grid(True, linestyle="--", color="0.8", linewidth=0.5)
plt.legend(loc="upper left", frameon=True, framealpha=1, edgecolor="black", fontsize=10)

plt.xlabel("Month", fontsize=12, fontname="Arial")
plt.ylabel("\# of Events", fontsize=12, fontname="Arial")
plt.xticks(fontsize=10, rotation=45, ha="right")
plt.yticks(fontsize=10)

plt.tight_layout()
plt.gcf().set_size_inches(4, 4)
plt.savefig("../graphs/churn.pdf", bbox_inches="tight", dpi=300)
