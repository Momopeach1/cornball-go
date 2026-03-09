package game

import (
	"math/rand"

	"codeberg.org/anaseto/gruid"
)

// GameMap represents the dungeon map
type GameMap struct {
	Width  int
	Height int
	Tiles  [][]Tile
}

// Tile represents a single map tile
type Tile struct {
	Rune     rune
	Walkable bool
	Explored bool
	Entity   *Entity
}

// TileType defines different tile types
type TileType int

const (
	TileFloor TileType = iota
	TileWall
	TileDoor
)

// NewGameMap creates a new game map
func NewGameMap(width, height int) *GameMap {
	gm := &GameMap{
		Width:  width,
		Height: height,
		Tiles:  make([][]Tile, height),
	}

	// Initialize tiles
	for y := 0; y < height; y++ {
		gm.Tiles[y] = make([]Tile, width)
		for x := 0; x < width; x++ {
			gm.Tiles[y][x] = Tile{
				Rune:     '.',
				Walkable: true,
				Explored: false,
			}
		}
	}

	// Generate dungeon layout
	gm.generateDungeon()

	return gm
}

// generateDungeon creates the dungeon layout
func (gm *GameMap) generateDungeon() {
	// Simple dungeon generation: create rooms and corridors
	// For now, create a basic layout with some walls

	// Create border walls
	for x := 0; x < gm.Width; x++ {
		gm.Tiles[0][x] = Tile{Rune: '#', Walkable: false}
		gm.Tiles[gm.Height-1][x] = Tile{Rune: '#', Walkable: false}
	}

	for y := 0; y < gm.Height; y++ {
		gm.Tiles[y][0] = Tile{Rune: '#', Walkable: false}
		gm.Tiles[y][gm.Width-1] = Tile{Rune: '#', Walkable: false}
	}

	// Add some random walls for variety
	for i := 0; i < (gm.Width*gm.Height)/20; i++ {
		x := rand.Intn(gm.Width-4) + 2
		y := rand.Intn(gm.Height-4) + 2
		gm.Tiles[y][x] = Tile{Rune: '#', Walkable: false}
	}
}

// IsWalkable checks if a position is walkable
func (gm *GameMap) IsWalkable(pos gruid.Point) bool {
	if pos.X < 0 || pos.X >= gm.Width || pos.Y < 0 || pos.Y >= gm.Height {
		return false
	}
	return gm.Tiles[pos.Y][pos.X].Walkable
}

// CanMoveTo checks if a position can be moved to (not blocked by entities)
func (gm *GameMap) CanMoveTo(pos gruid.Point, entity *Entity) bool {
	if !gm.IsWalkable(pos) {
		return false
	}

	tile := &gm.Tiles[pos.Y][pos.X]
	return tile.Entity == nil || tile.Entity.ID == entity.ID
}

// PlaceEntity places an entity on the map
func (gm *GameMap) PlaceEntity(entity *Entity) {
	// Remove from old position
	if entity.Position.X >= 0 && entity.Position.X < gm.Width &&
		entity.Position.Y >= 0 && entity.Position.Y < gm.Height {
		if gm.Tiles[entity.Position.Y][entity.Position.X].Entity == entity {
			gm.Tiles[entity.Position.Y][entity.Position.X].Entity = nil
		}
	}

	// Place at new position
	if gm.IsWalkable(entity.Position) {
		gm.Tiles[entity.Position.Y][entity.Position.X].Entity = entity
	}
}

// GetEntityAt returns the entity at a given position
func (gm *GameMap) GetEntityAt(pos gruid.Point) *Entity {
	if pos.X < 0 || pos.X >= gm.Width || pos.Y < 0 || pos.Y >= gm.Height {
		return nil
	}
	return gm.Tiles[pos.Y][pos.X].Entity
}

// SetExplored marks a tile as explored
func (gm *GameMap) SetExplored(pos gruid.Point) {
	if pos.X >= 0 && pos.X < gm.Width && pos.Y >= 0 && pos.Y < gm.Height {
		gm.Tiles[pos.Y][pos.X].Explored = true
	}
}
