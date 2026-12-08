package webtests

import (
	"fmt"
	"os"
	"strings"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	pw "github.com/mxschmitt/playwright-go"
)

var browser pw.Browser

func TestMain(m *testing.M) {
	os.Exit(runSuite(m))
}

func runSuite(m *testing.M) int {
	driver, err := pw.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer driver.Stop()
	browser, err = driver.Chromium.Launch()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer browser.Close()
	return m.Run()
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func scenario(t *testing.T, name, path string, body func(*allure.Context, pw.Page)) {
	allure.Test(t, name, func(a *allure.Context) {
		t := a.T()
		base := strings.TrimRight(os.Getenv("WEB_BASE_URL"), "/")
		if base == "" {
			base = "https://www.uitestingplayground.com"
		}
		ctx, err := browser.NewContext()
		check(t, err)
		defer ctx.Close()
		if path == "/shadowdom" {
			check(t, ctx.GrantPermissions([]string{"clipboard-read", "clipboard-write"}, pw.BrowserContextGrantPermissionsOptions{Origin: &base}))
		}
		page, err := ctx.NewPage()
		check(t, err)
		defer func() {
			if t.Failed() {
				if png, err := page.Screenshot(pw.PageScreenshotOptions{Timeout: pw.Float(5000)}); err == nil {
					a.Attachment("Страница при ошибке", png, "image/png")
				} else {
					t.Logf("Скриншот: %v", err)
				}
			}
		}()
		page.SetDefaultTimeout(15000)
		response, err := page.Goto(base+path, pw.PageGotoOptions{WaitUntil: pw.WaitUntilStateDomcontentloaded})
		check(t, err)
		if !response.Ok() {
			t.Fatalf("GET %s: HTTP %d", response.URL(), response.Status())
		}
		body(a, page)
	}, allure.WithSuite("UI Testing Playground"))
}
