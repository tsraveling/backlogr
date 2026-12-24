// Platform and Steam Deck data from the Steam store, cached on disk so a
// filtered run costs nothing after the first.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	storeItemsURL = "https://api.steampowered.com/IStoreBrowseService/GetItems/v1/"

	// more than this overflows the URL, and the endpoint is GET only
	storeChunk = 200

	storeTTL = 14 * 24 * time.Hour
)

// Steam's compatibility ratings
const (
	deckUnknown = iota
	deckUnsupported
	deckPlayable
	deckVerified
)

var storeClient = &http.Client{Timeout: 30 * time.Second}

// what we keep per app
type storeMeta struct {
	Known   bool  `json:"known"`
	Mac     bool  `json:"mac"`
	Windows bool  `json:"windows"`
	Linux   bool  `json:"linux"`
	Deck    int   `json:"deck"`
	Fetched int64 `json:"fetched"`
}

func (m storeMeta) fresh() bool {
	return time.Since(time.Unix(m.Fetched, 0)) < storeTTL
}

type storeItemRef struct {
	AppID int `json:"appid"`
}

type storeContext struct {
	Language    string `json:"language"`
	CountryCode string `json:"country_code"`
}

type storeDataRequest struct {
	IncludePlatforms bool `json:"include_platforms"`
}

type storeRequest struct {
	IDs         []storeItemRef   `json:"ids"`
	Context     storeContext     `json:"context"`
	DataRequest storeDataRequest `json:"data_request"`
}

// id is the app we asked for; appid comes back zero when the store has no entry
type storeItem struct {
	ID        int `json:"id"`
	Success   int `json:"success"`
	Platforms struct {
		Windows bool `json:"windows"`
		Mac     bool `json:"mac"`
		Linux   bool `json:"steamos_linux"`
		Deck    int  `json:"steam_deck_compat_category"`
	} `json:"platforms"`
}

// store data for the given apps, from the cache where it is still fresh
func storeMetaFor(appIDs []int) (map[int]storeMeta, error) {
	cache := loadStoreCache()
	out := make(map[int]storeMeta, len(appIDs))

	var stale []int
	for _, id := range appIDs {
		if m, ok := cache[id]; ok && m.fresh() {
			out[id] = m
			continue
		}
		stale = append(stale, id)
	}
	if len(stale) == 0 {
		return out, nil
	}

	notice(fmt.Sprintf("fetching store data for %d games", len(stale)))
	now := time.Now().Unix()
	for chunk := range slices.Chunk(stale, storeChunk) {
		fetched, err := fetchStoreMeta(chunk)
		if err != nil {
			return nil, err
		}
		for _, id := range chunk {
			m := fetched[id]
			m.Fetched = now
			out[id] = m
			cache[id] = m
		}
	}
	if err := saveStoreCache(cache); err != nil {
		notice("could not save the store cache: " + err.Error())
	}
	return out, nil
}

// one request, up to storeChunk apps; apps the store does not know come back unknown
func fetchStoreMeta(appIDs []int) (map[int]storeMeta, error) {
	req := storeRequest{
		IDs:         make([]storeItemRef, 0, len(appIDs)),
		Context:     storeContext{Language: "english", CountryCode: "US"},
		DataRequest: storeDataRequest{IncludePlatforms: true},
	}
	for _, id := range appIDs {
		req.IDs = append(req.IDs, storeItemRef{AppID: id})
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	q := url.Values{"input_json": {string(body)}}
	resp, err := storeClient.Get(storeItemsURL + "?" + q.Encode())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("steam store rejected the request (%s)", resp.Status)
	}

	var out struct {
		Response struct {
			StoreItems []storeItem `json:"store_items"`
		} `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	meta := make(map[int]storeMeta, len(out.Response.StoreItems))
	for _, it := range out.Response.StoreItems {
		if it.Success != 1 {
			continue
		}
		meta[it.ID] = storeMeta{
			Known:   true,
			Mac:     it.Platforms.Mac,
			Windows: it.Platforms.Windows,
			Linux:   it.Platforms.Linux,
			Deck:    it.Platforms.Deck,
		}
	}
	return meta, nil
}

func loadStoreCache() map[int]storeMeta {
	cache := map[int]storeMeta{}
	path, err := configPath("storemeta.json")
	if err != nil {
		return cache
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cache
	}
	if err := json.Unmarshal(data, &cache); err != nil {
		return map[int]storeMeta{}
	}
	return cache
}

func saveStoreCache(cache map[int]storeMeta) error {
	path, err := configPath("storemeta.json")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// progress and warnings go to stderr, so --format csv stays pipeable
func notice(msg string) {
	fmt.Fprintln(os.Stderr, HelpStyle.Render(msg))
}
