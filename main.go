package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Line struct {
	start rl.Vector2
	length float32
	angle float32 
	thickness float32
	color rl.Color
}

const (
	WIDTH int32 = 900;
	HEIGHT int32 = 700;
)

func main() {
	rl.InitWindow(WIDTH, HEIGHT, "Fractal Tree")
	defer rl.CloseWindow()

	rl.SetTargetFPS(30)

	for !rl.WindowShouldClose() {
    	rl.BeginDrawing()
    	rl.ClearBackground(rl.Black)

		drawFractalTree(Line {
			start: rl.Vector2{
				X: float32(WIDTH / 2), 
				Y: float32(HEIGHT),
			},
			length: 200,
			angle: 0,
			thickness: 10,
			color: rl.RayWhite,
		})

    	rl.EndDrawing()
  	}
}

func drawFractalTree(line Line) {
	if (line.length <= 1) {
		return
	}

	end := getEndVector(line.start.X, line.start.Y, line.angle, line.length)
	
	rl.DrawLineEx(line.start, end, line.thickness, line.color)

	line.length *= 0.7;
	line.start = end;
	line.angle += 20;
	line.thickness *= 0.7;

	drawFractalTree(line)

	line.angle -= 40;

	drawFractalTree(line)
}

func getEndVector(x, y, angle, length float32) rl.Vector2 {
	return rl.Vector2 {
		X: float32(float64(x) + math.Sin(float64(angle * rl.Deg2rad)) * float64(length)), 
		Y: float32(float64(y) - math.Cos(float64(angle * rl.Deg2rad)) * float64(length)),
	}
}
