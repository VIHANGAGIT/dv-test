package dvtest

import "github.com/fxamacker/cbor/v2"

func Encode(v any) ([]byte, error) { return cbor.Marshal(v) }
