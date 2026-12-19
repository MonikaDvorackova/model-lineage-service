# Model Lineage Service

[![CI](https://github.com/MonikaDvorackova/model-lineage-service/actions/workflows/ci.yml/badge.svg)](https://github.com/MonikaDvorackova/model-lineage-service/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-lightgrey.svg)](LICENSE)

## Overview

Minimal Go HTTP service for recording model, dataset, evaluation, and deployment nodes as a DAG. Rejects missing parents, duplicate identifiers, and cycles.

## Quickstart

```sh
go run .
```

## Verification

```sh
go test ./...
```

## Scope and limitations

In-memory state; no authentication or durable storage.

## Portfolio

Part of the [engineering prototype collection](https://github.com/MonikaDvorackova/MonikaDvorackova/blob/main/ENGINEERING.md).
