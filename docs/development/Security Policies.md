# Security policies

This document states how the project handles secrets, vulnerable dependencies and static analysis
findings. It complements the [Security Policy](../../.github/SECURITY.md) (how to report a
vulnerability and what we support) and the [Security Assurance Case](Assurance.md) (why SitRep meets
its security requirements). The numbers in the tables are targets for a project maintained by
volunteers, not guarantees.

## 1. Secrets and credentials

### What counts as a secret

- **Runtime:** the OIDC client secret, the cookie key and the database credentials of a deployment.
  They are set by the operator and never ship with the software.
- **CI and release:** the GitHub Actions secrets `CHANGELOG_APP_SECRET` (private key of the
  changelog GitHub App), `PACKAGE_REPO_DISPATCH_TOKEN` (triggers the package repository) and
  `SITREP_CH_DEPLOY_HOOK` (deploys the website; the URL is the secret), and the Dependabot secret
  `GH_PACKAGES_TOKEN` (read access to the private package registry).

### How secrets are stored and used

- Secrets are never committed. Local configuration (`config.yaml`, `config.dev.yaml`, `key.pem`,
  `cert.pem`) is ignored by git, and GitHub secret scanning with push protection is enabled.
- Database dumps, backups and exports of real data are never committed either. Keep them outside
  the repository. `backup-*.sql` and `backup.*.sql` are ignored as a safety net.
- CI secrets live in the GitHub Actions secrets of the repository, not in workflow files. Workflows
  use the least privileges they need (see the `permissions` blocks) and the default token is
  read-only.
- Releases are signed keyless with Sigstore and the workflow's OIDC identity. There is no
  long-lived signing key to protect or rotate. Release tags are signed with the maintainer's own
  key, which is registered on their GitHub account.
- Access to the repository, the organisation and the secrets is limited to the people listed in
  [GOVERNANCE.md](../../GOVERNANCE.md). Access is granted and removed as described there.

### Rotation

| Event | What we do |
| --- | --- |
| A secret is, or may have been, exposed | Revoke or rotate it immediately, before anything else. Then look for misuse. |
| A person with access to a secret leaves the project | Rotate the secrets that person could read, and remove their access. |
| A long-lived token or key | Rotate it at least once a year. |

If the exposed data is personal data and not a credential, rotating does not help. Remove the data
from the repository and its history, ask GitHub Support to purge cached views and pull request
references, and inform the owner of the data. GitHub's guide
[Removing sensitive data from a repository](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository)
describes the steps.

## 2. Dependencies (software composition analysis)

Dependencies are monitored with Dependabot (Go, npm, Docker and GitHub Actions). Every pull request
runs the `dependency-review` check, which is **required** for merging into `develop`. It blocks a
pull request that introduces a dependency with a known vulnerability. CodeQL and `golangci-lint`
(see section 3) cover the project's own code.

### Remediation thresholds

| Finding | Target |
| --- | --- |
| Critical or high vulnerability that affects SitRep | Fix or mitigate within 7 days of becoming aware of it |
| Moderate vulnerability that affects SitRep | Fix within 30 days |
| Low vulnerability | Fix with the next regular dependency update |
| Dependency with a licence that is not compatible with the AGPL-3.0-or-later | Replace or remove it before the next release |
| Dependency that is found to be malicious | Remove it immediately and follow section 1 if a secret may have been exposed |

A vulnerability that does not affect SitRep, for example because the vulnerable code is never
executed, may be dismissed in the Dependabot alert or suppressed in the dependency review. Give the
reason in the dismissal comment, so the decision can be checked.

### Before a release

A release is not cut while a critical or high Dependabot or code scanning alert is open. An alert
that is fixed, or dismissed with a reason because it does not affect SitRep, is not open.
`scripts/release.sh` enforces this for stable releases: it reads the open alerts with the `gh` CLI
and stops if there is one. It also stops if it cannot read the alerts, for example because `gh` is
not logged in. Use `--skip-security-check` only after you have checked the alerts by hand and have a
reason to release anyway. Release candidates and Helm chart releases are not checked. See
[Releasing](Releasing.md).

## 3. Static analysis (SAST)

- **CodeQL** (Go and JavaScript/TypeScript, plus the GitHub Actions workflows) runs on every pull
  request. The ruleset of `develop` blocks merging on CodeQL alerts of medium severity or higher.
- **golangci-lint** runs on every pull request and includes `gosec`, `staticcheck` and `depguard`.
  A finding fails the check and blocks the merge.

| Finding | Target |
| --- | --- |
| Critical or high alert on `develop` | Fix within 7 days |
| Medium alert on `develop` | Fix within 30 days |
| Low alert or warning | Triage in the regular maintenance, fix or dismiss |

A false positive or an accepted risk is dismissed in the code scanning alert (or suppressed with a
comment in the code) together with the reason. Do not disable a check to make a pull request pass.
