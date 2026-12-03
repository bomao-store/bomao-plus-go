package security

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const captchaChars = "23456789abcdefghjkmnpqrstuvwxyz"

// RandomCaptchaText returns a lowercase captcha string.
func RandomCaptchaText(length int) string {
	var b strings.Builder
	for i := 0; i < length; i++ {
		b.WriteByte(captchaChars[rand.Intn(len(captchaChars))])
	}
	return b.String()
}

// DrawCaptcha renders text on a 130x48 PNG and returns a data URI.
func DrawCaptcha(text string) (string, error) {
	img := image.NewRGBA(image.Rect(0, 0, 130, 48))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{245, 245, 245, 255}}, image.Point{}, draw.Src)
	for i := 0; i < 6; i++ {
		line := color.RGBA{uint8(rand.Intn(200)), uint8(rand.Intn(200)), uint8(rand.Intn(200)), 255}
		drawLine(img, rand.Intn(130), rand.Intn(48), rand.Intn(130), rand.Intn(48), line)
	}
	face := basicfont.Face7x13
	startX := 16
	for i, ch := range text {
		col := color.RGBA{uint8(40 + rand.Intn(80)), uint8(20 + rand.Intn(80)), uint8(80 + rand.Intn(100)), 255}
		d := &font.Drawer{
			Dst:  img,
			Src:  image.NewUniform(col),
			Face: face,
			Dot:  fixed.P(startX+i*20, 30+rand.Intn(6)),
		}
		d.DrawString(string(ch))
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// DrawArithmetic renders an arithmetic expression and returns its answer.
func DrawArithmetic() (string, int, error) {
	a := rand.Intn(9) + 1
	b := rand.Intn(9) + 1
	expression := ""
	answer := 0
	switch rand.Intn(3) {
	case 0:
		expression = itoa(a) + " + " + itoa(b) + " = ?"
		answer = a + b
	case 1:
		if a < b {
			a, b = b, a
		}
		expression = itoa(a) + " - " + itoa(b) + " = ?"
		answer = a - b
	default:
		expression = itoa(a) + " x " + itoa(b) + " = ?"
		answer = a * b
	}
	img := image.NewRGBA(image.Rect(0, 0, 130, 48))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{245, 245, 245, 255}}, image.Point{}, draw.Src)
	for i := 0; i < 6; i++ {
		line := color.RGBA{uint8(rand.Intn(200)), uint8(rand.Intn(200)), uint8(rand.Intn(200)), 255}
		drawLine(img, rand.Intn(130), rand.Intn(48), rand.Intn(130), rand.Intn(48), line)
	}
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.RGBA{83, 29, 171, 255}),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(8, 32),
	}
	d.DrawString(expression)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", 0, err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), answer, nil
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 int, c color.Color) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	if x1 > x2 {
		sx = -1
	}
	sy := 1
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy
	for {
		img.Set(x1, y1, c)
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var digits []byte
	for v > 0 {
		digits = append([]byte{byte('0' + v%10)}, digits...)
		v /= 10
	}
	return string(digits)
}
