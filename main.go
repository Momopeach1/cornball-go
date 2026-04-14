package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/ui"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/models"
)

func main() {
	replay := flag.Bool("replay", false, "launch a replay of the session after it ends")
	debug := flag.Bool("debug", false, "enable debug mode and inject a testing inventory loadout")
	flag.Parse()

	gd := gruid.NewGrid(constants.ScreenWidth, constants.ScreenHeight)
	m := models.NewGame(gd)
	if *debug {
		m.DebugMode = true
	}

	cfg := gruid.AppConfig{
		Driver: driver,
		Model:  m,
	}
	var framebuf *bytes.Buffer
	if *replay {
		framebuf = &bytes.Buffer{}
		cfg.FrameWriter = framebuf
	}

	// define new application
	app := gruid.NewApp(cfg)

	// start application
	if err := app.Start(context.Background()); err != nil {
		driver.Close()
		log.Fatal(err)
	}

	if !*replay {
		return
	}

	// launch replay just after the previous session
	fd, err := gruid.NewFrameDecoder(framebuf)
	if err != nil {
		log.Fatal(err)
	}
	gd = gruid.NewGrid(constants.ScreenWidth, constants.ScreenHeight)
	rep := ui.NewReplay(ui.ReplayConfig{
		Grid:         gd,
		FrameDecoder: fd,
	})
	app = gruid.NewApp(gruid.AppConfig{
		Driver: driver,
		Model:  rep,
	})
	if err := app.Start(context.Background()); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println("Successful quit.")
	}
}
