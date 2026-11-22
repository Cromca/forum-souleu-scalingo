package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	web "souleu/client/app"
	webconfig "souleu/client/config"
	"souleu/client/middleware"
	backend "souleu/server/app"
	"souleu/server/config"
	"souleu/server/migrations"
)

func main() {
	log.SetOutput(os.Stdout)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	config.LoadEnv()
	if len(args) > 1 || (len(args) == 1 && args[0] != "migrate" && args[0] != "seed") {
		return errors.New("usage : souleu [migrate|seed]")
	}
	var port string
	if len(args) == 0 {
		var err error
		port, err = webconfig.Port("8080")
		if err != nil {
			return err
		}
		if _, err := config.JWTSecret(); err != nil {
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	connect, cancel := context.WithTimeout(ctx, 10*time.Second)
	db, err := config.OpenDB(connect)
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()
	if len(args) == 1 {
		migrate, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		if args[0] == "migrate" {
			err = migrations.Apply(migrate, db)
		} else {
			err = migrations.Seed(migrate, db)
		}
		if err == nil {
			log.Printf("%s terminé", args[0])
		}
		return err
	}

	internal := backend.NewApp(db)
	srv := &http.Server{
		Addr: ":" + port, Handler: middleware.AccessLog(web.NewRouter(internal.Router)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second, WriteTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("écoute sur le port %s : %w", port, err)
	}
	log.Printf("Soulèu écoute sur le port %s", port)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		deadline, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(deadline); err != nil {
			log.Print("Délai d'arrêt du serveur dépassé")
		}
	}()
	if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-stopped
	return nil
}
