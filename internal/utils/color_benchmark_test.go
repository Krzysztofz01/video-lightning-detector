package utils

import (
	"math"
	"math/rand"
	"testing"
)

var sink float64

var colorToGrayscaleTestColors = [][3]uint8{
	{0, 0, 0},
	{255, 255, 255},
	{255, 0, 0},
	{0, 255, 0},
	{0, 0, 255},
	{255, 255, 0},
	{255, 0, 255},
	{0, 255, 255},
	{128, 128, 128},
	{64, 128, 192},
	{10, 20, 30},
	{50, 100, 150},
	{123, 45, 200},
	{17, 234, 91},
	{200, 150, 75},
}

func colorToGrayscaleNaive(x1, x2, x3 uint8) float64 {
	return ((float64(x1) * 0.299) +
		(float64(x2) * 0.587) +
		(float64(x3) * 0.114)) / 255.0
}

func BenchmarkColorToGrayscale(b *testing.B) {
	b.Run("Optimized", func(b *testing.B) {
		var result float64
		for i := 0; i < b.N; i++ {
			c := colorToGrayscaleTestColors[i%len(colorToGrayscaleTestColors)]
			result = ColorToGrayscale(c[0], c[1], c[2])
		}

		sink = result
	})

	b.Run("Naive", func(b *testing.B) {
		var result float64
		for i := 0; i < b.N; i++ {
			c := colorToGrayscaleTestColors[i%len(colorToGrayscaleTestColors)]
			result = colorToGrayscaleNaive(c[0], c[1], c[2])
		}

		sink = result
	})
}

var colorDifferenceTestColors = [][6]uint8{
	{0, 0, 0, 0, 0, 0},
	{255, 255, 255, 0, 0, 0},
	{255, 0, 0, 0, 255, 0},
	{0, 255, 0, 0, 0, 255},
	{0, 0, 255, 255, 255, 0},
	{128, 128, 128, 64, 64, 64},
	{10, 20, 30, 40, 50, 60},
	{123, 45, 200, 17, 234, 91},
	{200, 150, 75, 25, 100, 220},
	{255, 128, 64, 32, 16, 8},
}

func getColorDifferenceNaive(aR, aG, aB, bR, bG, bB uint8) float64 {
	rDiff := math.Abs(float64(aR) - float64(bR))
	gDiff := math.Abs(float64(aG) - float64(bG))
	bDiff := math.Abs(float64(aB) - float64(bB))

	return (rDiff + gDiff + bDiff) / (255.0 * 3.0)
}

func BenchmarkColorDifference(b *testing.B) {
	b.Run("Optimized", func(b *testing.B) {
		var result float64
		for i := 0; i < b.N; i++ {
			c := colorDifferenceTestColors[i%len(colorDifferenceTestColors)]

			result = GetColorDifference(
				c[0], c[1], c[2],
				c[3], c[4], c[5],
			)
		}

		sink = result
	})

	b.Run("Naive", func(b *testing.B) {
		var result float64
		for i := 0; i < b.N; i++ {
			c := colorDifferenceTestColors[i%len(colorDifferenceTestColors)]

			result = getColorDifferenceNaive(
				c[0], c[1], c[2],
				c[3], c[4], c[5],
			)
		}

		sink = result
	})
}

type brightnessFunc func(r, g, b uint8) float64

var brightnessFuncs = []struct {
	name string
	f    brightnessFunc
}{
	{"Exact_Precomputed+math.Cbrt", GetColorBrightness},
	{"Approx_Precomputed+SingleCubicPolynomialApprox+3NewtonRaphson", GetColorBrightnessApprox},
	{"Approx_Precomputed+FittedCubicPolynomialApprox", GetColorBrightnessApprox2},
}

func TestGetColorBrightnessErrorExhaustive(t *testing.T) {
	for _, f := range brightnessFuncs[1:] {
		var maxE, sum float64
		for c := range 1 << 24 {
			r, g, b := uint8(c>>16), uint8(c>>8), uint8(c)
			e := math.Abs(f.f(r, g, b) - GetColorBrightness(r, g, b))
			sum += e
			if e > maxE {
				maxE = e
			}
		}
		t.Logf("%-22s max=%.3e mean=%.3e\n", f.name, maxE, sum/(1<<24))
	}
}

func BenchmarkGetColorBrightness(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	px := make([]uint8, 3*4096)
	for i := range px {
		px[i] = uint8(rng.Intn(256))
	}

	for _, f := range brightnessFuncs {
		b.Run(f.name, func(b *testing.B) {
			var s float64
			for i := 0; i < b.N; i += 1 {
				// NOTE: Same as i % 4096 because 4096 is a ^2, then times 3 to get it in bytes (RGB)
				j := (i & 4095) * 3
				s += f.f(px[j], px[j+1], px[j+2])
			}
			sink = s
		})
	}
}
