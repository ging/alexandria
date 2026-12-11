# Alexandria

## Code Documentation & Comment Guidelines

All code comments must strictly follow these rules across all modules:

### 0. License Header (GPL-3.0-or-later)
- Every Go file under `cmd/` and `internal/` must start with this exact license block, followed by a blank line and the two-line file header below.
- If the file has a build constraint (`//go:build ...`), keep that line first, then a blank line, then the license block.
- The project is licensed under the GNU GPL v3 or later (see `LICENSE`); never add files under other license headers.
  ```go
  /*
   * Copyright (C) 2026 - Universidad Politécnica de Madrid - UPM
   *
   * This program is free software: you can redistribute it and/or modify
   * it under the terms of the GNU General Public License as published by
   * the Free Software Foundation, either version 3 of the License, or
   * (at your option) any later version.
   *
   * This program is distributed in the hope that it will be useful,
   * but WITHOUT ANY WARRANTY; without even the implied warranty of
   * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
   * GNU General Public License for more details.
   *
   * You should have received a copy of the GNU General Public License
   * along with this program. If not, see <https://www.gnu.org/licenses/>.
   */

  // <Line 1: Summary of file purpose and responsibility>
  // <Line 2: Context, architectural role, or primary interactions>
  package ...
  ```

### 1. File Header Comments
- After the license block, every file must have exactly **two lines of comments** explaining what the file does.
- Format:
  ```go
  // <Line 1: Summary of file purpose and responsibility>
  // <Line 2: Context, architectural role, or primary interactions>
  package ...
  ```

### 2. General Comments
- Comments must be **concise**, strictly **one line**, and written in **English**.
- Focus on *what* and *why*, never describing what the code trivially expresses.
- Avoid multi-line explanatory paragraphs or line-by-line tutorials.
- Every method, function or type must have one line explaining

### 3. In-Function Comments
- Comment inside a function body **only if there is something remarkable, non-obvious, or critical**.
- When present, must be strictly **one line and concise**.
- Omit comments for straightforward error checks, assignments, returns, or standard library calls.

---

## Architectural Structure

Alexandria follows **Hexagonal Architecture (Ports and Adapters)**:
- **Driving Adapters (`rest/`)**: HTTP routers and DTO projections.
- **Application Services / Domain (`wallet/`, `auth-proxy/`)**: Pure business rules and orchestration.
- **Secondary Ports (`ports.go`)**: Domain interfaces declaring required outbound capabilities (`wallet.Wallet`).
- **Driven Adapters (`fafnir/`, `identityhub/`, `postgres/`)**: Remote HTTP clients, databases, and infrastructure bindings.

## Testing & Build

- Execute unit tests:
  ```bash
  task test
  ```
- Execute integration tests against live backends (Fafnir / IdentityHub):
  ```bash
  task test:integration
  task test:integration:fafnir
  task test:integration:identityhub
  ```
- Execute full suite:
  ```bash
  task test:all
  ```
- Use `//go:build integration` for live test suites, and skip gracefully via `t.Skip` if the target container is not reachable.
- When running `go test` manually with tags, always provide `-tags="integration,jwx_es256k"`.

---

## Testing

* Tests must be concise, not long multi-purpose tests, but granular tests
* Please at the beginning of the test, put the fixutures, stubs, and helper functions with one-line comments explaining them. 