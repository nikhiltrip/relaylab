//go:build integration

package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	reports  = "http://api:8080/v1/tenants/10000000-0000-4000-8000-000000000001/deliveries"
	invoices = "http://api:8080/v1/tenants/10000000-0000-4000-8000-000000000002/deliveries"
	body     = `{"destination_id":"20000000-0000-4000-8000-000000000001","payload":{"report":42,"ready":true}}`
)

var client = &http.Client{Timeout: 8 * time.Second}

type result struct {
	Code  int
	ID    string
	State string
}

func request(t *testing.T, path, key, content string) result {
	t.Helper()
	method := http.MethodPost
	if content == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequest(method, path, strings.NewReader(content))
	if err != nil {
		t.Error(err)
		return result{}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	res, err := client.Do(req)
	if err != nil {
		t.Error(err)
		return result{}
	}
	defer res.Body.Close()
	var got result
	if res.StatusCode < 300 {
		if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
			t.Error(err)
		}
	} else {
		_, _ = io.Copy(io.Discard, res.Body)
	}
	got.Code = res.StatusCode
	return got
}

func TestIntake(t *testing.T) {
	var responses [20]result
	var group sync.WaitGroup
	start := make(chan struct{})
	for i := range responses {
		group.Go(func() {
			<-start
			responses[i] = request(t, reports, "same", body)
		})
	}
	close(start)
	group.Wait()

	id := responses[0].ID
	created := 0
	for _, got := range responses {
		if got.ID != id || id == "" || got.State != "queued" {
			t.Fatalf("inconsistent result %+v", got)
		}
		switch got.Code {
		case 202:
			created++
		case 200:
		default:
			t.Fatalf("unexpected status %d", got.Code)
		}
	}
	if created != 1 {
		t.Fatalf("got %d new deliveries, want 1", created)
	}
	t.Log("20 matching POSTs returned one 202 and nineteen 200s with the same queued ID")
	if got := request(t, reports+"/"+id, "", ""); got != (result{200, id, "queued"}) {
		t.Fatal(got)
	}
	if got := request(t, invoices+"/"+id, "", ""); got.Code != 404 {
		t.Fatal(got)
	}
	reordered := strings.Replace(body, `"report":42,"ready":true`, `"ready":true, "report":42`, 1)
	if got := request(t, reports, "same", reordered); got != (result{200, id, "queued"}) {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		key, data string
		want      int
	}{
		{"same", strings.Replace(body, "42", "43", 1), 409},
		{"bad", "{", 400},
		{"large", strings.Repeat("x", 65537), 413},
		{"", body, 400},
		{"array", strings.Replace(body, `{"report":42,"ready":true}`, `[]`, 1), 400},
	} {
		if got := request(t, reports, tc.key, tc.data); got.Code != tc.want {
			t.Errorf("%q got %d, want %d", tc.key, got.Code, tc.want)
		}
	}
	if got := request(t, invoices, "foreign", body); got.Code != 404 {
		t.Fatal(got)
	}
	other := strings.Replace(body, "000000000001", "000000000002", 1)
	if got := request(t, invoices, "same", other); got.Code != 202 || got.ID == id || got.ID == "" {
		t.Fatal(got)
	}
}
