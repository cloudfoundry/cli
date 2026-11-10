# Service-account commands (RFC lab)

This branch implements the org-owned service-account RFC against the lab's CAPI
extensions. These APIs are not released upstream. Unsupported foundations return
a CAPI error; an existing API version is not treated as proof of feature support.

## Allocate the org namespace (platform admin)

```sh
cf create-org acme --service-account-prefix acme-payments
# Or allocate once on an existing org:
cf set-org-service-account-prefix acme acme-payments
cf org acme
```

Prefixes are immutable, foundation-unique lowercase RFC 1123 labels, 3–63
characters. Setting the same prefix again is idempotent. Prefixes cannot be
renamed, cleared or reassigned; org deletion does not release them. An org without
a prefix can deploy apps normally but cannot create or newly use service accounts.
The API enforces allocation permissions and uniqueness atomically.

## Create and discover accounts

```sh
cf target -o acme -s development
cf create-service-account payments-worker --description "Background workers"
cf service-accounts
cf service-accounts --org
cf service-account payments-worker
```

Creation requires a targeted org and space and Space Developer/platform-admin
permission. The account belongs to the org; the targeted space receives its
initial entitlement. Account names are immutable org-local labels with the same
syntax as prefixes. CAPI supplies the identity, for example:

- Client ID/token subject: `cf:service-account:acme-payments:payments-worker`
- Certificate DNS SAN: `payments-worker.acme-payments.svc.identity`
- Route source: `cf:svc:acme-payments:payments-worker`

Creation does not grant roles or bind an app. UAA provisioning happens on first
authorized assignment. Existing legacy accounts retain their original identities.

The default list contains accounts entitled to the targeted space. `--org` lists
all visible accounts in the targeted org without requiring a space target; Org
Managers can see accounts with no entitlements. Show/lifecycle name lookup is
org-scoped. Detail shows entitled space names and GUIDs, retaining GUIDs for spaces
whose names the caller cannot list. All list pages, warnings and errors are retained.

## Entitle spaces and assign apps

```sh
cf entitle-service-account payments-worker production
cf target -s production
cf bind-service-account payments-api payments-worker
cf restart payments-api
cf unbind-service-account payments-api
cf restart payments-api
cf unentitle-service-account payments-worker production
```

Entitlement commands resolve both names within the targeted org; no space target
is needed. An Org Manager/admin can entitle a space; a Developer can do so when
they are a Developer of both an already-entitled space and the destination.
Unentitling requires an Org Manager/admin or Developer of that space; Developers
cannot revoke the last entitlement. CAPI rejects revocation while desired/active
app, task or captured service-binding references remain.

Binding requires app-write permission in the targeted entitled space. Bind/unbind
wait for asynchronous jobs but do not restart automatically. Restart applies the
desired identity; existing certificates/tokens are not revoked. Access granted to
the account is shared by every app using it in every entitled space. Entitlements,
Cloud Controller roles, route policies and external grants are independent.

Assign the account before binding brokered services. Existing service bindings
retain their captured identity; remove/recreate those bindings before reassignment.

## Lifecycle, deletion and reuse

```sh
cf disable-service-account payments-worker
cf enable-service-account payments-worker
cf delete-service-account payments-worker [-f]
cf create-service-account payments-worker --reuse-name
```

Disable/enable/delete require Org Manager/admin or Developer of an entitled space.
Disable stops new token issuance after reconciliation, not existing tokens,
certificates or exchanged cloud sessions. Delete requires an unused account,
waits for the CAPI job and retains the org-local name reservation. `-f` skips only
the confirmation prompt.

Explicit `--reuse-name` requires Org Manager/admin. It creates a fresh UUID and
initial entitlement without restoring roles, app bindings or other entitlements.
External grants and still-valid old certificates can apply to the reused identity;
the CLI explains this and displays CAPI warnings. Live collisions, quotas and
creation checks remain enforced. Space deletion retains the account; org deletion
cleans it up retryably.

## Roles, route policies and quotas

```sh
cf set-space-role cf:service-account:acme-payments:payments-worker acme production SpaceAuditor --client
cf add-route-policy apps.identity --hostname invoices --source-service-account payments-worker
cf remove-route-policy apps.identity --hostname invoices --source-service-account payments-worker -f
cf create-org-quota workers --service-accounts 20
cf update-org-quota workers --service-accounts -1
cf org-quota workers
```

The route flag resolves the account in the targeted org and writes its canonical
qualified source. It is mutually exclusive with other source flags. Raw qualified
sources are also accepted. Existing domain scope restrictions still apply; a
legacy unqualified account cannot produce a qualified route source.

`--service-accounts` accepts zero, a positive limit or `-1` for unlimited. Omitting
it leaves the platform default on create and preserves the limit on update. The
quota counts live accounts, including disabled ones, not bindings or tombstones.
The separate optional platform-wide seven-day creation budget remains server-owned;
its failures and warnings are surfaced normally.

## Development

From the workspace root, use the source CLI (the installed stock CLI lacks these
extensions):

```sh
devbox run -- env -C "$PWD/cli" go run ./main.go help entitle-service-account
devbox run -- env -C "$PWD/cli" go run github.com/onsi/ginkgo/v2/ginkgo --silence-skips --focus='Service Account|service-accounts Command|create-service-account' ./api/cloudcontroller/ccv3 ./actor/v7action ./command/v7
devbox run -- env -C "$PWD/cli" go test ./resources ./api/cloudcontroller/ccv3 ./actor/v7action ./command/v7 ./command/common
```

Use separate committed RED/GREEN cycles. Generate changed interface fakes with
the repository-pinned Counterfeiter; do not hand-edit generated output.
