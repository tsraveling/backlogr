# backlogr

Draws an unplayed game from your Steam library and sticks with it until you play or skip it.

## Install

```
go install github.com/tsraveling/backlogr@latest
```

First run opens Steam to mint a free Web API key, then logs you in.

## Flags

| Flag | Does |
| --- | --- |
| `-l`, `--list` | List every matching game instead of drawing one. |
| `-t`, `--threshold 2.5` | Count games under this many hours as unplayed. Default zero. |
| `-f`, `--format plain` | List format: `plain`, `md-checklist`, `csv`, `tsv`. Needs `--list`. |
| `--drawdeck DECK.md` | Write matching games to a markdown deck. Keeps checked items. |
| `--mac` | Only consider games with a macOS build. |
| `--deck` | Only consider Steam Deck games. Add `verified` or `playable` to narrow it. |
| `-s`, `--sequential` | Pick alphabetically instead of at random. |
| `--skip` | Skip the current game and draw another. |
| `--reset` | Clear all skips. |
| `--login` | Force a fresh Steam login. |
| `--key` | Enter a new Steam API key. |

## Platform filters

`--mac` and `--deck` ask the Steam store which of your games run where. A bare `--deck` takes Verified and Playable both. `--deck playable` does the same, since Verified is the stronger rating. `--deck verified` takes Verified alone.

The answers are cached in `~/.config/backlogr/storemeta.json` for 14 days, so only the first filtered run makes network calls. Games with no store entry, such as delisted ones, cannot be checked and are left out; backlogr says how many on stderr.

Filters shape what gets drawn. A game you are sticking with that fails the active filters is dropped, and backlogr draws another in its place and says so on stderr. Run without filters to keep your current pick safe.
