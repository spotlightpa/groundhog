package groundhogapp

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/earthboundkid/flagx/v2"
	"github.com/earthboundkid/hmacsig"
	"github.com/earthboundkid/versioninfo/v2"

	"github.com/getsentry/sentry-go"
)

const AppName = "Groundhog"

func CLI(args []string) int {
	var app appEnv
	err := app.ParseArgs(args)
	if err != nil {
		return 2
	}
	if err = app.Exec(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

func (app *appEnv) ParseArgs(args []string) error {
	fl := flag.NewFlagSet(AppName, flag.ContinueOnError)
	fl.Usage = func() {
		fmt.Fprintf(fl.Output(), `groundhog - %s

Preview server

Usage:

	groundhog [options]

Options:
`, versioninfo.Version)
		fl.PrintDefaults()
	}
	fl.StringVar(&app.addr, "addr", ":1249", "specify an address to listen on")
	sentryDSN := fl.String("sentry-dsn", "", "DSN `pseudo-URL` for Sentry")
	secret := fl.String("signing-secret", "", "`secret` for HMAC cookie signing")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if err := flagx.ParseEnv(fl, AppName); err != nil {
		return err
	}
	logger.SetPrefix(AppName + " ")
	logger.SetFlags(log.LstdFlags | log.Lshortfile)
	app.signer = hmacsig.NewSigner(*secret)
	if *secret == "" {
		logger.Println("WARNING: no signing-secret")
	}
	if err := app.initSentry(*sentryDSN); err != nil {
		return err
	}
	return nil
}

type appEnv struct {
	addr   string
	env    string
	signer hmacsig.Signer
}

func (app *appEnv) Exec() (err error) {
	logger.Printf("starting on %s", app.addr)
	return http.ListenAndServe(app.addr, app.routes())
}

func (app *appEnv) initSentry(dsn string) error {
	if dsn == "" {
		logger.Println("WARNING: no Sentry DSN")
		return nil
	}
	return sentry.Init(sentry.ClientOptions{
		Dsn:     dsn,
		Release: versioninfo.Revision,
	})
}

func (app *appEnv) isProd() bool {
	return strings.EqualFold(app.env, "prod")
}
