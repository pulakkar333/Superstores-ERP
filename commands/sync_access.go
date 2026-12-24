package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/access"
)

// SyncAccess copies the page registry to the database. Run it after every
// deployment that adds or renames a page.
type SyncAccess struct {
	prune bool
}

func (*SyncAccess) Name() string        { return "access:sync" }
func (*SyncAccess) Description() string { return "Copy the page registry to the database" }

func (s *SyncAccess) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&s.prune, "prune", false, "Delete pages that are no longer in the code, with the access given to them")
}

func (s *SyncAccess) Run(ctx context.Context, c *console.Console) error {
	result, err := access.Sync(ctx, s.prune)
	if err != nil {
		return err
	}

	for _, name := range result.Added {
		c.Infof("Added %s.", name)
	}
	for _, name := range result.Unknown {
		if s.prune {
			c.Infof("Deleted %s.", name)
		} else {
			c.Warnf("%s is no longer in the code. Run access:sync --prune to delete it.", name)
		}
	}
	c.Successf("The page registry is up to date.")

	return nil
}
