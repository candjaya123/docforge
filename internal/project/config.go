package project

import (
	"fmt"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type RuntimeSettings struct {
	QCTarget             string   `yaml:"qc_target"`
	QCTargetBuild        string   `yaml:"qc_target_build"`
	AllowedEnvironments  []string `yaml:"allowed_environments"`
	ProductionAccessMode string   `yaml:"production_access"`
}

func ReadSettings(root string) (RuntimeSettings, error) {
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return RuntimeSettings{}, err
	}
	data, err := readProjectConfig(canonical)
	if err != nil {
		return RuntimeSettings{}, err
	}
	var config struct {
		Settings RuntimeSettings `yaml:"settings"`
		Security struct {
			AllowedEnvironments []string `yaml:"allowed_environments"`
			ProductionAccess    string   `yaml:"production_access"`
		} `yaml:"security"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return RuntimeSettings{}, fmt.Errorf("project.yaml malformed: %w", err)
	}
	config.Settings.AllowedEnvironments = config.Security.AllowedEnvironments
	config.Settings.ProductionAccessMode = config.Security.ProductionAccess
	return config.Settings, nil
}
