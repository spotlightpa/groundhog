package groundhogapp

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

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
		logger.Printf("FATAL: %v\n", err)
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
	logger.Print("starting")
	srv := http.Server{
		Handler:  app.routes(),
		ErrorLog: logger,
	}

	ln, err := net.Listen("tcp", app.addr)
	if err != nil {
		return err
	}
	logger.Printf("listening on %v", ln.Addr())
	idleConnsClosed := make(chan struct{})
	go func() {
		defer close(idleConnsClosed)
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt)
		<-sigint

		ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		logger.Printf("http.Server.Shutdown: %v", srv.Shutdown(ctx))
	}()
	err = srv.Serve(ln)
	logger.Printf("http.Server.Serve: %v", err)
	<-idleConnsClosed
	if err == http.ErrServerClosed {
		return nil
	}
	return err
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
