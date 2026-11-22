package repositories

import (
	"database/sql"
	"fmt"
	"souleu/server/models"
	"strings"
	"time"
)

type FilRepository struct {
	db *sql.DB
}

func InitFilRepository(db *sql.DB) *FilRepository {
	return &FilRepository{db}
}

func (r *FilRepository) CreateFil(fil models.Fil) (int, error) {
	query := "INSERT INTO `fils` (`titre`, `fk_user`, `fk_tag`) VALUES (?,?,?);"

	sqlResult, sqlErr := r.db.Exec(query,
		fil.Titre,
		fil.User_c.Id,
		fil.Tag_c.Id,
	)

	if sqlErr != nil {
		return -1, fmt.Errorf(" Erreur ajout fil - Erreur : \n\t %s", sqlErr.Error())
	}

	id, idErr := sqlResult.LastInsertId()
	if idErr != nil {
		return -1, fmt.Errorf(" Erreur ajout fil - Erreur récupération identifiant : \n\t %s", idErr.Error())
	}

	return int(id), nil
}

func (r *FilRepository) ReadAll() ([]models.Fil, error) {
	var listFils []models.Fil

	sqlResult, sqlErr := r.db.Query("SELECT f.id, f.titre, f.statut, f.score, COALESCE(u.pseudo, 'Utilisateur supprimé'), COALESCE(t.id, 0), COALESCE(t.nom, 'Sans catégorie') FROM fils f LEFT JOIN users u ON f.fk_user = u.id LEFT JOIN tags t ON f.fk_tag = t.id WHERE f.statut != 'archivé' ORDER BY f.id ASC;")

	if sqlErr != nil {
		return listFils, fmt.Errorf("Erreur récupération fil - Erreur: \n\t %s", sqlErr.Error())
	}
	defer sqlResult.Close()
	for sqlResult.Next() {
		var fil models.Fil

		errScan := sqlResult.Scan(&fil.Id, &fil.Titre, &fil.Statut, &fil.Score, &fil.User_c.Pseudo, &fil.Tag_c.Id, &fil.Tag_c.Nom)
		if errScan != nil {
			return nil, errScan
		}
		listFils = append(listFils, fil)
	}
	return listFils, sqlResult.Err()
}

func (r *FilRepository) ReadById(id int) (models.Fil, error) {
	var fil models.Fil
	sqlErr := r.db.QueryRow("SELECT f.id, f.titre, f.statut, f.score, COALESCE(u.id, 0), COALESCE(u.pseudo, 'Utilisateur supprimé'), COALESCE(t.id, 0), COALESCE(t.nom, 'Sans catégorie') FROM fils f LEFT JOIN users u ON f.fk_user = u.id LEFT JOIN tags t ON f.fk_tag = t.id WHERE f.statut != 'archivé' AND f.id = ?;", id).
		Scan(&fil.Id, &fil.Titre, &fil.Statut, &fil.Score, &fil.User_c.Id, &fil.User_c.Pseudo, &fil.Tag_c.Id, &fil.Tag_c.Nom)

	if sqlErr != nil {
		if sqlErr == sql.ErrNoRows {
			return models.Fil{}, nil
		}
		return models.Fil{}, fmt.Errorf(" Erreur récupération produit - Erreur : \n\t %s", sqlErr.Error())
	}

	return fil, nil
}

func (r *FilRepository) FilByIdMessages(idFil int, tri string) ([]models.Message, error) {
	var listMessages []models.Message

	query := `SELECT m.id,
	m.contenu,
	m.date_publication,
	COALESCE(u.id, 0), COALESCE(u.pseudo, 'Utilisateur supprimé'),
	f.titre,
	COALESCE(t.id, 0),
	COUNT(CASE WHEN r.type_reaction = 'like' THEN 1 END) AS nb_likes,
    COUNT(CASE WHEN r.type_reaction = 'dislike' THEN 1 END) AS nb_dislikes,
	(COUNT(CASE WHEN r.type_reaction = 'like' THEN 1 END) - COUNT(CASE WHEN r.type_reaction = 'dislike' THEN 1 END)) AS score_popularite
	FROM messages m 
	LEFT JOIN users u ON m.fk_user = u.id 
	LEFT JOIN fils f ON m.fk_fil = f.id 
	LEFT JOIN tags t ON f.fk_tag = t.id 
	LEFT JOIN reactions r ON m.id = r.fk_message
	WHERE m.fk_fil = ? AND f.statut != 'archivé' 
	GROUP BY m.id, m.contenu, m.date_publication, u.id, u.pseudo, f.titre, t.id
	`
	switch tri {
	case "popularite":
		query += "ORDER BY score_popularite DESC, m.date_publication ASC, m.id ASC;"
	case "recent":
		query += "ORDER BY m.date_publication DESC, m.id DESC;"
	default:
		query += "ORDER BY m.date_publication ASC, m.id ASC;"
	}

	sqlResult, sqlErr := r.db.Query(query, idFil)
	if sqlErr != nil {
		return listMessages, fmt.Errorf("Erreur récupération messages - Erreur: \n\t %s", sqlErr.Error())
	}
	defer sqlResult.Close()
	for sqlResult.Next() {
		var message models.Message

		errScan := sqlResult.Scan(&message.Id, &message.Contenu, &message.PublishedAt, &message.User_c.Id, &message.User_c.Pseudo, &message.Fil_c.Titre, &message.Fil_c.Tag_c.Id, &message.NbLikes, &message.NbDislikes, &message.ScorePopularite)
		if errScan != nil {
			return nil, errScan
		}
		listMessages = append(listMessages, message)
	}
	return listMessages, sqlResult.Err()
}

func (r *FilRepository) CreateMessageFil(message models.Message) (int, error) {
	var statut string
	checkQuery := "SELECT statut FROM fils WHERE id = ?;"

	err := r.db.QueryRow(checkQuery, message.Fil_c.Id).Scan(&statut)
	if err != nil {
		return -1, fmt.Errorf("impossible de vérifier le statut du fil - Erreur : %s", err.Error())
	}

	if statut != "ouvert" {
		return -1, fmt.Errorf("impossible de publier : ce fil de discussion est %s", statut)
	}

	query := "INSERT INTO `messages` (`contenu`, `date_publication`, `fk_user`, `fk_fil`) VALUES (?,?,?,?) ;"

	sqlResult, sqlErr := r.db.Exec(query,
		message.Contenu,
		time.Now().Format("2006-01-02 15:04:05"),
		message.User_c.Id,
		message.Fil_c.Id,
	)

	if sqlErr != nil {
		return -1, fmt.Errorf(" Erreur ajout message - Erreur : \n\t %s", sqlErr.Error())
	}

	id, idErr := sqlResult.LastInsertId()
	if idErr != nil {
		return -1, fmt.Errorf(" Erreur ajout message - Erreur récupération identifiant : \n\t %s", idErr.Error())
	}

	return int(id), nil
}

func (r *FilRepository) FilsPetanque() ([]models.Fil, error) {
	var listFils []models.Fil

	sqlResult, sqlErr := r.db.Query("SELECT f.id, f.titre, f.statut, f.score, COALESCE(u.pseudo, 'Utilisateur supprimé'), COALESCE(t.id, 0), COALESCE(t.nom, 'Sans catégorie'), t.description FROM fils f LEFT JOIN users u ON f.fk_user = u.id LEFT JOIN tags t ON f.fk_tag = t.id WHERE f.statut != 'archivé' AND t.id = 1 ORDER BY f.id ASC;")

	if sqlErr != nil {
		return listFils, fmt.Errorf("Erreur récupération fil - Erreur: \n\t %s", sqlErr.Error())
	}
	defer sqlResult.Close()
	for sqlResult.Next() {
		var fil models.Fil

		errScan := sqlResult.Scan(&fil.Id, &fil.Titre, &fil.Statut, &fil.Score, &fil.User_c.Pseudo, &fil.Tag_c.Id, &fil.Tag_c.Nom, &fil.Tag_c.Description)
		if errScan != nil {
			return nil, errScan
		}
		listFils = append(listFils, fil)
	}
	return listFils, sqlResult.Err()
}

func (r *FilRepository) FilsCuisine() ([]models.Fil, error) {
	var listFils []models.Fil

	sqlResult, sqlErr := r.db.Query("SELECT f.id, f.titre, f.statut, f.score, COALESCE(u.pseudo, 'Utilisateur supprimé'), COALESCE(t.id, 0), COALESCE(t.nom, 'Sans catégorie'), t.description FROM fils f LEFT JOIN users u ON f.fk_user = u.id LEFT JOIN tags t ON f.fk_tag = t.id WHERE f.statut != 'archivé' AND t.id = 2 ORDER BY f.id ASC;")

	if sqlErr != nil {
		return listFils, fmt.Errorf("Erreur récupération fil - Erreur: \n\t %s", sqlErr.Error())
	}
	defer sqlResult.Close()
	for sqlResult.Next() {
		var fil models.Fil

		errScan := sqlResult.Scan(&fil.Id, &fil.Titre, &fil.Statut, &fil.Score, &fil.User_c.Pseudo, &fil.Tag_c.Id, &fil.Tag_c.Nom, &fil.Tag_c.Description)
		if errScan != nil {
			return nil, errScan
		}
		listFils = append(listFils, fil)
	}
	return listFils, sqlResult.Err()
}

func (r *FilRepository) FilsNature() ([]models.Fil, error) {
	var listFils []models.Fil

	sqlResult, sqlErr := r.db.Query("SELECT f.id, f.titre, f.statut, f.score, COALESCE(u.pseudo, 'Utilisateur supprimé'), COALESCE(t.id, 0), COALESCE(t.nom, 'Sans catégorie'), t.description FROM fils f LEFT JOIN users u ON f.fk_user = u.id LEFT JOIN tags t ON f.fk_tag = t.id WHERE f.statut != 'archivé' AND t.id = 3 ORDER BY f.id ASC;")

	if sqlErr != nil {
		return listFils, fmt.Errorf("Erreur récupération fil - Erreur: \n\t %s", sqlErr.Error())
	}
	defer sqlResult.Close()
	for sqlResult.Next() {
		var fil models.Fil

		errScan := sqlResult.Scan(&fil.Id, &fil.Titre, &fil.Statut, &fil.Score, &fil.User_c.Pseudo, &fil.Tag_c.Id, &fil.Tag_c.Nom, &fil.Tag_c.Description)
		if errScan != nil {
			return nil, errScan
		}
		listFils = append(listFils, fil)
	}
	return listFils, sqlResult.Err()
}

func (r *FilRepository) AjoutReaction(reaction models.Reaction) (int, error) {
	var currentType string

	query := "SELECT type_reaction FROM reactions WHERE fk_user = ? AND fk_message = ?; "

	err := r.db.QueryRow(query,
		reaction.User_c.Id,
		reaction.Message_c.Id).Scan(&currentType)

	if err != nil {
		if err == sql.ErrNoRows {
			queryInsert := "INSERT INTO reactions (fk_user, fk_message, type_reaction) VALUES (?, ?, ?);"
			_, errInsert := r.db.Exec(queryInsert,
				reaction.User_c.Id,
				reaction.Message_c.Id,
				reaction.Type_reac)
			if errInsert != nil {
				return -1, fmt.Errorf("Erreur insert réaction: %v", errInsert)
			}
			return 1, nil
		}
		return -1, fmt.Errorf("Erreur base de données lors de la sélection: %v", err)
	}

	currentType = strings.TrimSpace(currentType)
	targetType := strings.TrimSpace(reaction.Type_reac)

	if currentType == targetType {
		queryDelete := "DELETE FROM reactions WHERE fk_user = ? AND fk_message = ?;"
		_, errDelete := r.db.Exec(queryDelete,
			reaction.User_c.Id,
			reaction.Message_c.Id)
		if errDelete != nil {
			return -1, fmt.Errorf("Erreur delete réaction: %v", errDelete)
		}
		return 0, nil
	}

	queryUpdate := "UPDATE reactions SET type_reaction = ? WHERE fk_user = ? AND fk_message = ?;"
	_, errUpdate := r.db.Exec(queryUpdate,
		targetType,
		reaction.User_c.Id,
		reaction.Message_c.Id)
	if errUpdate != nil {
		return -1, fmt.Errorf("Erreur update réaction: %v", errUpdate)
	}
	return 1, nil
}

func (r *FilRepository) GetFilOwner(idFil int) (int, error) {
	var userID int
	query := "SELECT COALESCE(fk_user, 0) FROM fils WHERE id = ?;"
	err := r.db.QueryRow(query, idFil).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func (r *FilRepository) UpdateFilById(fil models.Fil) error {
	query := "UPDATE fils SET titre=?,`fk_tag`=? WHERE id=?;"

	sqlResult, sqlErr := r.db.Exec(query,
		fil.Titre,
		fil.Tag_c.Id,
		fil.Id)

	if sqlErr != nil {
		return fmt.Errorf(" Erreur modification fil - Erreur : \n\t %s", sqlErr.Error())
	}

	if nbrRow, _ := sqlResult.RowsAffected(); nbrRow <= 0 {
		return fmt.Errorf(" Erreur modification fil - Aucune ligne modifiée")
	}

	return nil
}

func (r *FilRepository) UpdateStatutFilById(fil models.Fil) error {
	query := "UPDATE fils SET statut=? WHERE id=?;"

	sqlResult, sqlErr := r.db.Exec(query,
		fil.Statut,
		fil.Id)

	if sqlErr != nil {
		return fmt.Errorf(" Erreur modification statut fil - Erreur : \n\t %s", sqlErr.Error())
	}

	if nbrRow, _ := sqlResult.RowsAffected(); nbrRow == 0 {
		return nil
	}

	return nil
}

func (r *FilRepository) DeleteFilById(id int) error {
	sqlResult, sqlErr := r.db.Exec("DELETE FROM fils WHERE id=?;", id)
	if sqlErr != nil {
		return fmt.Errorf(" Erreur suppression fil - Erreur : \n\t %s", sqlErr.Error())
	}

	if nbrRow, _ := sqlResult.RowsAffected(); nbrRow <= 0 {
		return fmt.Errorf(" Erreur suppression fil - Aucun fil supprime")
	}

	return nil
}

func (r *FilRepository) GetMessageOwner(idMessage int) (int, error) {
	var userID int
	query := "SELECT COALESCE(fk_user, 0) FROM messages WHERE id = ?;"
	err := r.db.QueryRow(query, idMessage).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func (r *FilRepository) UpdateMessageById(message models.Message) error {
	query := "UPDATE messages SET contenu=? WHERE id=?;"

	sqlResult, sqlErr := r.db.Exec(query,
		message.Contenu,
		message.Id)

	if sqlErr != nil {
		return fmt.Errorf(" Erreur modification message - Erreur : \n\t %s", sqlErr.Error())
	}

	if nbrRow, _ := sqlResult.RowsAffected(); nbrRow <= 0 {
		return fmt.Errorf(" Erreur modification message - Aucune ligne modifiée")
	}

	return nil
}

func (r *FilRepository) DeleteMessage(id int) error {
	sqlResult, sqlErr := r.db.Exec("DELETE FROM messages WHERE id=?;", id)
	if sqlErr != nil {
		return fmt.Errorf(" Erreur suppression message - Erreur : \n\t %s", sqlErr.Error())
	}

	if nbrRow, _ := sqlResult.RowsAffected(); nbrRow <= 0 {
		return fmt.Errorf(" Erreur suppression message - Aucun message supprime")
	}

	return nil
}
