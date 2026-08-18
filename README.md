# tmux-yoink

Yoink things out of your tmux scrollback without touching the mouse.

Reads the current pane's scrollback, splits it into command blocks, and lists
what is worth copying: file paths, URLs, JSON payloads, past commands, or any
raw line. Fuzzy filter, hit `enter`, it lands on your clipboard.

## Tabs

| Tab | What it lists |
| --- | --- |
| **Paths** | File paths, URLs (`http`/`https`/`ftp`/`file`/`git`/`ssh`), git SSH remotes. Most recent first. |
| **JSON** | Every valid JSON object/array found in output, pretty-printed in a side preview. |
| **Commands** | The commands you ran, newest first. |
| **Search Pane** | Every non-blank scrollback line, numbered, with surrounding context in a side preview. |

## Keys

| Key | Action |
| --- | --- |
| `h` / `l`, `←` / `→` | Previous / next tab |
| `1` `2` `3` `4` | Jump to tab |
| `j` / `k`, `↓` / `↑` | Move cursor |
| `/` | Filter (fuzzy) |
| `ctrl+n` / `ctrl+p` | Move cursor while filtering |
| `ctrl+u` | Clear the query |
| `esc` | Leave filter mode, or clear the query |
| `tab` | Focus the preview panel, then `j`/`k` scrolls it (JSON and Search Pane) |
| `enter` | Copy the selection and quit |
| `q`, `ctrl+c` | Quit |

Each tab keeps its own query, so switching tabs does not lose your filter.

## Install

```sh
go build -o tmux-yoink .
```

Drop the binary somewhere on `PATH`.

## Usage

Inside a tmux pane, with no arguments, it captures that pane itself:

```sh
tmux-yoink
```

It needs `TMUX_PANE` to be set, and errors out with
`not inside a tmux session (TMUX_PANE not set)` otherwise.

Pipe scrollback in instead, and it parses stdin:

```sh
tmux capture-pane -p -S - | tmux-yoink
```

The TUI still reads keys from `/dev/tty`, so piping does not break navigation.

Open on a specific tab:

```sh
tmux-yoink --tab json    # paths | json | commands | search
```

### tmux key binding

Popup over the current pane, bound to `prefix + y`:

```tmux
bind y display-popup -E -w 90% -h 90% 'tmux capture-pane -p -S - | tmux-yoink'
```

The pipe is required here: a popup is not a pane, so `TMUX_PANE` is unset
inside it and self-capture would fail. A bare `tmux capture-pane` still
resolves to the pane you opened the popup from. `#{...}` formats are not
expanded in the popup's command, so do not reach for `-t "#{pane_id}"`.

## Clipboard

Copying goes out as an OSC 52 escape written to `/dev/tty`, not `pbcopy`. tmux
forwards it to the outer terminal, which works over ssh and across detached
sessions. Your tmux config needs:

```tmux
set -g set-clipboard on
```

## How parsing works

A block starts at a prompt line and runs until the next one. The prompt is
detected by the `❯ ` marker, and a trailing `HH:MM` RPROMPT timestamp is
stripped from the captured command. A different prompt symbol means editing
`promptRe` in `parser.go`.

Path detection accepts two shapes:

- anchored: starts with `/`, `~/`, `./` or `../`, extension optional
- loose: relative with at least one `/` and a file extension, e.g. `foo/bar.go`

URLs and git remotes are matched first and blanked out before the path scan, so
a URL does not also yield fragments of itself. A match is dropped when the
character right before it could continue a token, which keeps `foo/bar/baz`
from also producing `/bar/baz` and `/baz`.

Bare filenames with no `/` are deliberately not matched.
