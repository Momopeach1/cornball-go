//go:build sdl
// +build sdl

package main

import (
	"log"

	"codeberg.org/anaseto/gruid"
	sdl "codeberg.org/anaseto/gruid-sdl"
)

var driver gruid.Driver

func init() {
	t, err := getTileDrawer()
	if err != nil {
		log.Fatal(err)
	}
	ts := t.TileSize()
	log.Printf("TileSize=%dx%d", ts.X, ts.Y)
	dr := sdl.NewDriver(sdl.Config{
		TileManager: t,
	})
	dr.SetScale(1.0, 1.0)
	dr.PreventQuit()
	driver = dr
}
