package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Game struct {
	Width    int
	Height   int
	State    [][]Droplet // 2D grid of water droplets [y][x]
	tileSize int
}

func (g *Game) Draw() {
	// Loop through each cell and call the cells' Draw() method
	for y := range g.State {
		for x := 0; x < len(g.State[y]); x++ {
			g.State[y][x].Draw(x, y, g.tileSize)
		}
	}
}

type Droplet struct {
	volume float64 // how much water this cell containers (0.0 to 1.0)
	size   int
}

func (d *Droplet) Draw(x, y, tileSize int) {
	// convert grid coords to pixel coords
	pixelX := x * tileSize
	pixelY := y * tileSize

	if d.volume > 0 {
		// draw the blue water rect
		rl.DrawRectangle(int32(pixelX), int32(pixelY), int32(tileSize), int32(tileSize), rl.Blue)
	}
}

func NewGame(width, height, tileSize int) *Game {
	// create a new game
	g := &Game{Width: width, Height: height, tileSize: tileSize}

	// create thew new game state
	// divide pixel dimensions by tile size to get grid size
	g.State = CreateGameState(g.Width/g.tileSize, g.Height/g.tileSize, tileSize)

	return g
}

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

func (g *Game) Update() {
	// create a new state to avoid modifying the current state while reading it
	newState := CreateGameState(len(g.State[0]), len(g.State), g.tileSize)

	// copy current state to new state
	for y := range g.State {
		copy(newState[y], g.State[y])
	}

	// process the simulation from the bottom upwards
	for y := len(g.State) - 1; y >= 0; y-- {
		for x := range g.State[y] {
			// only process cells that contain water
			if g.State[y][x].volume > 0 {
				// check if we are at the bottom boundary
				if y+1 < len(g.State) {
					//processWaterCell(x, y, &newState)
				}
			}
		}
	}

	// replace old state with new calculated state
	g.State = newState
}

func main() {
	// set up the new game
	game := NewGame(800, 400, 10)

	// init raylib graphics window
	rl.InitWindow(int32(game.Width), int32(game.Height), "Water simulation")
	defer rl.CloseWindow()

	// create a single water droplet and add it to the screen
	droplet := Droplet{size: game.tileSize, volume: 1.0}
	game.State[30/game.tileSize][750/game.tileSize] = droplet

	// setup the fps rate
	rl.SetTargetFPS(20)

	// main loop
	for !rl.WindowShouldClose() {
		// begin to draw and set the background to black
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		// draw the game state
		game.Draw()

		rl.EndDrawing()
	}
}
