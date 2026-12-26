package ocrlib

import (
	"context"
	"errors"
	"strings"

	harnesses "github.com/loopsrage/go_harness"
	anyocr "github.com/loopsrage/go_polyphonicmodel/anyspecialists/ocr"
	"github.com/loopsrage/go_polyphonicmodel/visionembed"
)

// MLToolsProvider adapts go_polyphonicmodel's unified AnyOCRExpert (or any custom harnesses.Inferrer)
// into a swappable ocrlib.Provider under either the "mltools" or "anyocr" provider key.
type MLToolsProvider struct {
	name   string
	expert *anyocr.AnyOCRExpert
	rec    *visionembed.SequenceRecognizer
}

var _ Provider = (*MLToolsProvider)(nil)

// NewMLToolsProvider constructs the built-in neural OCR provider backed by AnyOCRExpert ("mltools").
func NewMLToolsProvider(cfg MLToolsProviderConfig) (*MLToolsProvider, error) {
	ex, err := anyocr.NewAnyOCRExpert(anyocr.AnyOCRConfig{
		HeadType:                 cfg.HeadType,
		EmbedDim:                 64,
		BeamSize:                 cfg.BeamSize,
		Seed:                     cfg.Seed,
		EnableVisualEmbedding:    true,
		EnableDocExtractor:       true,
		EnableSpatialGlyphExpert: true,
	})
	if err != nil {
		return nil, err
	}
	return &MLToolsProvider{name: "mltools", expert: ex}, nil
}

// NewAnyOCRProvider constructs the first-class "anyocr" provider backed by AnyOCRExpert.
func NewAnyOCRProvider(cfg MLToolsProviderConfig) (*MLToolsProvider, error) {
	mp, err := NewMLToolsProvider(cfg)
	if err != nil {
		return nil, err
	}
	mp.name = "anyocr"
	return mp, nil
}

// NewAnyOCRProviderFromExpert aliases an existing AnyOCRExpert under provider key "anyocr"
// so "mltools" and "anyocr" share a single in-memory expert instance.
func NewAnyOCRProviderFromExpert(ex *anyocr.AnyOCRExpert) *MLToolsProvider {
	if ex == nil {
		return nil
	}
	return &MLToolsProvider{name: "anyocr", expert: ex}
}

// NewHarnessOCRProvider wraps any custom harnesses.Inferrer into an ocrlib.Provider.
func NewHarnessOCRProvider(name, modelID string, inferrer harnesses.Inferrer, vocab []rune) (*MLToolsProvider, error) {
	rec, err := visionembed.NewHarnessSequenceRecognizer(name, modelID, inferrer, vocab)
	if err != nil {
		return nil, err
	}
	return &MLToolsProvider{name: strings.TrimSpace(name), rec: rec}, nil
}

// Expert returns the underlying unified AnyOCRExpert (nil for custom harness inferrers).
func (m *MLToolsProvider) Expert() *anyocr.AnyOCRExpert { return m.expert }

func (m *MLToolsProvider) Name() string {
	if m.name != "" {
		return m.name
	}
	if m.expert != nil {
		return m.expert.Name()
	}
	return m.rec.Name()
}

func (m *MLToolsProvider) ModelID() string {
	if m.expert != nil {
		return m.expert.ModelID()
	}
	return m.rec.ModelID()
}

func (m *MLToolsProvider) Close() error { return nil }

func (m *MLToolsProvider) Recognize(_ context.Context, req RecognizeRequest) (*RecognizeResult, error) {
	imgPNG := req.ImagePNG
	if len(req.RawImagePNG) > 0 && visionembed.IsCleanRenderPNG(req.RawImagePNG) {
		imgPNG = req.RawImagePNG
	}
	if len(imgPNG) == 0 {
		return nil, errors.New("ocrlib(anyocr): empty ImagePNG")
	}
	if m.expert != nil {
		res, err := m.expert.RecognizePNG(imgPNG)
		if err != nil {
			return nil, err
		}
		return &RecognizeResult{
			Provider:   m.Name(),
			ModelID:    res.ModelID,
			Text:       res.Text,
			Confidence: res.Confidence,
			Vector:     res.VisualEmbedding,
			LatencyMs:  res.LatencyMs,
			Metadata:   res.Metadata,
		}, nil
	}
	res, err := m.rec.RecognizePNG(imgPNG)
	if err != nil {
		return nil, err
	}
	return &RecognizeResult{
		Provider:   res.Name,
		ModelID:    res.ModelID,
		Text:       res.Text,
		Confidence: res.Confidence,
		LatencyMs:  res.LatencyMs,
		Metadata:   res.Metadata,
	}, nil
}
