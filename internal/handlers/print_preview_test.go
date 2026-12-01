package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPrintPreviewChromium(t *testing.T) {
	chromium := os.Getenv("ALMAK_TEST_CHROMIUM_PATH")
	if chromium == "" {
		t.Skip("set ALMAK_TEST_CHROMIUM_PATH to exercise Chromium")
	}
	router := gin.New()
	router.POST("/preview", PrintPreview(chromium))
	document := `<style>@page{size:A4} .next{break-before:page}</style><h1>Заказ</h1><div class="next">Товары</div>`
	request := httptest.NewRequest(http.MethodPost, "/preview", strings.NewReader(document))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/pdf" ||
		response.Header().Get("Cache-Control") != "no-store" || !bytes.HasPrefix(response.Body.Bytes(), []byte("%PDF-")) ||
		!bytes.Contains(response.Body.Bytes(), []byte("/Count 2")) {
		t.Fatalf("unexpected two-page PDF response: HTTP %d, %s, %d bytes", response.Code, response.Header().Get("Content-Type"), response.Body.Len())
	}
}
