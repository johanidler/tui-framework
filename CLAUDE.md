# CLAUDE.md — Project Rules

## Architecture

- **Bubble Tea** model lives in `ui/model.go` — single top-level model, no nested tea.Model
- **Panels** are render methods on Model, not separate models (keeps state simple)
- **Keybindings** centralized in `keys/keys.go` using `bubbles/key`
- **Styles** centralized in `styles/styles.go` — never inline lipgloss styles

## Adding a New Panel

1. Add a `PanelFoo` constant in `ui/model.go`
2. Add `renderFoo(w, h int) string` method on Model
3. Wire it into `View()` layout
4. Update panel switching logic in `Update()`
5. Add any new keybindings to `keys/keys.go`

## Styling Conventions

- All colors defined as package-level `lipgloss.Color` vars in `styles/`
- Use Tokyo Night palette — don't mix in random colors
- Focused panels use `BorderFocus` color, blurred use `Border`
- Active title: inverted (text on accent bg). Inactive: accent foreground only

## Keybinding Conventions

- Always provide both vim keys AND arrow keys
- Every binding needs `WithHelp()` for the help overlay
- Group bindings logically in `HelpBindings()`

## File Organization

- `main.go` — only program bootstrap, no logic
- `ui/` — all view/update logic and data types
- `keys/` — only keybinding definitions
- `styles/` — only lipgloss styles and colors
- Keep it flat — avoid deep nesting until complexity demands it
