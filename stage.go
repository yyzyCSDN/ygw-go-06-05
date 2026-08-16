package reportdeadline

import (
	"context"
	"fmt"
	"strings"
)

type Stage interface {
	Name() string
	Run(context.Context, Request, Document) (Document, error)
}

type TemplateStage struct{}

func (TemplateStage) Name() string { return "template" }

func (TemplateStage) Run(_ context.Context, request Request, document Document) (Document, error) {
	if strings.TrimSpace(request.Template) == "" {
		return Document{}, fmt.Errorf("template is empty")
	}
	document.Title = request.Template
	return document, nil
}

type ParameterStage struct{}

func (ParameterStage) Name() string { return "parameters" }

func (ParameterStage) Run(_ context.Context, request Request, document Document) (Document, error) {
	document.Metadata = cloneMap(request.Parameters)
	for key, value := range request.Parameters {
		document.Sections = append(document.Sections, key+": "+value)
	}
	return document, nil
}

type FooterStage struct{ Text string }

func (FooterStage) Name() string { return "footer" }

func (s FooterStage) Run(_ context.Context, _ Request, document Document) (Document, error) {
	if s.Text != "" {
		document.Sections = append(document.Sections, s.Text)
	}
	return document, nil
}
