package route53

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/route53/types"
)

// fakeAPI is an in-memory Route53 for tests. Names are stored the way
// Route53 returns them: lower case, trailing dot, "*" escaped as "\052".
type fakeAPI struct {
	mu        sync.Mutex
	zones     []types.HostedZone
	sets      map[string][]types.ResourceRecordSet // zone ID -> sets
	pageSize  int
	listCalls int
	changes   []types.Change
	changeErr error
	// beforeChange runs at the start of ChangeResourceRecordSets, without
	// the lock, to simulate a concurrent change between read and write.
	beforeChange func()
}

func newFakeAPI() *fakeAPI {
	return &fakeAPI{sets: map[string][]types.ResourceRecordSet{}, pageSize: 2}
}

func (f *fakeAPI) addZone(id, name string, private bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.zones = append(f.zones, types.HostedZone{
		Id:     aws.String("/hostedzone/" + id),
		Name:   aws.String(name + "."),
		Config: &types.HostedZoneConfig{PrivateZone: private},
	})
}

func escape(name string) string { return strings.ReplaceAll(strings.ToLower(name), "*", `\052`) }

func (f *fakeAPI) addSet(zoneID, name, recordType string, ttl int64, values ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	set := recordSet(name, recordType, ttl, values...)
	set.Name = aws.String(escape(*set.Name))
	f.sets[zoneID] = append(f.sets[zoneID], *set)
}

// set returns the stored values and TTL of a set, or ok=false.
func (f *fakeAPI) set(zoneID, name, recordType string) (vals []string, ttl int64, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range f.sets[zoneID] {
		if *s.Name == escape(fqdn(name)) && string(s.Type) == recordType {
			return values(&s), aws.ToInt64(s.TTL), true
		}
	}
	return nil, 0, false
}

func (f *fakeAPI) listCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.listCalls
}

func (f *fakeAPI) sentChanges() []types.Change {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.changes)
}

func (f *fakeAPI) ListHostedZones(_ context.Context, in *route53.ListHostedZonesInput, _ ...func(*route53.Options)) (*route53.ListHostedZonesOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	start := 0
	if in.Marker != nil {
		start, _ = strconv.Atoi(*in.Marker)
	}
	end := min(start+f.pageSize, len(f.zones))
	out := &route53.ListHostedZonesOutput{HostedZones: slices.Clone(f.zones[start:end])}
	if end < len(f.zones) {
		out.IsTruncated = true
		out.NextMarker = aws.String(strconv.Itoa(end))
	}
	return out, nil
}

// sortKey orders sets by name, then type, like a listing.
func sortKey(s types.ResourceRecordSet) string { return *s.Name + " " + string(s.Type) }

func (f *fakeAPI) ListResourceRecordSets(_ context.Context, in *route53.ListResourceRecordSetsInput, _ ...func(*route53.Options)) (*route53.ListResourceRecordSetsOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sets := slices.Clone(f.sets[aws.ToString(in.HostedZoneId)])
	slices.SortFunc(sets, func(a, b types.ResourceRecordSet) int { return strings.Compare(sortKey(a), sortKey(b)) })
	start := escape(aws.ToString(in.StartRecordName)) + " " + string(in.StartRecordType)
	out := &route53.ListResourceRecordSetsOutput{}
	for _, s := range sets {
		if sortKey(s) >= start && len(out.ResourceRecordSets) < int(aws.ToInt32(in.MaxItems)) {
			out.ResourceRecordSets = append(out.ResourceRecordSets, s)
		}
	}
	return out, nil
}

// ChangeResourceRecordSets applies a batch completely or not at all, like
// Route53.
func (f *fakeAPI) ChangeResourceRecordSets(_ context.Context, in *route53.ChangeResourceRecordSetsInput, _ ...func(*route53.Options)) (*route53.ChangeResourceRecordSetsOutput, error) {
	if f.beforeChange != nil {
		f.beforeChange()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.changeErr != nil {
		return nil, f.changeErr
	}
	zoneID := aws.ToString(in.HostedZoneId)
	sets := slices.Clone(f.sets[zoneID])
	for _, change := range in.ChangeBatch.Changes {
		wanted := *change.ResourceRecordSet
		wanted.Name = aws.String(escape(*wanted.Name))
		index := slices.IndexFunc(sets, func(s types.ResourceRecordSet) bool { return sortKey(s) == sortKey(wanted) })
		switch change.Action {
		case types.ChangeActionUpsert:
			if index >= 0 {
				sets[index] = wanted
			} else {
				sets = append(sets, wanted)
			}
		case types.ChangeActionCreate:
			if index >= 0 {
				return nil, errors.New("InvalidChangeBatch: record set already exists")
			}
			sets = append(sets, wanted)
		case types.ChangeActionDelete:
			if index < 0 || !sameSet(sets[index], wanted) {
				return nil, fmt.Errorf("InvalidChangeBatch: delete does not match the existing record set")
			}
			sets = slices.Delete(sets, index, index+1)
		default:
			return nil, errors.New("unsupported action")
		}
	}
	f.sets[zoneID] = sets
	f.changes = append(f.changes, in.ChangeBatch.Changes...)
	return &route53.ChangeResourceRecordSetsOutput{}, nil
}

func sameSet(a, b types.ResourceRecordSet) bool {
	return aws.ToInt64(a.TTL) == aws.ToInt64(b.TTL) && slices.Equal(values(&a), values(&b))
}

func TestFakeAPIListingStartsAtName(t *testing.T) {
	api := newFakeAPI()
	api.addSet("Z1", "home2.example.com", "A", 60, "198.51.0.1")
	out, _ := api.ListResourceRecordSets(context.Background(), &route53.ListResourceRecordSetsInput{
		HostedZoneId: aws.String("Z1"), StartRecordName: aws.String("home.example.com."), StartRecordType: "A", MaxItems: aws.Int32(1),
	})
	if len(out.ResourceRecordSets) != 1 || *out.ResourceRecordSets[0].Name != "home2.example.com." {
		t.Fatalf("listing must return the next set like Route53 does: %+v", out.ResourceRecordSets)
	}
}

func TestFakeAPIRejectsInexactDelete(t *testing.T) {
	api := newFakeAPI()
	api.addSet("Z1", "home.example.com", "A", 60, "198.51.0.1")
	_, err := api.ChangeResourceRecordSets(context.Background(), &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: aws.String("Z1"),
		ChangeBatch: &types.ChangeBatch{Changes: []types.Change{{
			Action: types.ChangeActionDelete, ResourceRecordSet: recordSet("home.example.com", "A", 300, "198.51.0.1"),
		}}},
	})
	if err == nil {
		t.Fatal("delete with wrong TTL accepted")
	}
}
