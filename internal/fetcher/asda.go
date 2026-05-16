package fetcher

import (
	"context"
	"net/url"
	"path"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type ASDAFetcher struct{}

func (af *ASDAFetcher) FetchPage(ctx context.Context, targetUrl string) (*FetchResult, error) {

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/109.0.0.0 Safari/537.36"),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.WindowSize(1920, 1080),
		chromedp.Flag("lang", "en-GB,en"),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	timeoutCtx, cancel := context.WithTimeout(browserCtx, 30*time.Second)
	defer cancel()

	jsonChan := make(chan string, 1)

	chromedp.ListenTarget(timeoutCtx, func(ev interface{}) {
		switch ev := ev.(type) {
		case *network.EventResponseReceived:
			resp := ev.Response
			parsedURL, err := url.Parse(resp.URL)
			if err != nil {
				return
			}

			if path.Base(parsedURL.Path) == "check-url" {
				go func(requestID network.RequestID) {
					var body []byte
					err := chromedp.Run(timeoutCtx, chromedp.ActionFunc(func(ctx context.Context) error {
						var err error
						body, err = network.GetResponseBody(requestID).Do(ctx)
						return err
					}))
					if err == nil {
						select {
						case jsonChan <- string(body):
						default:
						}
					}
				}(ev.RequestID)
			}
		}
	})

	var htmlContent string
	err := chromedp.Run(timeoutCtx,
		network.Enable(),
		chromedp.Navigate(targetUrl),
		chromedp.WaitReady(`body`, chromedp.ByQuery),
		chromedp.OuterHTML(`html`, &htmlContent))

	if err != nil {
		return nil, err
	}

	result := &FetchResult{HTMLContent: htmlContent}

	select {
	case result.InterceptedJSON = <-jsonChan:
		return result, nil
	case <-time.After(8 * time.Second):
		return result, nil
	}
}

func NewAsdaFetcher() *ASDAFetcher {
	return &ASDAFetcher{}
}
