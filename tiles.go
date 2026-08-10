//go:build sdl || js
// +build sdl js

package main

import (
	"image"
	"image/color"

	"github.com/Momopeach1/cornball-go/game/constants"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/tiles"
)

func getTileDrawer() (*TileDrawer, error) {
	t := &TileDrawer{}
	var err error
	// We get a monospace font TTF.
	font, err := opentype.Parse(gomono.TTF)
	if err != nil {
		return nil, err
	}
	// We retrieve a font face.
	face, err := opentype.NewFace(font, &opentype.FaceOptions{
		Size: 12,
		DPI:  96,
	})
	if err != nil {
		return nil, err
	}
	// We create a new drawer for tiles using the previous face. Note that
	// if more than one face is wanted (such as an italic or bold variant),
	// you would have to create drawers for thoses faces too, and then use
	// the relevant one accordingly in the GetImage method.
	t.drawer, err = tiles.NewDrawer(face)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// Tile implements TileManager.
type TileDrawer struct {
	drawer *tiles.Drawer
}

func (t *TileDrawer) GetImage(c gruid.Cell) image.Image {
	// we use some selenized colors
	fg := image.NewUniform(color.RGBA{0xad, 0xbc, 0xbc, 255})
	bg := image.NewUniform(color.RGBA{0x18, 0x49, 0x56, 255})
	switch c.Style.Fg {
	case constants.ColorPlayer:
		fg = image.NewUniform(color.RGBA{0x46, 0x95, 0xf7, 255})
	case constants.ColorLOS:
		fg = image.NewUniform(color.RGBA{0xdb, 0xb3, 0x2d, 255})
	case constants.ColorNPC:
		fg = image.NewUniform(color.RGBA{0x75, 0xb9, 0x38, 255})
	case constants.ColorChampion:
		fg = image.NewUniform(color.RGBA{0xed, 0x48, 0x48, 255})
	case constants.ColorGrass:
		fg = image.NewUniform(color.RGBA{0x4e, 0x9a, 0x06, 255})
	case constants.ColorTree:
		fg = image.NewUniform(color.RGBA{0x2e, 0x6a, 0x04, 255})
	case constants.ColorDungeonEnt:
		fg = image.NewUniform(color.RGBA{0x8a, 0x5c, 0x2e, 255})
	case constants.ColorStone:
		fg = image.NewUniform(color.RGBA{0x7a, 0x7a, 0x6e, 255})
	}
	switch c.Style.Bg {
	case constants.ColorDark:
		bg = image.NewUniform(color.RGBA{0x10, 0x3c, 0x48, 255})
	}
	switch c.Style.Attrs {
	case constants.AttrReverse:
		fg, bg = bg, fg
	}
	return t.drawer.Draw(c.Rune, fg, bg)
}

func (t *TileDrawer) TileSize() gruid.Point {
	return t.drawer.Size()
}
