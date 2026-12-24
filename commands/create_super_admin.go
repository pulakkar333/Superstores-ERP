package commands

import (
	"context"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
	"app/models"
	"app/rules"
	"app/settings"
)

// CreateSuperAdmin adds a Super Admin to the system company.
type CreateSuperAdmin struct{}

func (*CreateSuperAdmin) Name() string { return "superadmin:create" }
func (*CreateSuperAdmin) Description() string {
	return "Create a Super Admin who runs the whole system"
}

type newSuperAdmin struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`

	passwordLength int
}

func (f *newSuperAdmin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Username, rule.Required, rules.Username{}, model.Unique[models.User]()),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Password.Min(f.passwordLength), hash.Password),
	)
}

func (*CreateSuperAdmin) Run(ctx context.Context, c *console.Console) error {
	current, err := settings.Current(ctx)
	if err != nil {
		return err
	}
	input := newSuperAdmin{passwordLength: current.PasswordLength}

	if input.Name, err = c.Ask(ctx, "Full name", console.Required()); err != nil {
		return err
	}
	if input.Username, err = c.Ask(ctx, "Username", console.Required()); err != nil {
		return err
	}
	if input.Email, err = c.Ask(ctx, "Email address", console.Required()); err != nil {
		return err
	}
	if input.Password, err = c.Secret(ctx, "Password", console.Required()); err != nil {
		return err
	}
	confirmation, err := c.Secret(ctx, "Repeat the password", console.Required())
	if err != nil {
		return err
	}

	input.Username = strings.ToLower(input.Username)
	input.Email = strings.ToLower(input.Email)

	failed, err := validation.Validate(ctx, &input)
	if err != nil {
		return err
	}
	if input.Password != confirmation {
		failed.Add("password", "The passwords don't match.")
	}
	if len(failed) > 0 {
		for _, problem := range failed {
			c.Error(strings.Join(problem.Messages, " "))
		}

		return console.Exit(1)
	}

	user, err := actions.CreateSuperAdmin(ctx, actions.UserInput{
		Name:     input.Name,
		Username: input.Username,
		Email:    input.Email,
	}, input.Password)
	if err != nil {
		return err
	}

	c.Successf("%s can now sign in as a Super Admin.", user.Name)

	return nil
}
