package v1

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	logicMocks "github.com/hieunguyendinhquoc98/go-shorten-url/internal/logic/mocks"
)

func setup(t *testing.T) (*Server, *logicMocks.Logic) {
	gin.SetMode(gin.TestMode)
	config.Values.BaseURL = "http://localhost:3000/"
	config.Values.SlugLength = 7
	config.Values.RateFormat = "1-S"
	m := logicMocks.NewLogic(t)
	return NewServer(&Dependencies{Logic: m, Cache: nil}), m
}

func TestHealthCheck(t *testing.T) {
	s, _ := setup(t)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/api/v1/health", nil)
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
}

// Encode tests
func Test_Encode_Success(t *testing.T) {
	s, m := setup(t)
	req := &models.EncodeRequest{URL: "https://example.com"}
	m.EXPECT().Encode(mock.Anything, req).Return(&models.EncodeResponse{ID: "abcdef1", URL: req.URL, ShortURL: config.Values.BaseURL + "abcdef1"}, nil)
	body, _ := json.Marshal(req)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodPost, "/api/v1/encode", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
}

func Test_Encode_BindError(t *testing.T) {
	s, _ := setup(t)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodPost, "/api/v1/encode", bytes.NewReader([]byte("{bad json}")))
	r.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func Test_Encode_Logic_Error(t *testing.T) {
	s, m := setup(t)
	req := &models.EncodeRequest{URL: "https://example.com"}
	m.EXPECT().Encode(mock.Anything, req).Return(nil, errors.New("fail"))
	body, _ := json.Marshal(req)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodPost, "/api/v1/encode", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// Decode tests
func Test_Decode_Success(t *testing.T) {
	s, m := setup(t)
	short := config.Values.BaseURL + "abc1234"
	m.EXPECT().Decode(mock.Anything, mock.Anything).Return(&models.DecodeResponse{OriginalURL: "https://target.com"}, nil)
	body, _ := json.Marshal(&models.DecodeRequest{URL: short})
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodPost, "/api/v1/decode", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
}

func Test_Decode_Bind_JSON_Error(t *testing.T) {
	s, _ := setup(t)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodPost, "/api/v1/decode", bytes.NewReader([]byte("{bad json}")))
	r.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func Test_Decode_Invalid_Slug(t *testing.T) {
	s, _ := setup(t)
	invalid := config.Values.BaseURL + "abc12"
	body, _ := json.Marshal(&models.DecodeRequest{URL: invalid})
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodPost, "/api/v1/decode", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func Test_Decode_Logic_Error(t *testing.T) {
	s, m := setup(t)
	short := config.Values.BaseURL + "abc1234"
	m.EXPECT().Decode(mock.Anything, mock.Anything).Return(nil, errors.New("fail"))
	body, _ := json.Marshal(&models.DecodeRequest{URL: short})
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodPost, "/api/v1/decode", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// Redirect tests
func Test_Redirect_Success(t *testing.T) {
	s, m := setup(t)
	m.EXPECT().Decode(mock.Anything, mock.Anything).Return(&models.DecodeResponse{OriginalURL: "https://target.com"}, nil)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/abc1234", nil)
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "https://target.com", w.Header().Get("Location"))
}

func Test_Redirect_NotFound_Invalid_Slug(t *testing.T) {
	s, _ := setup(t)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/bad", nil)
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func Test_Redirect_Decode_Error(t *testing.T) {
	s, m := setup(t)
	m.EXPECT().Decode(mock.Anything, mock.Anything).Return(nil, errors.New("fail"))
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/abc1234", nil)
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func Test_Redirect_Decode_Empty(t *testing.T) {
	s, m := setup(t)
	m.EXPECT().Decode(mock.Anything, mock.Anything).Return(&models.DecodeResponse{OriginalURL: ""}, nil)
	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/abc1234", nil)
	s.ServeHTTP(w, r)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
