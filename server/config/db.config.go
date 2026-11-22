package config

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// DatabaseConfigFromURL accepts a MySQL URI. Errors omit its credentials.
func DatabaseConfigFromURL(raw string) (*mysql.Config, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "mysql" || u.Hostname() == "" || u.User == nil || u.User.Username() == "" || u.Fragment != "" {
		return nil, errors.New("invalid MySQL URL: expected mysql://user:password@host:port/database")
	}
	database := strings.TrimPrefix(u.Path, "/")
	if database == "" || strings.Contains(database, "/") {
		return nil, errors.New("MySQL URL must name one database")
	}
	port := u.Port()
	if port == "" {
		port = "3306"
	}
	if err := validPort(port); err != nil {
		return nil, err
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, errors.New("invalid MySQL URL parameters")
	}
	tlsMode := "true"
	for key, values := range query {
		if len(values) != 1 {
			return nil, errors.New("repeated MySQL URL parameter")
		}
		switch key {
		case "tls", "useSSL":
			if values[0] != "true" && values[0] != "false" {
				return nil, errors.New("MySQL TLS must be true or false; insecure verification modes are not supported")
			}
		case "verifyServerCertificate":
			if values[0] != "true" && values[0] != "false" {
				return nil, errors.New("invalid verifyServerCertificate parameter")
			}
			// Scalingo may include false in its URL. We still verify the
			// certificate; MYSQL_CA_CERT can supply a private database CA.
		default:
			return nil, errors.New("unsupported MySQL URL parameter")
		}
	}
	if query.Has("tls") {
		tlsMode = query.Get("tls")
	}
	if query.Has("useSSL") {
		if query.Has("tls") && query.Get("useSSL") != tlsMode {
			return nil, errors.New("conflicting MySQL TLS parameters")
		}
		tlsMode = query.Get("useSSL")
	}
	cfg := baseDatabaseConfig()
	cfg.User = u.User.Username()
	cfg.Passwd, _ = u.User.Password()
	cfg.Addr = net.JoinHostPort(u.Hostname(), port)
	cfg.DBName = database
	cfg.TLSConfig = tlsMode
	return cfg, nil
}

func baseDatabaseConfig() *mysql.Config {
	cfg := mysql.NewConfig()
	cfg.Net = "tcp"
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 10 * time.Second
	cfg.WriteTimeout = 10 * time.Second
	cfg.Params = map[string]string{"charset": "utf8mb4"}
	return cfg
}

func validPort(port string) error {
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("database port must be between 1 and 65535")
	}
	return nil
}

func DatabaseConfig() (*mysql.Config, error) {
	var cfg *mysql.Config
	var err error
	if raw := os.Getenv("SCALINGO_MYSQL_URL"); raw != "" {
		cfg, err = DatabaseConfigFromURL(raw)
	} else if raw := os.Getenv("DATABASE_URL"); raw != "" {
		cfg, err = DatabaseConfigFromURL(raw)
	} else {
		cfg = baseDatabaseConfig()
		cfg.User = os.Getenv("DB_USER")
		cfg.DBName = os.Getenv("DB_NAME")
		host := os.Getenv("DB_HOST")
		port := GetEnvWithDefault("DB_PORT", "3306")
		if cfg.User == "" || cfg.DBName == "" || host == "" {
			return nil, errors.New("set SCALINGO_MYSQL_URL or DB_HOST, DB_USER and DB_NAME")
		}
		if err = validPort(port); err != nil {
			return nil, err
		}
		cfg.Addr = net.JoinHostPort(host, port)
		var present bool
		cfg.Passwd, present = os.LookupEnv("DB_PASSWORD")
		if !present {
			cfg.Passwd = os.Getenv("DB_PWD")
		}
		cfg.TLSConfig = GetEnvWithDefault("DB_TLS", "false")
		if cfg.TLSConfig != "true" && cfg.TLSConfig != "false" {
			return nil, errors.New("DB_TLS must be true or false")
		}
	}
	if err != nil {
		return nil, err
	}
	pem := os.Getenv("MYSQL_CA_CERT")
	if pem == "" && cfg.TLSConfig == "true" && os.Getenv("SCALINGO_MYSQL_URL") != "" {
		// Scalingo ships its database CA in the application image. Outside
		// Scalingo the file can be absent and the system trust store applies.
		certificate, err := os.ReadFile("/usr/share/ca-certificates/Scalingo/scalingo-database.pem")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("cannot read Scalingo database CA certificate")
		}
		pem = string(certificate)
	}
	if pem != "" {
		if cfg.TLSConfig == "false" {
			return nil, errors.New("MYSQL_CA_CERT requires TLS")
		}
		roots, err := x509.SystemCertPool()
		if err != nil || roots == nil {
			roots = x509.NewCertPool()
		}
		if !roots.AppendCertsFromPEM([]byte(pem)) {
			return nil, errors.New("MYSQL_CA_CERT must contain a PEM certificate")
		}
		host, _, _ := net.SplitHostPort(cfg.Addr)
		name := fmt.Sprintf("souleu-%x", sha256.Sum256([]byte(pem+host)))
		if err := mysql.RegisterTLSConfig(name, &tls.Config{RootCAs: roots, ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return nil, errors.New("cannot register MySQL CA certificate")
		}
		cfg.TLSConfig = name
	}
	return cfg, nil
}

func OpenDB(ctx context.Context) (*sql.DB, error) {
	cfg, err := DatabaseConfig()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, errors.New("cannot initialize MySQL connection")
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(3 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, errors.New("cannot connect to MySQL; check database credentials, network and TLS certificate")
	}
	return db, nil
}

func InitDB() *sql.DB {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := OpenDB(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Print("BDD - Connexion reussie")
	return db
}
