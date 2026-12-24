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
| `--deck verified` | Only consider games with that Steam Deck rating: `verified` or `playable`. |
| `-s`, `--sequential` | Pick alphabetically instead of at random. |
| `--skip` | Skip the current game and draw another. |
| `--reset` | Clear all skips. |
| `--login` | Force a fresh Steam login. |
| `--key` | Enter a new Steam API key. |

## Platform filters

`--mac` and `--deck` ask the Steam store which of your games run where. `--deck playable` includes Verified games too, since Verified is the stronger rating.

The answers are cached in `~/.config/backlogr/storemeta.json` for 14 days, so only the first filtered run makes network calls. Games with no store entry, such as delisted ones, cannot be checked and are left out; backlogr says how many on stderr.

Filters shape what gets drawn, not what you are already on. A game you are sticking with stays your current pick even when it fails the filter.
