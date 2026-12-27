package ollama

import (
	"testing"
)

func TestOllamaConnection(t *testing.T) {
	client := Newclient("http://127.0.0.1:11434")

	if err := client.CheckConnection(); err != nil {
		t.Fatalf("Ollama connection failed: %v", err)
	}
}

func TestListModels(t *testing.T) {
	client := Newclient("http://127.0.0.1:11434")

	models, err := client.ListModels()
	if err != nil {
		t.Fatalf("ListModels failed: %v", err)
	}

	if len(models) == 0 {
		t.Fatal("No Ollama models found")
	}

	for _, model := range models {
		t.Logf(
			"Model: %s | Parameters: %s | Quantization: %s",
			model.Name,
			model.Details.ParameterSize,
			model.Details.Quantization,
		)
	}
}
