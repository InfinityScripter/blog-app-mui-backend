package covers

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"
)

// poolFile has the stock photos. Topics share some of them on purpose. Tags without a topic, for example
// "новости", are absent: posts with them take any picture.
//
//go:embed pool.json
var poolFile []byte

const (
	seedFactor  = 31
	seedModulus = 1_000_000_007
)

type topic struct {
	Name string `json:"name"`
	// Search is the text for Unsplash. Its index is English, tags of the blog are Russian.
	Search string   `json:"search"`
	Tags   []string `json:"tags"`
	Covers []string `json:"covers"`
}

type pool struct {
	Topics []topic `json:"topics"`
	// Bundled are the pictures from the public folder.
	Bundled []string `json:"bundled"`
	// stock has the covers of all topics without repeats.
	stock []string
}

func loadPool() (pool, error) {
	var result pool

	if err := json.Unmarshal(poolFile, &result); err != nil {
		return result, fmt.Errorf("covers: read pool.json: %w", err)
	}

	known := make(map[string]bool)

	for _, item := range result.Topics {
		for _, cover := range item.Covers {
			if !known[cover] {
				known[cover] = true
				result.stock = append(result.stock, cover)
			}
		}
	}

	return result, nil
}

// findTopic returns the topic of the first tag that has one, or an empty topic.
func (p pool) findTopic(tags []string) topic {
	for _, tag := range tags {
		tag = strings.TrimSpace(strings.ToLower(tag))

		index := slices.IndexFunc(p.Topics, func(item topic) bool { return slices.Contains(item.Tags, tag) })
		if index >= 0 {
			return p.Topics[index]
		}
	}

	return topic{}
}

// pick returns the same cover for the same title and list, so a repeated request does not use up another picture.
func pick(covers []string, title string) string {
	if len(covers) == 0 {
		return ""
	}

	seed := 0
	for _, unit := range utf16.Encode([]rune(title)) {
		seed = (seed*seedFactor + int(unit)) % seedModulus
	}

	return covers[seed%len(covers)]
}
