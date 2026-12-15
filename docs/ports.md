# Ports

Do not reuse one port for different roles.

| Role | Port | Where it is set |
|---|---:|---|
| Release / portable default | **8460** | `internal/shared/contract/contract.go` (`PortBookbooru`) |
| Demo | **8461** | your local demo config (outside the repo) |
| Tests | **8471** | your local test config (outside the repo) |

## Rules

- **8460 is the release/portable default.** Never run the demo or tests on it.
- **8461 is demo only.** Do not point test runs at it.
- **8471 is test only.** Test servers use this port and test data.
- Before restarting anything, check the port and role. Do not kill the demo to free a test port.
- The demo config lives outside the repo; keep it on 8461.
- The test config lives outside the repo; keep it on 8471.

## Why this went wrong once

The demo was moved onto 8460 while tests were being run, and the release default was briefly
changed to 8461. That broke the "demo off release port" rule. The mapping above is the fix.
