package vm

// ProtocolMessageKind distinguishes native protocol messages transported in a smart contract result.
// The zero value is required for every ordinary smart contract result.
//
// NON_NORMATIVE_DRWA_PROTOTYPE
// DO_NOT_EXPOSE_AS_PUBLIC_WIRE_FORMAT
// REPLACED_BY_PART_B
//
// The DRWA numeric value is a temporary S1 prototype assignment, not a permanent discriminator.
type ProtocolMessageKind int32

const (
	// ProtocolMessageKindNone identifies an ordinary smart contract result.
	ProtocolMessageKindNone ProtocolMessageKind = iota

	// ProtocolMessageKindDRWA identifies a native DRWA protocol message.
	ProtocolMessageKindDRWA
)
