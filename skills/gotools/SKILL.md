---
name: gotools
description: >-
  Manifest and API reference for the private `gotools` Go helper library
  collection (git+https://github.com/loopsrage/gotools.git, module
  `github.com/loopsrage/gotools`, local path /Users/jarek/IdeaProjects/gotools).
  Consult this skill before importing, extending, or wiring any of the 71 Go
  packages under `lib/` (cloud SDK wrappers for AWS/Azure/GCP with unified
  `fileslib.FS` and `sqllib.CloudSQL` interfaces, swappable `ocrlib` /
  `visionlib` / `docpipeline` / `ollamalib` pipelines, `mcplib` JSON-RPC 2.0
  server, `oauthsession`, `scraperlib`, `webhooklib`, `emaillib`, `gmaillib`,
  `secretslib`, `featureflags`, `settings`, `auditlib`, `resilience`,
  `indexQueue`, `appcontroller`, `informationalindex`, `reflectindex`, and
  concurrency/lifecycle primitives).
---

# `gotools` (`github.com/loopsrage/gotools`) Manifest & Interface Reference

Shared Go 1.27 toolkit under `/Users/jarek/IdeaProjects/gotools/lib/` (55 top-level directories, 71 Go packages). Stateful services, clients, stores, registries, queues, and pipelines expose direct Go interfaces with compile-time assertions (`var _ Interface = (*Impl)(nil)`), while constructors return concrete pointers for backward compatibility.

---

## 1. Repository Setup & Verification

- **Git Remote**: `https://github.com/loopsrage/gotools`
- **Local Workspace Path**: `/Users/jarek/IdeaProjects/gotools`
- **Go Module**: `github.com/loopsrage/gotools` → import path `github.com/loopsrage/gotools/lib/<pkg>`

```sh
cd /Users/jarek/IdeaProjects/gotools

# Build and vet all 56 pure-Go packages (excluding CGO-only gocv/gosseract/pdfium packages)
PURE_LIB_PKGS=(${(f)"$(go list ./lib/... | grep -Ev '/(gocvlib|gosseractlib|pdfpipeline|gen/nodes|gen/pipelines)')"})
go build "${PURE_LIB_PKGS[@]}"
go vet "${PURE_LIB_PKGS[@]}" ./tests/...

# Run all 34 test suites under ./tests/... and modern ./lib/... suites
go test -count=1 ./tests/...
go test -count=1 ./lib/docpipeline ./lib/etllib ./lib/informationalindex ./lib/mcplib ./lib/mysqllib/mysqlProxy ./lib/oauthsession ./lib/reflectindex ./lib/scraperlib ./lib/timelib ./lib/visionlib
go test -count=1 -run TestOllamaProviderWithClientInterface ./lib/ocrlib
```

---

## 2. Direct Interface Catalog (37 Packages Declaring Interfaces, 31 With Compile-Time Assertions)

### Cloud, Storage & SQL

| Package | Exported Interface(s) | Concrete Implementations | Notes |
|---|---|---|---|
| `lib/sqllib` | `CloudSQL` | `*awslib.AwsSql`, `*azurelib.AzureSql`, `*gclib.GcpSql` | Unified 6-method contract (`InspectTables`, `InspectColumns`, `TableMetadata`, `BuildSearchQuery`, `Search`, `Close`). |
| `lib/fileslib` | `FS`, `MutableFS`, `Registry` | `*LocalFS`, `*MemoryFS`, `*FilesystemIndex`, `*awslib.AwsBlob`, `*azurelib.AzureBlob`, `*gclib.GcsBlob` | Cross-cloud unified filesystem contract. |
| `lib/awslib` | `AIClient`, `SecretsClient` | `*AwsAi`, `*AwsSecrets` (+ `*AwsBlob` -> `fileslib.FS`, `*AwsSql` -> `sqllib.CloudSQL`) | AWS SDK v2 wrappers (Bedrock, S3, Secrets Manager, RDS). |
| `lib/azurelib` | `AIClient`, `SecretsClient` | `*AzureAi`, `*AzureSecrets` (+ `*AzureBlob` -> `fileslib.FS`, `*AzureSql` -> `sqllib.CloudSQL`) | Azure SDK / OpenAI wrappers (OpenAI, Blob, Key Vault, SQL). |
| `lib/gclib` | `AIClient`, `SecretsClient` | `*GcpAi`, `*GcpSecrets` (+ `*GcsBlob` -> `fileslib.FS`, `*GcpSql` -> `sqllib.CloudSQL`) | GCP SDK wrappers (Vertex AI, GCS, Secret Manager, Cloud SQL). |

### AI, Vision, OCR & Document Pipelines

| Package | Exported Interface(s) | Concrete Implementations | Notes |
|---|---|---|---|
| `lib/ollamalib` | `Client` | `*OllamaClient` | Generation & embedding client contract. |
| `lib/visionlib` | `Processor`, `DocumentRenderer` | `*pureGoProcessor`, `*gocvProcessor`, `*PDFRenderer` | Dual-backend image processor + pure-Go wazero PDFium renderer. |
| `lib/ocrlib` | `Provider`, `ProviderRegistry` | `*TesseractCLIProvider`, `*GosseractProvider`, `*HTTPProvider`, `*OllamaProvider`, `*MLToolsProvider`, `*Registry` | `OllamaProvider` holds `ollamalib.Client` via `NewOllamaProviderWithClient`. |
| `lib/docpipeline` | `Pipeline` | `*Engine` | `NewEngine` accepts `ppsclient.PhaseClient`, `visionlib.Processor`, `visionlib.DocumentRenderer`, `ocrlib.ProviderRegistry` (typed-nil safe); `Engine.PPSClient()` returns `ppsclient.PhaseClient`, `Engine.OCRRegistry()` returns `ocrlib.ProviderRegistry`; uses `indexQueue.Queue`. |

### Web, Messaging, Auth, MCP & Proxy

| Package | Exported Interface(s) | Concrete Implementations | Notes |
|---|---|---|---|
| `lib/emaillib` | `MailSender` | `*Sender` | SMTP email and Google Fi SMS delivery. |
| `lib/gmaillib` | `GmailService`, `InboxSorter` | `*GmailClient`, `*GmailSorter` | `GmailSorter` consumes `GmailService`. |
| `lib/scraperlib` | `RobotsPolicy`, `Fetcher` | `*RobotsChecker`, `*Scraper` | `Scraper.Robots` is `RobotsPolicy` (injectable). |
| `lib/webhooklib` | `Queue` | `*WebhookQueue` | Outbound webhook delivery with exponential backoff and dead letters. |
| `lib/oauthsession` | `SessionManager` | `*Manager` | Google OAuth2 code/ID-token + HMAC-SHA256 session cookies. |
| `lib/mcplib` | `MCPServer` | `*Server` | Embeds `http.Handler`; JSON-RPC 2.0 over HTTP + stdio. |
| `lib/weblib` | `JSONConn` | `*WSConn` | JSON-framed RFC 6455 WebSocket wrapper. |
| `lib/mysqllib/mysqlProxy` | `Tunnel` | `*Proxy` | SSH port-forwarding tunnel lifecycle. |

### Stores, Configuration, Indexing, Resilience & Lifecycle

| Package | Exported Interface(s) | Concrete Implementations | Notes |
|---|---|---|---|
| `lib/secretslib` | `SecretStore` | `*Store` | Multi-source secrets (`mem -> env -> NAME_FILE -> .env`). |
| `lib/featureflags` | `FlagStore` | `*Store` | Thread-safe feature flag CRUD and SHA-256 percentage rollout. |
| `lib/settings` | `Store` | `*SettingsStore` | Hierarchical YAML/JSON dotted-path settings store. |
| `lib/auditlib` | `Logger` | `*AuditLog` | SHA-256 hash-chained audit trail. |
| `lib/benchmarkledger` | `ConversationLedger`, `Ledger` | `*AntigravityBrainLedger`, `*BenchmarkLedger` | Conversation scanning and persistent benchmark leaderboard. |
| `lib/informationalindex` | `CRUDService`, `GraphIndex` | `*FSBaseCrudService`, `*AgentInformationalGraphIndex` | File CRUD over `fileslib.FS` and PPS-backed graph index. |
| `lib/jsonIndexer` | `Reader` | `*JsonIndexer` | Flattened JSON settings index reader. |
| `lib/reflectindex` | `PathIndexer` | `*Indexer` | Reflection-cached dot-notation struct field reader. |
| `lib/featureSettings` | `AttributeStore` | `*Config` | Reflection-backed feature attribute store. |
| `lib/resilience` | `Breaker`, `Limiter` | `*CircuitBreaker`, `*RateLimiter` | `resilience.Do(ctx, rl, cb, retry, fn)` accepts `Limiter` and `Breaker` (typed-nil safe). |
| `lib/appcontroller` | `ServiceRegistry`, `Worker`, `Runner` | `*AppIndex`, `*PeriodicProducer`, `*WebAppWithWorkers` | `WebAppWithWorkers.Workers` is `[]Worker`. |
| `lib/indexQueue` | `Queue` | `*IndexQueue` | Multi-stage backpressure-bounded concurrent work queue. |
| `lib/serviceController` | `Controller`, `Action` | `*controller.Controller` | Ticker-driven service loop (`controller` asserts `serviceController.Controller`). |
| `lib/queueController` | `QueueAction`, `QueueD` | `*QueueData`, `*QueueActionWrapper` | `QueueActionWrapper` asserts `concurr.Action`. |
| `lib/concurr`, `lib/configBase`, `lib/gen/nodes`, `lib/gocvlib/effects`, `lib/jsonContainers/searcher`, `lib/timelib` | `Action`, `Feature`, `QueueAction`, `Effect`, `ContainerSearcher`, `TargetTime` | Package-specific implementations | Core framework extension points. |

---

## 3. Stateless & Concrete-Only Packages (No Interface Warranted)

`catchPanic`, `clsr`, `dataCollection/firstLastTime`, `dataCollection/totals`, `dataWrapper`, `etllib`, `fuzzy`, `gocvlib/gocvd`, `gocvlib/gocvf`, `gocvlib/utils`, `gosseractlib`, `gziplib`, `httplib`, `idlib`, `index`, `jsonContainers/container`, `jsonContainers/containerTreeBuilder`, `measureTime`, `onceler`, `pdfpipeline/actionData`, `pdfpipeline/pipeline`, `quickTimeFormats`, `reflectStruct`, `reflectTags`, `toggle`.

---

## 4. Design Invariants

- **Accept interfaces, return concrete structs**: All `New*` constructors preserve concrete return types (`*Engine`, `*Store`, `*AwsSql`, etc.) so external callers remain source-compatible, while shared callers accept interfaces.
- **Typed-nil interface safety**: `resilience.Do` and `docpipeline.NewEngine` guard against typed-nil pointer interface values (`var p *Concrete = nil`) via `isNilInterface` so callers passing nil concrete pointers do not panic.
- **Acyclic assertions**: Never introduce import cycles solely for `var _` checks (e.g., `gocvlib/effects` imports `gocvlib/effects/standard`, so `standard` must not import `effects`).
