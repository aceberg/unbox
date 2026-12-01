
# Change Log
All notable changes to this project will be documented in this file.

## [v1.1.3] - 2026-12-02
### Added
- Validate `ML-KEM-768` polynomial encoding
- Transport type `http`

## [v1.1.2] - 2026-11-15
### Added
- Simple TCP ping (for `vless`, `vmess`, `trojan`)
- Number of workers for unreachable checks
- Upd to `go 1.27.4`

## [v1.1.1] - 2026-11-14
### Added
- Validate VLESS encryption

## [v1.1.0] - 2026-11-14
### Added
- Parse `sing-box-lx` compatible URLs: `xhttp`, VLESS `encryption` (use `-lx` key)

## [v1.0.9] - 2026-11-08
### Added
- `VMess` support

## [v1.0.8] - 2026-09-23
### Added
- Small fixes

## [v1.0.7] - 2026-09-22
### Added
- Parse: add prefix before tag
- Conf: check TLS certificate of a host through proxy
- Faster Docker build
- Keep: refactor

## [v1.0.6] - 2026-09-10
### Added
- Validate `UUID` for `vless` and `tuic`
- Validate WebSocket transport `path`
- Validate Shadowsocks methods
- Better `tag` sanitize

## [v1.0.5] - 2026-09-09
### Added
- Validate `port`
- Validate `public_key` for `TLS.Realiry`
- Parallel scans when checking for unreachable nodes

## [v1.0.4] - 2026-08-05
### Added
- Client timeout to prevent hanging on unreachable checks
- Validate `short_id` for `TLS.Realiry`

## [v1.0.3] - 2026-07-20
### Added
- Shadowsocks fixes
- CLI flags `-n`,`-st` (see README.md)
- Sanitize Tags

## [v1.0.2] - 2026-07-16
### Added
- Experimental support of `AnyTLS`, `Shadowsocks`, `TUIC`
- Timeout for proxy delay (latency) check
- Small fixes

## [v1.0.1] - 2026-07-15
### Added
- Commands
- Examples
- Small fixes

## [v0.3.2] - 2026-07-02
### Added
- Bug fix and refactor

## [v0.3.1] - 2026-07-01
### Added
- Convert sing-box config outbounds to URLs
- Get all proxy tags from `selector` first, scan only if empty
- Moved some packages to pkg

## [v0.2.5] - 2026-06-24
### Added
- Refactor
- Clash API secret

## [v0.2.4] - 2026-06-23
### Added
- Remove duplicate outbounds from sing-box config
- Transport package
- Auto switch to faster proxy
- Support for switching main server elsewhere

## [v0.2.3] - 2026-06-16
### Fixed
- Fixed errors

## [v0.2.2] - 2026-06-13
### Added
- Flags for delays between proxy checks
- Better logs
- Small fixes for VLESS

## [v0.2.1] - 2026-06-07
### Added
- Option to remove offline servers from `sing-box` config
- Keep connection alive and switch to another server immediately if not

## [v0.1.5] - 2026-06-02
### Added
- Bug fixes for Trojan

## [v0.1.4] - 2026-05-21
### Added
- Trojan (ws) support

## [v0.1.3] - 2026-05-10
### Added
- Hysteria2 support
- Bug fixes

## [v0.1.2] - 2026-04-28
### Changed
- Package structure

## [v0.1.1] - 2026-04-27
### Added
- Validate and Indent `json` output
- Comments and small fixes

## [v0.1.0] - 2026-04-26
### Added
- Config template
- Output file
