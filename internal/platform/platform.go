package platform

import (
	"log"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

type Platform struct {
	sdlWindow   *sdl.Window
	sdlRenderer *sdl.Renderer
	sdlTexture  *sdl.Texture
}

func NewPlatform(title string, windowWidth int, windowHeight int, textureWidth int, textureHeight int) *Platform {
	sdl.Init(uint32(sdl.INIT_VIDEO))

	window, err := sdl.CreateWindow("Chip-8 Emulator", 0, 0, int32(windowWidth), int32(windowHeight), uint32(sdl.WINDOW_SHOWN))
	if err != nil {
		log.Fatal(err)
	}

	renderer, err := sdl.CreateRenderer(window, -1, uint32(sdl.RENDERER_ACCELERATED))
	if err != nil {
		log.Fatal(err)
	}

	texture, err := renderer.CreateTexture(uint32(sdl.PIXELFORMAT_RGBA8888), int(sdl.TEXTUREACCESS_STREAMING), int32(textureWidth), int32(textureHeight))

	if err != nil {
		log.Fatal(err)
	}

	return &Platform{
		sdlWindow:   window,
		sdlRenderer: renderer,
		sdlTexture:  texture,
	}
}

func (p *Platform) Destroy() {
	p.sdlTexture.Destroy()
	p.sdlRenderer.Destroy()
	p.sdlWindow.Destroy()
	sdl.Quit()
}

func (p *Platform) Update(buffer []uint32, pitch int) {
	var rect *sdl.Rect = nil
	buf := unsafe.Pointer(&buffer[0])
	p.sdlTexture.Update(rect, buf, pitch)
	err := p.sdlRenderer.Clear()
	if err != nil {
		log.Fatal(err)
	}
	p.sdlRenderer.Copy(p.sdlTexture, rect, rect)
	p.sdlRenderer.Present()
}

func (p *Platform) ProcessEvents(keys []uint8) bool {
	quit := false

	for event := sdl.PollEvent(); event != nil && !quit; event = sdl.PollEvent() {
		switch ev := event.(type) {
		case *sdl.QuitEvent:
			quit = true

		case *sdl.KeyboardEvent:
			// KEYDOWN or KEYUP
			if ev.Type == sdl.KEYDOWN {
				switch ev.Keysym.Sym {
				case sdl.K_ESCAPE:
					quit = true
				case sdl.K_x:
					keys[0] = 1
				case sdl.K_1:
					keys[1] = 1
				case sdl.K_2:
					keys[2] = 1
				case sdl.K_3:
					keys[3] = 1
				case sdl.K_q:
					keys[4] = 1
				case sdl.K_w:
					keys[5] = 1
				case sdl.K_e:
					keys[6] = 1
				case sdl.K_a:
					keys[7] = 1
				case sdl.K_s:
					keys[8] = 1
				case sdl.K_d:
					keys[9] = 1
				case sdl.K_z:
					keys[0xA] = 1
				case sdl.K_c:
					keys[0xB] = 1
				case sdl.K_4:
					keys[0xC] = 1
				case sdl.K_r:
					keys[0xD] = 1
				case sdl.K_f:
					keys[0xE] = 1
				case sdl.K_v:
					keys[0xF] = 1
				}
			} else if ev.Type == sdl.KEYUP {
				switch ev.Keysym.Sym {
				case sdl.K_x:
					keys[0] = 0
				case sdl.K_1:
					keys[1] = 0
				case sdl.K_2:
					keys[2] = 0
				case sdl.K_3:
					keys[3] = 0
				case sdl.K_q:
					keys[4] = 0
				case sdl.K_w:
					keys[5] = 0
				case sdl.K_e:
					keys[6] = 0
				case sdl.K_a:
					keys[7] = 0
				case sdl.K_s:
					keys[8] = 0
				case sdl.K_d:
					keys[9] = 0
				case sdl.K_z:
					keys[0xA] = 0
				case sdl.K_c:
					keys[0xB] = 0
				case sdl.K_4:
					keys[0xC] = 0
				case sdl.K_r:
					keys[0xD] = 0
				case sdl.K_f:
					keys[0xE] = 0
				case sdl.K_v:
					keys[0xF] = 0
				}
			}
		}
	}

	return quit
}
