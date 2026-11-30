package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"loomy-gateway/internal/config"
	"loomy-gateway/internal/db"
	"loomy-gateway/internal/pool"
	"loomy-gateway/internal/security"
	"loomy-gateway/internal/server"
)

func main() {
	subcmd := "serve"
	args := os.Args[1:]
	if len(args) > 0 && !stringsHasDash(args[0]) {
		subcmd = args[0]
		args = args[1:]
	}

	switch subcmd {
	case "serve":
		runServe(args)
	case "reset-admin":
		runResetAdmin(args)
	case "info":
		runInfo(args)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\nUsage: loomy-gateway [serve|reset-admin|info] -config <path>\n", subcmd)
		os.Exit(1)
	}
}

func stringsHasDash(s string) bool {
	return len(s) > 0 && s[0] == '-'
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfgPath := fs.String("config", "./config.json", "path to config.json")
	_ = fs.Parse(args)

	cfg, _, err := config.LoadOrInit(*cfgPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	masterKey, err := cfg.MasterKey()
	if err != nil {
		log.Fatalf("invalid master key: %v", err)
	}
	cipher, err := security.NewCipher(masterKey)
	if err != nil {
		log.Fatalf("init cipher failed: %v", err)
	}
	store, err := db.Open(cfg.DBPath(), cipher)
	if err != nil {
		log.Fatalf("open database failed: %v", err)
	}
	defer store.Close()

	created, adminUser, adminPass, err := store.EnsureInitialAdmin(cfg.InitAdminUser, cfg.InitAdminPass)
	if err != nil {
		log.Fatalf("init admin failed: %v", err)
	}
	if created {
		log.Println("================================================================")
		log.Printf("INITIAL ADMIN CREATED (shown once, change immediately in console)")
		log.Printf("  Admin Path : %s/", cfg.AdminPath)
		log.Printf("  Username   : %s", adminUser)
		log.Printf("  Password   : %s", adminPass)
		log.Println("================================================================")
	}

	poolMgr, err := pool.NewManager(store)
	if err != nil {
		log.Fatalf("init pool manager failed: %v", err)
	}
	poolMgr.Start()

	srv, err := server.New(cfg, store, poolMgr)
	if err != nil {
		log.Fatalf("init http server failed: %v", err)
	}

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("loomy-gateway listening on http://%s (admin console: %s/)", addr, cfg.AdminPath)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	poolMgr.Stop()
	log.Println("shutdown complete")
}

func runResetAdmin(args []string) {
	fs := flag.NewFlagSet("reset-admin", flag.ExitOnError)
	cfgPath := fs.String("config", "./config.json", "path to config.json")
	user := fs.String("user", "", "new admin username (optional, keeps existing)")
	pass := fs.String("pass", "", "new admin password (min 8 chars, random if empty)")
	_ = fs.Parse(args)

	cfg, _, err := config.LoadOrInit(*cfgPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	masterKey, err := cfg.MasterKey()
	if err != nil {
		log.Fatalf("invalid master key: %v", err)
	}
	cipher, err := security.NewCipher(masterKey)
	if err != nil {
		log.Fatalf("init cipher failed: %v", err)
	}
	store, err := db.Open(cfg.DBPath(), cipher)
	if err != nil {
		log.Fatalf("open database failed: %v", err)
	}
	defer store.Close()

	newPass := *pass
	if newPass == "" {
		newPass, err = security.GenerateStrongPassword(16)
		if err != nil {
			log.Fatalf("generate password failed: %v", err)
		}
	}
	finalUser, err := store.ResetFirstAdminPassword(*user, newPass)
	if err != nil {
		log.Fatalf("reset admin failed: %v", err)
	}
	fmt.Printf("Admin credentials updated (all previous sessions revoked):\n  Admin Path: %s/\n  Username  : %s\n  Password  : %s\n", cfg.AdminPath, finalUser, newPass)
}

func runInfo(args []string) {
	fs := flag.NewFlagSet("info", flag.ExitOnError)
	cfgPath := fs.String("config", "./config.json", "path to config.json")
	_ = fs.Parse(args)

	cfg, _, err := config.LoadOrInit(*cfgPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	fmt.Printf("Config     : %s\nListen     : %s:%d\nData Dir   : %s\nDB Path    : %s\nAdmin Path : %s/\n",
		cfg.ConfigFilePath, cfg.Host, cfg.Port, cfg.DataDir, cfg.DBPath(), cfg.AdminPath)
}
