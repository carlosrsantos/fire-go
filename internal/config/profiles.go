package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Profile struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	ProjectID       string `json:"projectId"`
	DatabaseID      string `json:"databaseId"`
	AuthType        string `json:"authType"`
	CredentialsPath string `json:"credentialsPath"`
	Environment     string `json:"environment"`
	ReadOnly        bool   `json:"readOnly"`
}

type profileFile struct {
	Version     int       `json:"version"`
	Connections []Profile `json:"connections"`
}

type Store struct{ Path string }

func UserStore() (Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{}, err
	}
	return Store{Path: filepath.Join(dir, "FireGo", "connections.json")}, nil
}

func (s Store) Read() ([]Profile, error) {
	raw, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return []Profile{}, nil
	}
	if err != nil {
		return nil, err
	}
	var file profileFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	if file.Version != 1 || file.Connections == nil {
		return nil, errors.New("configuração inválida ou versão incompatível")
	}
	seen := make(map[string]bool, len(file.Connections))
	for _, p := range file.Connections {
		if p.ID == "" || seen[p.ID] {
			return nil, errors.New("identificador de perfil ausente ou duplicado")
		}
		seen[p.ID] = true
	}
	return file.Connections, nil
}

// Write substitui o arquivo após concluir a gravação. O App serializa as alterações.
func (s Store) Write(profiles []Profile) error {
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "connections-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	data, err := json.MarshalIndent(profileFile{Version: 1, Connections: profiles}, "", "  ")
	if err == nil {
		_, err = f.Write(append(data, '\n'))
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(f.Name(), s.Path); err != nil {
		return fmt.Errorf("substituir configuração: %w", err)
	}
	return nil
}
