package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/ioutil"
	"log"
	"path/filepath"
	"sync"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

var (
	white  = &color.RGBA{255, 255, 255, 255}
	green  = &color.RGBA{62, 158, 62, 255}
	red    = &color.RGBA{181, 26, 40, 255}
	black  = &color.RGBA{0, 0, 0, 255}
	bgCol  = &color.RGBA{0, 0, 0, 255} 
)

const (
	width  = 72
	height = 72
)

// DrawTile renders the tile with server title and status circles
func DrawTile(title string, greenCount, redCount int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// Fill background
	draw.Draw(img, img.Bounds(), &image.Uniform{bgCol}, image.Point{}, draw.Src)

	// Draw Title (Centered, Top)
	drawLabel(&Label{
		text:     title,
		fontName: "Muli-ExtraBold.ttf",
		fontSize: 15, // Reduced from 16
		y:        18, // Move up slightly
		center:   true,
		clr:      white,
	}, img)

	// Draw Green Row (Middle) - Circle + Count
	// Circle Center (20, 38)
	drawCircle(img, 20, 38, 7, green)
	drawLabel(&Label{
		text:     fmt.Sprintf("%d", greenCount),
		fontName: "Lato-Bold.ttf",
		fontSize: 14,
		x:        35, // To right of circle
		y:        43, 
		center:   false, 
		clr:      white,
	}, img)

	// Draw Red Row (Bottom) - Circle + Count
	// Circle Center (20, 58)
	drawCircle(img, 20, 58, 7, red)
	drawLabel(&Label{
		text:     fmt.Sprintf("%d", redCount),
		fontName: "Lato-Bold.ttf",
		fontSize: 14,
		x:        35,
		y:        63,
		center:   false,
		clr:      white,
	}, img)

	return EncodePNG(img)
}

// DrawErrorTile renders a tile with a Red X indicating failure
func DrawErrorTile(title string) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// Fill background
	draw.Draw(img, img.Bounds(), &image.Uniform{bgCol}, image.Point{}, draw.Src)

	// Draw Title (Centered, Top)
	drawLabel(&Label{
		text:     title,
		fontName: "Muli-ExtraBold.ttf",
		fontSize: 15,
		y:        18,
		center:   true,
		clr:      white,
	}, img)

	// Draw Big Red X
	drawLabel(&Label{
		text:     "X", 
		fontName: "Muli-ExtraBold.ttf",
		fontSize: 45,
		y:        65, 
		center:   true,
		clr:      red,
	}, img)

	return EncodePNG(img)
}

func drawCircle(img *image.RGBA, x, y, r int, c *color.RGBA) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				img.Set(x+dx, y+dy, c)
			}
		}
	}
}

// Reuse font loading logic from ticker-stream
// ... (Copied helpers below)

type fpair struct {
	fontName string
	fontSize float64
}

type Label struct {
	text     string
	y        uint
	x        uint
	fontName string
	fontSize float64
	center   bool
	clr      *color.RGBA
}

type singleshared struct {
	fonts  map[string]*truetype.Font
	faces  map[fpair]font.Face
	pngEnc *png.Encoder
	pngBuf *bytes.Buffer
}

var sharedinstance *singleshared
var once sync.Once

func shared() *singleshared {
	once.Do(func() {
		sharedinstance = &singleshared{
			pngEnc: &png.Encoder{
				CompressionLevel: png.NoCompression,
			},
			pngBuf: bytes.NewBuffer(make([]byte, 0, 15697)),
		}
		sharedinstance.fonts = make(map[string]*truetype.Font)
		sharedinstance.faces = make(map[fpair]font.Face)
	})
	return sharedinstance
}

func (ss *singleshared) face(fontName string, fontSize float64) font.Face {
	if face, ok := ss.faces[fpair{fontName, fontSize}]; ok {
		return face
	}

	// For Plugin: Fonts are in the fonts/ subdirectory relative to the binary
	// Try multiple possible locations
	possiblePaths := []string{
		filepath.Join("fonts", fontName),
		filepath.Join("/home/nato/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/fonts", fontName),
		filepath.Join("com.nato.dockermonitor.sdPlugin", "fonts", fontName),
	}

	var fontData []byte
	var err error
	fontPath := ""

	for _, path := range possiblePaths {
		fontData, err = ioutil.ReadFile(path)
		if err == nil {
			fontPath = path
			log.Printf("Loaded font from: %s", fontPath)
			break
		}
	}

	if err != nil {
		log.Printf("Failed to load font %s from any location: %v", fontName, err)
		return nil
	}

	parsedFont, err := truetype.Parse(fontData)
	if err != nil {
		log.Fatal("failed to parse font")
	}
	ss.fonts[fontName] = parsedFont

	face := truetype.NewFace(parsedFont, &truetype.Options{Size: fontSize, DPI: 72})
	ss.faces[fpair{fontName, fontSize}] = face

	return face
}

func unfix(x fixed.Int26_6) float64 {
	const shift, mask = 6, 1<<6 - 1
	if x >= 0 {
		return float64(x>>shift) + float64(x&mask)/64
	}
	x = -x
	if x >= 0 {
		return -(float64(x>>shift) + float64(x&mask)/64)
	}
	return 0
}

func drawLabel(l *Label, img *image.RGBA) {
	shared := shared()
	lines := []string{l.text} // Simplified for now (single line)
	curY := l.y
	face := shared.face(l.fontName, l.fontSize)
	if face == nil {
		log.Printf("ERROR: Font face is nil for %s at size %f", l.fontName, l.fontSize)
		return
	}
	log.Printf("Drawing label: '%s' at y=%d with font %s", l.text, l.y, l.fontName)

	for _, line := range lines {
		var lwidth float64
		for _, x := range line {
			awidth, ok := face.GlyphAdvance(rune(x))
			if ok != true {
				log.Printf("drawLabel: Failed to GlyphAdvance for char '%c'", x)
				return
			}
			lwidth += unfix(awidth)
		}

		lx := float64(l.x)
		if l.center {
			lx = (float64(width) / 2.) - (lwidth / 2.)
		}

		log.Printf("Drawing text '%s' at position (%.2f, %d), color=RGBA(%d,%d,%d,%d)",
			line, lx, curY, l.clr.R, l.clr.G, l.clr.B, l.clr.A)

		point := fixed.Point26_6{X: fixed.Int26_6(lx * 64), Y: fixed.Int26_6(curY * 64)}

		d := &font.Drawer{
			Dst:  img,
			Src:  image.NewUniform(l.clr),
			Face: face,
			Dot:  point,
		}
		d.DrawString(line)
		log.Printf("Finished drawing text '%s'", line)
	}
}

func EncodePNG(img *image.RGBA) ([]byte, error) {
	bak := append(img.Pix[:0:0], img.Pix...)
	shared := shared()
	err := shared.pngEnc.Encode(shared.pngBuf, img)
	if err != nil {
		return nil, err
	}
	img.Pix = bak
	bts := shared.pngBuf.Bytes()
	shared.pngBuf.Reset()
	return bts, nil
}
