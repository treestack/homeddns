# Provider setup

## netcup

Your domain's DNS zone must be managed in the netcup CCP.

1. In the [CCP](https://www.customercontrolpanel.de/), open Stammdaten → API.
2. Create an API key and an API password. The customer number is shown at
   the top of the CCP.
3. Set `DNS_PROVIDER=netcup_ccp` (the default) and:

| Setting | Description |
|---|---|
| `NETCUP_CUSTOMER_NUMBER` | customer number |
| `NETCUP_API_KEY` | API key |
| `NETCUP_API_PASSWORD` | API password |

To keep them out of the environment, give each in a file with
`NETCUP_CUSTOMER_NUMBER_FILE`, `NETCUP_API_KEY_FILE` and
`NETCUP_API_PASSWORD_FILE` (see [Secrets](secrets.md)).

netcup sets TTLs per zone, so `DNS_TTL` has no effect with this provider.

## AWS Route53

Your domain needs a public hosted zone in Route53.

1. In IAM, create a user (e.g. `homeddns`) without console access.
2. Attach an inline policy that allows changing only your zone (replace
   the zone ID, shown in the Route53 console):

    ```json
    {
      "Version": "2012-10-17",
      "Statement": [
        {
          "Effect": "Allow",
          "Action": ["route53:ListResourceRecordSets", "route53:ChangeResourceRecordSets"],
          "Resource": "arn:aws:route53:::hostedzone/Z0123456789ABC"
        }
      ]
    }
    ```

3. Under Security credentials, create an access key.
4. Set `DNS_PROVIDER=aws_route53` (or `route53`) and:

| Setting | Description |
|---|---|
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | the access key; set both or neither, one alone stops the server |
| `ROUTE53_ZONE_ID` | the hosted zone ID (`/hostedzone/` prefix allowed); recommended |
| `AWS_SESSION_TOKEN` | only for temporary credentials |
| `AWS_REGION` | not needed: Route53 is global, default `us-east-1` |

Without `ROUTE53_ZONE_ID`, HomeDDNS finds the zone itself: the public hosted
zone with the longest matching name, so a delegated `dyn.example.com` zone
wins over `example.com`. If several public hosted zones carry that name —
an old one next to the current one, for example — HomeDDNS does not guess:
the update fails and the log names the zone IDs it found. Set
`ROUTE53_ZONE_ID` to the zone your registrar delegates to. This needs one
more permission:

```json
{ "Effect": "Allow", "Action": "route53:ListHostedZones", "Resource": "*" }
```

The condition key `route53:ChangeResourceRecordSetsNormalizedRecordNames`
can restrict the policy to certain names. Without static keys, credentials
come from the standard AWS chain (`~/.aws`, IRSA/web identity, instance or
container roles); on EKS, use IRSA and no keys are needed. Setting only one
of the two keys is refused at startup: HomeDDNS would otherwise sign with
whatever the chain offers instead of the key you meant to use.

Records get `DNS_TTL`. An update replaces a multi-value record set with the
single new address. Private zones are ignored; alias and routing-policy
records are never changed.

## Cloudflare

Your domain needs to be a zone in your Cloudflare account.

1. Under My Profile → API Tokens, create a token from the template **Edit
   zone DNS**, limited to your zone (permission Zone → DNS → Edit).
2. Copy the zone ID from the zone's Overview page (recommended), or add the
   permission Zone → Zone → Read so HomeDDNS can find the zone by name.
3. Set `DNS_PROVIDER=cloudflare` and:

| Setting | Description |
|---|---|
| `CLOUDFLARE_API_TOKEN` | the API token |
| `CLOUDFLARE_ZONE_ID` | the zone ID; recommended |

Without `CLOUDFLARE_ZONE_ID`, the zone of a hostname is the active zone named
like the hostname or its longest parent domain.

Records get `DNS_TTL`, which Cloudflare accepts from 60 to 86400 seconds
(30 on Enterprise). An update replaces all records of the name and type with
one record. A record that is proxied (orange cloud) stays proxied with an
automatic TTL, and its comment and tags are kept; new records are created as
DNS only. HomeDDNS has not been tested against the real Cloudflare API by its
maintainers yet; reports are welcome.

## Notes on all providers

All credentials of every provider (netcup's three values, the AWS keys and
session token, the Cloudflare token) can also be read from files, see
[Secrets](secrets.md).

`DNS_PROVIDER` selects the provider. `homeddns --list-providers` lists the
ones in your build. A record that already has the requested value is not
written again (answer `nochg`).

netcup logs in once and reuses the API session, replacing it after 10 minutes
of inactivity and retrying a rejected call once. A call rejected because of
netcup's rate limit is not retried; the update answers `911`, the log
mentions the rate limit and the status page shows `rate_limited`. netcup records are addressed relative to the zone
(`@` for the apex).
