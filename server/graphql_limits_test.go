package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// postGraphQL sends body to the GraphQL route of a server wired like production (login required,
// body limit and parser limit in place). A contentLength of -1 stands for a chunked upload.
func postGraphQL(t *testing.T, body io.Reader, contentLength int64) *httptest.ResponseRecorder {
	t.Helper()

	srv, err := NewServer(WithApiV2(Stack{}))
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v2/graphql", body)
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = contentLength

	rec := httptest.NewRecorder()
	srv.router.ServeHTTP(rec, req)

	return rec
}

// operation wraps query in the JSON envelope the UI sends.
func operation(query string) string {
	return `{"query":"` + query + `"}`
}

// errorCount returns how many errors a GraphQL response reports.
func errorCount(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper()

	var resp struct {
		Errors []json.RawMessage `json:"errors"`
	}

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))

	return len(resp.Errors)
}

func TestGraphQLAcceptsOrdinaryOperations(t *testing.T) {
	body := operation("{ __typename }")

	rec := postGraphQL(t, strings.NewReader(body), int64(len(body)))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":{"__typename":"Query"}}`, rec.Body.String())
}

func TestGraphQLRejectsOversizedBodyByContentLength(t *testing.T) {
	body := operation("{ __typename }") + strings.Repeat(" ", maxGraphQLBodyBytes)

	rec := postGraphQL(t, strings.NewReader(body), int64(len(body)))

	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	assert.NotContains(t, rec.Body.String(), "__typename")
}

// endlessReader hands out filler and counts what was taken from it, standing in for an upload whose
// length is not announced. It gives up after a few times the limit so that a missing limit fails the
// test instead of hanging it.
type endlessReader struct{ served int64 }

func (r *endlessReader) Read(p []byte) (int, error) {
	if r.served > 4*maxGraphQLBodyBytes {
		return 0, io.ErrUnexpectedEOF
	}

	for i := range p {
		p[i] = ' '
	}

	r.served += int64(len(p))

	return len(p), nil
}

func TestGraphQLStopsReadingAnUnannouncedBodyAtTheLimit(t *testing.T) {
	src := &endlessReader{}

	rec := postGraphQL(t, io.MultiReader(strings.NewReader(`{"query":"{ __typename }`), src), -1)

	// the server may take the limit, plus the one byte that shows it was crossed, from the stream;
	// the rest of the upload is never buffered and no operation runs.
	assert.LessOrEqual(t, src.served, int64(maxGraphQLBodyBytes)+1)
	assert.GreaterOrEqual(t, rec.Code, http.StatusBadRequest)
	assert.NotContains(t, rec.Body.String(), `"__typename":"Query"`)
}

// A body inside the byte limit can still hold a million fields. Each would become an AST node and, being
// unknown, a validation error, all before the complexity limit looks at the operation. The parser
// stops at its token limit instead, so the answer is the one parse error and validation never runs.
func TestGraphQLRefusesAnOperationWithTooManyTokensBeforeValidating(t *testing.T) {
	prefix, suffix := `{"query":"{`, `}"}`
	filler := strings.Repeat("a ", (maxGraphQLBodyBytes-len(prefix)-len(suffix))/2)
	body := prefix + filler + suffix
	require.LessOrEqual(t, len(body), maxGraphQLBodyBytes)

	rec := postGraphQL(t, strings.NewReader(body), int64(len(body)))

	assert.Equal(t, 1, errorCount(t, rec))
	assert.Less(t, rec.Body.Len(), 1024)
}

func TestGraphQLTokenLimitHoldsForAShortOperationToo(t *testing.T) {
	body := operation("{" + strings.Repeat("a ", maxGraphQLQueryTokens) + "}")

	rec := postGraphQL(t, strings.NewReader(body), int64(len(body)))

	assert.Equal(t, 1, errorCount(t, rec))
}

// Operations well past anything the UI sends still go through the parser.
func TestGraphQLAcceptsAnOperationBelowTheTokenLimit(t *testing.T) {
	body := operation("{" + strings.Repeat("__typename ", maxGraphQLQueryTokens/2) + "}")

	rec := postGraphQL(t, strings.NewReader(body), int64(len(body)))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":{"__typename":"Query"}}`, rec.Body.String())
}
