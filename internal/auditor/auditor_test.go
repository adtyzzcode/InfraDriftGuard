package auditor

import (
"path/filepath"
"testing"
)

func TestCostAndSchemaDrift(t *testing.T) {
costRes, err := EvaluateCostDrift(
filepath.Join("..", "..", "configs", "desired_state.json"),
filepath.Join("..", "..", "configs", "live_state.json"),
)
if err != nil || costRes.DriftedCount != 1 {
t.Fatalf("expected 1 cost drift, got %+v (err=%v)", costRes, err)
}
schemaRes, err := EvaluateSchemaDrift(
filepath.Join("..", "..", "configs", "schema_local.json"),
filepath.Join("..", "..", "configs", "schema_cloud.json"),
)
if err != nil || schemaRes.InSync || len(schemaRes.MissingInCloud) != 1 {
t.Fatalf("expected 1 missing column in cloud, got %+v (err=%v)", schemaRes, err)
}
}
