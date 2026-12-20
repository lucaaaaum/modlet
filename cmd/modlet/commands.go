package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"modlet/ent"
	"modlet/ent/group"
	"modlet/internal/application/access"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"modlet/internal/infrastructure/config"
	"modlet/internal/infrastructure/database"
)

const usage = "usage: modlet token create -name <name> (-expires-in-days <days> | -never-expires) [-group <group>] | modlet version"

// runCommand serves the commands that need no running API, such as issuing
// the first token, which the API itself can't issue without one.
func runCommand(ctx context.Context, args []string, getenv func(string) string, readFile func(string) ([]byte, error), out io.Writer) error {
	switch {
	case len(args) == 1 && args[0] == "version":
		_, err := fmt.Fprintln(out, buildVersion())
		return err
	case len(args) >= 2 && args[0] == "token" && args[1] == "create":
		return createToken(ctx, args[2:], getenv, readFile, out)
	default:
		return errors.New(usage)
	}
}

func createToken(ctx context.Context, args []string, getenv func(string) string, readFile func(string) ([]byte, error), out io.Writer) error {
	flags := flag.NewFlagSet("token create", flag.ContinueOnError)
	name := flags.String("name", "", "unique name of the token, telling whom it is issued to")
	days := flags.Int("expires-in-days", 0, fmt.Sprintf("days until the token expires, 1 to %d", domainaccess.MaxExpirationDays))
	never := flags.Bool("never-expires", false, "issue a token that never expires")
	groupName := flags.String("group", domainaccess.GroupAdministrator, "permission group of the token")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return errors.New(usage)
	}
	expiration := domainaccess.Expiration{InDays: *days, Never: *never}
	if err := expiration.Validate(); err != nil {
		return err
	}

	cfg, err := config.Load(getenv, readFile)
	if err != nil {
		return err
	}
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}

	var secret string
	err = uow.NewManager(db).Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		groupEntity, err := client.Group.Query().Where(group.Name(*groupName)).Only(ctx)
		if ent.IsNotFound(err) {
			return fmt.Errorf("no group is named %q", *groupName)
		}
		if err != nil {
			return err
		}
		_, secret, err = access.IssueToken(ctx, client, *name, groupEntity, expiration)
		return err
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, secret)
	return err
}
