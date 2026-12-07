package convertor

import (
	"image"
	"image/color"
	"math"
	"runtime"
)

func grayScale(r, g, b uint32) float64 {
	return float64(r+g+b) / (3 * 65535)
}

func toGrayScale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	result := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := img.At(x, y)
			r, g, b, _ := pixel.RGBA()
			gray := grayScale(r, g, b)
			result.SetGray(x, y, color.Gray{Y: uint8(gray * 255)})
		}
	}
	return result
}

func averageGray(img *image.Gray, cell image.Rectangle) uint8 {
	var sum uint64
	for y := cell.Min.Y; y < cell.Max.Y; y += 1 {
		for x := cell.Min.X; x < cell.Max.X; x += 1 {
			sum += uint64(img.GrayAt(x, y).Y)
		}
	}
	count := cell.Dx() * cell.Dy()
	return uint8(sum / uint64(count))
}

func WorkerCount(n int) int {
	if n <= 1 {
		return 1
	}
	return min(runtime.GOMAXPROCS(0), max(1, int(math.Log10(float64(n)))))
}
