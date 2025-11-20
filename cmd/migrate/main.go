package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/urfave/cli/v2"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"

	_ "github.com/golang-migrate/migrate/v4/source/file"
)

var (
	options struct {
		databaseURL        string
		up                 bool
		migrateSourceFiles string
		project            string
	}
	defaultSourceFilePatter = "file://./migrations/%v/db"
)

func main() {
	config.LoadConfigs()
	app := &cli.App{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Destination: &options.project,
				Name:        "project",
				Value:       "",
				Usage:       "specify the project",
			},
			&cli.BoolFlag{
				Destination: &options.up,
				Name:        "up migration",
				Usage:       "specify the type of migration",
				Value:       false,
			},
		},
		Action: func(_ *cli.Context) error {
			if len(options.migrateSourceFiles) == 0 {
				options.migrateSourceFiles = fmt.Sprintf(defaultSourceFilePatter, options.project)
			}
			options.databaseURL = config.Values.DatabaseURL
			logx.Infof("migrate: run migration on project [%v] from source files %v", options.project, options.migrateSourceFiles)

			err := runMigrations(options.up, options.databaseURL)
			if err != nil {
				logx.Panicf("migrate: ran migration failure on project [%v] with errors %v", options.project, err)
				return err
			}
			logx.Infof("migrate: ran migration success")
			return nil
		},
	}
	if err := app.Run(os.Args); err != nil {
		panic(err)
	}
}

func runMigrations(up bool, dbStr string) error {
	p := &postgres.Postgres{}
	driver, err := p.Open(fmt.Sprintf("%v?sslmode=disable", dbStr))
	if err != nil {
		logx.Panicf("migrate: open driver connection migration failure on project [%v] with errors %v", options.project, err)
	}
	defer func() {
		if err = driver.Close(); err != nil {
			logx.Panicf("migrate: ran migration failure on project [%v] with errors %v", options.project, err)
		}
	}()
	m, err := migrate.NewWithDatabaseInstance(fmt.Sprintf(defaultSourceFilePatter, options.project), "", driver)
	if err != nil {
		logx.Panicf("migrate: ran migration failure on project [%v] with errors %v", options.project, err)
	}

	// Run migrations
	var errMigrate error
	if up {
		errMigrate = m.Up()
	} else {
		errMigrate = m.Steps(-1)
	}

	if errMigrate != nil && !errors.Is(errMigrate, migrate.ErrNoChange) {
		return errMigrate
	}

	logx.Infoln("migrate completed successfully.")
	return nil
}
