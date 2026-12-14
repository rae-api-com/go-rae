package rae

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/pkg/errors"
	"github.com/sonirico/withttp"
)

// Lemario returns the page of lemmas the query selects, in alphabetical order.
func (c *Client) Lemario(ctx context.Context, q LemarioQuery) (LemarioPage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	return getLemario[LemarioPage](ctx, c, "/lemario", q.values())
}

// LemarioRandom returns one lemma the query selects, or ErrWordNotFound when
// none does.
func (c *Client) LemarioRandom(ctx context.Context, q LemarioQuery) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	q.Limit, q.Offset = 0, 0
	res, err := getLemario[WordSingle](ctx, c, "/lemario/random", q.values())
	return res.Word, err
}

// Exists answers, for each word and in the same order, whether the dictionary
// has it. One call admits up to 100 words.
func (c *Client) Exists(ctx context.Context, words ...string) ([]Existence, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	return getLemario[[]Existence](ctx, c, "/lemario/exists", url.Values{"w": words})
}

func getLemario[T any](ctx context.Context, c *Client, uri string, values url.Values) (T, error) {
	call := withttp.NewCall[*ApiResponse[T]](withttp.Fasthttp()).
		URI(uri).
		Request(rawQuery(values)).
		Method(http.MethodGet).
		Header("User-Agent", fmt.Sprintf("rae-api/%s See https://rae-api.com", c.version), false).
		ParseJSON().
		ExpectedStatusCodes(http.StatusOK, http.StatusBadRequest, http.StatusNotFound)

	var zero T
	if err := call.CallEndpoint(ctx, c.endpoint); err != nil {
		return zero, errors.Wrapf(err, "failed to request %s", uri)
	}
	res := call.BodyParsed
	switch {
	case res.Ok:
		return res.Data, nil
	case res.Err == "NOT_FOUND":
		return zero, ErrWordNotFound
	default:
		return zero, errors.Errorf("rae api: %s", res.Err)
	}
}
