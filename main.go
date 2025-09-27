package main

import rl "github.com/gen2brain/raylib-go/raylib"

func CreateGameState(newWidth, newHeight, tileSize int) [][]Droplet {
	// create a new game state
	newState := make([][]Droplet, newHeight)

	// loop thorugh each row
	for y := range newHeight {
		// create the columns
		newState[y] = make([]Droplet, newWidth)

		// loop thorugh each cell and create a Droplet
		for x := range newState[y] {
			newState[y][x] = Droplet{size: tileSize}
		}
	}

	return newState
}

func CreateWaterGenerateor(x, y, tileSize int, state *[][]Droplet) {
	droplet := Droplet{size: tileSize, volume: 1.0}
	(*state)[y][x] = droplet
}

func main() {
	// set up the new game
	game := NewGame(800, 400, 10)

	// init raylib graphics window
	rl.InitWindow(int32(game.Width), int32(game.Height), "Water simulation")
	defer rl.CloseWindow()

	// create a single water droplet and add it to the screen
	droplet := Droplet{size: game.tileSize, volume: 1.0}
	game.State[100/game.tileSize][400/game.tileSize] = droplet

	// setup the fps rate
	rl.SetTargetFPS(20)

	// main loop
	for !rl.WindowShouldClose() {
		// begin to draw and set the background to black
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		// draw the game state
		game.Draw()

		// update the game state based on the rules
		game.Update()

		rl.EndDrawing()
	}
}
