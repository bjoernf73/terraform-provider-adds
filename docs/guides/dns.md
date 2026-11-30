---
page_title: "DNS management"
subcategory: "Guides"
description: |-
  Manage Active Directory DNS records with the HashiCorp DNS provider.
---

# DNS management

This provider does not manage DNS records. Use the maintained
[HashiCorp DNS provider](https://registry.terraform.io/providers/hashicorp/dns/latest/docs)
alongside `adds` for DNS records instead of duplicating its functionality. The DNS
provider uses RFC 2136 dynamic updates; ensure the DNS server and zone accept the
chosen authentication method and that the account is authorized to update the zone.

For an Active Directory-integrated zone using secure dynamic updates, configure GSS-TSIG:

```hcl
terraform {
  required_providers {
    dns = {
      source = "hashicorp/dns"
    }
  }
}

provider "dns" {
  update {
    server = "dc1.contoso.local"

    gssapi {
      realm    = "CONTOSO.LOCAL"
      username = "svc-terraform"
      keytab   = "/run/secrets/kerberos/svc-terraform.keytab"
    }
  }
}

resource "dns_a_record_set" "app" {
  zone      = "contoso.local."
  name      = "app"
  addresses = ["192.0.2.10"]
  ttl       = 300
}
```

The zone must be an FQDN with a trailing dot. The resource manages the A record set
for that name; include all desired addresses. Use the DNS server's hostname, not an IP
address, so its Kerberos service principal can match. The runner must be able to reach
the DNS server and KDC and resolve their names. Configure Kerberos and time
synchronization for the realm; grant the account only the DNS update permissions needed.
See the DNS provider's documentation for supported record types, authentication methods,
and record-set behavior. Its `gssapi.keytab` option is not supported on Windows; it
also supports password authentication and, when `username` is omitted, the current user
session.

For Kubernetes runners, mount the keytab as a protected secret and do not commit it to
the repository. The DNS provider reads the keytab directly. The `adds` provider does not
currently accept a keytab directly, but can use a Kerberos credential cache obtained from
one; see [Connecting over WinRM and SSH](connections.md#kerberos-from-a-keytab).