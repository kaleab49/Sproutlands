package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 1000
	screenHeight = 480
)

var (
	running      = true
	bkgColor     = rl.NewColor(147, 211, 196, 255)
	grassSprite  rl.Texture2D
	playerSprite rl.Texture2D
	playerSrc    rl.Rectangle
	playerDest   rl.Rectangle
	playerSpeed  float32 = 1.5
	musicPaused  bool
	music        rl.Music
	cam          rl.Camera2D
	playerMoving bool
	playerDir    int
	playerUp     bool
	playerDown   bool
	playerRight  bool
	playerLeft   bool
	playerFrame  int
	tileDest     rl.Rectangle
	tileSrc      rl.Rectangle
	tileMap      []int
	SrcMap       []string
	mapW, mapH   int
	frameCount   int
)

func drawScene() {
	// rl.DrawTexture(grassSprite, 100, 50, rl.White)
	for i := 0; i < len(tileMap); i++ {
		if tileMap[i] != 0 {
			tileDest.X = tileDest.Width * float32(i%mapW)
			tileDest.Y = tileDest.Height * float32(i/mapW)
			tileSrc.X = tileSrc.Width * float32((tileMap[i]-1)%int(grassSprite.Width/int32(tileSrc.Width)))
			tileSrc.Y = tileSrc.Height * float32((tileMap[i]-1)/int(grassSprite.Width/int32(tileSrc.Width)))
			rl.DrawTexturePro(
				grassSprite,
				tileSrc,
				tileDest,
				rl.NewVector2(tileDest.Width, tileDest.Height),
				0,
				rl.White,
			)
		}
	}
	rl.DrawTexturePro(
		playerSprite,
		playerSrc,
		playerDest,
		rl.NewVector2(playerDest.Width/2, playerDest.Height/2),
		0,
		rl.White,
	)
}

func input() {
	playerMoving, playerUp, playerDown, playerLeft, playerRight = false, false, false, false, false
	if rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyUp) {
		playerUp = true
		playerMoving = true
		playerDir = 1
	}
	if rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyDown) {
		playerDown = true
		playerMoving = true
		playerDir = 0
	}
	if rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyLeft) {
		playerLeft = true
		playerMoving = true
		playerDir = 2
	}
	if rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyRight) {
		playerRight = true
		playerMoving = true
		playerDir = 3
	}
	if rl.IsKeyPressed(rl.KeyQ) {
		musicPaused = !musicPaused
	}
}

func update() {
	running = !rl.WindowShouldClose()
	playerSrc.X = playerSrc.Width * float32(playerFrame)
	if playerMoving {

		if playerUp {
			playerDest.Y -= playerSpeed
		}
		if playerDown {
			playerDest.Y += playerSpeed
		}
		if playerLeft {
			playerDest.X -= playerSpeed
		}
		if playerRight {
			playerDest.X += playerSpeed
		}
	}

	// FIXED: moving animates faster, idle animates slower
	if playerMoving {
		if frameCount%8 == 1 {
			playerFrame++
		}
	} else {
		if frameCount%45 == 1 {
			playerFrame++
		}
	}

	frameCount++

	// FIXED: frame reset applies to both idle & moving
	if playerFrame > 3 {
		playerFrame = 0
	}

	playerSrc.X = playerSrc.Width * float32(playerFrame)
	playerSrc.Y = playerSrc.Height * float32(playerDir)

	rl.UpdateMusicStream(music)
	if musicPaused {
		rl.PauseMusicStream(music)
	} else {
		rl.ResumeMusicStream(music)
	}

	cam.Target = rl.NewVector2(
		float32(playerDest.X-playerDest.Width/2),
		float32(playerDest.Y-playerDest.Height),
	)
}
func loadMap(mapFile string) {

	file, err := ioutil.ReadFile(mapFile)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	removeNewlines := strings.Replace(string(file), "\n", " ", -1)
	sliced := strings.Split(removeNewlines, " ")

	mapW = -1
	mapH = -1

	for i := 0; i < len(sliced); i++ {
		s, _ := strconv.ParseInt(sliced[i], 10, 64)
		m := int(s)
		if mapW == -1 {
			mapW = m

		} else if mapH == -1 {
			mapH = m
		} else {
			tileMap = append(tileMap, m)
		}
	}
	if len(tileMap) > mapW*mapH {
		tileMap = tileMap[:len(tileMap)-1]
	}

	// mapW = 5
	// mapH = 5
	// for i := 0; i < (mapW * mapH); i++ {
	// 	tileMap = append(tileMap, 1)
	// }
}

func init() {
	rl.InitWindow(screenWidth, screenHeight, "Sproutlands")
	rl.SetExitKey(0)
	rl.SetTargetFPS(60)
	grassSprite = rl.LoadTexture("./res/Tilesets/Grass.png")

	tileDest = rl.NewRectangle(0, 0, 16, 16)
	tileSrc = rl.NewRectangle(0, 0, 16, 16)

	playerSprite = rl.LoadTexture("./res/Characters/Basic Charakter Spritesheet.png")
	playerSrc = rl.NewRectangle(0, 0, 48, 48)
	playerDest = rl.NewRectangle(200, 200, 100, 100)
	rl.InitAudioDevice()
	music = rl.LoadMusicStream("./res/audio/music.mp3")
	rl.PlayMusicStream(music)
	cam = rl.NewCamera2D(
		rl.NewVector2(float32(screenWidth/2), float32(screenHeight/2)),
		rl.NewVector2(float32(playerDest.X-playerDest.Width/2), float32(playerDest.Y-playerDest.Height)),
		0.0,
		1.3,
	)

	loadMap("one.map")

}

func quit() {
	rl.UnloadTexture(playerSprite)
	rl.UnloadTexture(grassSprite)
	rl.UnloadMusicStream(music)
	rl.CloseAudioDevice()
	rl.CloseWindow()
}

func render() {
	rl.BeginDrawing()
	rl.ClearBackground(bkgColor)
	rl.BeginMode2D(cam)
	drawScene()
	rl.EndMode2D()
	rl.EndDrawing()
}

func main() {
	for running {
		input()
		update()
		render()
	}
	quit()
}
