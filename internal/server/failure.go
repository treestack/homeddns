package server

import (
	"fmt"
	"strings"
	"time"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/status"
)

// failureMessages are the only texts shown for a recorded 911. Provider
// error texts stay in the log and never reach the page or the JSON.
var failureMessages = map[failure.Reason]string{
	failure.AddressInvalid:       "The router sent an invalid address.",
	failure.ClientAddressUnknown: "No address was sent and the client's address could not be determined.",
	failure.CredentialsRejected:  "The DNS provider rejected the credentials, or the token lacks permission.",
	failure.RateLimited:          "The DNS provider's rate limit was reached.",
	failure.ZoneNotFound:         "The DNS provider has no zone for this hostname.",
	failure.Timeout:              "The DNS provider did not answer in time.",
	failure.ProviderUnreachable:  "The DNS provider could not be reached.",
	failure.ProviderError:        "The DNS provider reported an error; the server log has the details.",
}

// failureMessage returns the fixed message of a failure. For a non-public
// address it names the address and its kind, both from fixed sources.
func failureMessage(f *status.FailureInfo) string {
	if f.Reason == failure.AddressNotPublic {
		return fmt.Sprintf("%s is not a public address: %s.", f.Addr, f.Kind)
	}
	if message, ok := failureMessages[f.Reason]; ok {
		return message
	}
	return failureMessages[failure.ProviderError]
}

func family(recordType string) string {
	if recordType == "A" {
		return "IPv4"
	}
	return "IPv6"
}

// recordLine describes one record of a failed update in plain words.
func recordLine(r status.RecordOutcome) string {
	switch r.Result {
	case status.Changed:
		return fmt.Sprintf("%s updated to %s", family(r.Type), r.Addr)
	case status.Unchanged:
		return fmt.Sprintf("%s %s already up to date", family(r.Type), r.Addr)
	case status.Failed:
		return fmt.Sprintf("%s %s failed", family(r.Type), r.Addr)
	default:
		return fmt.Sprintf("%s %s not attempted", family(r.Type), r.Addr)
	}
}

// statusFailure is the last failure as shown on the page.
type statusFailure struct {
	Text    string // record lines and message
	Current bool   // the last update failed
	Time    time.Time
	Ago     string
}

func newStatusFailure(e status.Entry, now time.Time) *statusFailure {
	f := e.LastFailure
	if f == nil {
		return nil
	}
	var parts []string
	for _, r := range f.Records {
		parts = append(parts, recordLine(r))
	}
	text := failureMessage(f)
	if len(parts) > 0 {
		text = strings.Join(parts, "; ") + ". " + text
	}
	return &statusFailure{Text: text, Current: e.Status == status.Failure, Time: f.Time.UTC(), Ago: ago(now, f.Time)}
}

type failureJSON struct {
	Time    time.Time    `json:"time"`
	Reason  string       `json:"reason"`
	Message string       `json:"message"`
	Records []recordJSON `json:"records"`
}

type recordJSON struct {
	Type    string `json:"type"`
	Address string `json:"address"`
	Result  string `json:"result"`
}

func newFailureJSON(f *status.FailureInfo) *failureJSON {
	if f == nil {
		return nil
	}
	out := &failureJSON{Time: f.Time.UTC().Truncate(time.Second), Reason: string(f.Reason), Message: failureMessage(f), Records: []recordJSON{}}
	for _, r := range f.Records {
		out.Records = append(out.Records, recordJSON{Type: r.Type, Address: r.Addr.String(), Result: string(r.Result)})
	}
	return out
}
