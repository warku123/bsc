package vm

import (
	"time"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/cloudflare/circl/sign/slhdsa"
	"github.com/ethereum/go-ethereum/metrics"
	"github.com/ethereum/go-ethereum/params"
)

const (
	pqMessageSize       = 32
	mlDSA65MessageEnd   = mldsa65.PublicKeySize + pqMessageSize
	slhDSAPublicKeySize = 32
	slhDSASignatureSize = 7856
	slhDSAMessageEnd    = slhDSAPublicKeySize + pqMessageSize
)

type mlDSA65Verify struct{}

func (*mlDSA65Verify) RequiredGas([]byte) uint64 {
	return params.MLDSA65VerifyGas
}

func (*mlDSA65Verify) Run(input []byte) (result []byte, err error) {
	if metrics.Enabled() {
		start := time.Now()
		defer func() { mlDSA65Metrics.record(start, len(input), result) }()
	}
	if len(input) != mlDSA65MessageEnd+mldsa65.SignatureSize {
		return false32Byte, nil
	}
	var publicKey mldsa65.PublicKey
	if err := publicKey.UnmarshalBinary(input[:mldsa65.PublicKeySize]); err != nil {
		return false32Byte, nil
	}
	if mldsa65.Verify(&publicKey, input[mldsa65.PublicKeySize:mlDSA65MessageEnd], nil, input[mlDSA65MessageEnd:]) {
		return true32Byte, nil
	}
	return false32Byte, nil
}

func (*mlDSA65Verify) Name() string {
	return "MLDSA65VERIFY"
}

type slhDSASHA2128sVerify struct{}

func (*slhDSASHA2128sVerify) RequiredGas([]byte) uint64 {
	return params.SLHDSASHA2128sVerifyGas
}

func (*slhDSASHA2128sVerify) Run(input []byte) (result []byte, err error) {
	if metrics.Enabled() {
		start := time.Now()
		defer func() { slhDSASHA2128sMetrics.record(start, len(input), result) }()
	}
	if len(input) != slhDSAMessageEnd+slhDSASignatureSize {
		return false32Byte, nil
	}
	publicKey := slhdsa.PublicKey{ID: slhdsa.SHA2_128s}
	if err := publicKey.UnmarshalBinary(input[:slhDSAPublicKeySize]); err != nil {
		return false32Byte, nil
	}
	message := slhdsa.NewMessage(input[slhDSAPublicKeySize:slhDSAMessageEnd])
	if slhdsa.Verify(&publicKey, message, input[slhDSAMessageEnd:], nil) {
		return true32Byte, nil
	}
	return false32Byte, nil
}

func (*slhDSASHA2128sVerify) Name() string {
	return "SLHDSASHA2128SVERIFY"
}
