package ocrlib_test

import (
	"context"
	"testing"

	"github.com/loopsrage/gotools/lib/ocrlib"
	"github.com/loopsrage/gotools/lib/ollamalib"
	"github.com/ollama/ollama/api"
)

type stubOllamaClient struct {
	model    string
	response string
}

func (s *stubOllamaClient) Model() string          { return s.model }
func (s *stubOllamaClient) EmbeddingModel() string { return "" }
func (s *stubOllamaClient) Embeddings(_ *api.EmbeddingRequest) ([]float64, error) {
	return nil, nil
}
func (s *stubOllamaClient) NewRequest(prompt string, ctx []int, images []api.ImageData) *api.GenerateRequest {
	return &api.GenerateRequest{Model: s.model, Prompt: prompt, Context: ctx, Images: images}
}
func (s *stubOllamaClient) Request(req *api.GenerateRequest, handle ollamalib.GenerateResponseWrapper) error {
	return handle(req)(api.GenerateResponse{Response: s.response})
}

func TestOllamaProviderWithClientInterface(t *testing.T) {
	var cl ollamalib.Client = &stubOllamaClient{model: "llava-test", response: "  HELLO INTERFACE  "}
	prov, err := ocrlib.NewOllamaProviderWithClient(cl, "", "")
	if err != nil {
		t.Fatalf("NewOllamaProviderWithClient: %v", err)
	}

	var reg ocrlib.ProviderRegistry = ocrlib.NewRegistry()
	if err := reg.Register(prov); err != nil {
		t.Fatalf("Register: %v", err)
	}
	got, ok := reg.Get("ollama")
	if !ok {
		t.Fatal("expected ollama provider in registry")
	}

	res, err := got.Recognize(context.Background(), ocrlib.RecognizeRequest{
		ImagePNG: []byte("fake-png"),
	})
	if err != nil {
		t.Fatalf("Recognize: %v", err)
	}
	if res.Text != "HELLO INTERFACE" || res.ModelID != "ollama:llava-test" {
		t.Fatalf("unexpected RecognizeResult: %+v", res)
	}
}
