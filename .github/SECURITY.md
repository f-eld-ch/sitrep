# Security Policy

## Supported Versions

We follow [calendar versioning](https://calver.org/) for our releases. Only the latest minor version is supported with security updates. We do not support any version that is older than the latest minor version.

| Version | Supported          |
| ------- | ------------------ |
| Latest  | :white_check_mark: |
| Older   | :x:                |

## Reporting a Vulnerability

If you discover a security vulnerability, please report it to us using the private security vulnerability reporting feature of GitHub. You can find this feature under the "Security" tab of this repository or under this URL:
[https://github.com/f-eld-ch/sitrep/security](https://github.com/f-eld-ch/sitrep/security)

Please do not open a public issue or pull request for a vulnerability.

## Support

SitRep is maintained by volunteers, and we give no service level guarantee.

- **Scope:** only the latest minor release of the application and the latest Helm chart receive
  bug fixes and security updates. We do not backport fixes to older releases.
- **Duration:** a release is supported until the next minor release is published. From then on it
  receives no further bug fixes and no security updates. Upgrade to the latest release to get fixes.
- **Questions and help:** ask in the
  [discussions](https://github.com/f-eld-ch/sitrep/discussions), and report bugs as
  [issues](https://github.com/f-eld-ch/sitrep/issues). Report vulnerabilities as described above,
  never in a public issue.

## Our Response Process

We follow a coordinated vulnerability disclosure process:

| Step                    | Target                                                                          |
| ----------------------- | ------------------------------------------------------------------------------- |
| Acknowledge the report  | Within 5 working days                                                           |
| Initial assessment      | Within 14 days: we confirm whether we can reproduce the problem and its severity |
| Fix                     | As soon as possible, in a new release of the latest version                      |
| Public disclosure       | After the fix is released, coordinated with the reporter                         |

These are targets, not guarantees. SitRep is maintained by volunteers, so a fix can take longer for
a complex problem. We keep the reporter informed about the progress.

## Publishing Vulnerability Information

Once a fix is released, we publish a
[GitHub security advisory](https://github.com/f-eld-ch/sitrep/security/advisories) that names the
affected and the fixed versions and describes how to mitigate the problem. We request a CVE for
vulnerabilities that warrant one, and we credit the reporter unless they prefer to stay anonymous.
