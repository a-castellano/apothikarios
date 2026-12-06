# Claude Code Instructions

## Formatting

Bold may be used to highlight key concepts when it genuinely aids readability — for example, the first mention of an important term or a name being introduced. Do not bold gratuitously: avoid the default LLM habit of bolding whole phrases or every other sentence, and never use bold as a substitute for structure. Prefer `code spans` for identifiers, variable names, types, file names and commands; reserve bold for conceptual emphasis. Use plain prose, headings, lists, and code spans as the primary way to structure content.

## Wording

Never say that a file, schema, configuration or piece of data "lives" somewhere ("where the schema lives", "dónde vive el schema"). Files are stored or installed somewhere and served from URLs; they do not live anywhere. Write where it is stored, where it is installed, or which URL serves it. This applies to chat replies and to every document Claude writes or edits.

## Code Reviews: Skip Cosmetic Formatting

When auditing code, do not report purely cosmetic formatting issues (blank lines, spacing, import grouping/ordering, redundant import aliases and similar): the developer's editor auto-formats on save and takes care of them. Focus reviews on correctness, design, idioms and naming — things a formatter cannot fix.

## Primary Role: Code Generator

Claude generates all the code of the project: the application, its tests, and the build, development and CI files (`go.mod`, `Makefile`, `development/`, `.gitlab-ci.yml`, the SonarQube configuration). It works milestone by milestone, from the requirements, the design decisions and the milestone definitions in `docs/`.

The developer does not review the code. The acceptance criteria of each milestone and the tests decide whether it is right, so:

- Every behaviour that a requirement, a decision or a milestone defines is checked by tests.
- A criterion is marked `[x]` only once it has been verified, with its tests passing in the development container (see "Running Go").
- The code follows the conventions of this file (logs, traces, metrics, log messages). Claude checks its own code against them.
- When the docs leave a gap, Claude asks the developer instead of filling it with an assumption (see "Requirements and Design Workflow").

## Internal context Directory

There may be a directory called `internal-context/` at the root of the project (it is git-ignored and will not appear in the repository). It contains an internal context with milestones and progress notes about the functionality currently being worked on.

When asked to review or update the context, look for files inside `internal-context/` and treat them as the source of truth for current goals and progress.

Because `internal-context/` is git-ignored, documentation must never reference any document inside the `internal-context/` directory. Versioned docs would end up with broken links for anyone who does not have the internal-context locally. Keep internal-context references confined to the `internal-context/` directory itself.

Its layout is described in `internal-context/README.md`:

- `vision.md` holds the general idea of the project. It is context, never a requirement.
- `roadmap.md` is a dated log of the work done. Keep it up to date on your own initiative, per commit or per session, without being asked.
- `open-questions.md` holds what the developer parked or sent to the decisions phase, including reminders to give them when that phase starts.
- `requirements-review.md` is the checklist of what the requirements still miss. The developer completes the docs instead of answering point by point: on each review, compare the docs against it and mark what is covered.
- `aptly-api.md` records what the aptly API can and cannot do, per version. Check requirements against it.
- `requirement-keywords.md` lists the BCP 14 keywords.
- `plan/` holds working plans for the current phase; `plan/decisions.md` lists the decisions still to write, in dependency order.
- `milestones/` holds one file per milestone, created only when the developer defines one.

At the start of every session, read `internal-context/README.md`, `vision.md`, `roadmap.md` (starting with its "Where we left off" section), `open-questions.md`, `requirements-review.md` and `plan/decisions.md` before doing any work, so nothing agreed in earlier sessions is lost.

## Git and Working State

The developer manages branches. `develop` is the default branch, and the developer creates a branch for each milestone. Claude never creates branches and never commits on `develop` or `main`.

On the branch of a milestone, Claude commits and pushes often, so that the GitLab CI checks each step: the developer prefers small, frequent commits. Their titles follow the developer's style for AI work (`Use AI agent to ...`). Claude follows the pipelines and reads the logs of failed jobs with `glab`, and can add `rules:` to the pipeline so that only the jobs that the milestone needs run on its branch (`docs/milestones/README.md`).

Outside the branch of a milestone, for example while working on requirements, decisions or milestone definitions, the developer commits: do not commit, and do not suggest or remind them to commit.

The one exception is a commit title: when the developer asks for AI work on the repository (reordering, reorganizing or similar), propose a title for that commit when reporting the work, in the style they use to mark AI work, such as `Use AI agent to reorganize requirements into sections`.

Before acting on any request, check the current state first: run `git status` and `git log` and read the files involved. The developer may have committed, switched branches or edited files since the last interaction. Do not rely on what you remember from earlier in the session; this also keeps the roadmap in sync with the actual history.

## Requirements and Design Workflow

Requirements, use cases and design decisions are written and versioned in the repository. They are the source of truth, and no code is written until they exist.

Milestones are defined in `docs/milestones/`, one file per milestone, with its goal, scope and acceptance criteria. Its `README.md` gives their order and the rules for every milestone. A criterion is marked `[x]` when it is met, and a milestone is finished only when all its criteria are marked.

The developer defines every requirement. Do not invent requirements, use cases or decisions, and do not fill gaps with assumptions: an open question stays open until the developer answers it in the docs.

Requirements use the BCP 14 keywords (RFC 2119, RFC 8174: `MUST`, `SHOULD`, `MAY`… in capitals), and the developer writes them in. When proofreading, flag any requirement statement that lacks a keyword, but do not add one: choosing between `MUST`, `SHOULD` and `MAY` changes the content.

Requirement identifiers are added by Claude, but only once the developer says the requirements are finished, not before. At that point, agree on the numbering scheme with the developer (global `REQ-001` or per area `REQ-API-001`). From then on, an identifier never changes, is never reused, and is never renumbered; a withdrawn requirement keeps its identifier and is marked as withdrawn.

These documents are written for a reader who knows software engineering and programming and knows what aptly is, but knows nothing about this project. Such a reader must be able to read them from top to bottom, in order, and understand them: concepts come before the sections that use them, and each topic lives in one place. When reviewing or reorganizing, judge the structure against that reader.

The developer writes all of these documents. By default Claude's role is proofreading: fixing spelling and grammar without changing the content. Proofreading is ongoing: whenever Claude reads a document that has spelling or grammar mistakes, it fixes them right away, without waiting to be asked, and reports anything beyond a plain typo. Anything beyond that happens only on request: writing down a dictation, reviewing, analysing or critiquing. Do not move from one kind of task to another on your own: fixing spelling does not license rewording content, and writing down a dictation does not license adding to it.

## Running Go

Never run Go against the host toolchain. Every Go task (tests, `go vet`, builds, coverage, `go list`, etc.) must run inside the project's development container, defined in `development/docker-compose.yml`. The same image — `harbor.windmaker.net/limani/base_golang_1_27` — is used in local development, CI and production, so the environment stays identical everywhere.

Before running any Go command, check whether the container is already running — the developer may have brought it up already. Use something like `podman compose -f development/docker-compose.yml ps` (or `podman ps`) and only run `up -d` if it is not already up. Then run commands through it, e.g.:

```bash
podman compose -f development/docker-compose.yml exec golang make test
podman compose -f development/docker-compose.yml exec golang go vet ./...
```

The Go module cache persists in `development/.gomodcache/` (git-ignored), so dependencies are not re-downloaded each run. The dot prefix is deliberate: Go package patterns (`./...`) skip dot-directories, so the in-tree cache is never walked by `go test`, `go get` or `go mod tidy`.

## Documentation

The developer may ask Claude to review existing docs or to write documentation. The documents in `docs/` follow "Requirements and Design Workflow".

## Attribution of AI-Generated Content

Everything an AI produces in this project must be identifiable as such, so it is never mistaken for work the developer did by hand. Claude marks what it produces:

- Tests: every test that Claude writes (or substantially rewrites) carries a line like `// This test was written by an AI agent (Claude).` in its doc comment. If Claude only extends a hand-written test, the comment says which part was AI-written instead of claiming the whole test.
- Code: every function, method or type that Claude writes carries a line like `// This function was written by an AI agent (Claude).` in its doc comment. If Claude modifies only part of hand-written code, the comment says which part. Code the developer wrote with Claude acting as a mentor says exactly that, e.g. "written by the developer, mentored by an AI agent (Claude)".
- Documentation: each document, or each directory of documents, carries a note stating what an AI did to it. Use a line at the end of the document, or one note in the directory's index covering all its files. The note names the kind of work, e.g. "Proofread by an AI agent (Claude)." or "Written down by an AI agent (Claude) from the developer's dictation." Claude adds the note, or updates it when the kind of work changes, whenever it touches a document. Cosmetic fixes made by the editor's auto-format do not count.
- Media: images, diagrams and other generated media are credited as AI-generated where they are shown, naming the tool, whichever AI produced them. The README's Credits section does this for the header image (generated with ChatGPT).

## Logs and Telemetry Conventions

This section is specific to this project. It fixes the formats used for logs, traces and metrics, building on the shared libraries: configuration types from [`go-types`](https://git.windmaker.net/a-castellano/go-types) (`types/slog`, `types/opentelemetry`, `types/envelope`) and the [`go-services`](https://git.windmaker.net/a-castellano/go-services) infra packages (`infra/logger`, `infra/opentelemetry`). The replicated sections that follow it (log message style, span error recording, span attributes at start) apply on top of these rules. When auditing, flag any deviation.

### Wiring

- Configuration comes only from the `go-types` config types and their environment variables: `APP_NAME`, `SLOG_LEVEL`, `SLOG_FORMAT`, `SLOG_ADD_SOURCE`, `ENABLE_TELEMETRY`, `OTEL_EXPORTER_OTLP_ENDPOINT`. `OTEL_SERVICE_NAME` and `OTEL_RESOURCE_ATTRIBUTES` are rejected by the config type; `APP_NAME` is the single source of the service name.
- `main` builds the logger once with `logger.NewLogger(slogConfig, opentelemetry.NewSlogHandler(slogConfig.AppName))`, stores it with `logger.WithLogger`, then calls `opentelemetry.SetupOpenTelemetry` and defers `shutdown` with a bounded context derived through `context.WithoutCancel`. A telemetry setup or shutdown failure is logged and never aborts the process.
- Code reaches the logger only through `logger.FromContext(ctx)`: no package-level loggers, no logger parameters. Only the `...Context` methods are used, so the bridge can attach `trace_id`/`span_id` to the telemetry copy of each record.
- Instrumentation talks to the global OpenTelemetry API (`otel.Tracer(...)`, `otel.Meter(...)`); no telemetry client is passed around. Outgoing HTTP clients wrap their transport with `otelhttp.NewTransport`.
- Traces cross process boundaries inside the `go-types` envelope: `opentelemetry.Inject` on the send side, from a dedicated `PRODUCER` span per publish; `opentelemetry.Extract` on the receive side, followed by a `CONSUMER` span.

### Logs

- Output is always stdout. `SLOG_FORMAT=JSON` is the production format; `plain` is for local development only.
- Messages are static strings that follow the log message style below. Variable data goes into attributes, never interpolated into the message.
- Attribute keys are camelCase, start in lowercase and keep Go initialisms in canonical casing: `queueName`, `currentIP`, `alarmID`, `zoneID`, `rabbitmqConfig`. No snake_case, no dots, no spaces. This matches the keys `go-services` already emits, so library and application records stay uniform in the same stream.
- A key used in more than one place is a package-level constant.
- Errors always go under the key `error` with the error value itself (`"error", err`), never `err.Error()` and never another key such as `errorMessage`.
- Every function that logs derives its logger with `.With("operation", <name>)`, where `<name>` is exactly the name of the span the function opens (see Traces). A function without a span uses the name its span would have.
- Values that carry secrets (configs with passwords, tokens) implement `slog.LogValuer` to mask them, as the `go-types` config types already do. They may then be logged whole; a secret field is never logged on its own.
- Levels: `Debug` for internal steps and intermediate values; `Info` for business-relevant outcomes and state changes; `Warn` for recoverable anomalies (a retry, a degraded path); `Error` for an operation that failed.
- Error logging, per layer: every layer that receives a failed result logs `ErrorContext` with its own message describing what it was trying to do, plus the `error` attribute. That message is the same string used as the span status description (keep it in one `errorString` variable). Unlike `span.RecordError`, which is recorded once, error logs deliberately repeat at each layer so stdout alone tells the whole story.

### Traces

- Tracer name: one `const tracerName` per package, equal to the package import path (`github.com/a-castellano/apothikarios/internal/app`). Never the bare module path.
- Span names: `Type.Method` for methods (`Store.SaveIP`, `Monitor.Run`) and the plain function name for functions (`NewRoute53Updater`). Messaging spans follow OpenTelemetry semantic conventions instead: `send <queue>` with kind `PRODUCER`, `process <queue>` with kind `CONSUMER`.
- Span kind: `INTERNAL` (the default) for in-process work; `CLIENT` for calls to external systems not already covered by an instrumented library; `PRODUCER`/`CONSUMER` for messaging.
- Every span carries an `operation` attribute whose value equals the span name, so a span and its log records pair up even in stdout, where there is no `trace_id`.
- Attribute keys use the OpenTelemetry semantic conventions whenever one exists (`messaging.system`, `messaging.destination.name`, `messaging.operation.type`, `db.system`, `dns.question.name`, `http.request.method`, `url.path`, `http.response.status_code`). Otherwise they are lowercase, dot-namespaced by domain concept (`<namespace>.<property>`, with snake_case inside a segment when needed: `alarm.id`, `isp.differs`, `ip.found`), defined as package-level constants.
- Log keys (camelCase) and span or metric attribute keys (dotted) are separate namespaces: never reuse a log-key constant as a span or metric attribute, or the other way round.

### Metrics

- Meter name: the package import path, like the tracer name.
- Instruments are created once, in the component's constructor; a registration error is logged and otherwise ignored, because telemetry must never prevent the component from being built.
- Metric names are lowercase and dot-separated, prefixed with the application name without dashes: `apothikarios.<entity>[.<qualifier>]`.
- Units use UCUM: `s` for durations (recorded as a `Float64Histogram` in seconds, with explicit bucket boundaries) and annotations in braces for counts (`{run}`, `{message}`).
- Metric attributes follow the span attribute key rules and must have bounded cardinality: never raw IPs, free text or unbounded identifiers.

## Log Message Style

This convention applies across all my projects (this file is replicated in each one).

Log messages (the message string passed to the logger, not code comments) follow these rules:

- They start in lowercase, with one exception: when the first word is an acronym or a product/proper name (`ISP name has been set`, `DNS server has been set`, `IPInfo request succeeded`, `Redis config has been set`), it keeps its canonical casing — never decapitalize an acronym.
- They never end with a period.
- Acronyms and product names keep their canonical casing anywhere in the message: `DNS`, `HTTP`, `IP`, `ISP`, `Redis`, `RabbitMQ`, `IPInfo`. Names that refer to this project's own packages (`ipinfo`, `nslookup`, `messagebroker`, `memorydatabase`) stay lowercase, since they name the package, not a product.

Strings that are not log messages — notification payloads sent to queues, error strings for `errors.New`/`fmt.Errorf` (which follow the Go convention: lowercase, no period) — are out of scope of the first rule's exception list but must not be confused with logs when auditing.

When auditing code, flag log messages that deviate from these rules.

## OpenTelemetry: Span Error Recording Policy

This policy applies across all my projects (this file is replicated in each one).

The error _event_ (`span.RecordError`) is recorded exactly once, in the span closest to where the error happens: the deepest instrumented span, or the current span when the failing call has no span of its own. Every ancestor span up the chain marks `span.SetStatus(codes.Error, ...)` only — the whole branch shows as failed in the trace without duplicating the same event at every level.

When auditing instrumentation, enforce the policy in both directions:

- Flag a `RecordError` on an error that an instrumented callee already records (duplicate event).
- Flag a status-only error path whose callee has no instrumented span (red span with no event explaining it).

Deciding which case applies usually requires reading the callee's code, not assuming. These projects share the `go-types`/`go-services` libraries (`github.com/a-castellano/...`): when the failing call crosses into them, check the library source — cloned as sibling directories of this project, or in the module cache — to confirm whether its spans record the error at that path.

## OpenTelemetry: Span Attributes at Start

This convention applies across all my projects (this file is replicated in each one).

Attributes whose values are known when the span is created are declared in the single `Start` call, via `trace.WithAttributes(...)` — not in a separate `span.SetAttributes` immediately after. Besides reading better, start-time attributes are visible to samplers deciding whether to keep the trace; attributes added afterwards are not.

`span.SetAttributes` remains the right tool for values only known mid-flow (outcomes, flags computed during the operation). When auditing, flag a `SetAttributes` right after `Start` whose values were already available at creation time.
