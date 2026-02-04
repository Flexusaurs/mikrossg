package generator

import (
	"fmt"
	"os"
	"path/filepath"

	"mikrossg/internal/content"
	theme "mikrossg/internal/themes"
)

const pageSize = 5

func Generate(site *content.Site, dev bool) {
	generatePosts(site)
	generateIndex(site, dev)
}

func generatePosts(site *content.Site) {
	for _, post := range site.Posts {
		dir := filepath.Join("public/posts", post.Slug)
		os.MkdirAll(dir, 0755)

		t := theme.LoadTemplates("post.html")

		f, _ := os.Create(filepath.Join(dir, "index.html"))
		defer f.Close()

		t.ExecuteTemplate(f, "base", post)
	}
}

func generateIndex(site *content.Site, dev bool) {
	total := len(site.Posts)
	pages := (total + pageSize - 1) / pageSize

	for i := 0; i < pages; i++ {
		start := i * pageSize
		end := min(start+pageSize, total)

		data := struct {
			Title      string
			Posts      []content.Post
			Pagination struct {
				HasNext bool
				HasPrev bool
				NextURL string
				PrevURL string
			}
		}{
			Title: "Home",
			Posts: site.Posts[start:end],
		}

		if i > 0 {
			data.Pagination.HasPrev = true
			if i == 1 {
				data.Pagination.PrevURL = "/"
			} else {
				data.Pagination.PrevURL = fmt.Sprintf("/page/%d/", i)
			}
		}
		if i < pages-1 {
			data.Pagination.HasNext = true
			data.Pagination.NextURL = fmt.Sprintf("/page/%d/", i+2)
		}

		var dir string
		if i == 0 {
			dir = "public"
		} else {
			dir = fmt.Sprintf("public/page/%d", i+1)
		}

		os.MkdirAll(dir, 0755)

		t := theme.LoadTemplates("index.html")

		f, _ := os.Create(filepath.Join(dir, "index.html"))
		defer f.Close()

		t.ExecuteTemplate(f, "base", data)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
