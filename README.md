# terraform-provider-spicedb

Minimal Terraform provider for SpiceDB. It exposes a single resource,
`spicedb_relationship_set`, which authoritatively manages the **complete** set of
subjects for one `(resource, relation)` pair:

- Subjects added directly in SpiceDB (outside Terraform) are **deleted** on the next apply.
- Subjects missing from SpiceDB are **re-added**.
- Reconciliation happens in a single atomic `WriteRelationships` call
  (`TOUCH` for desired subjects, `DELETE` for extras), so access is never
  dropped-and-recreated mid-apply.
- Reads use full consistency, so drift detection never acts on a stale view.

## Usage

```hcl
terraform {
  required_providers {
    spicedb = {
      source = "registry.terraform.io/onesignal/spicedb"
    }
  }
}

provider "spicedb" {
  endpoint = "localhost:50051"          # or SPICEDB_ENDPOINT
  token    = "secret-grpc-preshared-key" # or SPICEDB_TOKEN
  insecure = true                        # plaintext gRPC; or SPICEDB_INSECURE=true
}

resource "spicedb_relationship_set" "engineers" {
  resource_type = "organization"
  resource_id   = "acme"
  relation      = "admin"
  subjects      = ["user:jose", "user:juan"]
}
```

Changing `resource_type`, `resource_id`, or `relation` replaces the resource.
`subjects` entries are plain `type:id` strings.

### Import

```bash
terraform import spicedb_relationship_set.engineers system/global/superuser_engineering
```

## Development

Start the local SpiceDB (schema in `schema/root.zed` is loaded on boot):

```bash
docker compose up -d --wait
```

Build the provider and point Terraform at it with a dev override:

```bash
go build -o bin/terraform-provider-spicedb .

cat > dev.tfrc <<EOF
provider_installation {
  dev_overrides {
    "registry.terraform.io/onesignal/spicedb" = "$PWD/bin"
  }
  direct {}
}
EOF

export TF_CLI_CONFIG_FILE=$PWD/dev.tfrc
terraform apply   # no terraform init needed with dev_overrides
```

## Releasing

Releases are published to the [Terraform Registry](https://registry.terraform.io)
under `OneSignal/spicedb`. Pushing a `v*` tag triggers the release workflow,
which builds all platforms with goreleaser, signs the checksums with the
org's provider GPG key (`GPG_PRIVATE_KEY` / `PASSPHRASE` repo secrets, same
key as terraform-provider-bitwarden), and creates a GitHub release that the
registry ingests automatically.

```bash
git tag v0.1.0
git push origin v0.1.0
```
