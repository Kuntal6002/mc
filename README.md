# `mc` Engineering Blueprint

> **Version:** 0.1
> **Status:** Active Development
> **Language:** Go
> **Type:** Cross-platform CLI
> **Architecture:** Filesystem First

---

# 1. Vision

`mc` aims to become the operating system for Minecraft servers.

Instead of exposing implementation details such as Java installation, process management, Docker, plugins, backups and networking, the project provides a single consistent command line interface capable of managing the complete server lifecycle.

The project favors transparency over abstraction. Every server remains a normal directory on disk that can be inspected, modified or migrated using standard filesystem tools.

The CLI should simplify infrastructure without hiding it.

---

# 2. Engineering Principles

The following principles govern every architectural decision.

## Filesystem First

The filesystem is the canonical source of truth.

Server state should exist as ordinary files instead of opaque databases.

A user should always be able to understand a server using standard operating system tools.

---

## Standard Library First

The Go standard library is preferred whenever practical.

External dependencies should only be introduced when they provide substantial engineering value that cannot reasonably be implemented using the standard library.

---

## Cross Platform

Linux, macOS and Windows are all supported equally.

Implementation should avoid platform-specific shell commands whenever possible.

---

## Local First

No cloud service is required.

Cloud storage, remote management and synchronization remain optional features layered on top of the local system.

---

## Thin Commands

CLI commands should only:

* Parse arguments
* Validate input
* Call domain packages
* Display results

Business logic belongs inside internal packages.

---

## Single Responsibility

Each package owns one domain.

Examples:

```
internal/server
internal/process
internal/install
internal/backup
internal/plugin
internal/world
internal/java
```

Packages should not own multiple unrelated concerns.

---

## Human Readable

Configuration should remain inspectable.

Metadata should use YAML whenever practical.

Generated files should be understandable without proprietary tooling.

---

# 3. Current Architecture

```
                Cobra CLI

                     │

          cmd/<command>.go

                     │

        ┌────────────┴────────────┐

        │                         │

 internal/server           internal/install

        │                         │

 internal/process          internal/logs

        │

 Filesystem
```

Commands orchestrate.

Packages implement behavior.

Filesystem stores state.

---

# 4. Current Progress

The following milestones have been completed.

## CLI Foundation

* Go modules
* Cobra
* Root command
* Version command

---

## Server Management

* Create server
* Read manifests
* List servers
* Discover server metadata

---

## Installation

* Paper installation
* Server downloads

---

## Runtime

* Start
* Stop
* Status
* PID management
* Process lifecycle
* Log streaming
* Signal handling
* Basic supervision

---

## Backup

Currently in development.

Foundation exists.

Recursive backup engine is under implementation.

---

# 5. Filesystem Layout

```
servers/

    survival/

        manifest.yaml

        server.jar

        eula.txt

        server.properties

        logs/

        plugins/

        worlds/

backups/

config/

cache/
```

Servers remain independent.

Backups remain portable.

No hidden metadata.

---

# 6. Domain Packages

## server

Responsible for:

* locating servers
* reading manifests
* validation
* lifecycle orchestration

Never:

* downloads
* backups
* plugin management

---

## process

Responsible for:

* PID files
* process lookup
* cleanup

Never:

* server discovery
* manifests

---

## install

Responsible for:

* Paper
* Fabric
* Purpur
* Mojang downloads

Future:

* checksums
* mirrors
* version resolution

---

## logs

Responsible for:

* stdout
* stderr
* streaming

Future:

* structured events
* filtering

---

## backup

Responsible for:

* snapshots
* restore
* archive creation

Must remain unaware of Minecraft-specific metadata.

Input:

Directory.

Output:

Backup.

---

## java

Future package.

Responsibilities:

* runtime discovery
* installation
* version selection

---

## plugin

Future package.

Responsibilities:

* installation
* removal
* updates
* dependency resolution

---

## world

Future package.

Responsibilities:

* import
* export
* cloning
* templates

---

## remote

Future package.

Responsibilities:

* SSH
* SCP/SFTP
* remote execution

---

# 7. Package Dependency Rules

```
cmd

↓

server

↓

backup

↓

filesystem
```

Commands may depend on internal packages.

Internal packages should never depend on commands.

Domain packages should avoid depending on each other unless ownership clearly requires it.

---

# 8. Development Roadmap

## Phase 1

Foundation ✅

* CLI
* Server creation
* Installation
* Runtime

---

## Phase 2

Data Management

* Backup
* Restore
* Snapshot history

Concepts:

* WalkDir
* io.Copy
* archive/tar
* compress/gzip
* checksums

---

## Phase 3

Java Runtime

* detect Java
* install runtime
* runtime selection
* JVM profiles

---

## Phase 4

Plugins

* install
* remove
* update
* version compatibility

Research:

* Paper API
* Modrinth
* Hangar

---

## Phase 5

World Management

* import
* export
* templates
* cloning

---

## Phase 6

Networking

* RCON
* server status
* reverse proxy helpers
* optional tunneling

---

## Phase 7

Remote Management

```
mc remote add

mc start --remote home

mc backup --remote nas
```

Technology:

* SSH
* SCP
* SFTP

---

## Phase 8

Docker

Generate Docker Compose.

Manage containers.

Container-aware networking.

---

## Phase 9

Daemon

Background service.

Responsibilities:

* scheduling
* health monitoring
* automatic restart
* backup scheduling

---

## Phase 10

Terminal UI

Bubble Tea.

Interactive dashboard.

Live logs.

Plugin browser.

Backup manager.

---

## Phase 11

REST API

Optional.

Reuse existing domain packages.

No duplicated business logic.

CLI and API become separate frontends over the same internal architecture.

---

# 9. Control Flow

Example:

```
mc backup survival

↓

cobra

↓

cmd/backup.go

↓

server.Get()

↓

backup.Create()

↓

filesystem
```

Commands coordinate.

Packages perform work.

Filesystem persists state.

---

# 10. Future Architecture

```
                 CLI

                  │

         REST API (optional)

                  │

               TUI (optional)

                  │

──────────────────────────────────

            Domain Packages

 server

 install

 backup

 process

 java

 plugin

 world

 remote

 scheduler

──────────────────────────────────

        Infrastructure Layer

 filesystem

 HTTP

 SSH

 Docker

 archive

 compression

──────────────────────────────────

 Operating System
```

Every frontend shares the same business logic.

---

# 11. Testing Strategy

The project emphasizes:

* unit tests
* table-driven tests
* filesystem integration tests
* process lifecycle tests
* HTTP mocking
* archive verification
* benchmark critical filesystem operations

Future CI should validate behavior across Linux, Windows and macOS.

---

# 12. Future Research

The following APIs should be documented before implementation:

* PaperMC Downloads
* Purpur API
* Fabric Meta
* Mojang Version Manifest
* Adoptium
* Docker Engine API
* RCON Protocol
* SSH (golang.org/x/crypto/ssh)

Each research document should capture:

* authentication
* endpoints
* versioning
* rate limits
* response schema
* implementation considerations

---

# 13. Long-Term Goals

The project should evolve into a complete Minecraft infrastructure platform while preserving the following guarantees:

* filesystem remains the source of truth
* users retain ownership of their data
* configuration remains human readable
* packages maintain clear responsibilities
* commands remain orchestration layers
* architecture favors composition over complexity
* the Go standard library remains the default foundation

The objective is not to become the largest Minecraft management tool, but to become a maintainable, portable and transparent systems application that can be extended for years without architectural rewrites.
