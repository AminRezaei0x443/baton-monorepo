import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import scienceplots
import os

# fix style
plt.style.use("science")
import matplotlib
import numpy as np

cmap = matplotlib.cm.get_cmap("Greys")


def get_n_colors(N):
    gradient = np.linspace(0, 1, N)
    colors = [matplotlib.colors.to_hex(cmap(i)) for i in gradient]
    return colors


def get_colors(a):
    colors = [matplotlib.colors.to_hex(cmap(i)) for i in a]
    return colors


def get_color(a):
    return matplotlib.colors.to_hex(cmap(a))


def amortized_add(send, create, factor=1):
    return [a + b / factor for a, b in zip(send, create)]


# cost of sending a message over baton N-hop channel
baton_send = [304170, 607110, 845514, 1082304, 1324114, 1561545, 1797749]
# cost of creating an N-hop channel using baton
baton_create = [537635, 972465, 1316241, 1650014, 1997346, 2391732, 2752969]
# cost of sending a message manually over N-hops (A->B->C->D) all chains record the message
simple_send = [306551, 1007200, 1510800, 2014400, 2518000, 3021600, 3525200]
x = list(range(1, len(baton_send) + 1))

import pandas as pd

# Prepare data for bar chart
N = 4
hops = list(range(1, N + 1))

data = {
    "Hop": hops * 4,
    "Gas Used": (
        simple_send[:N]
        + baton_send[:N]
        + amortized_add(baton_send, baton_create, 1)[:N]
        + amortized_add(baton_send, baton_create, 10)[:N]
    ),
    "Method": (
        ["Manual Send"] * N
        + ["Baton Send"] * N
        + ["Baton Create \\& Send (AF: 1)"] * N
        + ["Baton Create \\& Send (AF: 10)"] * N
    ),
}

df = pd.DataFrame(data)
fig, ax = plt.subplots(figsize=(5, 2))
colors = get_n_colors(6)[2:]
methods = [
    "Manual Send",
    "Baton Send",
    "Baton Create \\& Send (AF: 1)",
    "Baton Create \\& Send (AF: 10)",
]
x = np.arange(len(hops))
width = 0.2

bars = []
hatches = ["", "\\\\\\", "///", "xxx"]
for i, method in enumerate(methods):
    method_data = df[df["Method"] == method]["Gas Used"].values
    offset = (i - 1.5) * width
    bars.append(
        ax.bar(
            x + offset,
            method_data,
            width,
            label=method,
            color=colors[i],
            edgecolor="white",
            linewidth=0.7,
            hatch=hatches[i],
        )
    )

ax.set_xlabel("Hop Count")
ax.set_ylabel("Gas Used")
ax.set_xticks(x)
ax.set_xticklabels([f"{h}" for h in hops])
ax.set_ylim(0, 3.5e6)

ax.set_yticks([0, 1e6, 2e6, 3e6])
ax.set_yticklabels(["0", "1M", "2M", "3M"])

ax.legend(loc="upper left", framealpha=0.95, edgecolor="black", fontsize=9, ncol=2)
ax.grid(True, axis="y", alpha=0.3, linewidth=0.5)
ax.set_axisbelow(True)

plt.tight_layout()
plt.savefig("../graphs/costs.pdf")
