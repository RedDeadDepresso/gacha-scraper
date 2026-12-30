package scrapers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"slices"
	"strings"
)

const silverPalaceURL = "https://raw.githubusercontent.com/mc-ctrl/SilverPalaceWiki/refs/heads/main/WikiOutput/characters.json"

// Languages of the "names" object besides "en" (converted with LangCode).
var silverPalaceLangs = []string{"zh", "zhtw", "ja", "ko", "ru"}

// Characters whose "name_with_job" ends in a name they are also known by rather
// than a generic job ("Ashley: Cinderella").
var silverPalaceTitled = map[string]bool{"Ashley": true}

// SilverPalace reads characters.json of the SilverPalaceWiki repo.
type SilverPalace struct{}

func (SilverPalace) Name() string { return "Silver Palace" }

// Scrape skips everything when the source file's ETag hasn't changed since the
// last run (cached in config/etags.json). Otherwise it rebuilds the list,
// newest-first.
func (s SilverPalace) Scrape(existing []Character) ([]Character, error) {
	tag, err := SourceTag(silverPalaceURL)
	if err != nil {
		return nil, err
	}
	if upToDate(s.Name(), tag, existing) {
		log.Printf("[Silver Palace] SilverPalaceWiki unchanged (%s), skipping", tag[:7])
		return existing, nil
	}

	body, err := get(silverPalaceURL)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	chars, err := parseSilverPalace(body)
	if err != nil {
		return nil, err
	}

	if err := SaveTag(s.Name(), tag); err != nil {
		return nil, err
	}
	log.Printf("[Silver Palace] %d characters (etag %s)", len(chars), tag[:7])
	return chars, nil
}

// parseSilverPalace returns the characters newest-first. A lower id is treated
// as older. The file has one entry per playable version (the Detective has
// several), so entries sharing an English name are merged into the oldest one.
func parseSilverPalace(r io.Reader) ([]Character, error) {
	type entry struct {
		ID          int               `json:"id"`
		Names       map[string]string `json:"names"`
		NameWithJob map[string]string `json:"name_with_job"`
	}
	var doc struct {
		Characters []entry `json:"characters"`
	}
	if err := json.NewDecoder(r).Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse characters.json: %w", err)
	}
	entries := doc.Characters
	slices.SortFunc(entries, func(a, b entry) int { return a.ID - b.ID })

	var chars []Character
	pos := map[string]int{}
	for _, e := range entries {
		name := strings.TrimSpace(e.Names["en"])
		if name == "" {
			continue
		}
		b := newNameBuilder().Name(LangEN, name)
		for _, lang := range silverPalaceLangs {
			b.Name(lang, e.Names[lang])
		}
		if silverPalaceTitled[name] {
			for _, lang := range append([]string{"en"}, silverPalaceLangs...) {
				b.Alias(titleAliases(e.NameWithJob[lang])...)
			}
		}
		// Bangumi lists characters as "name·job" (库拉蒂·骑士), which only
		// matches with that exact form. "{0}" stands for the name.
		b.Alias(strings.ReplaceAll(e.NameWithJob["zh"], "{0}", e.Names["zh"]))
		c := b.Character()
		key := strings.ToLower(c.Name[LangEN])
		if p, ok := pos[key]; ok {
			chars[p] = builderOf(chars[p]).Merge(c).Character()
			continue
		}
		pos[key] = len(chars)
		chars = append(chars, c)
	}
	if len(chars) == 0 {
		return nil, fmt.Errorf("silver palace: no characters found")
	}
	slices.Reverse(chars)
	return chars, nil
}

// titleAliases returns the full titled name and the title alone. The languages
// separate name and title with ":", "·" or "・".
func titleAliases(full string) []string {
	i := strings.IndexAny(full, ":·・")
	if i < 0 {
		return nil
	}
	title := strings.TrimLeft(full[i:], ":·・ ")
	return []string{full, title}
}
