package handler

import (
	"bytes"
	"encoding/json"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
)

var update = flag.Bool("update", false, "update golden files")

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func TestWriteDataContract(t *testing.T) {
	t.Parallel()

	c, w := newTestContext(http.MethodGet, "/healthz")
	c.Set("request_id", "req_123")

	writeData(c, http.StatusOK, HealthResponse{Status: "ok"})

	assertStatus(t, w, http.StatusOK)
	assertGoldenJSON(t, "write_data", w.Body.Bytes())
}

func TestWriteErrorContract(t *testing.T) {
	t.Parallel()

	c, w := newTestContext(http.MethodGet, "/groups")
	c.Set("request_id", "req_456")

	detail := []ValidationErrorDetail{{Field: "limit", Rule: "max", Param: "200"}}
	writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, detail)

	assertStatus(t, w, http.StatusBadRequest)
	assertGoldenJSON(t, "write_error", w.Body.Bytes())
}

func TestParsePaginationInvalidLimit(t *testing.T) {
	t.Parallel()

	c, w := newTestContext(http.MethodGet, "/expenses?limit=999")
	c.Set("request_id", "req_789")

	_, ok := parsePagination(c)
	if ok {
		t.Fatal("expected parsePagination to fail")
	}

	assertStatus(t, w, http.StatusBadRequest)
	assertGoldenJSON(t, "parse_pagination_invalid", w.Body.Bytes())
}

func TestMetaWithPaginationIncludesRequestID(t *testing.T) {
	t.Parallel()

	c, _ := newTestContext(http.MethodGet, "/expenses?limit=10&offset=5")
	c.Set("request_id", "req_meta")

	meta := metaWithPagination(c, PaginationParams{Limit: 10, Offset: 5}, 42)
	if meta == nil {
		t.Fatal("expected meta to be set")
	}
	if meta.RequestID != "req_meta" {
		t.Fatalf("request_id = %q; want %q", meta.RequestID, "req_meta")
	}
	if meta.Pagination == nil {
		t.Fatal("expected pagination to be set")
	}
	if meta.Pagination.Limit != 10 || meta.Pagination.Offset != 5 || meta.Pagination.Total != 42 {
		t.Fatalf("unexpected pagination: %+v", meta.Pagination)
	}
}

func TestWriteValidationError(t *testing.T) {
	t.Parallel()

	c, w := newTestContext(http.MethodPost, "/groups")
	c.Set("request_id", "req_val")

	type payload struct {
		Name string `validate:"required"`
	}

	err := validator.New().Struct(payload{})
	if err == nil {
		t.Fatal("expected validation error")
	}

	writeValidationError(c, err)

	assertStatus(t, w, http.StatusBadRequest)
	var got ErrorEnvelope
	decodeJSON(t, w.Body.Bytes(), &got)
	if got.Error.Code != errcode.CodeInvalidInput {
		t.Fatalf("error code = %q; want %q", got.Error.Code, errcode.CodeInvalidInput)
	}
	details, ok := got.Error.Details.([]interface{})
	if !ok || len(details) != 1 {
		t.Fatalf("expected 1 validation detail, got %#v", got.Error.Details)
	}
}

func TestWriteDataOmitsMetaWithoutRequestID(t *testing.T) {
	t.Parallel()

	c, w := newTestContext(http.MethodGet, "/healthz")
	writeData(c, http.StatusOK, HealthResponse{Status: "ok"})

	assertStatus(t, w, http.StatusOK)
	var got Envelope
	decodeJSON(t, w.Body.Bytes(), &got)
	if got.Meta != nil {
		t.Fatalf("expected meta to be nil, got %#v", got.Meta)
	}
}

func newTestContext(method, target string) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(method, target, nil)
	c.Request = req
	return c, w
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status = %d; want %d", w.Code, want)
	}
}

func decodeJSON(t *testing.T, input []byte, out any) {
	t.Helper()
	if err := json.Unmarshal(input, out); err != nil {
		t.Fatalf("decode json: %v", err)
	}
}

func assertGoldenJSON(t *testing.T, name string, input []byte) {
	t.Helper()

	normalized := normalizeJSON(t, input)
	goldenPath := filepath.Join("testdata", name+".golden.json")

	if *update {
		if err := os.WriteFile(goldenPath, normalized, 0o644); err != nil {
			t.Fatalf("write golden file: %v", err)
		}
		return
	}

	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}

	if !bytes.Equal(normalized, want) {
		t.Fatalf("golden mismatch for %s\n\n%s", name, diffBytes(want, normalized))
	}
}

func normalizeJSON(t *testing.T, input []byte) []byte {
	t.Helper()

	var v any
	if err := json.Unmarshal(input, &v); err != nil {
		t.Fatalf("normalize json: %v", err)
	}

	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("format json: %v", err)
	}

	return out
}

func diffBytes(want, got []byte) string {
	return "want:\n" + string(want) + "\n\ngot:\n" + string(got)
}
