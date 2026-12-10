---
page_title: "spicedb_relationship_set Resource"
description: |-
  Authoritatively manages the full set of subjects for a single
  (resource, relation) pair in SpiceDB.
---

# spicedb_relationship_set (Resource)

Authoritatively manages the **complete** set of subjects for a single
`(resource, relation)` pair in SpiceDB:

- Subjects added directly in SpiceDB (outside Terraform) are **deleted** on
  the next apply.
- Subjects missing from SpiceDB are **re-added**.
- Reconciliation happens in a single atomic `WriteRelationships` call
  (`TOUCH` for desired subjects, `DELETE` for extras), so access is never
  dropped and recreated mid-apply.
- Reads use full consistency, so drift detection never acts on a stale view.

## Example Usage

```terraform
resource "spicedb_relationship_set" "admins" {
  resource_type = "organization"
  resource_id   = "acme"
  relation      = "admin"
  subjects      = ["user:jose", "user:juan"]
}
```

## Schema

### Required

- `resource_type` (String) SpiceDB resource type (e.g. `organization`).
  Changing it replaces the resource.
- `resource_id` (String) SpiceDB resource ID (e.g. `acme`). Changing it
  replaces the resource.
- `relation` (String) Relation on the resource (e.g. `admin`). Changing it
  replaces the resource.
- `subjects` (Set of String) Complete set of subjects as `type:id` strings
  (e.g. `user:jose`). This is the authoritative list: anything else on this
  relation is removed.

### Read-Only

- `id` (String) Synthetic ID: `resource_type/resource_id/relation`.

## Import

```shell
terraform import spicedb_relationship_set.admins organization/acme/admin
```
