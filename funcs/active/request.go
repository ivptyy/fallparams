package active

import (
	"bytes"
	"context"
	"crypto/tls"
	"github.com/ImAyrix/fallparams/funcs/opt"
	"github.com/ImAyrix/fallparams/funcs/utils"
	"github.com/ImAyrix/fallparams/funcs/validate"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/projectdiscovery/gologger"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// The shared transport is configured once: Start runs SendRequest from several
// goroutines, and rewriting it on every call races with requests in flight.
var configureTransport sync.Once

func SendRequest(link string, myOptions *opt.Options) (*http.Response, string) {
	client := &http.Client{
		Timeout: 60 * time.Second,
	}
	configureTransport.Do(func() {
		transport := http.DefaultTransport.(*http.Transport)
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
		if myOptions.ProxyUrl != "" {
			pUrl, _ := url.Parse(myOptions.ProxyUrl)
			transport.Proxy = http.ProxyURL(pUrl)
		}
	})

	req, err := http.NewRequest(strings.ToUpper(myOptions.RequestHttpMethod), link, bytes.NewBuffer([]byte(myOptions.RequestBody)))
	if err != nil {
		// Callers read the response headers, so never hand back a nil response.
		return &http.Response{}, "temp"
	}
	if myOptions.InputHttpRequest == "" {
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
		req.Header.Set("Accept-Language", "en-US,en;q=0.5")
		req.Header.Set("Sec-Fetch-Dest", "document")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Site", "none")
		req.Header.Set("Sec-Fetch-User", "?1")
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/114.0")
		req.Header.Set("Referer", link)
	}

	if len(myOptions.CustomHeaders) != 0 {
		for _, v := range myOptions.CustomHeaders {
			if name, value, ok := validate.SplitHeader(v); ok {
				req.Header.Set(name, value)
				// net/http takes the Host header from the request, not
				// from the header map.
				if strings.EqualFold(name, "Host") {
					req.Host = value
				}
			}
		}
	}
	res, err := client.Do(req)
	var resByte []byte
	if err == nil && res != nil {
		defer res.Body.Close()
		// A response cut off part-way is still worth scanning, and must not
		// end a run over many URLs.
		resByte, _ = io.ReadAll(res.Body)
	} else {
		return &http.Response{}, "temp"
	}
	if myOptions.Delay != 0 {
		time.Sleep(time.Duration(int32(myOptions.Delay)) * time.Second)
	}
	return res, string(resByte)
}

// chromedpErrorf logs chromedp errors as the library does by default, except
// "could not unmarshal event": a browser newer than the bundled protocol
// definitions sends events chromedp cannot decode, which is harmless but would
// be printed for every such event.
func chromedpErrorf(format string, args ...interface{}) {
	if strings.HasPrefix(format, "could not unmarshal event") {
		return
	}
	log.Printf("ERROR: "+format, args...)
}

func HeadlessBrowser(link string, myOptions *opt.Options) string {
	options := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("disable-infobars", true),
		chromedp.Flag("headless", true),
		chromedp.Flag("enable-automation", false),
		chromedp.Flag("password-store", false),
		chromedp.Flag("disable-extensions", false),
		chromedp.Flag("ignore-certificate-errors", "1"),
	)

	if myOptions.ProxyUrl != "" {
		options = append(options, chromedp.Flag("proxy-server", myOptions.ProxyUrl))
	}

	headers := map[string]interface{}{}
	if myOptions.InputHttpRequest == "" {
		headers = map[string]interface{}{
			"User-Agent":      "Mozilla/5.0 (X11; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/114.0",
			"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8",
			"Accept-Language": "en-US,en;q=0.5",
			"Sec-Fetch-Dest":  "document",
			"Sec-Fetch-Mode":  "navigate",
			"Sec-Fetch-Site":  "none",
			"Sec-Fetch-User":  "?1",
			"Referer":         link,
		}
	}
	if len(myOptions.CustomHeaders) > 0 {
		for _, head := range myOptions.CustomHeaders {
			if key, value, ok := validate.SplitHeader(head); ok {
				headers[key] = value
			}
		}
	}

	// Create a new context
	allocContext, _ := chromedp.NewExecAllocator(context.Background(), options...)
	ctx, cancel := chromedp.NewContext(allocContext, chromedp.WithErrorf(chromedpErrorf))
	defer cancel()

	// Set up network interception to add custom headers
	err := chromedp.Run(ctx, network.Enable(), network.SetExtraHTTPHeaders(headers))
	utils.CheckError(err)

	// Navigate to the URL and retrieve the page DOM
	// Same limit as the plain HTTP client, so a page that never finishes
	// loading cannot hang the run.
	navCtx, cancelNav := context.WithTimeout(ctx, 60*time.Second)
	defer cancelNav()
	var htmlContent string
	err = chromedp.Run(navCtx,
		chromedp.Navigate(link),
		chromedp.WaitReady("body"),
		chromedp.OuterHTML("html", &htmlContent),
	)
	if err != nil {
		// One page that fails to load must not end a run over many URLs.
		gologger.Error().Msgf("Could not load %s: %s", link, err)
		return ""
	}

	return htmlContent
}
