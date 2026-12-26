// Package route53 implements the aws_route53 provider: A and AAAA records
// in AWS Route53 public hosted zones.
package route53

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/aws/smithy-go"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/provider"
)

// Name is the name the provider is registered under.
const Name = "aws_route53"

// defaultRegion is used when no region is configured; Route53 is a global
// service, so any region reaches it.
const defaultRegion = "us-east-1"

// defaultTTL is used if a record arrives without a TTL.
const defaultTTL = 60

func init() {
	provider.Register(Name, func(ctx context.Context, settings provider.Settings) (provider.Provider, error) {
		cfg, err := loadConfig(ctx, settings)
		if err != nil {
			return nil, err
		}
		return newClient(route53.NewFromConfig(cfg), settings("ROUTE53_ZONE_ID")), nil
	})
}

// loadConfig builds the AWS configuration: static keys and region from the
// settings take precedence over the SDK's default chain.
func loadConfig(ctx context.Context, settings provider.Settings) (aws.Config, error) {
	var options []func(*config.LoadOptions) error
	keyID, secret := settings("AWS_ACCESS_KEY_ID"), settings("AWS_SECRET_ACCESS_KEY")
	if keyID != "" && secret != "" {
		options = append(options, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(keyID, secret, settings("AWS_SESSION_TOKEN"))))
	}
	if region := settings("AWS_REGION"); region != "" {
		options = append(options, config.WithRegion(region))
	}
	cfg, err := config.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return aws.Config{}, fmt.Errorf("load AWS configuration: %w", err)
	}
	if cfg.Region == "" {
		cfg.Region = defaultRegion
	}
	return cfg, nil
}

// API is the part of the Route53 client the provider uses.
type API interface {
	ListHostedZones(ctx context.Context, in *route53.ListHostedZonesInput, opts ...func(*route53.Options)) (*route53.ListHostedZonesOutput, error)
	ListResourceRecordSets(ctx context.Context, in *route53.ListResourceRecordSetsInput, opts ...func(*route53.Options)) (*route53.ListResourceRecordSetsOutput, error)
	ChangeResourceRecordSets(ctx context.Context, in *route53.ChangeResourceRecordSetsInput, opts ...func(*route53.Options)) (*route53.ChangeResourceRecordSetsOutput, error)
}

// Client is the Route53 provider.
type Client struct {
	api       API
	fixedZone string // ROUTE53_ZONE_ID without "/hostedzone/"; disables discovery

	mu    sync.Mutex
	zones map[string]string // hostname -> hosted zone ID
}

func newClient(api API, zoneID string) *Client {
	return &Client{
		api:       api,
		fixedZone: strings.TrimPrefix(strings.TrimSpace(zoneID), "/hostedzone/"),
		zones:     map[string]string{},
	}
}

// Name implements provider.Provider.
func (c *Client) Name() string { return Name }

// Close implements provider.Provider; there is nothing to release.
func (c *Client) Close(context.Context) error { return nil }

// normalizeName turns a Route53 or requested name into the form used for
// comparisons: lower case, no trailing dot, "\052" as "*".
func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSuffix(strings.ReplaceAll(name, `\052`, "*"), "."))
}

func fqdn(name string) string { return normalizeName(name) + "." }

// zoneFor returns the hosted zone ID for a hostname: the fixed zone, or the
// public zone with the longest name that equals the hostname or is a
// suffix of it at a label boundary. Hits are cached.
func (c *Client) zoneFor(ctx context.Context, name string) (string, error) {
	if c.fixedZone != "" {
		return c.fixedZone, nil
	}
	name = normalizeName(name)
	c.mu.Lock()
	zoneID, cached := c.zones[name]
	c.mu.Unlock()
	if cached {
		return zoneID, nil
	}

	var bestName, bestID string
	input := &route53.ListHostedZonesInput{}
	for {
		out, err := c.api.ListHostedZones(ctx, input)
		if err != nil {
			return "", classify(fmt.Errorf("route53 list hosted zones for %s: %w", name, err))
		}
		for _, zone := range out.HostedZones {
			if zone.Config != nil && zone.Config.PrivateZone {
				continue
			}
			zoneName := normalizeName(aws.ToString(zone.Name))
			if (name == zoneName || strings.HasSuffix(name, "."+zoneName)) && len(zoneName) > len(bestName) {
				bestName, bestID = zoneName, strings.TrimPrefix(aws.ToString(zone.Id), "/hostedzone/")
			}
		}
		if !out.IsTruncated || out.NextMarker == nil {
			break
		}
		input = &route53.ListHostedZonesInput{Marker: out.NextMarker}
	}
	if bestID == "" {
		return "", provider.Failure(failure.ZoneNotFound, fmt.Errorf("route53: no public hosted zone for %s", name))
	}

	c.mu.Lock()
	c.zones[name] = bestID
	c.mu.Unlock()
	return bestID, nil
}

// errNotSimple reports record sets this provider must not touch.
var errNotSimple = errors.New("record set is an alias or uses a routing policy, which HomeDDNS does not manage")

// find returns the record set with exactly this name and type.
func (c *Client) find(ctx context.Context, zoneID, name, recordType string) (*types.ResourceRecordSet, error) {
	out, err := c.api.ListResourceRecordSets(ctx, &route53.ListResourceRecordSetsInput{
		HostedZoneId:    aws.String(zoneID),
		StartRecordName: aws.String(fqdn(name)),
		StartRecordType: types.RRType(recordType),
		MaxItems:        aws.Int32(1),
	})
	if err != nil {
		return nil, err
	}
	if len(out.ResourceRecordSets) == 0 {
		return nil, provider.ErrNotFound
	}
	set := out.ResourceRecordSets[0]
	if normalizeName(aws.ToString(set.Name)) != normalizeName(name) || !strings.EqualFold(string(set.Type), recordType) {
		return nil, provider.ErrNotFound
	}
	if set.AliasTarget != nil || set.SetIdentifier != nil {
		return nil, errNotSimple
	}
	return &set, nil
}

// change sends one change batch; Route53 applies a batch completely or not
// at all.
func (c *Client) change(ctx context.Context, zoneID string, changes ...types.Change) error {
	_, err := c.api.ChangeResourceRecordSets(ctx, &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: aws.String(zoneID),
		ChangeBatch:  &types.ChangeBatch{Changes: changes},
	})
	return err
}

func values(set *types.ResourceRecordSet) []string {
	result := make([]string, len(set.ResourceRecords))
	for i, rr := range set.ResourceRecords {
		result[i] = aws.ToString(rr.Value)
	}
	return result
}

func recordSet(name, recordType string, ttl int64, vals ...string) *types.ResourceRecordSet {
	set := &types.ResourceRecordSet{Name: aws.String(fqdn(name)), Type: types.RRType(recordType), TTL: aws.Int64(ttl)}
	for _, v := range vals {
		set.ResourceRecords = append(set.ResourceRecords, types.ResourceRecord{Value: aws.String(v)})
	}
	return set
}

// Get implements provider.Provider. It returns the first value of the set.
func (c *Client) Get(ctx context.Context, _ string, name, recordType string) (provider.Record, error) {
	zoneID, err := c.zoneFor(ctx, name)
	if err != nil {
		return provider.Record{}, err
	}
	set, err := c.find(ctx, zoneID, name, recordType)
	if err != nil {
		return provider.Record{}, wrap("read", name, recordType, err)
	}
	record := provider.Record{Name: name, Type: string(set.Type), TTL: int(aws.ToInt64(set.TTL))}
	if vals := values(set); len(vals) > 0 {
		record.Value = vals[0]
	}
	return record, nil
}

// Upsert implements provider.Provider. The set ends up with exactly the
// requested value and TTL; nothing is sent if it already has them.
func (c *Client) Upsert(ctx context.Context, _ string, record provider.Record) (bool, error) {
	zoneID, err := c.zoneFor(ctx, record.Name)
	if err != nil {
		return false, err
	}
	ttl := int64(record.TTL)
	if ttl <= 0 {
		ttl = defaultTTL
	}
	existing, err := c.find(ctx, zoneID, record.Name, record.Type)
	switch {
	case err == nil:
		if vals := values(existing); len(vals) == 1 && vals[0] == record.Value && aws.ToInt64(existing.TTL) == ttl {
			return false, nil
		}
	case !errors.Is(err, provider.ErrNotFound):
		return false, wrap("read", record.Name, record.Type, err)
	}
	if err := c.change(ctx, zoneID, types.Change{
		Action:            types.ChangeActionUpsert,
		ResourceRecordSet: recordSet(record.Name, record.Type, ttl, record.Value),
	}); err != nil {
		return false, wrap("update", record.Name, record.Type, err)
	}
	return true, nil
}

// Delete implements provider.Provider. A set holding only record.Value is
// deleted; from a multi-value set only that value is removed.
func (c *Client) Delete(ctx context.Context, _ string, record provider.Record) error {
	zoneID, err := c.zoneFor(ctx, record.Name)
	if err != nil {
		return err
	}
	existing, err := c.find(ctx, zoneID, record.Name, record.Type)
	if err != nil {
		return wrap("read", record.Name, record.Type, err)
	}
	vals := values(existing)
	var remaining []string
	for _, v := range vals {
		if v != record.Value {
			remaining = append(remaining, v)
		}
	}
	switch {
	case len(remaining) == len(vals):
		return provider.ErrNotFound
	case len(remaining) == 0:
		// Route53 deletes a set only if the request matches it exactly, so
		// a set changed since it was read is left alone.
		err = c.change(ctx, zoneID, types.Change{Action: types.ChangeActionDelete, ResourceRecordSet: existing})
	default:
		// Delete the set as read and create it with the remaining values in
		// one batch: if the set changed in the meantime, the DELETE fails
		// and the whole batch is rejected, so nothing newer is overwritten.
		err = c.change(ctx, zoneID,
			types.Change{Action: types.ChangeActionDelete, ResourceRecordSet: existing},
			types.Change{
				Action:            types.ChangeActionCreate,
				ResourceRecordSet: recordSet(record.Name, record.Type, aws.ToInt64(existing.TTL), remaining...),
			})
	}
	if err != nil {
		return wrap("delete", record.Name, record.Type, err)
	}
	return nil
}

// wrap adds operation and hostname to API errors; ErrNotFound stays as is.
func wrap(op, name, recordType string, err error) error {
	if errors.Is(err, provider.ErrNotFound) {
		return err
	}
	return classify(fmt.Errorf("route53 %s %s record of %s: %w", op, recordType, name, err))
}

// classify marks AWS errors whose code tells the reason of the failure.
func classify(err error) error {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return err
	}
	switch apiErr.ErrorCode() {
	case "AccessDenied", "AccessDeniedException", "InvalidClientTokenId", "SignatureDoesNotMatch",
		"UnrecognizedClientException", "ExpiredToken", "ExpiredTokenException":
		return provider.Failure(failure.CredentialsRejected, err)
	case "Throttling", "ThrottlingException", "PriorRequestNotComplete":
		return provider.Failure(failure.RateLimited, err)
	case "NoSuchHostedZone":
		return provider.Failure(failure.ZoneNotFound, err)
	}
	return err
}
