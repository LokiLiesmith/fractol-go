package main

import (
	"fmt"
	"image/color"
	"os"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func renderFractal(pixels []color.RGBA, view *View) {
	switch os.Args[1] {
	case "mandelbrot":
		renderMandelbrot(pixels, view)
	case "julia":
		fmt.Println(os.Args[1])
	case "ship":
		fmt.Println(os.Args[1])
	default:
		fmt.Println("Invalid Fractal")
		return
	}

}

type View struct {
	scale   float64
	offsetX float64
	offsetY float64
	maxIter int
}

func zoom(view *View) bool {
	wheel := rl.GetMouseWheelMove()
	if wheel == 0 {
		return false
	}
	oldScale := view.scale
	if wheel > 0 {
		view.scale *= 0.9
	} else {
		view.scale /= 0.9
	}

	mx := float64(rl.GetMousePosition().X) - float64(rl.GetScreenWidth()/2)
	my := float64(rl.GetScreenHeight()/2) - float64(rl.GetMousePosition().Y)

	view.offsetX += mx * (oldScale - view.scale)
	view.offsetY += my * (oldScale - view.scale)

	return true

}

func pan(view *View) bool {
	if !rl.IsMouseButtonDown(rl.MouseLeftButton) {
		return false
	}

	delta := rl.GetMouseDelta()
	if delta.X == 0 && delta.Y == 0 {
		return false
	}

	view.offsetX -= float64(delta.X) * view.scale
	view.offsetY += float64(delta.Y) * view.scale
	return true
}

func changeIterations(view *View) bool {
	if rl.IsKeyPressed(rl.KeyKpAdd) {
		view.maxIter += 50
		return true
	}
	if rl.IsKeyPressed(rl.KeyKpSubtract) && view.maxIter > 50 {
		view.maxIter -= 50
		return true
	}
	return false
}

func handleInput(view *View) bool {

	changed := false

	if zoom(view) {
		changed = true
	}
	if pan(view) {
		changed = true
	}
	if changeIterations(view) {
		changed = true
	}
	return changed
}

func worker(jobs chan int, done chan struct{}, pixels []color.RGBA, view View, width, height int) {
	for y := range jobs {
		renderRows(pixels, view, width, height, y, y+1)
	}
	done <- struct{}{}
}

func renderMandelbrot(pixels []color.RGBA, view *View) {
	width := rl.GetScreenWidth()
	height := rl.GetScreenHeight()

	workers := runtime.GOMAXPROCS(0)

	jobs := make(chan int)
	done := make(chan struct{})
	//spin up worker threads
	for range workers {
		go worker(jobs, done, pixels, *view, width, height)
	}
	//assign jobs by sending ys to the int channel
	for y := range height {
		jobs <- y
	}
	close(jobs)
	//wait for workers
	for range workers {
		<-done
	}
}

func renderRows(pixels []color.RGBA, view View, width, height, startY, endY int) {
	for y := startY; y < endY; y++ {
		for x := range width {
			cx := (float64(x)-float64(width/2))*view.scale - 0.5 + view.offsetX
			cy := (float64(height/2)-float64(y))*view.scale + view.offsetY

			c := complex(cx, cy)
			pixels[y*width+x] = calcMandelbrot(c, view.maxIter)
		}
	}
}

func calcMandelbrot(c complex128, maxIter int) rl.Color {
	z := complex(0, 0)

	for i := range maxIter {
		z = z*z + c
		if imag(z)*imag(z)+real(z)*real(z) > 4 {
			// shade := uint8(255 * (i + 1) / maxIter)
			shade := uint8(255 - 255*(i+1)/maxIter)
			// r := uint8((i * 9) % 256)
			// g := uint8((i * 13) % 256)
			// b := uint8((i * 7) % 256)

			return color.RGBA{shade / 12, shade / 3, shade / 3, 255}
			// return color.RGBA{r, g, b, 255}
		}
	}
	return rl.Black
}

func main() {

	fmt.Println(os.Args)

	if len(os.Args) < 2 {
		fmt.Println("Usage: ./fractol <mandelbrot | julia <x y> | ship>")
		return
	}

	//create window
	rl.InitWindow(1000, 1000, "Fractol")
	defer rl.CloseWindow()

	view := View{
		scale:   2.4 / float64(rl.GetScreenHeight()),
		offsetX: 0.0,
		offsetY: 0.0,
		maxIter: 100,
	}
	width := rl.GetScreenWidth()
	height := rl.GetScreenHeight()
	pixels := make([]color.RGBA, width*height)

	//create image buffer
	img := rl.GenImageColor(rl.GetScreenWidth(), rl.GetScreenHeight(), rl.Black)
	defer rl.UnloadImage(img)
	renderFractal(pixels, &view)

	//create texture
	texture := rl.LoadTextureFromImage(img)
	defer rl.UnloadTexture(texture)

	rl.UpdateTexture(texture, pixels)

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {

		if handleInput(&view) {
			renderFractal(pixels, &view)
			rl.UpdateTexture(texture, pixels)
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		rl.DrawTexture(texture, 0, 0, rl.White)
		rl.EndDrawing()
	}
	fmt.Println("Go go, fractol, go!")
}
