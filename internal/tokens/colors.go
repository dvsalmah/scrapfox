package tokens

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type RGB struct {
	R, G, B float64
}
type XYZ struct {
	X, Y, Z float64
}

type Lab struct {
	L, A, B float64
}

var rgbFuncRe = regexp.MustCompile(`^rgb\(\s*(\d+(?:\.\d+)?)\s*,\s*(\d+(?:\.\d+)?)\s*,\s*(\d+(?:\.\d+)?)\s*\)$`)

func ParseColor(raw string) (RGB, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(s, "#") {
		hex := strings.TrimPrefix(s, "#")
		switch len(hex) {
		case 3:
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		case 8:
			hex = hex[:6]
		case 6:
			// valid as is
		default:
			return RGB{}, fmt.Errorf("invalid hex color %q", raw)
		}

		val, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			return RGB{}, fmt.Errorf("invalid hex color %q: %w", raw, err)
		}
		return RGB{
			R: float64((val >> 16) & 0xFF),
			G: float64((val >> 8) & 0xFF),
			B: float64(val & 0xFF),
		}, nil
	}

	if m := rgbFuncRe.FindStringSubmatch(s); m != nil {
		r, err1 := strconv.ParseFloat(m[1], 64)
		g, err2 := strconv.ParseFloat(m[2], 64)
		b, err3 := strconv.ParseFloat(m[3], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			return RGB{}, fmt.Errorf("invalid rgb color %q", raw)
		}
		if r > 255 || g > 255 || b > 255 {
			return RGB{}, fmt.Errorf("nilai rgb di luar rentang 0-255: %q", raw)
		}
		return RGB{R: r, G: g, B: b}, nil
	}

	return RGB{}, fmt.Errorf("unsupported color format %q", raw)
}

func linearizeChannel(v float64) float64 {
	c := v / 255.0
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func RGBToXYZ(c RGB) XYZ {
	r := linearizeChannel(c.R) * 100.0
	g := linearizeChannel(c.G) * 100.0
	b := linearizeChannel(c.B) * 100.0

	return XYZ{
		X: r*0.4124564 + g*0.3575761 + b*0.1804375,
		Y: r*0.2126729 + g*0.7151522 + b*0.0721750,
		Z: r*0.0193339 + g*0.1191920 + b*0.9503041,
	}
}

func labPivot(t float64) float64 {
	const delta = 6.0 / 29.0
	if t > delta*delta*delta {
		return math.Cbrt(t)
	}
	return t/(3.0*delta*delta) + 4.0/29.0
}

func XYZToLab(c XYZ) Lab {
	const (
		xn = 95.047
		yn = 100.0
		zn = 108.883
	)

	fx := labPivot(c.X / xn)
	fy := labPivot(c.Y / yn)
	fz := labPivot(c.Z / zn)

	return Lab{
		L: 116.0*fy - 16.0,
		A: 500.0 * (fx - fy),
		B: 200.0 * (fy - fz),
	}
}

// Euclidean distance
func DeltaE76(a, b Lab) float64 {
	dl := a.L - b.L
	da := a.A - b.A
	db := a.B - b.B
	return math.Sqrt(dl*dl + da*da + db*db)
}
