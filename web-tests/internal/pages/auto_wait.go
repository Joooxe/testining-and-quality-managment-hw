package pages

import (
	"fmt"

	pw "github.com/mxschmitt/playwright-go"
)

type AutoWait struct {
	page  pw.Page
	Input pw.Locator
}

func NewAutoWait(page pw.Page) AutoWait {
	return AutoWait{page: page, Input: page.Locator("#target")}
}

func (p AutoWait) ApplyReadOnly(seconds int) error {
	_, err := p.page.Locator("#element-type").SelectOption(pw.SelectOptionValues{Values: &[]string{"input"}})
	if err != nil {
		return err
	}
	if err := p.page.Locator("#editable").Uncheck(); err != nil {
		return err
	}
	return p.page.Locator(fmt.Sprintf("#applyButton%d", seconds)).Click()
}
