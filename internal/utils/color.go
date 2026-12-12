package utils

import "math"

// Convert a RGB color to grayscale that will be represented as a value from zero to one.
// Based on: ((float64(r) * 0.299) + (float64(g) * 0.587) + (float64(b) * 0.114)) / 255.0
func ColorToGrayscale(r, g, b uint8) float64 {
	return (rgbLumaLookup[r] + rgbLumaLookup[int(g)+256] + rgbLumaLookup[int(b)+512]) / 255.0
}

// Calculate the brightness of the RGB color that will be represented as a value from zero to one.
func GetColorBrightness(r, g, b uint8) float64 {
	luminance := rgbLinearLookup[r] + rgbLinearLookup[int(g)+256] + rgbLinearLookup[int(b)+512]
	if luminance <= 0.008856 {
		return luminance * 9.033
	}

	return (math.Cbrt(luminance)*116 - 16) * 0.01
}

// Calculate the approximation of the brightness of the RGB color that will be represented as a value from zero to one.
// Approximation error: max=3.071e-03 mean=1.555e-05
func GetColorBrightnessApprox(r, g, b uint8) float64 {
	l := rgbLinearLookup[r] + rgbLinearLookup[int(g)+256] + rgbLinearLookup[int(b)+512]
	if l <= 0.008856 {
		return l * 9.033
	}

	// NOTE: Quadratic function based approximation
	reg := (-0.358955950652834 * l * l) + (0.934309346877746 * l) + 0.414814427166639

	// NOTE: Unrolled Newton-Raphson
	regp2 := reg * reg
	reg = (2*reg + l/regp2) / 3

	regp2 = reg * reg
	reg = (2*reg + l/regp2) / 3

	regp2 = reg * reg
	reg = (2*reg + l/regp2) / 3

	return (reg*116 - 16) * 0.01
}

// Calculate the approximation of the brightness of the RGB color that will be represented as a value from zero to one.
// Approximation error: max=5.977e-08 mean=1.211e-08
func GetColorBrightnessApprox2(r, g, b uint8) float64 {
	l := rgbLinearLookup[r] + rgbLinearLookup[int(g)+256] + rgbLinearLookup[int(b)+512]
	if l <= 0.008856 {
		return l * 9.033
	}
	s := &cbrtSeg[(math.Float64bits(l)>>49)-cbrtSegBase]
	t := l - s[0]
	x := ((s[4]*t+s[3])*t+s[2])*t + s[1]

	x = (x*116 - 16) * 0.01
	if x < 0 {
		return 0
	} else if x > 1 {
		return 1
	}

	return x
}

// Calculate the difference between two RGB colors that will be represented as a value from zero to one using the mean of RGB components difference.
func GetColorDifference(aR, aG, aB, bR, bG, bB uint8) float64 {
	diff := 0

	if aR > bR {
		diff += int(aR - bR)
	} else {
		diff += int(bR - aR)
	}

	if aG > bG {
		diff += int(aG - bG)
	} else {
		diff += int(bG - aG)
	}

	if aB > bB {
		diff += int(aB - bB)
	} else {
		diff += int(bB - aB)
	}

	return float64(diff) / 765.0
}

// Perform a binary threshold on a given RGB color with specfied cutoff threshold and return a uint8 represented black or white color.
// The threshold arguments despit being a floating point number is also expected to be in the byte value range.
func BinaryThreshold(r, g, b uint8, t float64) bool {
	if rgbLumaLookup[r]+rgbLumaLookup[int(g)+256]+rgbLumaLookup[int(b)+512] < t {
		return false
	} else {
		return true
	}
}
