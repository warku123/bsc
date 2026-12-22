package vm

import (
	"bytes"
	"time"

	"github.com/ethereum/go-ethereum/metrics"
)

var (
	mlDSA65Metrics        = newPQVerifyMetrics("vm/pq/mldsa65")
	slhDSASHA2128sMetrics = newPQVerifyMetrics("vm/pq/slhdsa_sha2_128s")
)

// These are local precompile executions, including simulations and replays.
// Keep early rejections out of the successful verification latency sample.
type pqVerifyMetrics struct {
	valid, invalid *metrics.Timer
	inputBytes     *metrics.Counter
}

func newPQVerifyMetrics(prefix string) pqVerifyMetrics {
	return pqVerifyMetrics{
		valid:      metrics.NewRegisteredTimer(prefix+"/valid_ns", nil),
		invalid:    metrics.NewRegisteredTimer(prefix+"/invalid_ns", nil),
		inputBytes: metrics.NewRegisteredCounter(prefix+"/input_bytes", nil),
	}
}

func (m *pqVerifyMetrics) record(start time.Time, size int, result []byte) {
	elapsed := time.Since(start)
	m.inputBytes.Inc(int64(size))
	if bytes.Equal(result, true32Byte) {
		m.valid.Update(elapsed)
	} else {
		m.invalid.Update(elapsed)
	}
}
