package main

import (
	"embed"
	"fmt"
	"io"
	"log"
	"path"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	camera "github.com/tducasse/ebiten-camera"
	"golang.org/x/image/colornames"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed assets
var EmbeddedAssets embed.FS

type cameraDemoGame struct {
	background     *ebiten.Image //the background image on disk
	displayedLevel *ebiten.Image //the world image: background + player
	cameraView     *camera.Camera
	player         player
	drawOps        ebiten.DrawImageOptions
	textOps        text.DrawOptions
	drawFont       *text.GoXFace
}

type player struct {
	pict *ebiten.Image
	x, y int
}

func (demo *cameraDemoGame) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyLeft) && demo.player.x > 100 {
		demo.player.x -= 5
	} else if ebiten.IsKeyPressed(ebiten.KeyRight) && demo.player.x < 1800 {
		demo.player.x += 5
	}
	if ebiten.IsKeyPressed(ebiten.KeyUp) && demo.player.y > 100 {
		demo.player.y -= 5
	} else if ebiten.IsKeyPressed(ebiten.KeyDown) && demo.player.y < 900 {
		demo.player.y += 5
	}
	return nil
}

func (demo *cameraDemoGame) Draw(screen *ebiten.Image) {
	//draw to the world at first
	//first draw background
	demo.drawOps.GeoM.Reset()
	demo.displayedLevel.DrawImage(demo.background, &demo.drawOps)
	//next draw player
	demo.drawOps.GeoM.Reset()
	demo.drawOps.GeoM.Translate(float64(demo.player.x), float64(demo.player.y))
	demo.displayedLevel.DrawImage(demo.player.pict, &demo.drawOps)

	//now move the camera to be over the player
	demo.cameraView.Follow.H = demo.player.y * 2
	demo.cameraView.Follow.W = demo.player.x * 2
	//finally draw to the screen
	demo.cameraView.Draw(demo.displayedLevel, screen)
	//Newly adding a first pass at an interface
	demo.textOps.GeoM.Reset()
	demo.textOps.GeoM.Translate(50, 50) //let's start the text in the upper left of the window
	demo.textOps.ColorScale.Reset()
	demo.textOps.ColorScale.ScaleWithColor(colornames.Wheat)
	info := fmt.Sprintf("Player is at %d, %d", demo.player.x, demo.player.y)
	text.Draw(screen, info, demo.drawFont, &demo.textOps)
}

func (demo *cameraDemoGame) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func main() {
	ebiten.SetWindowSize(800, 720)
	ourCamera := camera.Init(800, 720)
	backgroundImage := LoadEmbeddedImage("background", "BACKGROUND4.png")
	displayWorld := ebiten.NewImage(backgroundImage.Bounds().Dx(), backgroundImage.Bounds().Dy())
	fontFace := LoadFontEmbedded("Square-Black.ttf", 18)
	drawFace := text.NewGoXFace(fontFace)
	theplayer := player{
		pict: LoadEmbeddedImage("sprites", "player.png"),
		x:    100,
		y:    100,
	}
	game := &cameraDemoGame{
		background:     backgroundImage,
		displayedLevel: displayWorld,
		cameraView:     ourCamera,
		player:         theplayer,
		drawFont:       drawFace,
	}
	err := ebiten.RunGame(game)
	if err != nil {
		log.Fatal(err)
	}
}

func LoadEmbeddedImage(folderName string, imageName string) *ebiten.Image {
	embeddedFile, err := EmbeddedAssets.Open(path.Join("assets", folderName, imageName))
	if err != nil {
		log.Fatal("failed to load embedded image ", imageName, err)
	}
	ebitenImage, _, err := ebitenutil.NewImageFromReader(embeddedFile)
	if err != nil {
		fmt.Println("Error loading tile image:", imageName, err)
	}
	return ebitenImage
}

func LoadFontEmbedded(fontFile string, size float64) font.Face {
	fileHandle, err := EmbeddedAssets.Open(path.Join("assets", fontFile))
	if err != nil {
		log.Fatal(err)
	}
	fontData, err := io.ReadAll(fileHandle)
	if err != nil {
		log.Fatal(err)
	}
	ttFont, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal(err)
	}
	fontFace, err := opentype.NewFace(ttFont, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	return fontFace
}
