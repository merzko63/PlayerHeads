package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 5 * time.Second}

func httpGet(ctx context.Context, url string) ([]byte, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false
	}
	resp, err := httpClient.Do(req)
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

func downloadSkinTL(name string) ([]byte, bool) {
	return httpGet(context.Background(), fmt.Sprintf("https://auth.tlauncher.org/skin/fileservice/skins/skin_%s.png", name))
}

func downloadSkinEly(name string) ([]byte, bool) {
	ctx := context.Background()
	prof, ok := httpGet(ctx, fmt.Sprintf("https://authserver.ely.by/api/users/profiles/minecraft/%s", name))
	if !ok {
		return nil, false
	}
	var p struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(prof, &p) != nil || p.ID == "" {
		return nil, false
	}
	sess, ok := httpGet(ctx, fmt.Sprintf("https://authserver.ely.by/session/profile/%s", p.ID))
	if !ok {
		return nil, false
	}
	var s struct {
		Properties []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"properties"`
	}
	if json.Unmarshal(sess, &s) != nil {
		return nil, false
	}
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
			} `json:"textures"`
		}
		if json.Unmarshal(dec, &t) != nil {
			continue
		}
		if t.Textures.Skin.URL != "" {
			if b, ok := httpGet(ctx, t.Textures.Skin.URL); ok {
				return b, true
			}
		}
	}
	return nil, false
}

func downloadSkinMS(name string) ([]byte, bool) {
	ctx := context.Background()
	prof, ok := httpGet(ctx, fmt.Sprintf("https://api.mojang.com/users/profiles/minecraft/%s", name))
	if !ok {
		return nil, false
	}
	var p struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(prof, &p) != nil || p.ID == "" {
		return nil, false
	}
	uuid := p.ID
	if len(uuid) == 32 {
		uuid = uuid[0:8] + "-" + uuid[8:12] + "-" + uuid[12:16] + "-" + uuid[16:20] + "-" + uuid[20:32]
	}
	sess, ok := httpGet(ctx, fmt.Sprintf("https://sessionserver.mojang.com/session/minecraft/profile/%s?unsigned=false", uuid))
	if !ok {
		return nil, false
	}
	var s struct {
		Properties []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"properties"`
	}
	if json.Unmarshal(sess, &s) != nil {
		return nil, false
	}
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
			} `json:"textures"`
		}
		if json.Unmarshal(dec, &t) != nil {
			continue
		}
		if t.Textures.Skin.URL != "" {
			if b, ok := httpGet(ctx, t.Textures.Skin.URL); ok {
				return b, true
			}
		}
	}
	return nil, false
}

func downloadSkin(name string) ([]byte, bool) {
	name = strings.TrimSpace(name)
	for _, fn := range []func(string) ([]byte, bool){downloadSkinTL, downloadSkinEly, downloadSkinMS} {
		if data, ok := fn(name); ok {
			return data, true
		}
	}
	return nil, false
}
