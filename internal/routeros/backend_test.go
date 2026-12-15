package routeros

import (
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gerolf-vent/mikrolb/internal/routeros/api"
	"github.com/gerolf-vent/mikrolb/internal/routeros/mock"
	"github.com/go-logr/logr"
)

func newTestBackend(t *testing.T, ros *mock.RouterOS) *backend {
	t.Helper()

	srv := httptest.NewServer(ros.Handler())
	t.Cleanup(srv.Close)

	endpoint, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("failed to parse mock server URL: %v", err)
	}

	return NewBackend(api.NewClient(endpoint, nil, time.Minute, logr.Discard()), logr.Discard())
}

// inputRuleComments returns the comments of all input chain rules in order.
func inputRuleComments(ros *mock.RouterOS, path string) []string {
	var comments []string
	for _, r := range ros.Resources(path) {
		if r["chain"] == "input" {
			comment, _ := r["comment"].(string)
			comments = append(comments, comment)
		}
	}
	return comments
}

func assertComments(t *testing.T, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got input rules %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got input rules %q, want %q", got, want)
		}
	}
}

func TestSetupCreatesRejectRules(t *testing.T) {
	ros := mock.NewRouterOS()
	b := newTestBackend(t, ros)

	want := []string{
		"mikrolb: reject unmatched advertised IP ports",
		"mikrolb: reject unmatched LB ports",
	}

	// A second run must not add, remove or reorder any rules
	for run := 1; run <= 2; run++ {
		if err := b.Setup(); err != nil {
			t.Fatalf("Setup run %d failed: %v", run, err)
		}
		assertComments(t, inputRuleComments(ros, "/ip/firewall/filter"), want)
		assertComments(t, inputRuleComments(ros, "/ipv6/firewall/filter"), want)
	}
}

func TestSetupPlacesAdvertisedIPsRejectRuleBeforeExistingLBIPsRejectRule(t *testing.T) {
	ros := mock.NewRouterOS()
	ros.Seed("/ip/firewall/filter",
		map[string]interface{}{"chain": "input", "action": "accept", "comment": "user: before"},
		map[string]interface{}{
			"chain":            "input",
			"action":           "reject",
			"reject-with":      "icmp-admin-prohibited",
			"protocol":         "!icmp",
			"dst-address-list": "mikrolb-lb-ips",
			"comment":          "mikrolb: reject unmatched LB ports",
			"disabled":         "false",
		},
		map[string]interface{}{"chain": "input", "action": "drop", "comment": "user: after"},
	)
	lbRuleID := ros.Resources("/ip/firewall/filter")[1][".id"]
	b := newTestBackend(t, ros)

	want := []string{
		"user: before",
		"mikrolb: reject unmatched advertised IP ports",
		"mikrolb: reject unmatched LB ports",
		"user: after",
	}

	// A second run must not add, remove or reorder any rules
	for run := 1; run <= 2; run++ {
		if err := b.Setup(); err != nil {
			t.Fatalf("Setup run %d failed: %v", run, err)
		}
		assertComments(t, inputRuleComments(ros, "/ip/firewall/filter"), want)
	}

	if got := ros.Resources("/ip/firewall/filter")[2][".id"]; got != lbRuleID {
		t.Fatalf("existing LB IPs reject rule was replaced: got id %v, want %v", got, lbRuleID)
	}
}
