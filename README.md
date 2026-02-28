# TUI Framework

A feature-rich terminal UI starter template built with the [Charm](https://charm.sh) stack — Bubble Tea, Lip Gloss, and Bubbles.

Designed to feel like lazygit/gh-dash quality out of the box.

## Quick Start

```bash
go run .
```

## Features

- **Split panel layout** — sidebar + detail view
- **Vim-style navigation** — `hjkl`, arrow keys, Tab
- **Styled with Lip Gloss** — Tokyo Night-inspired dark theme
- **Help overlay** — press `?`
- **Mouse support** — cell motion tracking
- **Responsive** — adapts to terminal size
- **Status bar** — context-aware bottom bar

## Keybindings

| Key | Action |
|---|---|
| `j/k` or `↑/↓` | Navigate items |
| `Tab` or `h/l` | Switch panels |
| `?` | Toggle help |
| `q` / `Ctrl+C` | Quit |

## Architecture

```
main.go          Entry point
├── ui/
│   ├── model.go   Top-level Bubble Tea model (Update/View)
│   └── item.go    Data types + demo content
├── keys/
│   └── keys.go    Keybinding definitions
└── styles/
    └── styles.go  Lip Gloss style constants
```

## Customization

- **Theme**: Edit `styles/styles.go` color constants
- **Keybindings**: Edit `keys/keys.go`
- **Data**: Replace `SampleItems()` in `ui/item.go` with your own
- **New panels**: Add new panel constants and render methods in `ui/model.go`

## License

MIT
