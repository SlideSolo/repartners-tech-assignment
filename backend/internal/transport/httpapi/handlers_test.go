package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/domain/packs"
	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/infrastructure/memory"
	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/transport/httpapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T) (*httptest.Server, *memory.PackSizeRepository) {
	t.Helper()
	repo, err := memory.NewPackSizeRepository([]packs.PackSize{250, 500, 1000, 2000, 5000})
	require.NoError(t, err)
	srv := httptest.NewServer(httpapi.NewRouter(httpapi.NewHandler(repo), nil))
	t.Cleanup(srv.Close)
	return srv, repo
}

func TestGetPackSizes(t *testing.T) {
	srv, _ := newTestServer(t)

	resp, err := http.Get(srv.URL + "/api/v1/pack-sizes")
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var body struct {
		Sizes []int `json:"sizes"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, []int{250, 500, 1000, 2000, 5000}, body.Sizes)
}

func TestUpdatePackSizes(t *testing.T) {
	t.Run("valid replacement", func(t *testing.T) {
		srv, repo := newTestServer(t)
		body, _ := json.Marshal(map[string][]int{"sizes": {100, 200, 300}})
		req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/v1/pack-sizes", bytes.NewReader(body))
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, []packs.PackSize{100, 200, 300}, repo.Get())
	})

	t.Run("rejects duplicates with 400", func(t *testing.T) {
		srv, _ := newTestServer(t)
		body, _ := json.Marshal(map[string][]int{"sizes": {250, 250}})
		req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/v1/pack-sizes", bytes.NewReader(body))
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("rejects malformed json with 400", func(t *testing.T) {
		srv, _ := newTestServer(t)
		req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/v1/pack-sizes", bytes.NewReader([]byte("not json")))
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestCalculate(t *testing.T) {
	t.Run("happy path order 12001", func(t *testing.T) {
		srv, _ := newTestServer(t)
		body, _ := json.Marshal(map[string]int{"order": 12001})
		resp, err := http.Post(srv.URL+"/api/v1/calculate", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var got struct {
			Packs []struct {
				Size  int `json:"size"`
				Count int `json:"count"`
			} `json:"packs"`
			TotalItems int `json:"totalItems"`
			TotalPacks int `json:"totalPacks"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
		assert.Equal(t, 12250, got.TotalItems)
		assert.Equal(t, 4, got.TotalPacks)
		require.Len(t, got.Packs, 3, "expected exactly 3 distinct pack sizes")
		assert.Equal(t, 5000, got.Packs[0].Size)
		assert.Equal(t, 2, got.Packs[0].Count)
	})

	t.Run("rejects negative order with 400", func(t *testing.T) {
		srv, _ := newTestServer(t)
		body, _ := json.Marshal(map[string]int{"order": -1})
		resp, err := http.Post(srv.URL+"/api/v1/calculate", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestMethodNotAllowed(t *testing.T) {
	srv, _ := newTestServer(t)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/pack-sizes", nil)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestRequestTooLarge(t *testing.T) {
	srv, _ := newTestServer(t)

	huge := bytes.Repeat([]byte("x"), 70*1024)
	body := []byte(`{"order":12001,"junk":"`)
	body = append(body, huge...)
	body = append(body, `"}`...)

	resp, err := http.Post(srv.URL+"/api/v1/calculate",
		"application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
