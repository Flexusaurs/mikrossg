package content

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/adrg/frontmatter"
	"github.com/yuin/goldmark"
)

type Post struct {
	Title   string    `yaml:"title"`
	Date    time.Time `yaml:"date"`
	Slug    string    `yaml:"slug"`
	Content template.HTML
}

type Site struct {
	Posts []Post
}

func LoadSite() (*Site, error) {
	var posts []Post

	filepath.Walk("content/posts", func(path string, info os.FileInfo, err error) error {
		if filepath.Ext(path) != ".md" {
			return nil
		}

		data, _ := os.ReadFile(path)
		var meta Post
		body, _ := frontmatter.Parse(bytes.NewReader(data), &meta)

		var buf bytes.Buffer
		goldmark.Convert(body, &buf)

		meta.Content = template.HTML(buf.String())
		posts = append(posts, meta)

		return nil
	})

	sort.Slice(posts, func(i, j int) bool {
		return posts[i].Date.After(posts[j].Date)
	})

	return &Site{Posts: posts}, nil
}
