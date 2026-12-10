---
page_title: "SpiceDB Provider"
description: |-
  Manage SpiceDB relationships from Terraform.
---

# SpiceDB Provider

Manages [SpiceDB](https://authzed.com/spicedb) relationships. The provider
exposes a single resource, `spicedb_relationship_set`, which authoritatively
manages the complete set of subjects for one `(resource, relation)` pair:
subjects added outside Terraform are removed on the next apply, and missing
subjects are restored, in a single atomic `WriteRelationships` call.

## Example Usage

```terraform
provider "spicedb" {
  endpoint = "spicedb.example.com:50051"
  token    = var.spicedb_token
}

resource "spicedb_relationship_set" "admins" {
  resource_type = "organization"
  resource_id   = "acme"
  relation      = "admin"
  subjects      = ["user:jose", "user:juan"]
}
```

## Schema

- `endpoint` (String, Optional) SpiceDB gRPC endpoint as `host:port`. Falls
  back to the `SPICEDB_ENDPOINT` environment variable, then
  `localhost:50051`.
- `token` (String, Optional, Sensitive) SpiceDB preshared key. Falls back to
  the `SPICEDB_TOKEN` environment variable.
- `insecure` (Boolean, Optional) Use plaintext gRPC instead of TLS. Falls
  back to the `SPICEDB_INSECURE` environment variable (`"true"`/`"false"`),
  then `false`.
