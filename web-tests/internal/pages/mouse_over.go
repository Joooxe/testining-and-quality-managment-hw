package pages

import pw "github.com/mxschmitt/playwright-go"

type MouseOver struct {
	link  pw.Locator
	Count pw.Locator
}

func NewMouseOver(page pw.Page) MouseOver {
	return MouseOver{
		link:  page.GetByText("Click me", pw.PageGetByTextOptions{Exact: pw.Bool(true)}),
		Count: page.Locator("#clickCount"),
	}
}

func (p MouseOver) Hover() error { return p.link.Hover() }
func (p MouseOver) Click() error { return p.link.Click() }
