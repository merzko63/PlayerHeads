package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	tlSkinURL  = "https://auth.tlauncher.org/skin/fileservice/skins/skin_%s.png"
	tlCloakURL = "http://auth.tlauncher.org/skin/fileservice/cloaks/cloak_%s.png"
	elyProfile = "https://authserver.ely.by/api/users/profiles/minecraft/%s"
	elySession = "https://authserver.ely.by/session/profile/%s"
	msProfile  = "https://api.mojang.com/users/profiles/minecraft/%s"
	msSession  = "https://sessionserver.mojang.com/session/minecraft/profile/%s?unsigned=false"
)

var skinHTTP = &http.Client{Timeout: 5 * time.Second}

func fetch(ctx context.Context, url string) ([]byte, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false
	}
	resp, err := skinHTTP.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil || len(b) == 0 {
		return nil, false
	}
	return b, true
}

func fetchTL(name string) ([]byte, []byte, bool) {
	ctx := context.Background()
	skin, sok := fetch(ctx, sprintf(tlSkinURL, name))
	cloak, cok := fetch(ctx, sprintf(tlCloakURL, name))
	if !sok && !cok {
		return nil, nil, false
	}
	return skin, cloak, true
}

func fetchEly(name string) ([]byte, []byte, bool) {
	ctx := context.Background()
	prof, ok := fetch(ctx, sprintf(elyProfile, name))
	if !ok {
		return nil, nil, false
	}
	var p struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(prof, &p) != nil || p.ID == "" {
		return nil, nil, false
	}
	sess, ok := fetch(ctx, sprintf(elySession, p.ID))
	if !ok {
		return nil, nil, false
	}
	var s struct {
		Properties []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"properties"`
	}
	if json.Unmarshal(sess, &s) != nil {
		return nil, nil, false
	}
	var skin, cloak []byte
	for _, prop := range s.Properties {
		if prop.Name != "textures" {
			continue
		}
		dec, err := base64.StdEncoding.DecodeString(prop.Value)
		if err != nil {
			continue
		}
		var t struct {
			Textures struct {
				Skin struct {
					URL string `json:"url"`
				} `json:"SKIN"`
				Cape struct {
					URL string `json:"url"`
				} `json:"CAPE"`
			} `json:"textures"`
		}
		if json.Unmarshal(dec, &t) != nil {
			continue
		}
		if t.Textures.Skin.URL != "" {
			if b, ok := fetch(ctx, t.Textures.Skin.URL); ok {
				skin = b
			}
		}
		if t.Textures.Cape.URL != "" {
			if b, ok := fetch(ctx, t.Textures.Cape.URL); ok {
				cloak = b
			}
		}
	}
	if skin == nil && cloak == nil {
		return nil, nil, false
	}
	return skin, cloak, true
}

func fetchMS(name string) ([]byte, []byte, bool) {
	ctx := context.Background()
	prof, ok := fetch(ctx, sprintf(msProfile, name))
	if !ok {
		return nil, nil, false
	}
	var p struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(prof, &p) != nil || p.ID == "" {
		return nil, nil, false
	}
	sess, ok := fetch(ctx, sprintf(msSession, p.ID))
	if !ok {
		return nil, nil, false
	}
	var s struct {
		Properties []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"properties"`
	}
	if json.Unmarshal(sess, &s) != nil {
		return nil, nil, false
	}
	var skin, cloak []byte
	for _, prop := range s.Properties {
		if prop.Name != "textures" {
			continue
		}
		dec, err := base64.StdEncoding.DecodeString(prop.Value)
		if err != nil {
			continue
		}
		var t struct {
			Textures struct {
				Skin struct {
					URL string `json:"url"`
				} `json:"SKIN"`
				Cape struct {
					URL string `json:"url"`
				} `json:"CAPE"`
			} `json:"textures"`
		}
		if json.Unmarshal(dec, &t) != nil {
			continue
		}
		if t.Textures.Skin.URL != "" {
			if b, ok := fetch(ctx, t.Textures.Skin.URL); ok {
				skin = b
			}
		}
		if t.Textures.Cape.URL != "" {
			if b, ok := fetch(ctx, t.Textures.Cape.URL); ok {
				cloak = b
			}
		}
	}
	if skin == nil && cloak == nil {
		return nil, nil, false
	}
	return skin, cloak, true
}

func sprintf(f string, a ...interface{}) string {
	return fmt.Sprintf(f, a...)
}

func downloadSkinMulti(name string) ([]byte, bool) {
	cacheDir := filepath.Join("static", "skins")
	os.MkdirAll(cacheDir, 0755)
	cache := filepath.Join(cacheDir, name+".png")
	if data, err := os.ReadFile(cache); err == nil && len(data) > 0 {
		return data, true
	}
	providers := []func(string) ([]byte, []byte, bool){fetchTL, fetchEly, fetchMS}
	for _, fn := range providers {
		skin, _, ok := fn(name)
		if ok && skin != nil {
			os.WriteFile(cache, skin, 0644)
			return skin, true
		}
	}
	return nil, false
}

func cropHeadFromImage(skin image.Image) ([]byte, error) {
	b := skin.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 8 && h == 8 {
		var buf bytes.Buffer
		png.Encode(&buf, skin)
		return buf.Bytes(), nil
	}
	if w == 16 && h == 16 {
		var buf bytes.Buffer
		png.Encode(&buf, skin)
		return buf.Bytes(), nil
	}
	if w == 32 && h == 32 {
		var buf bytes.Buffer
		png.Encode(&buf, skin)
		return buf.Bytes(), nil
	}
	if w < 64 || h < 32 {
		return nil, os.ErrInvalid
	}
	scale := w / 64
	if scale < 1 {
		scale = 1
	}
	srcX0 := 8 * scale
	srcY0 := 8 * scale
	srcW := 8 * scale
	srcH := 8 * scale
	srcRect := image.Rect(srcX0, srcY0, srcX0+srcW, srcY0+srcH).Intersect(b)
	if srcRect.Empty() {
		return nil, os.ErrInvalid
	}
	head := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			sx := srcRect.Min.X + x*srcRect.Dx()/8
			sy := srcRect.Min.Y + y*srcRect.Dy()/8
			if sx >= srcRect.Max.X {
				sx = srcRect.Max.X - 1
			}
			if sy >= srcRect.Max.Y {
				sy = srcRect.Max.Y - 1
			}
			head.Set(x, y, skin.At(sx, sy))
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, head)
	return buf.Bytes(), nil
}
