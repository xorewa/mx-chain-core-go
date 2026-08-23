package vm

// ProtocolMessageKind distinguishes native protocol messages transported in a smart contract result.
// The zero value is required for every ordinary smart contract result.
type ProtocolMessageKind int32

const (
	// ProtocolMessageKindNone identifies an ordinary smart contract result.
	ProtocolMessageKindNone ProtocolMessageKind = iota

	// ProtocolMessageKindDRWA identifies a native DRWA protocol message.
	ProtocolMessageKindDRWA
)
