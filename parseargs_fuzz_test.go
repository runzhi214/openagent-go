package openagent

import (
	"encoding/json"
	"testing"
)

type fuzzParseArgsInput struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func FuzzParseArgsNoPanic(f *testing.F) {
	for _, seed := range []string{
		`{"name":"ok","count":1}`,
		`{}`,
		`null`,
		`[]`,
		`{"name":"x","count":"bad"}`,
		`{`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		_, _ = ParseArgs[fuzzParseArgsInput](json.RawMessage(raw))
	})
}
