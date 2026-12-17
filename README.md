# Mail Services - Infrastructure

[![Build status](https://img.shields.io/github/actions/workflow/status/muhlba91/muehlbachler-mail-services-infrastructure/pipeline.yml?style=for-the-badge)](https://github.com/muhlba91/muehlbachler-mail-services-infrastructure/actions/workflows/pipeline.yml)
[![License](https://img.shields.io/github/license/muhlba91/muehlbachler-mail-services-infrastructure?style=for-the-badge)](LICENSE.md)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/muhlba91/muehlbachler-mail-services-infrastructure/badge?style=for-the-badge)](https://scorecard.dev/viewer/?uri=github.com/muhlba91/muehlbachler-mail-services-infrastructure)

This repository contains the infrastructure as code (IaC) for mail services using [Pulumi](http://pulumi.com).

---

## Requirements

- [mise](https://mise.jdx.dev), which provides Go, golangci-lint and Pulumi (see [Development](#development))

## Creating the Infrastructure

To create the services, a [Pulumi Stack](https://www.pulumi.com/docs/concepts/stack/) with the correct configuration needs to exists.

The stack can be deployed via:

```bash
pulumi up
```

## Destroying the Infrastructure

The entire infrastructure can be destroyed via:

```bash
pulumi destroy
```

## Secrets

[fnox](https://fnox.jdx.dev) loads the secrets from Vault (`fnox.toml`). CI logs in to Vault through GitHub OIDC (repository secrets `VAULT_ADDR`, `VAULT_PATH`, `VAULT_ROLE`) and assumes the AWS CI role by OIDC. Locally (`FNOX_PROFILE=dev`) the Vault token is the machine's own, Google credentials impersonate the CI service account, and the `aws` lease assumes the same AWS role from your IAM Identity Center login:

```bash
aws sso login --profile ci-assume   # once per session
fnox exec -- pulumi preview --stack prod
```

Local overrides go into `fnox.local.toml` (gitignored).

---

## Configuration

The following section describes the configuration which must be set in the Pulumi Stack.

***Attention:*** do use [Secrets Encryption](https://www.pulumi.com/docs/concepts/secrets/#:~:text=Pulumi%20never%20sends%20authentication%20secrets,“secrets”%20for%20extra%20protection.) provided by Pulumi for secret values!

### Network

```yaml
network:
  name: the network name to use (if it exists, `cidr` is ignored)
  cidr: the network CIDR
  subnetCidr: the subnet CIDR (must be within the network CIDR `cidr`)
```

### Server

```yaml
server:
  location: the Hetzner cloud server location (e.g. `nbg1`, `fsn1`)
  type: the Hetzner cloud server type/size
  ip: the internal IP address (must be within the subnet CIDR `network.subnetCidr`)
  publicSsh: connect to the server through its public ip address (`true`) or private ip address (`false`) (optional, default: `false`)
```

### Mail

```yaml
mail:
  main: the main domain of the mail server (mailname will be `mail.<DOMAIN_NAME>`)
    name: the domain
    zoneId: the zone identifier in Google Cloud to set the DNS entries
    project: the Google Cloud project where the zone is located (optional)
  additional: additional domains to use (optional)
    name: the domain
    zoneId: the zone identifier in Google Cloud to set the DNS entries
    project: the Google Cloud project where the zone is located (optional)
  dkimSignHeaders: the list of headers to sign with DKIM (see note below)
```

When using an outbound relay, the e-mail will be signed twice with DKIM.
Usually, this doesn't create any problems. However, to increase compatibility it's advised to skip signing `message-id` and `date`.
You can define the list of headers to signed in `dkimSignHeaders`.

Pulumi creates the TLS keys of the mail server, installs them, and publishes them as `TLSA` records (DANE) for SMTP.
Mailcow keeps them across certificate renewals, and they are not part of the backups.
Before replacing a key, publish its `TLSA` record next to the current one, and wait for the old records to expire.

### DNS

```yaml
dns:
  project: the Google Cloud project where the zone is located (will be overwritten by each `mail.XXX.project` if set)
  email: the e-mail address for ACME to use
```

### Database

A database is created with the corresponding user.

```yaml
database:
  databases: a map of databases to create and their owner
  users: a list of users to create
```

### SimpleLogin

```yaml
simplelogin:
  domain: the URL/domain for the SimpleLogin web interface
  mail: the email domain configuration
    domain: the domain to use for relaying emails
    mx: the expected MX record name
    zoneId: the Google Cloud zone identifier (optional)
    project: the Google Cloud project (optional)
  oidc: the OIDC configuration
    wellKnownUrl: the well-known URL to set
    clientId: the OIDC client id for the application
    clientSecret: the OIDC client secret for the application
```

### Bucket

```yaml
bucketId: the bucket identifier to store output assets in
backupBucketId: the backup bucket identifier
```

---

## Continuous Integration and Automations

- [GitHub Actions](https://docs.github.com/en/actions) are linting, and verifying the code.
- [Renovate Bot](https://github.com/renovatebot/renovate) is updating Go modules, and GitHub Actions.

## Development

Tool versions (Go, golangci-lint, Pulumi) are managed with [mise](https://mise.jdx.dev): run `mise trust` and `mise install` once, then use the usual commands (`make lint`, `make test`, `go test ./...`).
