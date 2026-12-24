package access

import (
	"context"
	"reflect"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Fields is what the user who makes the request may do with a page's fields.
type Fields struct {
	levels map[string]Level
}

func FieldsOf(ctx context.Context, pageName string) (Fields, error) {
	current, err := Of(ctx)
	if err != nil {
		return Fields{}, err
	}

	page, _ := Find(pageName)
	levels := map[string]Level{}
	for _, element := range page.Elements {
		level := current.Element(pageName, element.Name)
		for _, field := range element.fields() {
			if known, ok := levels[field]; ok {
				level = lowest(level, known)
			}
			levels[field] = level
		}
	}

	return Fields{levels: levels}, nil
}

// Visible reports whether the user may see a field. Check it before searching or
// sorting by a field that can be restricted.
func (f Fields) Visible(name string) bool {
	level, restricted := f.levels[name]

	return !restricted || level.Allows(Read)
}

func (f Fields) Editable(name string) bool {
	level, restricted := f.levels[name]

	return !restricted || level.Allows(Edit)
}

// Check applies rules to a field only when the user may change it. A field they
// may not change keeps its stored value, whatever the request says or leaves out.
func (f Fields) Check(name string, rules ...validation.Rule) validation.Rule {
	return rule.When(f.Editable(name), rules...)
}

// Hide removes the values the user may not see.
func (f Fields) Hide(values map[string]any) map[string]any {
	for name := range values {
		if !f.Visible(name) {
			delete(values, name)
		}
	}

	return values
}

// Changes removes the columns the user may not change.
func (f Fields) Changes(values db.Values) db.Values {
	for name := range values {
		if !f.Editable(name) {
			delete(values, name)
		}
	}

	return values
}

// Keep overwrites the submitted values the user may not change with the stored
// ones. Call it in a form's Rules method, and wrap those fields' rules in Check,
// because rules read the request and not the form.
func (f Fields) Keep(form, stored any) {
	submitted := reflect.ValueOf(form).Elem()
	original := reflect.Indirect(reflect.ValueOf(stored))

	for field := range submitted.Type().Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || f.Editable(name) {
			continue
		}
		submitted.FieldByIndex(field.Index).Set(original.FieldByIndex(field.Index))
	}
}
