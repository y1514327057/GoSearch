package searchEngine

import (
	"GoSearch/config"
	"strconv"

	"github.com/meilisearch/meilisearch-go"
)

var SearchClient meilisearch.ServiceManager

func InitSearchEngine() {
	c := config.Cfg
	client := meilisearch.New("http://"+c.URL+":"+strconv.Itoa(c.Port), meilisearch.WithAPIKey(c.Password))
	SearchClient = client
}
func SearchDocs(indexName string, query string) (*meilisearch.SearchResponse, error) {
	resp, err := SearchClient.Index(indexName).Search(query, &meilisearch.SearchRequest{
		Limit: 5,
	})
	if err != nil {
		return nil, err
	}
	return resp, err
}
