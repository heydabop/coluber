package main

import (
	"github.com/nsf/termbox-go"
	"log"
	"math/rand"
	"strconv"
	"time"
)

const (
	ColorWall  = termbox.ColorRed
	ColorEmpty = termbox.ColorBlack
	ColorSnake = termbox.ColorGreen
	ColorFood  = termbox.ColorYellow
)

type Cell struct {
	X     int
	Y     int
	Clear bool
	Color termbox.Attribute
	Reachable bool
}

type Segment struct {
	X   int
	Y   int
	Dir int
}

func gameOver(snake []Segment, board [][]Cell) {
	for i := range snake {
		termbox.SetCell(snake[i].X, snake[i].Y, 0x0020, termbox.ColorBlack, termbox.ColorRed)
	}
	termbox.Flush()
	return
}

func renderScore(score uint64) {
	scoreStr := strconv.FormatUint(score, 10)
	for i := range scoreStr {
		termbox.SetCell(i, 0, rune(scoreStr[i]), termbox.ColorBlack, ColorWall)
	}
}

func initGame() ([]Segment, [][]Cell) {
	boardSizeY := 40
	boardSizeX := boardSizeY * 2
	termSizeX, termSizeY := termbox.Size()
	if termSizeY < boardSizeY {
		boardSizeY = termSizeY
	}
	if termSizeX < boardSizeX {
		boardSizeX = termSizeX
	}
	board := make([][]Cell, boardSizeY)
	for y := range board {
		board[y] = make([]Cell, boardSizeX)
		for x := range board[y] {
			if x == 0 || y == 0 || x == (boardSizeX)-1 || y == boardSizeY-1 {
				board[y][x] = Cell{x, y, false, ColorWall, false}
			} else {
				board[y][x] = Cell{x, y, true, ColorEmpty, false}
			}
		}
	}
	snake := make([]Segment, 7)
	midX := boardSizeX/2
	midY := boardSizeY/2
	for i := range snake {
		snake[i] = Segment{midX - i, midY, 1}
		board[midY][midX-i].Color = ColorSnake
		board[midY][midX-i].Clear = false
	}
	makeWalls(board)
	for _, row := range board {
		for _, cell := range row {
			termbox.SetCell(cell.X, cell.Y, 0x0020, termbox.ColorBlack, cell.Color)
		}
	}
	termbox.Flush()
	return snake, board
}

func makeWalls(board [][]Cell) {
	boardValid := false //set to false if sections of board get walled off
	oldBoard := make([][]Cell, len(board))
	copy(oldBoard, board)
	for !boardValid {
		for i := 0; i < 6; i++ {
			length := rand.Intn(25) + 7
			y := rand.Intn(len(board))
			x := rand.Intn(len(board[0]))
			dir := rand.Intn(4)
			for j := 0; j < length; j++ {
				if !(y >= 0 && y < len(board) && x >= 0 && x < len(board[0])) ||
					!board[y][x].Clear {
					break
				}
				board[y][x].Clear = false
				board[y][x].Color = ColorWall
				change := rand.Intn(10)
				if change >= 8 {
					if change == 9 {
						dir = (dir + 1) % 4
					} else {
						dir = (dir - 1) % 4
					}
				}
				switch dir {
				case 0:
					y -= 1
					break
				case 1:
					x += 1
					break
				case 2:
					y += 1
					break
				case 3:
					x -= 1
					break
				}
			}
		}
		if(!floodFill(board)) { //board has sections unreachable from start
			boardValid = false
			copy(board, oldBoard) //reset board
		} else {
			boardValid = true
		}
	}
}

func floodFill(board [][]Cell) bool {
	log.Println("floodFill")
	floodGrid := make([][]bool, len(board))
	for i := range floodGrid {
		floodGrid[i] = make([]bool, len(board[i]))
		for j := range floodGrid[i] {
			floodGrid[i][j] = false
		}
	}
	fill(len(board[0])/2 + 1, len(board)/2, board, floodGrid)
	for y := range board {
		for x := range board[y] {
			if board[y][x].Clear && !floodGrid[y][x] { //board space is clear but unaccesible from start
				log.Printf("ERROR AT %d, %d\n", x, y)
				return false
			}
		}
	}
	return true
}

func fill(x, y int, board [][]Cell, floodGrid [][]bool) {
	log.Printf("Checking %d, %d", x, y)
	if floodGrid[y][x] == true || !board[y][x].Clear {
		log.Println("Not true.")
		return
	}
	log.Println("True.")
	floodGrid[y][x] = true
	if y - 1 >= 0 {
		fill(x, y-1, board, floodGrid)
	}
	if y + 1 < len(board) {
		fill(x, y+1, board, floodGrid)
	}
	if x - 1 >= 0 {
		fill(x-1, y, board, floodGrid)
	}
	if x + 1 < len(board[y]) {
		fill(x+1, y, board, floodGrid)
	}
}

// Only the movement goroutine touches the snake, even when append reallocates it.
func waitForMove(snake []Segment, turns <-chan int, tick <-chan time.Time) bool {
	lastDir := snake[0].Dir
	for {
		select {
		case dir, ok := <-turns:
			if !ok {
				return false
			}
			if dir != (lastDir+2)%4 {
				snake[0].Dir = dir
			}
		case <-tick:
			return true
		}
	}
}

func moveSnake(snake []Segment, board [][]Cell, turns <-chan int, gameOverC chan<- bool) {
	defer close(gameOverC)
	score := uint64(0)
	renderScore(score)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	food := false
	for {
		if !food {
			randX := rand.Intn(len(board[0]))
			randY := rand.Intn(len(board))
			for !board[randY][randX].Clear {
				randX = rand.Intn(len(board[0]))
				randY = rand.Intn(len(board))
			}
			board[randY][randX].Clear = false
			board[randY][randX].Color = ColorFood
			termbox.SetCell(randX, randY, 0x0020, termbox.ColorBlack, ColorFood)
			food = true
		}
		for i := 0; i < len(snake); i++ {
			if i == len(snake)-1 {
				board[snake[i].Y][snake[i].X].Color = ColorEmpty
				board[snake[i].Y][snake[i].X].Clear = true
				termbox.SetCell(snake[i].X, snake[i].Y, 0x0020, termbox.ColorBlack, ColorEmpty)
			}
			switch snake[i].Dir {
			case 0:
				snake[i].Y -= 1
				break
			case 1:
				snake[i].X += 1
				break
			case 2:
				snake[i].Y += 1
				break
			case 3:
				snake[i].X -= 1
				break
			}
			if i == 0 {
				if !board[snake[0].Y][snake[0].X].Clear { //collision
					if board[snake[0].Y][snake[0].X].Color == ColorFood { //with food
						food = false
						newX := snake[len(snake)-1].X
						newY := snake[len(snake)-1].Y
						switch snake[len(snake)-1].Dir {
						case 0:
							newY += 1
							break
						case 1:
							newX -= 1
							break
						case 2:
							newY -= 1
							break
						case 3:
							newX += 1
							break
						}
						snake = append(snake, Segment{newX, newY, snake[len(snake)-1].Dir})
						board[newY][newX].Color = ColorSnake
						board[newY][newX].Clear = false
						score++
						renderScore(score)
					} else { //with wall
						switch snake[0].Dir { //undo move of head segment
						case 0:
							snake[0].Y += 1
							break
						case 1:
							snake[0].X -= 1
							break
						case 2:
							snake[0].Y -= 1
							break
						case 3:
							snake[0].X += 1
							break
						}
						gameOver(snake, board)
						return
					}
				}
				board[snake[0].Y][snake[0].X].Color = ColorSnake
				board[snake[0].Y][snake[0].X].Clear = false
				termbox.SetCell(snake[0].X, snake[0].Y, 0x0020, termbox.ColorBlack, ColorSnake)
			}
		}
		for j := len(snake) - 1; j > 0; j-- {
			snake[j].Dir = snake[j-1].Dir
		}
		termbox.Flush()
		if !waitForMove(snake, turns, ticker.C) {
			return
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())
	err := termbox.Init()
	if err != nil {
		log.Panicln(err)
	}
	defer termbox.Close()
	termbox.SetInputMode(termbox.InputEsc)

OutsideGameLoop:
	for {
		gameLoop()
		switch ev := termbox.PollEvent(); ev.Type {
		case termbox.EventKey:
			if ev.Ch != 0 { //letter key
				switch ev.Ch {
				case 'q':
					return
				case 'n':
					continue OutsideGameLoop
				}
			} else {
				switch ev.Key {
				case termbox.KeyCtrlC:
					return
				}
			}
		case termbox.EventError:
			log.Panic(ev.Err)
			break
		}
	}
}

func gameLoop() {
	snake, board := initGame()
	turns := make(chan int)
	defer close(turns)
	gameOverC := make(chan bool)
	go moveSnake(snake, board, turns, gameOverC)
	for {
		select {
		case <-gameOverC:
			return
		default:
		}
		ev := termbox.PollEvent()
		if ev.Type == termbox.EventError {
			log.Panic(ev.Err)
		}
		if ev.Type != termbox.EventKey {
			continue
		}
		var dir int
		switch {
		case ev.Key == termbox.KeyCtrlC:
			return
		case ev.Key == termbox.KeyArrowUp || ev.Ch == 'w':
			dir = 0
		case ev.Key == termbox.KeyArrowRight || ev.Ch == 'd':
			dir = 1
		case ev.Key == termbox.KeyArrowDown || ev.Ch == 's':
			dir = 2
		case ev.Key == termbox.KeyArrowLeft || ev.Ch == 'a':
			dir = 3
		default:
			continue
		}
		select {
		case turns <- dir:
		case <-gameOverC:
			return
		}
	}
}
