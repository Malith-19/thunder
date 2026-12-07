// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package bootstrap

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"

	"github.com/thunder-id/thunderid/internal/system/managedresource"
)

// defaultProjectDocument is the project the default resources are created in on a deployment that requires
// projects, unless the bundle has its own project with the same handle.
//
//go:embed default_project.yaml
var defaultProjectDocument string

const (
	defaultProjectHandle = "default"
	projectIDField       = "projectId"
)

// projectScopedTypes are the bundle's resource types that belong to a project on a deployment that requires
// projects. Organization units are left out: the default organization unit is shared by every project.
var projectScopedTypes = map[string]bool{
	managedresource.TypeApplication:             true,
	managedresource.TypeAgent:                   true,
	managedresource.TypeAuthorizationDetailType: true,
	managedresource.TypeFlow:                    true,
	managedresource.TypeLayout:                  true,
	managedresource.TypeTheme:                   true,
	managedresource.TypeNotificationTemplate:    true,
	managedresource.TypePresentationDefinition:  true,
	managedresource.TypeCredentialConfiguration: true,
}

// placeInDefaultProject puts the bundle's project-scoped resources that name no project in the default
// project, adding that project when the bundle has none with its handle. A resource that names a project
// keeps it.
func placeInDefaultProject(content []byte) ([]byte, error) {
	docs, err := decodeDocuments(content)
	if err != nil {
		return nil, err
	}
	projectID := findProjectID(docs, defaultProjectHandle)
	if projectID == "" {
		defaults, err := decodeDocuments([]byte(defaultProjectDocument))
		if err != nil {
			return nil, fmt.Errorf("failed to read the default project definition: %w", err)
		}
		projectID = fieldValue(defaults[0], "id")
		docs = append(defaults, docs...)
	}

	for _, doc := range docs {
		if !projectScopedTypes[fieldValue(doc, "resource_type")] || fieldValue(doc, projectIDField) != "" {
			continue
		}
		setField(doc, projectIDField, projectID)
	}
	return encodeDocuments(docs)
}

// decodeDocuments reads each YAML document's root mapping.
func decodeDocuments(content []byte) ([]*yaml.Node, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	var docs []*yaml.Node
	for {
		var doc yaml.Node
		err := decoder.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return docs, nil
		}
		if err != nil {
			return nil, fmt.Errorf("failed to parse a bootstrap document: %w", err)
		}
		if len(doc.Content) == 0 {
			continue
		}
		docs = append(docs, doc.Content[0])
	}
}

// encodeDocuments writes the documents back as one multi-document payload.
func encodeDocuments(docs []*yaml.Node) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	for _, doc := range docs {
		if err := encoder.Encode(doc); err != nil {
			return nil, fmt.Errorf("failed to write a bootstrap document: %w", err)
		}
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("failed to write the bootstrap documents: %w", err)
	}
	return buffer.Bytes(), nil
}

// findProjectID returns the ID of the bundle's project with the given handle, or "" when there is none.
func findProjectID(docs []*yaml.Node, handle string) string {
	for _, doc := range docs {
		if fieldValue(doc, "resource_type") == managedresource.TypeProject && fieldValue(doc, "handle") == handle {
			return fieldValue(doc, "id")
		}
	}
	return ""
}

// fieldValue returns a top-level scalar field of a mapping, or "" when it is absent.
func fieldValue(node *yaml.Node, key string) string {
	if node.Kind != yaml.MappingNode {
		return ""
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1].Value
		}
	}
	return ""
}

// setField adds a top-level scalar field to a mapping.
func setField(node *yaml.Node, key, value string) {
	node.Content = append(node.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
}
