# Hooke PQ verification benchmarks

Run from the repository root. Record the Git revision and local diff, Go
version, CPU model, CPU quota, CGO setting and any competing load with each
result. Use the same build settings for the baseline and instrumented node.

## Local precompile throughput

```sh
go test ./core/vm -run '^(TestHookePrecompiles|TestPQVerifyMetrics)$' -count=1
go test ./core/vm -run '^$' -bench '^BenchmarkPQVerify$/^Parallel$' \
  -cpu=1,2,4,8,16 -benchtime=5s -count=3 -benchmem
```

The parallel cases run ECRECOVER, ML-DSA-65 and SLH-DSA-SHA2-128s with
pre-generated valid inputs. Each worker reuses the same immutable input.
`calls/s` is aggregate completed precompile calls per wall-clock second,
not block throughput. Parallel `ns/op` is the reciprocal throughput, not a
latency percentile. For the original serial cases, including wrong messages,
use `-bench '^BenchmarkPQVerify$' -cpu=1` and exclude the `Parallel/` rows.
`ECDSA_VERIFY` is a direct library call, unlike the ECRECOVER precompile.

## Instrumented node

Build with `make geth`. Append the following to the **isolated Hooke devnet**
node's existing launch arguments, choosing a free loopback port per process:

```text
--metrics --metrics.addr 127.0.0.1 --metrics.port 6060
```

```sh
curl -fsS http://127.0.0.1:6060/debug/metrics/prometheus | grep '^vm_pq_'
```

For each prefix `vm_pq_mldsa65_` and `vm_pq_slhdsa_sha2_128s_`:

| Suffix | Meaning |
| --- | --- |
| `valid_ns_count`, `invalid_ns_count` | Cumulative calls by verification result |
| `valid_ns`, `invalid_ns` | Sampled duration quantiles in nanoseconds, including input parsing |
| `input_bytes` | Cumulative input bytes for both results, including the message |

Take counter differences over a stable interval on one process, discarding
intervals spanning restarts. Malformed inputs count as invalid. Out-of-gas
calls rejected before `Run` do not count. Simulations, re-executions and
reverted transactions can all contribute. Do not sum validator counters or
average their percentiles. Repeat an identical workload without metrics to
check instrumentation overhead.

## End-to-end reporting

Use only an isolated network for load tests. Compare predeployed ERC-4337
accounts with the same transfer, EntryPoint and bundling policy. Count unique
successful `UserOperationEvent` hashes in canonical blocks over the measurement
window, checking finality before reporting. Report outer transactions/s,
successful UserOps/s, submission-to-inclusion and finality P95/P99, bundler
rejections, queue growth, block bytes, gas and CPU separately. Track signing
time outside the precompile benchmark. Do not label a single-host result as
public testnet capacity.
