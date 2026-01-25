/*
 Simple benchmark runner for xroute-benchmark.
 - Builds the benchmark binary once
 - Runs flood-ibc-transfers for desired rate profiles
 - Streams output to console and per-run log files
 - Waits for completion and fails fast on any error
*/

import { spawn } from 'child_process';
import * as fs from 'fs';
import * as path from 'path';

type RunSpec = {
  id: number;
  count: number;
  rate: number;
  msgsPerTx: number;
  csvFile: string;
};

const ROOT = process.cwd();
const BIN_NAME = 'xroute-benchmark';
const BIN_PATH = path.join(ROOT, 'target', 'debug', BIN_NAME);

const SLEEP_SECS = parseInt(process.env.SLEEP_SECS || '10', 20); // pause between runs

const BASE_ARGS = {
  src: 'chain-a',
  dst: 'chain-c',
  channel: 'channel-0',
  count: 8000,
  rate: 320,
  amount: 100,
  accountsFile: 'configs/accounts.json',
  ackWorkers: 64,
};

const REPORTS_DIR = path.join(ROOT, 'reports', 'xr');
const LOGS_DIR = path.join(ROOT, 'logs');

function ensureDir(p: string) {
  if (!fs.existsSync(p)) fs.mkdirSync(p, { recursive: true });
}

function timestamp() {
  const d = new Date();
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}_${pad(d.getHours())}-${pad(d.getMinutes())}-${pad(d.getSeconds())}`;
}

function sleep(ms: number) {
  return new Promise((res) => setTimeout(res, ms));
}

async function runCmd(cmd: string, args: string[], logFile?: string) {
  return new Promise<void>((resolve, reject) => {
    const proc = spawn(cmd, args, { stdio: ['ignore', 'pipe', 'pipe'] });

    let ws: fs.WriteStream | undefined;
    if (logFile) {
      ensureDir(path.dirname(logFile));
      ws = fs.createWriteStream(logFile, { flags: 'a' });
      ws.write(`# ${cmd} ${args.join(' ')}\n`);
      ws.write(`# started: ${new Date().toISOString()}\n\n`);
    }

    const onData = (data: Buffer) => {
      process.stdout.write(data);
      ws?.write(data);
    };
    const onErr = (data: Buffer) => {
      process.stderr.write(data);
      ws?.write(data);
    };

    proc.stdout?.on('data', onData);
    proc.stderr?.on('data', onErr);

    proc.on('error', (err) => {
      ws?.end(`\n# error: ${err.message}\n`);
      reject(err);
    });

    proc.on('close', (code, signal) => {
      ws?.end(`\n# finished: code=${code} signal=${signal ?? ''}\n`);
      if (code === 0) resolve();
      else reject(new Error(`${cmd} exited with code ${code}`));
    });
  });
}

async function cargoBuild() {
  console.log('==> Building xroute-benchmark (cargo build --bin xroute-benchmark)');
  await runCmd('cargo', ['build', '--bin', BIN_NAME]);
  if (!fs.existsSync(BIN_PATH)) {
    throw new Error(`Binary not found at ${BIN_PATH}`);
  }
}

function buildRunArgs(spec: RunSpec): string[] {
  return [
    'flood-ibc-transfers',
    '--src',
    BASE_ARGS.src,
    '--dst',
    BASE_ARGS.dst,
    '--channel',
    BASE_ARGS.channel,
    '--count',
    String(spec.count),
    '--rate',
    String(spec.rate),
    '--amount',
    String(BASE_ARGS.amount),
    '--accounts-file',
    BASE_ARGS.accountsFile,
    '--csv',
    spec.csvFile,
    '--ack-workers',
    String(BASE_ARGS.ackWorkers),
    '--msgs-per-tx',
    String(spec.msgsPerTx),
  ];
}

async function runBenchmark(spec: RunSpec) {
  const tag = `tpxr_rate_${spec.rate}_mpt_${spec.msgsPerTx}_${spec.id}`;
  const logFile = path.join(LOGS_DIR, `benchmark_${tag}_${timestamp()}.log`);

  console.log(`\n==> Running benchmark: ${tag}`);
  console.log(`    CSV: ${spec.csvFile}`);

  // Prefer running built binary directly for speed and stability
  const args = buildRunArgs(spec);
  await runCmd(BIN_PATH, args, logFile);
}

async function main() {
  try {
    ensureDir(REPORTS_DIR);
    ensureDir(LOGS_DIR);

    await cargoBuild();

    const rates = [10, 20, 40, 80, 160, 320];
    const repeats = [3, 3, 3, 3, 0, 1];
    const mptx = [0, 0, 0, 0, 0, 100];
    rates.reverse();
    repeats.reverse();
    for (const [idx, r] of rates.entries()) {
      for (let i = 0; i < repeats[idx]!; i++) {
        const spec: RunSpec = {
          id: i,
          rate: r,
          count: r * 5 * 3,
          msgsPerTx: mptx[idx] != 0 ? mptx[idx]!:r,
          csvFile: path.join('reports', 'xr', `ibc_flood_log_ntpxr_e${r}_${i}.csv`),
        };
        await runBenchmark(spec);

        console.log(`\n==> Sleeping ${SLEEP_SECS}s before next run...`);
        await sleep(SLEEP_SECS * 1000);
      }
    }

    console.log('\n==> All benchmarks completed successfully.');
  } catch (err) {
    console.error('\n!! Benchmark run failed:', err instanceof Error ? err.message : err);
    process.exit(1);
  }
}

main();
