package smartContractResult_test

import (
	"errors"
	"io"
	"testing"

	"github.com/multiversx/mx-chain-core-go/data/smartContractResult"
	"github.com/stretchr/testify/require"
)

func TestQualProtocolMessageKindRejectsMalformedWire(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		wire        []byte
		expectedErr error
	}{
		{
			name:        "wrong wire type",
			wire:        []byte{0x8a, 0x01, 0x00},
			expectedErr: errors.New("proto: wrong wireType = 2 for field ProtocolMessageKind"),
		},
		{
			name:        "truncated varint",
			wire:        []byte{0x88, 0x01, 0x80},
			expectedErr: io.ErrUnexpectedEOF,
		},
		{
			name: "overflowing varint",
			wire: []byte{
				0x88, 0x01,
				0x80, 0x80, 0x80, 0x80, 0x80,
				0x80, 0x80, 0x80, 0x80, 0x80,
			},
			expectedErr: smartContractResult.ErrIntOverflowSmartContractResult,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			scr := &smartContractResult.SmartContractResult{}
			err := scr.Unmarshal(test.wire)
			require.EqualError(t, err, test.expectedErr.Error())
		})
	}
}
