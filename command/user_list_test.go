package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PagerDuty/go-pagerduty"
)

func TestWriteUsersPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("query") != "dev" || q.Get("team_ids[]") != "team" {
			t.Errorf("missing filters: %s", r.URL)
		}
		switch q.Get("offset") {
		case "", "0":
			fmt.Fprint(w, `{"users":[{"name":"first"}],"offset":0,"limit":1,"more":true}`)
		case "1":
			fmt.Fprint(w, `{"users":[{"name":"second"}],"offset":1,"limit":1,"more":false}`)
		default:
			t.Errorf("unexpected offset: %s", r.URL)
			http.Error(w, "unexpected offset", http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	client := pagerduty.NewClient("test", pagerduty.WithAPIEndpoint(srv.URL))
	opts := pagerduty.ListUsersOptions{Query: "dev", TeamIDs: []string{"team"}}
	var out bytes.Buffer
	if err := writeUsers(&out, client, opts); err != nil {
		t.Fatal(err)
	}
	output := out.String()
	if strings.Count(output, "Entry:") != 2 || !strings.Contains(output, "Entry:  1\n") ||
		!strings.Contains(output, "name: first") || !strings.Contains(output, "name: second") {
		t.Errorf("unexpected output: %s", output)
	}
}
