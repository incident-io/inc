package cmd

import (
	"encoding/json"
	"reflect"
	"testing"
)

// The API clears every attribute missing from attribute_values unless
// update_attributes limits the update, so the command has to name the
// attributes it was given.
func TestCatalogEntriesUpdate_OnlyTouchesGivenAttributes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"name only", nil, []string{}},
		{"some attributes", []string{"--attribute-values", `{"tier":{"value":{"literal":"1"}},"owner":{"value":{"literal":"sre"}}}`}, []string{"owner", "tier"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newStubServer(t)
			srv.respond("PUT /v3/catalog_entries/entry-id", `{"catalog_entry":{"id":"entry-id","name":"New name"}}`)

			args := append([]string{"catalog", "entries", "update", "entry-id", "--name", "New name", "--output", "json"}, tt.args...)
			res := runCommand(t, srv.args(args...)...)
			if res.exit != 0 {
				t.Fatalf("exit = %d, stderr: %s", res.exit, res.stderr)
			}
			if len(srv.requests) != 1 {
				t.Fatalf("requests = %d, want 1", len(srv.requests))
			}

			var body struct {
				AttributeValues  map[string]any `json:"attribute_values"`
				UpdateAttributes []string       `json:"update_attributes"`
			}
			if err := json.Unmarshal([]byte(srv.requests[0].Body), &body); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body.UpdateAttributes, tt.want) {
				t.Fatalf("update_attributes = %#v, want %#v; body: %s", body.UpdateAttributes, tt.want, srv.requests[0].Body)
			}
			if len(body.AttributeValues) != len(tt.want) {
				t.Fatalf("attribute_values = %v, want keys %v", body.AttributeValues, tt.want)
			}
		})
	}
}
