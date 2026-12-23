import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  Layers,
  Activity,
  Database,
  ChartNoAxesColumn,
  Server,
  RotateCw,
  ArrowUpRight,
  ArrowDownLeft,
  Clock3,
  MemoryStick,
} from "lucide-react";
import "./app.css";
type NodeInfo = {
  ID: number;
  Role: string;
  Term: number;
  Last: number;
  Commit: number;
  Applied: number;
  Isolated: boolean;
  Reads: number;
  Writes: number;
  Heap: number;
  TotalMS: number;
  host: string;
};
type Sample = { r: number; w: number };
type Bench = { Workload: string; Rate: number; P95: number };
type Report = { machine: string; baseline: Bench[]; current: Bench[] };
async function api(url: string, data?: object) {
  const response = await fetch(url, {
    cache: "no-store",
    signal: AbortSignal.timeout(4500),
    ...(data
      ? {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-Titan-Demo": "1" },
          body: JSON.stringify(data),
        }
      : {}),
  });
  if (!response.ok)
    throw Error((await response.text()).trim() || "Node unavailable");
  return response.json();
}
function Chart({ points }: { points: Sample[] }) {
  const high =
    Math.max(1, Math.ceil(Math.max(...points.flatMap((s) => [s.r, s.w])) / 4)) *
    4;
  return (
    <>
      <div className="chart">
        <div className="axis">
          {[4, 3, 2, 1, 0].map((i) => (
            <span key={i}>{(high * i) / 4}</span>
          ))}
        </div>
        <svg
          viewBox="0 0 600 120"
          preserveAspectRatio="none"
          width="100%"
          height="130"
          aria-label="Read and write operations per second"
        >
          {[0, 30, 60, 90, 120].map((y) => (
            <path
              key={y}
              d={"M0 " + y + "H600"}
              stroke="#e2e7e6"
              strokeDasharray="3 3"
            />
          ))}
          {(["r", "w"] as const).map((k) => (
            <polyline
              key={k}
              stroke={k === "r" ? "#00836d" : "#8663cd"}
              strokeWidth="2.4"
              vectorEffect="non-scaling-stroke"
              fill="none"
              points={points
                .map((p, i) =>
                  [
                    600 - (points.length - 1 - i) * 10,
                    120 - (p[k] * 120) / high,
                  ].join(","),
                )
                .join(" ")}
            />
          ))}
        </svg>
      </div>
      <div className="scale">
        <span>Latest 61 samples · ops/s</span>
        <span>Now</span>
      </div>
    </>
  );
}
function App() {
  const [tab, setTab] = useState("Overview"),
    [nodes, setNodes] = useState<NodeInfo[]>([]),
    [points, setPoints] = useState<Sample[]>([]),
    [report, setReport] = useState<Report>(),
    [error, setError] = useState(""),
    [key, setKey] = useState(""),
    [value, setValue] = useState(""),
    [result, setResult] = useState(""),
    [busy, setBusy] = useState(false),
    [tick, refresh] = useState(0);
  useEffect(() => {
    api("/bench.json")
      .then(setReport)
      .catch(() => setError("Benchmark report unavailable"));
  }, []);
  useEffect(() => {
    let active = true,
      prev: NodeInfo[] = [],
      at = 0,
      timer: number;
    async function poll() {
      try {
        const hosts: string[] = await api("/members");
        const ns: NodeInfo[] = await Promise.all(
          hosts.map(async (host, i) => {
            try {
              const [s, m] = await Promise.all(
                ["status", "metrics"].map((p) => api("/node/" + i + "/" + p)),
              );
              return { ...s, ...m, host };
            } catch {
              return { ID: i, host, Role: "offline" };
            }
          }),
        );
        if (!active) return;
        const now = performance.now();
        if (at) {
          const rate = (k: "Reads" | "Writes") =>
            (ns.reduce(
              (sum, n, i) =>
                sum + Math.max(0, (n[k] ?? 0) - (prev[i]?.[k] ?? n[k] ?? 0)),
              0,
            ) *
              1000) /
            (now - at);
          setPoints((old) => [
            ...old.slice(-60),
            { r: rate("Reads"), w: rate("Writes") },
          ]);
        }
        prev = ns;
        at = now;
        setNodes(ns);
      } catch {
        if (active) {
          setNodes([]);
          setError("Console disconnected. Refresh to retry.");
        }
      }
      if (active) timer = window.setTimeout(poll, 1000);
    }
    poll();
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [tick]);
  const live = nodes.filter(
    (n) => n.Role !== "offline" && n.Role !== "failed" && !n.Isolated,
  );
  const leader = live
    .filter((n) => n.Role === "leader")
    .sort((a, b) => b.Term - a.Term)[0];
  const last = points.at(-1),
    total = live.reduce((a, n) => a + n.Reads + n.Writes, 0);
  const stats = [
    [ArrowDownLeft, "Reads / s", last?.r.toFixed(1)],
    [ArrowUpRight, "Writes / s", last?.w.toFixed(1)],
    [
      Clock3,
      "Mean latency",
      total
        ? (live.reduce((a, n) => a + n.TotalMS, 0) / total).toFixed(2) + " ms"
        : null,
    ],
    [
      MemoryStick,
      "Go heap",
      live.length
        ? (live.reduce((a, n) => a + n.Heap, 0) / 1048576).toFixed(1) + " MB"
        : null,
    ],
  ] as const;
  async function isolate(n: NodeInfo) {
    if (
      !n.Isolated &&
      !confirm(
        "Partition node " +
          (n.ID + 1) +
          " from its peers? This can interrupt service.",
      )
    )
      return;
    try {
      await api("/node/" + n.ID + "/isolate?on=" + (n.Isolated ? 0 : 1), {});
      setError("");
      refresh((x) => x + 1);
    } catch {
      setError("Isolation requires a reachable node started with -demo.");
    }
  }
  async function run(Op: string) {
    if (!leader || !key || busy) return;
    if (Op === "DELETE" && !confirm("Delete " + key + "?")) return;
    setBusy(true);
    try {
      const r = await api("/node/" + leader.ID + "/kv", {
        Key: key,
        Op,
        Value: Op === "SET" ? value : "",
      });
      setResult(JSON.stringify(r, null, 2));
    } catch (e) {
      setResult(String(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <>
      <header>
        <nav>
          <strong>
            <Layers size={25} />
            TitanDB
          </strong>
          {[
            [Activity, "Overview"],
            [Database, "Explorer"],
            [ChartNoAxesColumn, "Benchmarks"],
          ].map(([Icon, name]: any) => (
            <button
              key={name}
              className={tab === name ? "on" : ""}
              onClick={() => setTab(name)}
            >
              <Icon size={16} />
              {name}
            </button>
          ))}
          <span className="right">
            {live.length} / {nodes.length} connected
          </span>
        </nav>
      </header>
      <main>
        <div className="line">
          <h1>
            {tab === "Overview"
              ? "Cluster overview"
              : tab === "Explorer"
                ? "Key explorer"
                : "Storage benchmarks"}
          </h1>
          <button
            className="outline"
            onClick={() => {
              setError("");
              refresh((x) => x + 1);
            }}
          >
            <RotateCw size={14} />
            Refresh
          </button>
        </div>
        {error && <p role="alert">{error}</p>}
        {tab === "Overview" ? (
          <>
            <div className="stats">
              {stats.map(([Icon, label, val]) => (
                <section key={label}>
                  <label>
                    <Icon size={16} />
                    {label}
                  </label>
                  <b>{live.length ? (val ?? "—") : "—"}</b>
                </section>
              ))}
            </div>
            <section>
              <div className="line">
                <h2>Throughput</h2>
                <small>
                  <i /> Reads <i className="purple" /> Writes
                </small>
              </div>
              <Chart points={points} />
            </section>
            <section>
              <div className="line">
                <h2>Raft members</h2>
                <small>
                  {leader
                    ? "Leader N" + (leader.ID + 1) + " · Term " + leader.Term
                    : "Awaiting leader"}
                </small>
              </div>
              <div className="scroll">
                <table>
                  <thead>
                    <tr>
                      {[
                        "Node",
                        "Role",
                        "Term",
                        "Log end",
                        "Committed",
                        "Applied",
                        "Demo",
                      ].map((c) => (
                        <th key={c}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {nodes.map((n) => (
                      <tr key={n.ID}>
                        <td>
                          <div className="host">
                            <Server size={17} />N{n.ID + 1}{" "}
                            <code>{n.host}</code>
                          </div>
                        </td>
                        <td>
                          <em className={n.Isolated ? "offline" : n.Role}>
                            {n.Isolated ? "isolated" : n.Role}
                          </em>
                        </td>
                        {[n.Term, n.Last, n.Commit, n.Applied].map((v, i) => (
                          <td key={i}>{v ?? "—"}</td>
                        ))}
                        <td>
                          <button
                            disabled={n.Role === "offline"}
                            className="outline"
                            onClick={() => isolate(n)}
                          >
                            {n.Isolated ? "Rejoin" : "Isolate"}
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          </>
        ) : tab === "Explorer" ? (
          <section>
            <h2>
              {leader ? "Connected to N" + (leader.ID + 1) : "Awaiting leader"}
            </h2>
            <label htmlFor="key">Key</label>
            <input
              id="key"
              value={key}
              onChange={(e) => setKey(e.target.value)}
            />
            <label htmlFor="value">Value for SET</label>
            <textarea
              id="value"
              rows={5}
              value={value}
              onChange={(e) => setValue(e.target.value)}
            />
            <div className="actions">
              {["GET", "SET", "EXISTS", "DELETE"].map((op) => (
                <button
                  className="outline"
                  disabled={!leader || !key || busy}
                  key={op}
                  onClick={() => run(op)}
                >
                  {op}
                </button>
              ))}
            </div>
            <pre aria-live="polite">
              {busy ? "Waiting for quorum…" : result}
            </pre>
          </section>
        ) : (
          report && (
            <section>
              <h2>Standalone operations per second</h2>
              <p>
                {report.machine} · 16,000 operations per workload · Saved run
              </p>
              {report.current.map((c, i) => (
                <article key={i}>
                  <h3>{c.Workload}</h3>
                  {[report.baseline[i], c].map((b, j) => (
                    <div className="bar" key={j}>
                      <span>{j ? "Optimized" : "4f2c6c3"}</span>
                      <div
                        style={{
                          width:
                            (b.Rate /
                              Math.max(c.Rate, report.baseline[i].Rate)) *
                              100 +
                            "%",
                          background: j ? "#00836d" : "#acc2cc",
                        }}
                      />
                      <b>{Math.round(b.Rate).toLocaleString()}</b>
                      <small>p95 {b.P95.toFixed(1)} μs</small>
                    </div>
                  ))}
                </article>
              ))}
            </section>
          )
        )}
      </main>
    </>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
