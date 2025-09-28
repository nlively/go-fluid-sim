package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Droplet struct {
	volume     float64 // how much water this cell containers (0.0 to 1.0)
	size       int
	isObstacle bool // is this cell an obstacle?
}

func (d *Droplet) Draw(x, y, tileSize int, hasWaterAbove bool) {
	// convert grid coords to pixel coords
	pixelX := x * tileSize
	pixelY := y * tileSize

	if d.isObstacle {
		// draw obstacle as brown recgtangle
		rl.DrawRectangle(int32(pixelX), int32(pixelY), int32(tileSize), int32(tileSize), rl.Brown)
	}

	if d.volume > 0 {
		// calculate visual height based on water volume
		// full volume (1.0) = full tile height, half volume (0.5) = half height
		height := int(float64(tileSize) * d.volume)

		// fill up from the bottom
		offsetY := tileSize - height

		// if water above, fill from the top instead
		if hasWaterAbove {
			offsetY = 0
		}

		// draw the blue water rect
		rl.DrawRectangle(int32(pixelX), int32(pixelY+offsetY), int32(tileSize), int32(tileSize), rl.Blue)
	}
}
