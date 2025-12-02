package jsonReader

import (
	"encoding/json"
	"hw4/internal/domain/dto"
	"os"
)

type ReaderJson struct{}

func (rj *ReaderJson) ReadConfig(path string) (dto.Config, error) {
	var config dto.Config
	file, err := os.Open(path)
	if err != nil {
		return config, err
	}
	defer func() {
		_ = file.Close()
	}()
	err = json.NewDecoder(file).Decode(&config)
	return config, err
}
