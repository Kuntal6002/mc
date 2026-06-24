# IMPLEMENTATION_GUIDE.md

> The engineering playbook for building `mc`.
>
> This document describes **how every major feature will be implemented**, the technologies involved, the APIs to study, and the architectural decisions behind them.
>
> **Current Stage:** Phase 1 (CLI Foundation)

---

# Philosophy

Every feature should be implemented in four stages:

1. Understand the problem.
2. Read the official documentation.
3. Design the architecture.
4. Write code.

Documentation always comes before implementation.

---

# Current Status

Completed

* Project initialization
* Cobra CLI
* Root command
* Version command
* Create command
* Server directory creation
* Manifest generation
* YAML serialization
* Project layout

Next milestone:

Server installation.

---

# Phase 1 — CLI Foundation ✅

Already completed.

Learned

* Cobra
* Go modules
* Packages
* File IO
* YAML
* Error handling

No further work required except refactoring as needed.

---

# Phase 2 — Server Installation

## Goal

Automatically install Minecraft server software.

Instead of asking users to download JAR files manually:

```bash
mc install paper
```

should perform the entire installation.

---

## What needs to happen?

User

↓

CLI

↓

Installer Service

↓

Paper API

↓

Download JAR

↓

Verify checksum

↓

Save to server directory

---

## Architecture

Create

internal/installer

Containing

installer.go

paper.go

fabric.go

purpur.go

vanilla.go

Each implementation knows only how to install its own server type.

---

## APIs to Study

Paper

https://fill.papermc.io/

Fabric

https://meta.fabricmc.net/

Purpur

https://api.purpurmc.org/

Mojang version manifest

https://piston-meta.mojang.com/

---

## Go Packages

net/http

encoding/json

io

os

path/filepath

crypto/sha256

---

## Concepts

* HTTP GET
* JSON decoding
* Downloading files
* Streaming responses
* Checksums
* Temporary files
* Atomic rename

---

## Expected Flow

```text
mc install paper

↓

Find latest version

↓

Download metadata

↓

Find build

↓

Download server.jar

↓

Verify checksum

↓

Move into server folder
```

---

# Phase 3 — Java Runtime Management

## Goal

Users should never install Java manually.

Example

```bash
mc java install 21

mc java use 21

mc java list
```

---

## Architecture

internal/java

runtime.go

detect.go

download.go

install.go

---

## Responsibilities

Detect installed JDKs

Download new JDK

Choose runtime

Validate compatibility

Store installed runtimes

---

## Documentation

Study

* Java version compatibility
* Adoptium API
* Operating-system specific paths

---

## Go Packages

os/exec

runtime

archive/zip

compress/gzip

---

# Phase 4 — Process Manager

## Goal

Run Minecraft servers.

Example

```bash
mc start

mc stop

mc restart

mc logs
```

---

## Architecture

internal/process

manager.go

process.go

signal.go

logs.go

---

## Concepts

Process lifecycle

Standard output

Standard error

Signals

Context cancellation

Graceful shutdown

PID management

---

## Documentation

Read

Go os/exec

Go context

Go signal package

Go io

Go bufio

---

## Design

Never shell out.

Always use

exec.CommandContext()

instead of

sh -c

---

# Phase 5 — Configuration

Goal

Modify

server.properties

using Go structures.

Instead of string replacement.

---

Architecture

internal/config

parser.go

writer.go

validator.go

---

Need to Learn

Key-value parsing

Validation

Default values

File rewriting

---

# Phase 6 — Plugin Manager

Goal

Install plugins.

Example

```bash
mc plugin install worldedit
```

---

Architecture

internal/plugin

plugin.go

installer.go

search.go

update.go

---

Research

Plugin repositories

Download APIs

Version compatibility

Checksums

Dependencies

---

Need to Learn

REST APIs

ZIP archives

HTTP downloads

Semantic versioning

---

# Phase 7 — World Management

Architecture

internal/world

create.go

backup.go

restore.go

delete.go

---

Need to Learn

Directory traversal

Compression

Tar archives

Zip archives

Filesystem metadata

---

# Phase 8 — Snapshot System

Snapshots differ from backups.

Snapshots preserve

Entire server state

Plugins

Config

World

Manifest

Logs

---

Architecture

internal/snapshot

snapshot.go

restore.go

metadata.go

---

Need to Learn

Archive formats

SHA256

Compression

Immutable storage

---

# Phase 9 — Networking

Goal

Expose servers safely.

Future commands

```bash
mc expose

mc tunnel

mc domain
```

---

Possible Integrations

Caddy

Tailscale

Cloudflare Tunnel

Reverse proxy

---

Need to Learn

TCP

Reverse proxies

TLS

DNS

Certificates

---

# Phase 10 — Docker

Goal

Generate Docker deployments.

Commands

```bash
mc docker init

mc docker up
```

---

Need to Learn

Docker Compose

Volumes

Networking

Bind mounts

---

Architecture

internal/docker

compose.go

dockerfile.go

network.go

---

# Phase 11 — Scheduler

Goal

Automatic backups.

Automatic restarts.

Automatic updates.

---

Need to Learn

Cron

Timers

Goroutines

Contexts

Cancellation

---

Architecture

internal/scheduler

scheduler.go

jobs.go

runner.go

---

# Phase 12 — TUI

Goal

Interactive terminal dashboard.

Packages

Bubble Tea

Lip Gloss

Huh

---

Dashboard

CPU

RAM

Players

Logs

TPS

Plugin status

---

# Future Reading List

Go Standard Library

* context
* os
* os/exec
* io
* fs
* filepath
* net/http
* archive/zip
* compress/gzip
* crypto/sha256
* sync
* sync/atomic
* errors
* log/slog
* time
* encoding/json

---

# External Libraries

Cobra

yaml.v3

Bubble Tea

Lip Gloss

Huh

---

# Design Rules

Every new subsystem should have:

A domain package.

A service layer.

Interfaces where substitution is useful.

No business logic inside Cobra commands.

No filesystem operations inside commands.

No HTTP calls inside commands.

Commands only orchestrate.

Business logic belongs in internal packages.

---

# Before Starting Any Phase

Always answer these questions first:

1. What problem am I solving?
2. What official documentation should I read?
3. What APIs are available?
4. What are the inputs?
5. What are the outputs?
6. What data structures represent the domain?
7. What failures can occur?
8. How should errors be surfaced?
9. How can this be tested?
10. How will this evolve in future milestones?

Only after these questions are answered should implementation begin.

---

# Long-Term Vision

By the end of the project, `mc` should feel like a lightweight operating system dedicated to Minecraft server management.

It should abstract away infrastructure complexity while remaining transparent, portable, and maintainable. Every subsystem should have a single responsibility, clear boundaries, and rely on the Go standard library whenever practical. Features should compose cleanly, allowing future additions—such as remote management, web APIs, or clustered deployments—without major architectural rewrites.
