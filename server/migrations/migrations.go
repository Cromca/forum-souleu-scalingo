// Package migrations applique les évolutions du schéma sans supprimer les données.
package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"time"
)

//go:embed *.sql
var scripts embed.FS

// Apply exécute les migrations non encore appliquées dans l'ordre de leur nom.
// Les DDL MySQL ne sont pas transactionnels : chaque instruction de la migration
// initiale est réexécutable si un déploiement s'interrompt avant son enregistrement.
func Apply(ctx context.Context, db *sql.DB) error {
	conn, release, err := lock(ctx, db)
	if err != nil {
		return err
	}
	defer release()

	_, err = conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version BIGINT NOT NULL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		checksum CHAR(64) NOT NULL,
		applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`)
	if err != nil {
		return fmt.Errorf("création du suivi des migrations : %w", err)
	}

	names, err := fs.Glob(scripts, "*.sql")
	if err != nil {
		return fmt.Errorf("lecture des migrations : %w", err)
	}
	for _, name := range names {
		version, err := strconv.ParseInt(strings.SplitN(name, "_", 2)[0], 10, 64)
		if err != nil || version < 1 {
			return fmt.Errorf("nom de migration invalide : %s", name)
		}
		content, err := scripts.ReadFile(name)
		if err != nil {
			return fmt.Errorf("lecture de %s : %w", name, err)
		}
		// Un checkout Windows peut utiliser CRLF ; l'empreinte doit rester
		// identique lors du déploiement Linux.
		content = []byte(strings.ReplaceAll(string(content), "\r\n", "\n"))
		checksum := fmt.Sprintf("%x", sha256.Sum256(content))
		var recordedChecksum string
		err = conn.QueryRowContext(ctx, "SELECT checksum FROM schema_migrations WHERE version = ?", version).Scan(&recordedChecksum)
		if err == nil {
			if recordedChecksum != checksum {
				return fmt.Errorf("migration %s modifiée après application ; ajouter une nouvelle version", name)
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("lecture de la version %d : %w", version, err)
		}

		// Les scripts contiennent des DDL simples sans procédures ni ';' littéraux.
		// On exécute une instruction à la fois, sans activer multiStatements.
		for index, statement := range strings.Split(string(content), ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if _, err := conn.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("migration %s, instruction %d : %w", name, index+1, err)
			}
		}
		if _, err := conn.ExecContext(ctx, "INSERT INTO schema_migrations (version, name, checksum) VALUES (?, ?, ?)", version, name, checksum); err != nil {
			return fmt.Errorf("enregistrement de %s : %w", name, err)
		}
	}
	return nil
}

// Seed ajoute seulement les trois catégories attendues par les routes du forum.
// Il ne crée aucun compte et ne remplace aucune donnée déjà présente.
func Seed(ctx context.Context, db *sql.DB) error {
	if err := Apply(ctx, db); err != nil {
		return err
	}
	conn, release, err := lock(ctx, db)
	if err != nil {
		return err
	}
	defer release()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("début du seed : %w", err)
	}
	defer tx.Rollback()

	tags := []struct {
		id          int
		name        string
		description string
	}{
		{1, "Pétanque", "Règles officielles et astuces du carreau."},
		{2, "Cuisine du Sud", "Les secrets des recettes provençales."},
		{3, "Coins secrets", "Les plus belles calanques et balades cachées de Provence."},
	}
	for _, tag := range tags {
		var name string
		err := tx.QueryRowContext(ctx, "SELECT nom FROM tags WHERE id = ?", tag.id).Scan(&name)
		if err == nil {
			if name != tag.name {
				return fmt.Errorf("seed interrompu : l'identifiant de catégorie %d est déjà utilisé", tag.id)
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("lecture de la catégorie %d : %w", tag.id, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO tags (id, nom, description) VALUES (?, ?, ?)", tag.id, tag.name, tag.description); err != nil {
			return fmt.Errorf("création de la catégorie %d : %w", tag.id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation du seed : %w", err)
	}
	return nil
}

// Le verrou est attaché à une connexion, pas au pool. Son nom est propre à la
// base pour que deux applications utilisant la même base ne migrent pas en même temps.
func lock(ctx context.Context, db *sql.DB) (*sql.Conn, func(), error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("connexion pour les migrations : %w", err)
	}
	var database string
	if err := conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&database); err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("identification de la base : %w", err)
	}
	name := fmt.Sprintf("souleu-migrations-%x", sha256.Sum256([]byte(database)))[:64]
	var acquired sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 10)", name).Scan(&acquired); err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("verrouillage des migrations : %w", err)
	}
	if !acquired.Valid || acquired.Int64 != 1 {
		conn.Close()
		return nil, nil, errors.New("une autre migration est en cours ; réessayer plus tard")
	}
	release := func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var released sql.NullInt64
		err := conn.QueryRowContext(cleanupCtx, "SELECT RELEASE_LOCK(?)", name).Scan(&released)
		if err != nil || !released.Valid || released.Int64 != 1 {
			// Ne jamais remettre dans le pool une connexion gardant un verrou.
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
		conn.Close()
	}
	return conn, release, nil
}
