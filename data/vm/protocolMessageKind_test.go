package vm

import "testing"

import "github.com/stretchr/testify/require"

func TestProtocolMessageKindValues(t *testing.T) {
	require.Equal(t, ProtocolMessageKind(0), ProtocolMessageKindNone)
	require.Equal(t, ProtocolMessageKind(1), ProtocolMessageKindDRWA)
}
