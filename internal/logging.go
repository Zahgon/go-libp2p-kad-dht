package internal

func multibaseB32Encode(k []byte) string { _ = "STUB: not implemented"; return "" }

// Should be unreachable

func tryFormatLoggableRecordKey(k string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// it's a path (probably)

type LoggableRecordKeyString string

func (lk LoggableRecordKeyString) String() string { _ = "STUB: not implemented"; return "" }

type LoggableRecordKeyBytes []byte

func (lk LoggableRecordKeyBytes) String() string { _ = "STUB: not implemented"; return "" }

type LoggableProviderRecordBytes []byte

func (lk LoggableProviderRecordBytes) String() string { _ = "STUB: not implemented"; return "" }

func tryFormatLoggableProviderKey(k []byte) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// The DHT used to provide CIDs, but now provides multihashes
// TODO: Drop this when enough of the network has upgraded
