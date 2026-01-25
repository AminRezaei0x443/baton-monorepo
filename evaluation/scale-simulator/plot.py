import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import scienceplots

plt.style.use("science")

import matplotlib
from matplotlib.ticker import ScalarFormatter
import numpy as np

cmap = matplotlib.cm.get_cmap("YlGnBu")


def get_n_colors(N):
    gradient = np.linspace(0, 1, N)
    colors = [matplotlib.colors.to_hex(cmap(i)) for i in gradient]
    return colors


def get_colors(a):
    colors = [matplotlib.colors.to_hex(cmap(i)) for i in a]
    return colors


def get_color(a):
    return matplotlib.colors.to_hex(cmap(a))


df = pd.read_csv("res.csv")
X = df["pps"].unique()
baseline = df[df["mode"] == "baseline"]
multihop = df[df["mode"] == "overlay"]
Y = baseline["mean_s"]
Y2 = multihop["mean_s"]

plt.plot(X, Y, linestyle="--", marker=".", color=get_color(0.6))
plt.plot(X, Y2, linestyle="-", marker="*", color=get_color(0.9))
plt.legend(["Hub-and-Spoke", "Baton"])
plt.xlabel("Cross-Chain Packets/s", fontsize=9)
plt.ylabel("Avg Delivery Time (s)", fontsize=9)
plt.yscale("log", base=2)
plt.xscale("log", base=2)
plt.gca().xaxis.set_major_formatter(ScalarFormatter())
plt.gca().yaxis.set_major_formatter(ScalarFormatter())
plt.xticks(X, labels=list(map(lambda x: f"{int(x//1000)}k", X)))
ff = plt.gcf()
ff.set_figheight(1.5)
ff.set_figwidth(5)
plt.savefig("../graphs/perf.pdf")
