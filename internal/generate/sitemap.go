package generate

import (
	"encoding/xml"
	"sort"
)

const sitemapNS = "http://www.sitemaps.org/schemas/sitemap/0.9"

type sitemap struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

func renderSitemap(origin string, posts, pages []entry) (string, error) {
	urls := []sitemapURL{{Loc: origin + "/"}}
	for _, post := range posts {
		urls = append(urls, sitemapURL{Loc: origin + "/" + post.Slug + "/"})
	}
	pages = append([]entry(nil), pages...)
	sort.Slice(pages, func(i, j int) bool {
		return pages[i].Slug < pages[j].Slug
	})
	for _, page := range pages {
		urls = append(urls, sitemapURL{Loc: origin + "/" + page.Slug + "/"})
	}
	body, err := xml.MarshalIndent(sitemap{Xmlns: sitemapNS, URLs: urls}, "", "  ")
	if err != nil {
		return "", err
	}
	return xml.Header + string(body) + "\n", nil
}
