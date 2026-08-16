package store

import (
	"encoding/json"
	"github.com/Xiang1218-Yu/work-flow/internal/domain"
	"os"
)

type FileStore struct{}

func (FileStore) Load(path string) (domain.Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Workflow{}, err
	}
	var w domain.Workflow
	if err = json.Unmarshal(data, &w); err != nil {
		return domain.Workflow{}, nil
	}
	return w, nil
}
