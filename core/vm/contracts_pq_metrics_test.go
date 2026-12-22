package vm

import (
	"os"
	"os/exec"
	"testing"

	"github.com/ethereum/go-ethereum/metrics"
	"github.com/stretchr/testify/require"
)

func TestPQVerifyMetrics(t *testing.T) {
	// Enable is process-wide and cannot be undone. Keep other tests and
	// benchmarks on their normal, uninstrumented path.
	if os.Getenv("BSC_PQ_METRICS_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestPQVerifyMetrics$")
		cmd.Env = append(os.Environ(), "BSC_PQ_METRICS_CHILD=1")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", output)
		return
	}
	metrics.Enable()
	t.Run("Hooke", TestHookePrecompiles)
	for prefix, size := range map[string]int64{
		"vm/pq/mldsa65":          5293,
		"vm/pq/slhdsa_sha2_128s": 7920,
	} {
		// One valid input, nil, short, long and wrong message. Out-of-gas
		// and pre-fork calls never enter the PQ precompile.
		valid := metrics.DefaultRegistry.Get(prefix + "/valid_ns").(*metrics.Timer).Snapshot()
		invalid := metrics.DefaultRegistry.Get(prefix + "/invalid_ns").(*metrics.Timer).Snapshot()
		input := metrics.DefaultRegistry.Get(prefix + "/input_bytes").(*metrics.Counter)
		require.Equal(t, int64(1), valid.Count(), prefix)
		require.Equal(t, int64(4), invalid.Count(), prefix)
		require.Equal(t, 4*size, input.Snapshot().Count(), prefix)
	}
}
