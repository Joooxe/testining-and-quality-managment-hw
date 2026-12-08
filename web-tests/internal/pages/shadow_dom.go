package pages

import pw "github.com/mxschmitt/playwright-go"

type ShadowDOM struct {
	Generator GUIDGenerator
}

type GUIDGenerator struct {
	root pw.Locator
}

func NewShadowDOM(page pw.Page) ShadowDOM {
	return ShadowDOM{Generator: GUIDGenerator{root: page.Locator("guid-generator")}}
}

func (g GUIDGenerator) Generate() error        { return g.root.Locator("#buttonGenerate").Click() }
func (g GUIDGenerator) Value() (string, error) { return g.root.Locator("#editField").InputValue() }
func (g GUIDGenerator) Copy() error            { return g.root.Locator("#buttonCopy").Click() }
