package models

import (
	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

type Player struct {
	Pos    gruid.Point
	Fov    *rl.FOV
	HP     int
	MaxHP  int
	Atk    int
	Def    int
	Level  int
	XP     int
	NextXP int
}

// NewPlayer creates a new player with default stats.
func NewPlayer(pos gruid.Point, fov *rl.FOV) *Player {
	return &Player{
		Pos:    pos,
		Fov:    fov,
		HP:     20,
		MaxHP:  20,
		Atk:    5,
		Def:    1,
		Level:  1,
		XP:     0,
		NextXP: 10,
	}
}

// Rest recovers HP based on the player's Def stat and advances the monster turn.
// Recovery amount: 1 + Def, capped at MaxHP.
func (p *Player) Rest(game *Game) {
	if p.HP >= p.MaxHP {
		game.AddMessage("You are already at full health.")
		return
	}
	recover := 1 + p.Def
	p.HP = min(p.HP+recover, p.MaxHP)
	game.AddMessage("You rest and recover %d HP. (HP: %d/%d)", recover, p.HP, p.MaxHP)
	game.UpdateMonsters()
}

func (p *Player) MovePlayer(to gruid.Point, game *Game) {
	// Check for monster at target position - trigger combat instead of moving
	if mon, exists := game.MonsterPositions[to]; exists {
		p.Attack(mon, game)
		return
	}

	// Shift FOV range to center on new position
	rg := gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1)
	p.Fov.SetRange(rg.Add(to).Intersect(game.Mapgd.Range()))
	p.Pos = to

	// Update explored cells based on new FOV
	for _, fp := range p.Fov.SSCVisionMap(p.Pos, constants.MaxLOS, game.passable, false) {
		if utils.Distance(fp, p.Pos) > constants.MaxLOS {
			continue
		}
		c := game.Mapgd.At(fp)
		if !utils.Explored(c) {
			game.Mapgd.Set(fp, c|constants.Explored)
		}
	}

	game.UpdateMonsters()
}

func (p *Player) Attack(mon *Monster, game *Game) {
	damageToMonster := max(0, p.Atk-mon.Def)
	mon.HP -= damageToMonster
	game.AddMessage("%s took %d damage! (HP: %d)", mon.Type, damageToMonster, mon.HP)
	if mon.HP <= 0 {
		game.removeMonster(mon)
		return
	}

	// Monster retaliates
	damageToPlayer := max(0, mon.Atk-p.Def)
	p.HP -= damageToPlayer
	game.AddMessage("You took %d damage! (HP: %d)", damageToPlayer, p.HP)
	if p.HP <= 0 {
		game.AddMessage("You have been slain by the %s!", mon.Type)
		game.Dead = true
		game.KilledBy = mon.Type
	}
}
