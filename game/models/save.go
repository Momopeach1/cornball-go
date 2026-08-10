package models

import (
	"encoding/gob"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/paths"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
)

const runSaveVersion = 2

// SerializedGrid is a portable encoding of rl.Grid (which has unexported fields).
type SerializedGrid struct {
	W, H  int
	Cells []rl.Cell
}

// SavedFloorState is the serializable form of FloorState.
// MonsterPositions is omitted and rebuilt on load from Monsters.
type SavedFloorState struct {
	Mapgd      SerializedGrid
	Monsters   []*Monster
	FloorItems map[gruid.Point]*Item
	NPCs       []*NPC
}

// RunSave is the on-disk representation of an in-progress run.
type RunSave struct {
	Version        int
	Floor          int
	MonstersKilled int
	EchosThisRun   int
	Player         *Player
	FloorCache     map[int]*SavedFloorState
	StairLinks     map[StairEndpoint]StairEndpoint
	EntryStair     rl.Cell
	EntryPos       gruid.Point
	UseEntryPos    bool
	Messages       []string
	Creation       CharCreation
}

func gridToSerial(g rl.Grid) SerializedGrid {
	sz := g.Size()
	cells := make([]rl.Cell, sz.X*sz.Y)
	for y := 0; y < sz.Y; y++ {
		for x := 0; x < sz.X; x++ {
			cells[y*sz.X+x] = g.At(gruid.Point{X: x, Y: y})
		}
	}
	return SerializedGrid{W: sz.X, H: sz.Y, Cells: cells}
}

func serialToGrid(s SerializedGrid) rl.Grid {
	g := rl.NewGrid(s.W, s.H)
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			idx := y*s.W + x
			if idx < len(s.Cells) {
				g.Set(gruid.Point{X: x, Y: y}, s.Cells[idx])
			}
		}
	}
	return g
}

func runSavePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cornball-go", "run.gob"), nil
}

func RunSaveExists() bool {
	p, err := runSavePath()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

func DeleteRunSave() error {
	p, err := runSavePath()
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// SaveRun serializes the current run state to disk.
func SaveRun(m *Game) error {
	m.cacheCurrentFloor()

	serialCache := make(map[int]*SavedFloorState, len(m.FloorCache))
	for floor, state := range m.FloorCache {
		serialCache[floor] = &SavedFloorState{
			Mapgd:      gridToSerial(state.Mapgd),
			Monsters:   state.Monsters,
			FloorItems: state.FloorItems,
			NPCs:       state.NPCs,
		}
	}

	// rl.FOV has unexported fields — nil it before encoding, restore after.
	savedFov := m.Player.Fov
	m.Player.Fov = nil

	rs := RunSave{
		Version:        runSaveVersion,
		Floor:          m.Floor,
		MonstersKilled: m.MonstersKilled,
		EchosThisRun:   m.EchosThisRun,
		Player:         m.Player,
		FloorCache:     serialCache,
		StairLinks:     m.StairLinks,
		EntryStair:     m.EntryStair,
		EntryPos:       m.EntryPos,
		UseEntryPos:    m.UseEntryPos,
		Messages:       m.LogPanel.Messages,
		Creation:       m.Creation,
	}

	m.Player.Fov = savedFov

	p, err := runSavePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer f.Close()

	return gob.NewEncoder(f).Encode(rs)
}

// LoadRun deserializes a saved run into the provided Game (which must already have Grid set).
func LoadRun(m *Game) error {
	p, err := runSavePath()
	if err != nil {
		return err
	}
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()

	var rs RunSave
	if err := gob.NewDecoder(f).Decode(&rs); err != nil {
		return err
	}
	if rs.Version != runSaveVersion {
		return fmt.Errorf("incompatible save version %d (expected %d)", rs.Version, runSaveVersion)
	}

	m.Floor = rs.Floor
	m.MonstersKilled = rs.MonstersKilled
	m.EchosThisRun = rs.EchosThisRun
	m.RunEnded = false
	m.Player = rs.Player
	m.StairLinks = rs.StairLinks
	m.EntryStair = rs.EntryStair
	m.EntryPos = rs.EntryPos
	m.UseEntryPos = rs.UseEntryPos
	m.Creation = rs.Creation
	m.Mode = GameModePlaying
	m.DirtyRun = false

	m.LogPanel = NewLogPanel()
	if len(rs.Messages) > 0 {
		m.LogPanel.Messages = rs.Messages
	}

	// Restore floor cache; rebuild MonsterPositions from the Monsters slice.
	m.FloorCache = make(map[int]*FloorState, len(rs.FloorCache))
	for floor, saved := range rs.FloorCache {
		fs := &FloorState{
			Mapgd:      serialToGrid(saved.Mapgd),
			Monsters:   saved.Monsters,
			FloorItems: saved.FloorItems,
			NPCs:       saved.NPCs,
		}
		fs.MonsterPositions = make(map[gruid.Point]*Monster, len(saved.Monsters))
		for _, mon := range saved.Monsters {
			fs.MonsterPositions[mon.Pos] = mon
		}
		fs.NPCPositions = make(map[gruid.Point]*NPC, len(saved.NPCs))
		for _, npc := range saved.NPCs {
			fs.NPCPositions[npc.Pos] = npc
		}
		m.FloorCache[floor] = fs
	}

	cur, ok := m.FloorCache[m.Floor]
	if !ok {
		return fmt.Errorf("save missing data for floor %d", m.Floor)
	}
	m.Mapgd = cur.Mapgd
	m.Monsters = cur.Monsters
	m.MonsterPositions = cur.MonsterPositions
	m.FloorItems = cur.FloorItems
	m.NPCs = cur.NPCs
	m.NPCPositions = cur.NPCPositions

	// Rebuild non-serializable runtime state.
	m.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	m.Pr = paths.NewPathRange(m.Mapgd.Range())

	fov := rl.NewFOV(gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1))
	m.Fov = fov
	m.Player.Fov = fov

	m.placePlayer(m.Player.Pos)
	m.updateCamera()

	return nil
}
