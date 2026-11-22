package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"souleu/client/dto"
	"strconv"
)

type FilApi struct {
	handler http.Handler
}

func InitFilApi(handler http.Handler) *FilApi {
	return &FilApi{handler: handler}
}

func (api *FilApi) executeRequest(req *http.Request, result interface{}) (int, error) {
	req.Header.Set("Content-Type", "application/json")
	resp, err := dispatch(api.handler, req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return resp.StatusCode, readErr
	}

	if resp.StatusCode >= 400 {
		return resp.StatusCode, StatusError{Code: resp.StatusCode}
	}

	if result != nil {
		if err = json.Unmarshal(body, result); err != nil {
			return resp.StatusCode, fmt.Errorf("Erreur decode données - %s", err.Error())
		}
	}

	return resp.StatusCode, nil
}

func (api *FilApi) Create(fil dto.FilDto, token string) (int, dto.FilDto, error) {
	payload, err := json.Marshal(fil)
	if err != nil {
		return 0, dto.FilDto{}, err
	}

	req, err := http.NewRequest(http.MethodPost, "/api/fils", bytes.NewReader(payload))
	if err != nil {
		return 0, dto.FilDto{}, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	var created dto.FilDto
	_, err = api.executeRequest(req, &created)
	if err != nil {
		return 0, dto.FilDto{}, err
	}

	return created.Id, created, nil
}

func (api *FilApi) CreateMessage(message dto.MessageDto, filId int, token string) (int, dto.MessageDto, error) {
	payload, err := json.Marshal(message)
	if err != nil {
		return 0, dto.MessageDto{}, err
	}

	url := fmt.Sprintf("/api/fil/%d/messages", filId)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return 0, dto.MessageDto{}, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	var created dto.MessageDto
	_, err = api.executeRequest(req, &created)
	if err != nil {
		return 0, dto.MessageDto{}, err
	}

	return created.Id, created, nil
}

func (api *FilApi) ReadAll() ([]dto.FilDto, error) {
	req, err := http.NewRequest(http.MethodGet, "/api/fils", nil)
	if err != nil {
		return nil, err
	}

	var list []dto.FilDto
	_, err = api.executeRequest(req, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (api *FilApi) ReadById(id int) (dto.FilDto, error) {
	req, err := http.NewRequest(http.MethodGet, "/api/fil/"+strconv.Itoa(id), nil)
	if err != nil {
		return dto.FilDto{}, err
	}

	var fil dto.FilDto
	status, err := api.executeRequest(req, &fil)
	if err != nil {
		if status == http.StatusNotFound {
			return dto.FilDto{}, nil
		}
		return dto.FilDto{}, err
	}

	return fil, nil
}

func (api *FilApi) ReadByIdMessages(id int, tri string) ([]dto.MessageDto, error) {
	req, err := http.NewRequest(http.MethodGet, "/api/fil/"+strconv.Itoa(id)+"/messages?tri="+tri, nil)
	if err != nil {
		return nil, err
	}

	var messages []dto.MessageDto

	status, err := api.executeRequest(req, &messages)
	if err != nil {
		if status == http.StatusNotFound {
			return []dto.MessageDto{}, nil
		}
		return nil, err
	}

	return messages, nil
}

func (api *FilApi) FilsPetanque() ([]dto.FilDto, error) {
	req, err := http.NewRequest(http.MethodGet, "/api/fils/petanque", nil)
	if err != nil {
		return nil, err
	}

	var list []dto.FilDto
	_, err = api.executeRequest(req, &list)
	if err != nil {
		return nil, err
	}

	return list, nil
}

func (api *FilApi) FilsCuisine() ([]dto.FilDto, error) {
	req, err := http.NewRequest(http.MethodGet, "/api/fils/cuisine", nil)
	if err != nil {
		return nil, err
	}

	var list []dto.FilDto
	_, err = api.executeRequest(req, &list)
	if err != nil {
		return nil, err
	}

	return list, nil
}

func (api *FilApi) FilsNature() ([]dto.FilDto, error) {
	req, err := http.NewRequest(http.MethodGet, "/api/fils/nature", nil)
	if err != nil {
		return nil, err
	}

	var list []dto.FilDto
	_, err = api.executeRequest(req, &list)
	if err != nil {
		return nil, err
	}

	return list, nil
}

func (api *FilApi) AjoutReaction(reaction dto.Reaction, token string) (int, dto.Reaction, error) {

	payload, err := json.Marshal(reaction)
	if err != nil {
		return -1, dto.Reaction{}, err
	}

	req, err := http.NewRequest(http.MethodPost, "/api/message/reaction", bytes.NewReader(payload))
	if err != nil {
		return 0, dto.Reaction{}, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	var created dto.Reaction
	_, err = api.executeRequest(req, &created)
	if err != nil {
		return 0, dto.Reaction{}, err
	}

	return 1, created, nil
}

func (api *FilApi) UpdateFilById(fil dto.FilDto, token string) error {
	payload, err := json.Marshal(fil)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPut, "/api/fil/"+strconv.Itoa(fil.Id), bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	_, err = api.executeRequest(req, nil)
	return err
}

func (api *FilApi) DeleteFilById(id int, token string) error {
	req, err := http.NewRequest(http.MethodDelete, "/api/fil/"+strconv.Itoa(id), nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	_, err = api.executeRequest(req, nil)
	return err
}

func (api *FilApi) UpdateStatutFilById(fil dto.FilDto, token string) error {
	payload, err := json.Marshal(fil)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPut, "/api/dashboard/fil/"+strconv.Itoa(fil.Id), bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	_, err = api.executeRequest(req, nil)
	return err
}

func (api *FilApi) UpdateMessageById(message dto.MessageDto, token string) error {
	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPut, "/api/message/update", bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	_, err = api.executeRequest(req, nil)
	return err
}

func (api *FilApi) DeleteMessage(id int, token string) error {
	messageDto := dto.MessageDto{
		Id: id,
	}

	payload, err := json.Marshal(messageDto)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodDelete, "/api/message/delete", bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	_, err = api.executeRequest(req, nil)
	return err
}
