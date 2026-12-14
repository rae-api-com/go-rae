package rae

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sonirico/withttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// apiFixture is a Client bound to a fake API that answers every request with
// the same status and body and records the last request URI it saw.
type apiFixture struct {
	client     *Client
	requestURI *string
}

func newTestAPI(t *testing.T, status int, body string) apiFixture {
	t.Helper()

	requestURI := new(string)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requestURI = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write fake response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	client := New()
	client.endpoint = withttp.NewEndpoint("RaeAPITest").
		Request(withttp.BaseURL(srv.URL + "/api"))
	return apiFixture{client: client, requestURI: requestURI}
}

func TestClientLemario(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name    string
		query   LemarioQuery
		wantURI string
	}

	cases := []testCase{
		{name: "no filters", wantURI: "/api/lemario"},
		{
			name: "every filter and the page",
			query: LemarioQuery{
				Pattern: "*ción", Length: 7, Difficulty: DifficultyEasy, Limit: 20, Offset: 40,
			},
			wantURI: "/api/lemario?difficulty=easy&length=7&limit=20&offset=40&pattern=%2Aci%C3%B3n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name+" reach the API", func(t *testing.T) {
			t.Parallel()
			f := newTestAPI(t, http.StatusOK, `{"ok":true,"data":{"words":[],"total":0,"limit":100,"offset":0}}`)

			_, err := f.client.Lemario(context.Background(), tc.query)

			require.NoError(t, err)
			assert.Equal(t, tc.wantURI, *f.requestURI)
		})
	}

	t.Run("decodes the page", func(t *testing.T) {
		t.Parallel()
		f := newTestAPI(t, http.StatusOK, `{"ok":true,"data":{
			"words":[{"word":"casa","difficulty":"easy"},{"word":"zaque"}],
			"total":2,"limit":100,"offset":0}}`)

		page, err := f.client.Lemario(context.Background(), LemarioQuery{})

		require.NoError(t, err)
		assert.Equal(t, LemarioPage{
			Words: []LemarioWord{{Word: "casa", Difficulty: DifficultyEasy}, {Word: "zaque"}},
			Total: 2,
			Limit: 100,
		}, page)
	})

	t.Run("reports the error code of a rejected query", func(t *testing.T) {
		t.Parallel()
		f := newTestAPI(t, http.StatusBadRequest, `{"ok":false,"error":"INVALID_PATTERN"}`)

		_, err := f.client.Lemario(context.Background(), LemarioQuery{Pattern: "ca%"})

		assert.EqualError(t, err, "rae api: INVALID_PATTERN")
	})
}

func TestClientLemarioRandom(t *testing.T) {
	t.Parallel()

	t.Run("sends the filters without the page", func(t *testing.T) {
		t.Parallel()
		f := newTestAPI(t, http.StatusOK, `{"ok":true,"data":{"word":"casa"}}`)

		word, err := f.client.LemarioRandom(
			context.Background(), LemarioQuery{Pattern: "c_s_", Limit: 20, Offset: 40},
		)

		require.NoError(t, err)
		assert.Equal(t, "casa", word)
		assert.Equal(t, "/api/lemario/random?pattern=c_s_", *f.requestURI)
	})

	t.Run("no lemma matches", func(t *testing.T) {
		t.Parallel()
		f := newTestAPI(t, http.StatusNotFound, `{"ok":false,"error":"NOT_FOUND"}`)

		_, err := f.client.LemarioRandom(context.Background(), LemarioQuery{Pattern: "z*z*z"})

		assert.ErrorIs(t, err, ErrWordNotFound)
	})
}

func TestClientExists(t *testing.T) {
	t.Parallel()

	t.Run("asks for every word and decodes each answer", func(t *testing.T) {
		t.Parallel()
		f := newTestAPI(t, http.StatusOK, `{"ok":true,"data":[
			{"query":"arbol","exists":true,"word":"árbol","lemma":true},
			{"query":"zzz","exists":false,"lemma":false}]}`)

		existences, err := f.client.Exists(context.Background(), "arbol", "zzz")

		require.NoError(t, err)
		assert.Equal(t, "/api/lemario/exists?w=arbol&w=zzz", *f.requestURI)
		assert.Equal(t, []Existence{
			{Query: "arbol", Exists: true, Word: "árbol", Lemma: true},
			{Query: "zzz"},
		}, existences)
	})
}

func TestClientRandom(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name    string
		opts    []RandomOption
		wantURI string
	}

	cases := []testCase{
		{name: "no options", wantURI: "/api/random"},
		{
			name:    "length range",
			opts:    []RandomOption{WithMinLength(4), WithMaxLength(6)},
			wantURI: "/api/random?max_length=6&min_length=4",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name+" reach the API", func(t *testing.T) {
			t.Parallel()
			f := newTestAPI(t, http.StatusOK, `{"ok":true,"data":{"word":"casa"}}`)

			word, err := f.client.Random(context.Background(), tc.opts...)

			require.NoError(t, err)
			assert.Equal(t, "casa", word)
			assert.Equal(t, tc.wantURI, *f.requestURI)
		})
	}
}
