package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const (
	skinsDir  = "static/skins"
	avatarDir = "avatars"
)

var (
	nameRe     = regexp.MustCompile(`[^a-zA-Z0-9_]`)
	avatarMu   sync.Mutex
	avatarLock = map[string]*sync.Mutex{}
)

func safeName(raw string) string {
	n := nameRe.ReplaceAllString(raw, "")
	if n == "" {
		return "steve"
	}
	return n
}

func lockFor(name string) *sync.Mutex {
	avatarMu.Lock()
	defer avatarMu.Unlock()
	if m, ok := avatarLock[name]; ok {
		return m
	}
	m := &sync.Mutex{}
	avatarLock[name] = m
	return m
}

func emptyAvatar() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func cropHead(skin image.Image) ([]byte, error) {
	b := skin.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 8 && h == 8 || w == 16 && h == 16 || w == 32 && h == 32 {
		var buf bytes.Buffer
		if err := png.Encode(&buf, skin); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	if w < 64 || h < 32 {
		return nil, os.ErrInvalid
	}
	scale := w / 64
	if scale < 1 {
		scale = 1
	}
	srcX0, srcY0 := 8*scale, 8*scale
	srcW, srcH := 8*scale, 8*scale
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
	if err := png.Encode(&buf, head); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func getOrCreateHead(name string) ([]byte, bool) {
	os.MkdirAll(skinsDir, 0755)
	os.MkdirAll(avatarDir, 0755)

	avatarPath := filepath.Join(avatarDir, name+".png")
	if data, err := os.ReadFile(avatarPath); err == nil && len(data) > 0 {
		return data, true
	}

	m := lockFor(name)
	m.Lock()
	defer m.Unlock()

	if data, err := os.ReadFile(avatarPath); err == nil && len(data) > 0 {
		return data, true
	}

	skinPath := filepath.Join(skinsDir, name+".png")
	var skinData []byte
	if data, err := os.ReadFile(skinPath); err == nil && len(data) > 0 {
		skinData = data
	} else {
		var ok bool
		skinData, ok = downloadSkin(name)
		if !ok {
			return emptyAvatar(), false
		}
		os.WriteFile(skinPath, skinData, 0644)
	}

	img, err := png.Decode(bytes.NewReader(skinData))
	if err != nil {
		return emptyAvatar(), false
	}

	head, err := cropHead(img)
	if err != nil {
		return emptyAvatar(), false
	}

	if err := os.WriteFile(avatarPath, head, 0644); err != nil {
		return head, false
	}
	return head, true
}

func headsAvatarHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = r.URL.Query().Get("nick")
	}
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	data, _ := getOrCreateHead(safeName(name))
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(data)
}

func headsListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	entries, err := os.ReadDir(avatarDir)
	if err != nil {
		json.NewEncoder(w).Encode([]string{})
		return
	}
	names := []string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
			continue
		}
		n := strings.TrimSuffix(e.Name(), ".png")
		if n == "steve" {
			continue
		}
		names = append(names, n)
	}
	json.NewEncoder(w).Encode(names)
}
