package news

var GenreFeedMap = map[string][]string{
	"technology": {
		"https://news.ycombinator.com/rss",
		"https://feeds.feedburner.com/TechCrunch/",
		"https://www.theverge.com/rss/index.xml",
	},
	"business": {
		"https://feeds.reuters.com/reuters/businessNews",
		"https://www.nikkei.com/rss/",
	},
	"science": {
		"https://www.nature.com/nature.rss",
		"https://www.sciencedaily.com/rss/all.xml",
	},
	"world": {
		"https://feeds.reuters.com/reuters/worldNews",
		"https://feeds.bbci.co.uk/news/world/rss.xml",
	},
	"japan": {
		"https://www3.nhk.or.jp/rss/news/cat0.xml",
	},
	"ai": {
		"https://www.technologyreview.com/feed/",
		"https://export.arxiv.org/rss/cs.AI",
	},
}

func AvailableGenres() []string {
	genres := make([]string, 0, len(GenreFeedMap))
	for g := range GenreFeedMap {
		genres = append(genres, g)
	}
	return genres
}
