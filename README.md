# gdug

A small terminal disk usage viewer for Linux, inspired by [gdu](https://github.com/dundee/gdu).

It scans the current directory once, then lets you browse the result, largest entries first. Hard links and data shared between btrfs snapshots or reflink copies are counted once.

## Build and run

Requires Go 1.27.5 or newer.

```sh
go build ./cmd/gdug
./gdug
```

It takes no arguments: to scan another directory, run the binary from there.

## Keys

| Key | Action |
| --- | --- |
| `j` / `k`, arrows | move down / up |
| `l`, right, Enter | open directory |
| `h`, left | go back, never above the start directory |
| `gg` / `G` | first / last entry |
| `q`, Ctrl+C | quit |

## Structure

```
cmd/gdug/         entry point
internal/fsys/    scanning and size calculation
internal/ui/      terminal interface (Bubble Tea)
```

## Design patterns

| Pattern | Where | Why |
| --- | --- | --- |
| Composite | `Node` in `fsys/tree.go` | files and directories share one type; a directory's size includes its children's |
| Decorator | `HardlinkOnce` in `fsys/sizer.go` | adds hard link handling to any `Sizer` |
| Chain of Responsibility | `SharedExtents` -> `DiskBlocks` -> `FileLength` in `fsys` | each step measures a file or passes it to the next |
| Command | `ui/commands.go` | each key maps to an action object |

## Limitations

- Compressed btrfs files are shown at up to their uncompressed size.
- Shared data is charged to the first copy scanned, so later copies can show `0 B`.
- Unreadable subdirectories appear empty, without a warning.
- Mounts without a real device (`/proc`, tmpfs, FUSE, but also ZFS and network drives) appear empty unless you start inside them.
