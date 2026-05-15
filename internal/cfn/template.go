// Package cfn models a CloudFormation template and marshals it to YAML or JSON.
package cfn

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Template is a minimal CloudFormation template.
// Parameters, Mappings, Outputs etc. will be added as the prototype grows.
type Template struct {
	AWSTemplateFormatVersion string              `yaml:"AWSTemplateFormatVersion,omitempty" json:"AWSTemplateFormatVersion,omitempty"`
	Description              string              `yaml:"Description,omitempty" json:"Description,omitempty"`
	Resources                map[string]Resource `yaml:"Resources" json:"Resources"`
}

// Resource is a single CloudFormation resource.
type Resource struct {
	Type       string                 `yaml:"Type" json:"Type"`
	Properties map[string]interface{} `yaml:"Properties,omitempty" json:"Properties,omitempty"`
}

// NewTemplate returns a template with sensible defaults.
func NewTemplate(description string) *Template {
	return &Template{
		AWSTemplateFormatVersion: "2010-09-09",
		Description:              description,
		Resources:                map[string]Resource{},
	}
}

// AddResource adds a resource under the given logical ID.
func (t *Template) AddResource(logicalID string, r Resource) {
	t.Resources[logicalID] = r
}

// ToYAML returns the YAML representation.
func (t *Template) ToYAML() ([]byte, error) {
	b, err := yaml.Marshal(t)
	if err != nil {
		return nil, fmt.Errorf("marshal yaml: %w", err)
	}
	return b, nil
}

// ToJSON returns the indented JSON representation.
func (t *Template) ToJSON() ([]byte, error) {
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal json: %w", err)
	}
	return b, nil
}
