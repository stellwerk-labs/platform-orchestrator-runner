package rolloutexec

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	steps "github.com/stellwerk-labs/platform-orchestrator-runner/internal/pipelinesteps"
)

const ManifestValidationCapability = "manifest.validate.v1"

const ManifestValidationToolID = "validate-manifest-schema-v1"

// The schema projects DeploymentManifest and its referenced definitions from
// Data Plane's OpenAPI specification at a6f6a41aea5200d66a567c9bb31ef60ba0def73e.
//
//go:embed deployment-manifest.schema.json
var manifestSchema []byte

var compileManifestSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(manifestSchema))
	if err != nil {
		return nil, err
	}
	compiler := jsonschema.NewCompiler()
	const schemaID = "deployment-manifest.schema.json"
	if err = compiler.AddResource(schemaID, doc); err != nil {
		return nil, err
	}
	return compiler.Compile(schemaID)
})

func (e *Executor) builtinManifestValidation(id string) bool {
	return id == ManifestValidationToolID && contains(e.Capabilities, ManifestValidationCapability)
}

func validateManifest(manifest, parameters json.RawMessage) (steps.Result, error) {
	var values map[string]json.RawMessage
	if json.Unmarshal(parameters, &values) != nil || values == nil || len(values) != 0 {
		return steps.Result{}, errors.New("invalid manifest validation parameters")
	}
	schema, err := compileManifestSchema()
	if err != nil {
		return steps.Result{}, errors.New("manifest schema unavailable")
	}
	manifestValue, err := jsonschema.UnmarshalJSON(bytes.NewReader(manifest))
	if err != nil || schema.Validate(manifestValue) != nil {
		return steps.Result{}, errors.New("deployment manifest does not match schema")
	}
	return steps.Result{Decision: "allow", Category: "ok"}, nil
}
