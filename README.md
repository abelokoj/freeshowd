# freeshowd: Clean-Room Pure-Go Live Show-Control, Embedded MVCC/WAL Storage, Positional Inverted Index, and Multi-Surface WebSocket Projection Platform

`freeshowd` is an early clean-room, `MIT`-licensed live presentation and stage-projection platform written purely in the Go standard library (zero external `go.mod` modules, zero `SQLite` subprocesses, and zero `GPL-3.0` `FreeShow` code). It is an independent personal project built from public `.show`, `OSIS`, `Zefania`, `OpenSong`, and `RFC 6455` format specifications.

## Current Early Starter Layout (Pre-Session Baseline)

- `go.mod`: Pure Go standard-library module (`github.com/abelokoj/freeshowd`, zero third-party dependencies).
- `internal/schema/show.go` and `internal/schema/show_test.go`: Clean-room Go structs for `.show` presentation documents, slide groups, stage-monitor notes, layout sequences, and canonical verse-range coordinates (~190 lines of Go).
- `cmd/freeshowd/main.go`: Minimal CLI entry point loading baseline fixture counts from `fixtures/`.
- `fixtures/shows/` and `fixtures/scriptures/`: Synthetic `.show.json` presentation fixture and strictly `Public Domain` scripture corpus (`bbe_public_domain.zdat` with 31,086 verses from the Public Domain *Bible in Basic English*, plus `sample_osis_pd.xml`).

## Planned Core Subsystems (Built From Scratch in Pure Go + Clean-Room Web Views)

1. **Custom Pure-Go Embedded MVCC/WAL Storage Engine (`internal/store`, no `SQLite` or external drivers)**: Append-only `CRC32C`-framed Write-Ahead Log (WAL), copy-on-write slotted-page B+Tree record store, snapshot-isolated Multi-Version Concurrency Control (MVCC) supporting 64 concurrent writers with zero lost updates, and torn-write crash recovery.
2. **In-Process Positional Inverted Scripture & Lyric Index (`internal/index` & `internal/scripture`)**: Prefix-compressed term dictionary and `VarInt` delta-encoded `(docID, verseOrdinal, tokenPos)` posting segments with streaming `OSIS`, `Zefania`, `OpenSong`, and `.fsb` importers, cross-chapter verse-range resolution, and sub-2-millisecond in-process phrase and prefix search across 31,102 verses.
3. **Zero-Dependency `RFC 6455` `WebSocket` Multiplexer & Monotonic-Epoch Cue Timeline Engine (`internal/ws` & `internal/cue`)**: Raw `net/http` connection hijack, frame masking, fragmentation reassembly, heartbeat supervision, `HMAC-SHA256` capability-token role isolation (`operator` versus `read-only`), delta-compressed monotonic epoch broadcasts across `operator`, `audience`, `stage`, and `remote` channels, and missed-epoch ring-buffer catch-up on client reconnect.
4. **Clean-Room `MIT` Multi-Screen Browser Suite (`web/`)**: Standalone `TypeScript`, HTML, and CSS `audience`, `stage`, `operator`, and `remote` browser views driven over native `WebSocket` frames and verified end-to-end in headless Chrome with `Playwright`.
