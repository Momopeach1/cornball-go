# Tile Rendering Migration Guide

This document captures the plan for migrating from ASCII glyph rendering to sprite-based tile rendering.

It is intended to stay relevant even as gameplay systems evolve, because rendering is already cleanly isolated behind the tile manager.

## Why this stays relevant

The game currently draws the world into a gruid grid, and gruid asks one component for cell images.

- World logic decides what cell rune and style to draw.
- The tile manager converts each cell into an image.
- SDL displays those images.

As long as this architecture remains, gameplay changes do not require redesigning the migration approach.

## Current rendering seam

The key seam is:

- tiles.go: TileDrawer.GetImage(c gruid.Cell) image.Image
- sdl.go: SDL driver config uses TileManager from tiles.go

Everything else writes runes and style into the grid and should continue to work.

## Migration strategy (recommended phased approach)

## Phase 1: Swap font glyphs for sprite crops

Goal: Keep game logic untouched while replacing visual output.

1. Select a tile size and tileset (for example 16x16).
2. Load a sprite sheet image in tiles.go.
3. Add a lookup table mapping runes to sprite rectangles.
4. Update GetImage so it returns sprite crops instead of drawing font glyphs.
5. Keep style handling simple at first (optional tinting later).

Result: You keep existing rune-based gameplay code and get tile art immediately.

## Phase 2: Optional style-aware mapping

If multiple entities share a rune but need distinct sprites, add a secondary key.

Options:

- Map by rune plus color/style
- Map by a custom tile id embedded in rune usage

Result: Better visual differentiation without rewriting core mechanics.

## Phase 3: Optional explicit tile ids

For long-term scalability, move from semantic ASCII runes to explicit tile ids.

- Keep game behavior the same
- Treat the rendered symbol as a visual id
- Use a stable id table per entity type/item type

Result: Easy art swaps and clearer control over visuals as content grows.

## Files likely to change

Always:

- tiles.go: load sheet, map symbols to sprite regions, return images
- sdl.go: usually unchanged except possible scale/window tuning

Likely:

- game/constants/constants.go: window size values if changing tile dimensions

Optional later:

- game/models/render.go: if introducing explicit tile ids
- game/models/item.go and game/models/monster.go: if replacing glyph constants

## Window and tile sizing notes

Window dimensions in SDL are pixel dimensions.

If your logical grid is 100x30 and your art tiles are 16x16, a full-resolution window target is:

- Width: 1600 px
- Height: 480 px

You can also use SDL scaling to keep a smaller window while preserving crisp visuals.

## Fallback behavior (important)

Always keep a safe fallback sprite for unknown mappings.

Recommended behavior in GetImage:

- If rune key not found, use a blank tile or placeholder tile.
- Avoid hard failures when new symbols appear during development.

## Suggested data structure in tiles.go

Use a structure like:

- sprite sheet image handle
- tile width and tile height
- map from key to sprite rectangle

Key can start as rune only, then evolve to a struct key when needed.

## Performance and caching notes

gruid typically reuses rendered cell images, so this path is already efficient if GetImage returns consistent images for repeated cells.

Good practices:

- Load sprite sheet once at init
- Precompute rectangle lookup table
- Avoid per-call file IO or dynamic decoding

## Art pipeline recommendations

- Use one tileset style for visual consistency
- Keep transparent backgrounds in sprites
- Reserve a small debug tileset for development
- Keep a mapping reference table in source control

## Risks and mitigations

Risk: Several game objects currently share one rune.
Mitigation: Add secondary mapping key (style or explicit id).

Risk: Window size and tile size mismatch.
Mitigation: Recalculate constants and verify HUD/map fit at target resolution.

Risk: New symbols introduced later are unmapped.
Mitigation: Keep fallback tile and add mapping checks in tests.

## Implementation checklist

1. Add sprite loading in tiles.go.
2. Add rune-to-rect mapping table.
3. Replace font draw path in GetImage with sprite crop return.
4. Verify player, walls, floor, stairs, monsters, and common items render.
5. Tune SDL window dimensions and scale if needed.
6. Add fallback mapping for unknown symbols.
7. Optional: introduce secondary key or explicit tile ids.

## Definition of done for first milestone

- No font-rendered glyphs in gameplay view.
- Core entities and terrain show correct sprites.
- HUD and overlays still function.
- Build succeeds with -tags=sdl.
- No gameplay logic changes required for the migration.

## Future-proofing note

Even as combat, classes, and systems grow, this migration remains valid because it relies on a stable abstraction boundary: world state writes cells, tile manager draws images.
