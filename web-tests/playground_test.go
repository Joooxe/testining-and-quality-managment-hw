package webtests

import (
	"fmt"
	"strconv"
	"testing"

	"hw5/web-tests/internal/pages"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	pw "github.com/mxschmitt/playwright-go"
)

var expect = pw.NewPlaywrightAssertions()

func TestMouseOver(t *testing.T) {
	scenario(t, "Mouse Over", "/mouseover", func(a *allure.Context, page pw.Page) {
		mouse := pages.NewMouseOver(page)
		check(a.T(), expect.Locator(mouse.Count).ToHaveText("0"))
		check(a.T(), mouse.Hover())
		for i := 1; i <= 2; i++ {
			a.Step(fmt.Sprintf("Клик %d и проверка счётчика", i), func(step *allure.Context) {
				check(step.T(), mouse.Click())
				check(step.T(), expect.Locator(mouse.Count).ToHaveText(strconv.Itoa(i)))
			})
		}
	})
}

func TestShadowDOM(t *testing.T) {
	scenario(t, "Shadow DOM", "/shadowdom", func(a *allure.Context, page pw.Page) {
		generator := pages.NewShadowDOM(page).Generator
		guid := allure.Step(a, "Сгенерировать GUID и прочитать поле", func(step *allure.Context) string {
			check(step.T(), generator.Generate())
			value, err := generator.Value()
			check(step.T(), err)
			if value == "" {
				step.Fatalf("После генерации поле GUID пустое")
			}
			return value
		})
		a.Step("Скопировать GUID и сверить с буфером обмена", func(step *allure.Context) {
			check(step.T(), generator.Copy())
			_, err := page.WaitForFunction("async expected => (await navigator.clipboard.readText()) === expected", guid)
			check(step.T(), err)
		})
	})
}

func TestAutoWait(t *testing.T) {
	for _, seconds := range []int{3, 5} {
		scenario(t, fmt.Sprintf("Apply %ds", seconds), "/autowait", func(a *allure.Context, page pw.Page) {
			form := pages.NewAutoWait(page)
			a.Step("Временно запретить редактирование поля", func(step *allure.Context) {
				check(step.T(), form.ApplyReadOnly(seconds))
				check(step.T(), expect.Locator(form.Input).Not().ToBeEditable())
			})
			a.Step("Ввести текст и проверить значение поля", func(step *allure.Context) {
				const text = "Проверка ввода"
				check(step.T(), form.Input.Fill(text))
				check(step.T(), expect.Locator(form.Input).ToHaveValue(text))
			})
		})
	}
}
