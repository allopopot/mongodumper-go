# mongodumper-go

A terminal UI for backing up and restoring MongoDB collections. Pick a MongoDB URI, choose backup or restore, select databases and collections visually, and watch per-collection progress bars while data — and indexes — are copied in parallel.

## Features

- **Single-page setup** — MongoDB URI, operation mode, and backup folder on one screen; the URI is validated (connection + ping) before you continue.
- **Visual selection** — browse databases/collections in two panes that scroll to follow the cursor; toggle whole databases or individual collections.
- **Live progression** — per-database and per-collection document counts with progress bars for backup and restore.
- **Indexes included** — backups store each collection's index specifications alongside its data, and restores recreate them (unique, TTL, partial, collation, etc.).
- **Duplicate-safe restore** — documents whose `_id` already exists are skipped instead of failing the restore; the remaining documents in the batch still insert.

## Requirements

- Go 1.26 (see `go.mod`)
- A MongoDB instance reachable from the machine running the app — local or Atlas — via a standard connection URI (`mongodb://…` / `mongodb+srv://…`)

## Build and run

```bash
go build -o mongodumper-go .
./mongodumper-go        # Windows: mongodumper-go.exe
```

Or run without building:

```bash
go run .
```

## Usage

The first screen collects everything needed to start:

| Field | Description |
| --- | --- |
| Enter MongoDB URI Connection | Connection string to your MongoDB instance; validated before proceeding |
| Select Operation Mode | `Backup` or `Restore` |
| Select Path | Folder read from (restore) or written to (backup); the picker only allows directories |

### Backup flow

1. The app introspects the connected server and lists its databases and collections (the `admin`/`local` system databases are skipped).
2. Select what to back up, then confirm.
3. Each selected collection is exported in parallel; the progression screen shows `done/total` counts and a bar per database and collection.
4. Backups are written as described under [Backup file format](#backup-file-format).

### Restore flow

1. The app scans the selected folder for `<database>/<collection>.json` files.
2. Select what to restore, then confirm.
3. Documents are inserted in batches of 1000 (unordered), then each collection's indexes are recreated from its sidecar file.
4. On completion the app shows an "OPERATION COMPLETE" screen.

### Keyboard controls

Global:

| Key | Action |
| --- | --- |
| `q` / `Ctrl+C` | Quit |

Selection screens (backup and restore):

| Key | Action |
| --- | --- |
| `↑` / `↓` | Move cursor in the active column |
| `←` / `→` | Switch between the database and collection columns |
| `Space` | Toggle the cursored database (all its collections) or collection |
| `a` | Select all — everything in the database column, or the current database's collections in the collection column |
| `d` | Deselect all (same scope as `a`) |
| `Enter` | Start the operation with the current selection |

Progression screens: scroll long lists with the mouse wheel or `PgUp`/`PgDn` (`u`/`d` for half pages).

Complete screen: `Enter` or `q` exits.

On the setup form, type the URI and use `Tab`/`Enter` to move between fields; use the arrow keys in the mode select and file-picker, pressing `Enter` to enter directories.

## Backup file format

A backup of database `shop` collection `orders` with backup root `backups/` produces:

```
backups/
└── shop/
    ├── orders.json
    └── orders.indexes.json
```

- `orders.json` — JSON array (MongoDB canonical extended JSON) of the collection's documents.
- `orders.indexes.json` — JSON array of the collection's index specifications, in the same format returned by `listIndexes`. The implicit `_id` index is not stored; MongoDB recreates it automatically.

Re-running a backup to the same path overwrites these files.

### Restore behavior notes

- Restoring **appends** to the target collection; it is never dropped or cleared first.
- Documents that already exist (duplicate `_id`, error code 11000) are skipped; the rest of the batch is still inserted. Re-running a restore over the same backup is therefore a no-op for already-restored documents.
- Indexes whose specs already exist (error 68) or conflict with an existing index of the same name (error 86) are skipped; other errors abort the restore.
- Backups made before index support have no `.indexes.json` sidecar; they restore documents only.
- In the restore selection list, `<collection>.indexes.json` files are recognized as index sidecars (not collections) when `<collection>.json` sits next to them.

## Project structure

```
main.go            entry point: starts the BubbleTea program
dbcontext/         MongoDB client initialization (connect + ping)
operations/        backup/restore operations and index handling
views/             the TUI pages (setup, selection, progression, complete)
```

## License

MIT — see [LICENSE](LICENSE).
