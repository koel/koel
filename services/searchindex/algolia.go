package searchindex

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	algolia "github.com/algolia/algoliasearch-client-go/v4/algolia/search"
	"go.laravel.com/httpclient"
	"go.laravel.com/search"

	koelconfig "app/config"
	"app/models"
)

// Algolia is for the installations that set SCOUT_DRIVER to algolia. Without credentials only its own calls fail.
type Algolia struct {
	connect func() (*algolia.APIClient, error)
}

func NewAlgolia(settings koelconfig.Search) Algolia {
	return Algolia{connect: sync.OnceValues(func() (*algolia.APIClient, error) {
		return algolia.NewClient(settings.AlgoliaAppID, settings.AlgoliaSecret,
			func(config *algolia.SearchConfiguration) { config.Requester = appRequester{} })
	})}
}

func (engine Algolia) Upsert(ctx context.Context, index *search.Index, documents []search.Document) error {
	client, err := engine.connect()
	if err != nil {
		return err
	}

	objects := make([]map[string]any, len(documents))
	for i, document := range documents {
		objects[i] = map[string]any{"objectID": fmt.Sprint(document.Key)}
		for column, value := range document.Values {
			objects[i][column] = value
		}
	}

	_, err = client.SaveObjects(index.Name, objects, algolia.WithContext(ctx))

	return err
}

func (engine Algolia) Delete(ctx context.Context, index *search.Index, keys []any) error {
	client, err := engine.connect()
	if err != nil {
		return err
	}

	ids := make([]string, len(keys))
	for i, key := range keys {
		ids[i] = fmt.Sprint(key)
	}

	_, err = client.DeleteObjects(index.Name, ids, algolia.WithContext(ctx))

	return err
}

func (engine Algolia) Search(ctx context.Context, index *search.Index, request search.Request) (search.Hits, error) {
	client, err := engine.connect()
	if err != nil {
		return search.Hits{}, err
	}

	if err := supportsTextOnly(request); err != nil {
		return search.Hits{}, err
	}

	fields, _ := request.Options[models.SearchedFields].([]string)
	params := algolia.NewSearchParamsObject(
		algolia.WithSearchParamsObjectRestrictSearchableAttributes(fields),
		algolia.WithSearchParamsObjectQuery(request.Terms),
		algolia.WithSearchParamsObjectOffset(int32(request.Offset)),
		algolia.WithSearchParamsObjectLength(int32(request.Limit)),
		algolia.WithSearchParamsObjectAttributesToRetrieve([]string{"objectID"}),
		algolia.WithSearchParamsObjectAttributesToHighlight([]string{}),
	)
	found, err := client.SearchSingleIndex(
		client.NewApiSearchSingleIndexRequest(index.Name).
			WithSearchParams(algolia.SearchParamsObjectAsSearchParams(params)),
		algolia.WithContext(ctx),
	)
	if err != nil {
		return search.Hits{}, exceptMissing(err)
	}

	hits := search.Hits{Keys: make([]string, len(found.Hits)), Total: int(found.GetNbHits())}
	for i, hit := range found.Hits {
		hits.Keys[i] = hit.ObjectID
	}

	return hits, nil
}

func (engine Algolia) Flush(ctx context.Context, index *search.Index) error {
	client, err := engine.connect()
	if err != nil {
		return err
	}

	_, err = client.ClearObjects(client.NewApiClearObjectsRequest(index.Name), algolia.WithContext(ctx))

	return exceptMissing(err)
}

func (engine Algolia) SyncIndex(ctx context.Context, index *search.Index) error {
	client, err := engine.connect()
	if err != nil {
		return err
	}

	var columns []string
	for _, field := range index.Text() {
		columns = append(columns, field.Column)
	}

	settings := algolia.NewIndexSettings(algolia.WithIndexSettingsSearchableAttributes(columns))
	_, err = client.SetSettings(client.NewApiSetSettingsRequest(index.Name, settings), algolia.WithContext(ctx))

	return err
}

func (engine Algolia) DeleteIndex(ctx context.Context, name string) (bool, error) {
	client, err := engine.connect()
	if err != nil {
		return false, err
	}

	_, err = client.DeleteIndex(client.NewApiDeleteIndexRequest(name), algolia.WithContext(ctx))

	return err == nil, exceptMissing(err)
}

// exceptMissing drops the error of an index that doesn't exist.
func exceptMissing(err error) error {
	if failure, ok := errors.AsType[*algolia.APIError](err); ok && failure.Status == http.StatusNotFound {
		return nil
	}

	return err
}

func supportsTextOnly(request search.Request) error {
	if request.Mode != search.TextSearch || len(request.Filters) > 0 || len(request.Orders) > 0 {
		return errors.New("the search indexes are searched by text only, without filters or orders: " +
			"filter and sort the rows in the database")
	}

	return nil
}

// appRequester sends Algolia's requests through the application's HTTP client, which tests fake.
type appRequester struct{}

func (appRequester) Request(request *http.Request, timeout, connectTimeout time.Duration) (*http.Response, error) {
	client := httpclient.Timeout(timeout).ConnectTimeout(connectTimeout)
	for name := range request.Header {
		client = client.Header(name, request.Header.Get(name))
	}

	if request.Body != nil {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
		client = client.Body(body, request.Header.Get("Content-Type"))
	}

	return client.Stream(request.Context(), request.Method, request.URL.String())
}
