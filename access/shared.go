package access

import (
	"context"
)

// PageAccess tells the frontend what to show. The server decides again on every
// request.
type PageAccess struct {
	Page  string `json:"page"`
	Level Level  `json:"level"`
	// Elements holds only the fields, sections and buttons below EDIT.
	Elements map[string]Level `json:"elements"`
}

func Shared(ctx context.Context, routeName string) (*PageAccess, error) {
	page, ok := PageOf(routeName)
	if !ok {
		return nil, nil
	}
	current, err := Of(ctx)
	if err != nil {
		return nil, err
	}

	shared := &PageAccess{Page: page.Route, Level: current.Page(page.Route), Elements: map[string]Level{}}
	for _, element := range page.Elements {
		if level := current.Element(page.Route, element.Name); level != Edit {
			shared.Elements[element.Name] = level
		}
	}

	return shared, nil
}
