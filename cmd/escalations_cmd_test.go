package cmd

import (
	"net/url"
	"testing"
)

func TestEscalationsLists_CapPageSize(t *testing.T) {
	escalations := []string{"escalations", "list"}
	paths := []string{"escalations", "paths", "list"}

	tests := []struct {
		name string
		args []string
		want string
	}{
		{"escalations above the max", append(escalations, "--page-size", "100"), "50"},
		{"escalations at the max", append(escalations, "--page-size", "50"), "50"},
		{"escalations below the max", append(escalations, "--page-size", "10"), "10"},
		{"escalations default", escalations, "25"},
		{"paths above the max", append(paths, "--page-size", "100"), "25"},
		{"paths below the max", append(paths, "--page-size", "10"), "10"},
		{"paths default", paths, "25"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newStubServer(t)
			srv.respond("GET /v3/escalations", `{"escalations":[]}`)
			srv.respond("GET /v3/escalation_paths", `{"escalation_paths":[]}`)

			res := runCommand(t, srv.args(tt.args...)...)
			if res.exit != 0 {
				t.Fatalf("exit = %d, stderr: %s", res.exit, res.stderr)
			}
			if len(srv.requests) != 1 {
				t.Fatalf("requests = %d, want 1", len(srv.requests))
			}
			query, err := url.ParseQuery(srv.requests[0].Query)
			if err != nil {
				t.Fatal(err)
			}
			if got := query.Get("page_size"); got != tt.want {
				t.Errorf("page_size = %q, want %q", got, tt.want)
			}
		})
	}
}
