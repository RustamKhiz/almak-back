package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/html"
)

var printPreviewSlot = make(chan struct{}, 1)

func PrintPreview(chromiumPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if chromiumPath == "" {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "PDF-предпросмотр на сервере пока недоступен."})
			return
		}
		select {
		case printPreviewSlot <- struct{}{}:
			defer func() { <-printPreviewSlot }()
		default:
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Сейчас формируется другой документ. Попробуйте ещё раз."})
			return
		}

		html, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20))
		if err != nil || len(bytes.TrimSpace(html)) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Документ пуст или превышает допустимый размер."})
			return
		}
		pdf, err := renderPrintPDF(c.Request.Context(), chromiumPath, string(html))
		if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Не удалось сформировать PDF. Попробуйте ещё раз."})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "application/pdf", pdf)
	}
}

func renderPrintPDF(parent context.Context, executable, source string) ([]byte, error) {
	document, err := printableDocument(source)
	if err != nil {
		return nil, err
	}
	timeout, cancel := context.WithTimeout(parent, 25*time.Second)
	defer cancel()
	options := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(executable),
		chromedp.Flag("no-sandbox", false),
		chromedp.DisableGPU,
	)
	allocator, release := chromedp.NewExecAllocator(timeout, options...)
	defer release()
	browser, closeBrowser := chromedp.NewContext(allocator)
	defer closeBrowser()

	var pdf []byte
	err = chromedp.Run(browser,
		network.Enable(),
		network.SetBlockedURLS([]string{"http://*", "https://*", "file://*", "ftp://*", "ws://*", "wss://*"}),
		emulation.SetScriptExecutionDisabled(true),
		chromedp.Navigate("data:text/html;charset=utf-8;base64,"+base64.StdEncoding.EncodeToString([]byte(document))),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			pdf, _, err = page.PrintToPDF().WithPreferCSSPageSize(true).WithPrintBackground(true).Do(ctx)
			return err
		}),
	)
	return pdf, err
}

func printableDocument(source string) (string, error) {
	doc, err := html.Parse(strings.NewReader(source))
	if err != nil {
		return "", err
	}
	var body strings.Builder
	body.WriteString(`<!doctype html><meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">`)
	for child := doc.FirstChild; child != nil; child = child.NextSibling {
		cleanPrintNode(child)
		if child.Type == html.ElementNode && child.Data == "html" {
			err = html.Render(&body, child)
			break
		}
	}
	return body.String(), err
}

func cleanPrintNode(node *html.Node) {
	attrs := node.Attr[:0]
	for _, attr := range node.Attr {
		switch attr.Key {
		case "class", "id", "style", "width", "height", "alt", "colspan", "rowspan":
			attrs = append(attrs, attr)
		case "src":
			if node.Data == "img" && strings.HasPrefix(attr.Val, "data:image/jpeg;base64,") {
				attrs = append(attrs, attr)
			}
		}
	}
	node.Attr = attrs

	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		if child.Type == html.ElementNode && child.Namespace == "" {
			switch child.Data {
			case "head", "body", "title", "style", "div", "span", "h1", "strong", "br", "img",
				"table", "thead", "tbody", "tfoot", "tr", "th", "td", "col", "colgroup":
				cleanPrintNode(child)
			default:
				node.RemoveChild(child)
			}
		} else if child.Type != html.TextNode {
			node.RemoveChild(child)
		}
		child = next
	}
}
