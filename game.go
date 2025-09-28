package main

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
			// check if there is water above this cell
			hasWaterAbove := y > 0 && g.State[y-1][x].volume > 0
			g.State[y][x].Draw(x, y, g.tileSize, hasWaterAbove)
		}
	}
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
					processWaterCell(x, y, &newState)
				}
			}
		}
	}

	// replace old state with new calculated state
	g.State = newState
}

func processWaterCell(x, y int, newState *[][]Droplet) {
	// try to flow downwards, as if by gravity (but not into obstacles)
	if y+1 < len(*newState) && !(*newState)[y+1][x].isObstacle {
		fill(&(*newState)[y][x], &(*newState)[y+1][x], 1.0, 0.5)
	}

	// if all water flowed down, no need to continue
	if (*newState)[y][x].volume == 0 {
		return
	}

	// if water can still flow down, don't try other directions yet
	if canFlowDown(x, y, newState) {
		return
	}

	// water spreads sideways when blocked below
	tryHorizontalFlow(x, y, newState)

	if (*newState)[y][x].volume > 0 {
		tryDiagonalFlow(x, y, newState)
	}
}

func canFlowDown(x, y int, state *[][]Droplet) bool {
	return y+1 < len(*state) && (*state)[y+1][x].volume < 1.0 && !(*state)[y+1][x].isObstacle
}

func tryDiagonalFlow(x, y int, state *[][]Droplet) {
	current := &(*state)[y][x]

	// flow diagonally down-right if space is available
	if x+1 < len((*state)[y]) && y+1 < len(*state) && (*state)[y+1][x+1].volume < 1.0 && !(*state)[y+1][x+1].isObstacle {
		fill(current, &(*state)[y+1][x+1], 1.0, 0.25)
	}

	// flow diagonally down-left if space is available
	if x > 0 && y+1 < len(*state) && (*state)[y+1][x-1].volume < 1.0 && !(*state)[y+1][x-1].isObstacle {
		fill(current, &(*state)[y+1][x-1], 1.0, 0.25)
	}
}

func tryHorizontalFlow(x, y int, state *[][]Droplet) {
	current := &(*state)[y][x]

	// only cascade if ther'es water below
	hasWaterBelow := y+1 < len(*state) && (*state)[y+1][x].volume > 0.5
	if !hasWaterBelow {
		return
	}

	// cascaded right - distribute to multiple cells
	for offset := 1; offset <= 3 && x+offset < len((*state)[y]); offset++ {
		target := &(*state)[y][x+offset]
		if target.volume < current.volume && !target.isObstacle {
			flowRate := (current.volume - target.volume) * 0.1 / float64(offset)
			fill(current, target, 1.0, flowRate)
		}
	}

	// cascade left - distribute to multiple cells
	for offset := 1; offset <= 3 && x-offset > 0; offset++ {
		target := &(*state)[y][x-offset]
		if target.volume < current.volume && !target.isObstacle {
			flowRate := (current.volume - target.volume) * 0.1 / float64(offset)
			fill(current, target, 1.0, flowRate)
		}
	}
}

// calculate how much more water a droplet can hold
func remainder(droplet Droplet, maxVolume float64) float64 {
	return maxVolume - droplet.volume
}

// fill transfers water between two droplets at a controlled rate
func fill(current, target *Droplet, maxVolume, flowRate float64) {
	// calculate how much water can be transferred
	transfer := remainder(*target, maxVolume)

	// limit transfer to the flow rate (prevents instant teleportation)
	if transfer > flowRate {
		transfer = flowRate
	}

	// move water from source to target
	current.volume -= transfer
	target.volume += transfer
}

func NewGame(width, height, tileSize int) *Game {
	// create a new game
	g := &Game{Width: width, Height: height, tileSize: tileSize}

	// create thew new game state
	// divide pixel dimensions by tile size to get grid size
	g.State = CreateGameState(g.Width/g.tileSize, g.Height/g.tileSize, tileSize)

	return g
}
