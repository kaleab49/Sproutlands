package main

import "github.com/gen2brain/raylib-go/raylib"

const (
	screenWidth  = 1000
	screenHeight = 480
)
var (
	running = true
	bkgColor = rl.NewColor(147, 211, 196, 255)
)
func input()  {}
func update() {

	running = !rl.WindowShouldClose()

}

func init(){
	rl.InitWindow(screenWidth, screenHeight, "My First Raylib-Go Game")
	rl.SetExitKey(0)
	rl.SetTargetFPS(60)
}

func quit(){
	rl.CloseWindow()

}

func render() {
	rl.BeginDrawing()
	rl.ClearBackground(bkgColor)
	drawScene()
	rl.EndDrawing()
}
func drawScene() {
}

func main() {

	for running {
		input()
		update()
		render()
	}
	quit()
}
