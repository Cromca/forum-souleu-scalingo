package migrations_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"souleu/server/config"
	"souleu/server/migrations"
	"souleu/server/repositories"
	"testing"
	"time"
)

// TEST_MYSQL_URL doit désigner une base de test dédiée. Le test n'efface que les
// données qu'il crée ; il conserve le schéma et les catégories après son passage.
func TestApplyAndSeedPreserveExistingData(t *testing.T) {
	rawURL := os.Getenv("TEST_MYSQL_URL")
	if rawURL == "" {
		t.Skip("TEST_MYSQL_URL non définie : test d'intégration MySQL ignoré")
	}
	settings, err := config.DatabaseConfigFromURL(rawURL)
	if err != nil {
		t.Fatal("TEST_MYSQL_URL invalide")
	}
	db, err := sql.Open("mysql", settings.FormatDSN())
	if err != nil {
		t.Fatal("impossible d'ouvrir la connexion de test")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatalf("première migration : %v", err)
	}
	if err := migrations.Seed(ctx, db); err != nil {
		t.Fatalf("premier seed : %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	user, err := db.ExecContext(ctx,
		"INSERT INTO users (pseudo, email, passwd) VALUES (?, ?, ?)",
		"migration_"+suffix, "migration_"+suffix+"@example.invalid", "integration-test-not-a-valid-password-hash")
	if err != nil {
		t.Fatalf("création de la sentinelle : %v", err)
	}
	userID, err := user.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM users WHERE id = ?", userID)
	thread, err := db.ExecContext(ctx,
		"INSERT INTO fils (titre, fk_user, fk_tag) VALUES (?, ?, 1)", "Migration "+suffix, userID)
	if err != nil {
		t.Fatal(err)
	}
	threadID, err := thread.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM fils WHERE id = ?", threadID)
	if _, err := db.ExecContext(ctx,
		"INSERT INTO messages (contenu, fk_user, fk_fil) VALUES (?, ?, ?)",
		"Contenu conservé après redéploiement", userID, threadID); err != nil {
		t.Fatal(err)
	}

	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatalf("deuxième migration : %v", err)
	}
	if err := migrations.Seed(ctx, db); err != nil {
		t.Fatalf("deuxième seed : %v", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages m
		JOIN fils f ON m.fk_fil = f.id JOIN users u ON f.fk_user = u.id
		WHERE u.id = ? AND f.id = ? AND m.contenu = ?`,
		userID, threadID, "Contenu conservé après redéploiement").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("le redéploiement a modifié les données : %d message(s) conservé(s)", count)
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tags WHERE id IN (1, 2, 3)").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("catégories attendues après deux seeds : 3, reçu %d", count)
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = 1").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("la version initiale doit être enregistrée une fois, reçu %d", count)
	}

	// Les clés étrangères conservent les publications si le compte disparaît.
	if _, err := db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", userID); err != nil {
		t.Fatal(err)
	}
	forum := repositories.InitFilRepository(db)
	fil, err := forum.ReadById(int(threadID))
	if err != nil || fil.Id != int(threadID) || fil.User_c.Pseudo != "Utilisateur supprimé" {
		t.Fatalf("fil inaccessible après suppression de son auteur : %v", err)
	}
	messages, err := forum.FilByIdMessages(int(threadID), "recent")
	if err != nil || len(messages) != 1 || messages[0].User_c.Pseudo != "Utilisateur supprimé" {
		t.Fatalf("message inaccessible après suppression de son auteur : %v", err)
	}
}
