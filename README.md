# Fractol-Go

Fractol-Go is an interactive fractal visualizer written in Go using
Raylib. Inspired by the original Fract-ol project at 42, this project
revisits fractal rendering with a focus on concurrency, parallel
computation, and the capabilities of Go.

<p align="center">
  <img src="screenshots/mandelbrot.png" width="800">
</p>

## Features

- Interactive Mandelbrot set visualization
- Mouse-centered zooming
- Click-and-drag navigation
- Adjustable iteration count
- Escape-time coloring
- Concurrent rendering using a worker pool
- Automatic worker count based on `GOMAXPROCS`
- Direct pixel-buffer manipulation
- Texture updates only when the view changes

## Getting Started

### Requirements

- Go 1.27.5 or compatible
- Platform-specific Raylib dependencies

### Installation

```bash
git clone https://github.com/LokiLiesmith/fractol-go.git
cd fractol-go
go mod download
```

### Build and Run

```bash
go build -o fractol .
./fractol mandelbrot
```

Alternatively, run directly without compiling a separate executable:

```bash
go run . mandelbrot
```

## Controls

| Input | Action |
|---|---|
| Scroll up | Zoom in |
| Scroll down | Zoom out |
| Left mouse button + drag | Pan |
| Numpad + | Increase iterations by 50 |
| Numpad - | Decrease iterations by 50 |
| Escape | Exit |

Increasing the iteration count reveals finer fractal details at the
cost of additional computation.

## The Mathematics

The Mandelbrot set is defined by the iterative equation:

$$
z_{n+1} = z_n^2 + c
$$

Starting with $z_0 = 0$, each pixel is mapped to a complex number $c$.

If the magnitude of $z$ exceeds 2, the sequence is considered to
have escaped. The number of iterations required to escape determines
the pixel's color.

Points that do not escape within the iteration limit are rendered black.

## Concurrent Rendering

Rather than calculating every pixel sequentially, Fractol-Go distributes
the rendering workload across a pool of goroutines.

```mermaid
flowchart TD
    A[Render Mandelbrot] --> B[Jobs Channel]
    B --> C[Worker 1]
    B --> D[Worker 2]
    B --> E[Worker N]
    C --> F[Shared Pixel Buffer]
    D --> F
    E --> F
    C --> G[Done Channel]
    D --> G
    E --> G
    G --> H[Wait for All Workers]
    H --> I[Update Texture]
    F --> I
    I --> J[Draw Frame]
```

Each worker receives a row index through the jobs channel, calculates
the corresponding pixels, and writes them into the shared pixel buffer.

Since workers operate on distinct rows, pixel writes do not require
mutex protection. Each worker also receives its own copy of the
current view configuration.

The main goroutine waits for every worker to finish before uploading
the completed pixel buffer to the texture.

## Project Goals

This project serves as a practical exploration of:

- Go's concurrency model
- Goroutines and channels
- Worker pool architecture
- Shared memory and synchronization
- Complex numbers and fractal mathematics
- Computer graphics and rendering optimization

## Roadmap

- [x] Mandelbrot set
- [x] Interactive zooming and panning
- [x] Adjustable iteration count
- [x] Concurrent worker pool
- [ ] Julia set
- [ ] Burning Ship fractal
<!-- - [ ] Multiple color palettes
- [ ] Performance benchmarking
- [ ] Arbitrary-precision deep zooming
- [ ] GPU-accelerated rendering -->

## Resources

- [Go](https://go.dev/)
- [Raylib](https://www.raylib.com/)
- [Raylib-Go](https://github.com/gen2brain/raylib-go)
- [A Tour of Go — Concurrency](https://go.dev/tour/concurrency/1)

## License

This project is distributed under the [MIT License](LICENSE).

---

*Go go, Fractol, go!*