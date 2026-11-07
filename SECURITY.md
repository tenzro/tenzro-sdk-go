# Security policy

## Reporting a vulnerability

Please report security issues privately. Do not open a public issue, pull
request or discussion for an unpatched vulnerability.

- Email **eng@tenzro.com**, or
- use GitHub private vulnerability reporting ("Report a vulnerability" under
  the Security tab) on this repository.

Include what you found, how to reproduce it, the version or commit, and the
impact you expect. We acknowledge each report, keep you informed while we work
on the fix, and agree the disclosure with you. Please do not test against other
people's accounts or nodes, and do not disclose the issue publicly until a fix
is available.

## Scope

This Go client (`github.com/tenzro/tenzro-sdk-go`). It contains no signing
code and never holds a private key; vulnerabilities in the node, other SDKs or
tenzro.com belong to their own repositories under the `tenzro` organization.
