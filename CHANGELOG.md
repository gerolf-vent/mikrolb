# Changelog

All notable changes to this project will be documented in this file.

## [v0.1.3] - 2026-12-15

### Security-Fixes

- Reject rule did not cover SNAT IPs, so the router's own services were reachable on SNAT-only IPs ([GHSA-rcrj-q3p4-r379](https://github.com/gerolf-vent/mikrolb/security/advisories/GHSA-rcrj-q3p4-r379), CVSS 5.3 Medium).

### Fixed

- RouterOS backend now ignores the read-only IPv6 address lifetimes (`preferred`, `valid`) introduced in RouterOS 7.24

### Changed

- Container image is now built with ko on a distroless base image (`cgr.dev/chainguard/static`) instead of Alpine
- Updated Go to 1.27.5 and Go dependencies (Kubernetes libraries v0.37.4, controller-runtime v0.25.3)

## [v0.1.2] - 2026-08-17

### Security-Fixes

- Forward chain accepted all traffic, as the mangle rule marked every forwarded connection as a load balancer connection ([GHSA-vf4f-5fwv-vchh](https://github.com/gerolf-vent/mikrolb/security/advisories/GHSA-vf4f-5fwv-vchh), CVSS 7.2 High).

## [v0.1.1] - 2026-04-12

### Added

- Gratuitous ARP advertisements support in the RouterOS backend
- Policies fetcher to the RouterOS API client
- Policies check in the backend for gratuitous advertisements

### Fixed

- Mangle rule in RouterOS backend
- Missing image tag in Kustomization
- Missing labels in Kustomization
- Go lint warning for slice length check

### Improved

- Documentation (getting started and installation guides, README)

## [v0.1.0] - 2026-04-07

Initial release of MikroLB, a Kubernetes controller that turns a MikroTik RouterOS v7 device into a `LoadBalancer` provider for your cluster.

### Added

#### Core controller
- `mikrolb-controller` command as the controller entrypoint
- Service reconciler that allocates external IPs and programs RouterOS load balancing rules
- `IPPool` and `IPAllocation` reconcilers
- Validating webhook for `IPPool` resources
- API v1alpha1 with `IPPool` and `IPAllocation` types
- Configuration type for controller settings

#### RouterOS integration
- Backend interface and shared service type
- RouterOS v7 backend implementation
- HTTPS REST API client and mock server for RouterOS
- IP range (set) implementations for pool address tracking

#### Utilities
- Helper for generating unique hashes from strings
- Helper for metric number formatting

#### Packaging and deployment
- Container image build
- Kustomization for deploying the controller
- Makefile target for manifest generation
- Improved container image build in the Makefile

#### Documentation
- Documentation site source
- Guide pages
- Configuration and annotation reference
- API reference
- Project README

#### CI/CD
- GitHub workflow for building and publishing the container image
- GitHub workflow for deploying the documentation site

### Fixed
- `setup-envtest` target in the Makefile
