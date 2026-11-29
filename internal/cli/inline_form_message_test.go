package cli

import "testing"

// A validation error names a field that is empty or wrong. Once the user types
// into that field the error is out of date, and leaving it up makes a fixed
// form look as if it is still rejected.
func TestInlineFormDropsAValidationErrorOnceTheFieldIsEdited(t *testing.T) {
	form := newInlineForm("Log in", "Log in", []formField{{label: "Email", validate: requiredField("Email")}})
	form.focus(0)

	next, _ := form.Update(key("ctrl+s"))
	form = next.(inlineForm)
	if form.message == "" {
		t.Fatal("submitting an empty required field gave no error")
	}
	next, _ = form.Update(key("a"))
	form = next.(inlineForm)
	if form.message != "" {
		t.Fatalf("typing into the field left the error up: %q", form.message)
	}
}
