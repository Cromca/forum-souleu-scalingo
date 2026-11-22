package config

import (
	"os"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestDatabaseURLPreservesEscapedCredentialsAndTLS(t *testing.T) {
	cfg, err := DatabaseConfigFromURL("mysql://test%40user:p%40ss%3Aword%2Ftest@[::1]:3307/souleu?useSSL=true&verifyServerCertificate=false")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.User != "test@user" || cfg.Passwd != "p@ss:word/test" || cfg.Addr != "[::1]:3307" || cfg.DBName != "souleu" || cfg.TLSConfig != "true" {
		t.Fatal("URL parsing lost credentials, address, database or strict TLS")
	}
	roundTrip, err := mysql.ParseDSN(cfg.FormatDSN())
	if err != nil || roundTrip.Passwd != cfg.Passwd || roundTrip.User != cfg.User {
		t.Fatal("driver DSN does not round-trip escaped credentials")
	}
	if roundTrip.TLS == nil || roundTrip.TLS.InsecureSkipVerify {
		t.Fatal("database certificate verification must stay enabled")
	}
}

func TestDatabaseURLRejectsInvalidAndUnsafeOptions(t *testing.T) {
	for _, raw := range []string{
		"mysql://user:sensitive_password@host/",
		"postgres://user:sensitive_password@host/db",
		"mysql://user:sensitive_password@host:99999/db",
		"mysql://user:sensitive_password@host/db?tls=skip-verify",
		"mysql://user:sensitive_password@host/db?tls=preferred",
		"mysql://user:sensitive_password@host/db?tls=true&useSSL=false",
		"mysql://user:sensitive_password@host/db?multiStatements=true",
		"mysql://user:sensitive_password@host/db?tls=true&tls=false",
		"mysql://user:sensitive_password@host/db?tls=%zz",
	} {
		_, err := DatabaseConfigFromURL(raw)
		if err == nil {
			t.Error("invalid URL accepted")
		} else if strings.Contains(err.Error(), "sensitive_password") {
			t.Error("configuration error disclosed the password")
		}
	}
}

func TestDatabaseConfigEnvironmentPriority(t *testing.T) {
	for _, key := range []string{"SCALINGO_MYSQL_URL", "DATABASE_URL", "MYSQL_CA_CERT", "DB_PASSWORD", "DB_PWD"} {
		t.Setenv(key, "")
	}
	t.Setenv("SCALINGO_MYSQL_URL", "mysql://scalingo:pass@host/scalingo_db?tls=true")
	t.Setenv("DATABASE_URL", "mysql://fallback:pass@host/fallback_db?tls=false")
	cfg, err := DatabaseConfig()
	if err != nil || cfg.DBName != "scalingo_db" || cfg.TLSConfig != "true" {
		t.Fatal("Scalingo URL must take precedence")
	}
	t.Setenv("SCALINGO_MYSQL_URL", "")
	cfg, err = DatabaseConfig()
	if err != nil || cfg.DBName != "fallback_db" {
		t.Fatal("DATABASE_URL fallback failed")
	}
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_NAME", "souleu")
	t.Setenv("DB_USER", "souleu")
	t.Setenv("DB_TLS", "false")
	t.Setenv("DB_PASSWORD", "new_password")
	t.Setenv("DB_PWD", "legacy_password")
	cfg, err = DatabaseConfig()
	if err != nil || cfg.Passwd != "new_password" {
		t.Fatal("DB_PASSWORD should take precedence over DB_PWD")
	}
	if err := os.Unsetenv("DB_PASSWORD"); err != nil {
		t.Fatal(err)
	}
	cfg, err = DatabaseConfig()
	if err != nil || cfg.Passwd != "legacy_password" {
		t.Fatal("DB_PWD compatibility failed")
	}
}
