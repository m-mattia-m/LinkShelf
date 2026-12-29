package domain

import (
	"backend/internal/infrastructure/api/model"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Unit_NormalizeBlock_Text_ClearsLinkFields(t *testing.T) {
	block := &model.Link{LinkBase: model.LinkBase{Type: "text", Content: "**hi**", Title: "x", Link: "javascript:alert(1)", Color: "red"}}

	require.NoError(t, normalizeBlock(block))
	require.Equal(t, model.LinkBase{Type: "text", Content: "**hi**"}, block.LinkBase)
}

func Test_Unit_NormalizeBlock_Spacer_Line_Defaults(t *testing.T) {
	block := &model.Link{LinkBase: model.LinkBase{Type: "spacer", Color: "#ff0000", Spacer: &model.Spacer{Variant: "line"}}}

	require.NoError(t, normalizeBlock(block))
	require.Equal(t, &model.Spacer{Variant: "line", Orientation: "horizontal", LineStyle: "solid", Thickness: 1, Size: 48}, block.Spacer)
	require.Equal(t, "#ff0000", block.Color)
}

func Test_Unit_NormalizeBlock_Spacer_Empty_DropsLineSettings(t *testing.T) {
	block := &model.Link{LinkBase: model.LinkBase{Type: "spacer", Color: "#ff0000", Spacer: &model.Spacer{Variant: "empty", LineStyle: "dotted", Thickness: 4, Size: 24}}}

	require.NoError(t, normalizeBlock(block))
	require.Equal(t, &model.Spacer{Variant: "empty", Size: 24}, block.Spacer)
	require.Empty(t, block.Color)
}

func Test_Unit_NormalizeBlock_Spacer_Percent(t *testing.T) {
	block := &model.Link{LinkBase: model.LinkBase{Type: "spacer", Spacer: &model.Spacer{Variant: "line", SizeUnit: "percent", Size: 5}}}
	require.NoError(t, normalizeBlock(block))
	require.Equal(t, "percent", block.Spacer.SizeUnit)
	require.Equal(t, 5, block.Spacer.Size)

	for name, spacer := range map[string]model.Spacer{
		"over 100":     {Variant: "line", SizeUnit: "percent", Size: 101},
		"vertical":     {Variant: "line", Orientation: "vertical", SizeUnit: "percent", Size: 50},
		"empty":        {Variant: "empty", SizeUnit: "percent", Size: 50},
		"unknown unit": {Variant: "line", SizeUnit: "em", Size: 50},
	} {
		t.Run(name, func(t *testing.T) {
			block := &model.Link{LinkBase: model.LinkBase{Type: "spacer", Spacer: &spacer}}
			require.ErrorIs(t, normalizeBlock(block), ErrInvalidInput)
		})
	}
}

func Test_Unit_NormalizeBlock_Rejects(t *testing.T) {
	line := func(change func(*model.Spacer)) *model.Spacer {
		spacer := &model.Spacer{Variant: "line"}
		change(spacer)
		return spacer
	}
	for name, block := range map[string]model.LinkBase{
		"unknown type":      {Type: "video"},
		"link without url":  {Type: "link", Title: "t"},
		"empty text":        {Type: "text", Content: "  "},
		"spacer no config":  {Type: "spacer"},
		"spacer variant":    {Type: "spacer", Spacer: &model.Spacer{Variant: "wave"}},
		"spacer color":      {Type: "spacer", Color: "red;}", Spacer: &model.Spacer{Variant: "line"}},
		"spacer thickness":  {Type: "spacer", Spacer: line(func(s *model.Spacer) { s.Thickness = 99 })},
		"spacer size":       {Type: "spacer", Spacer: line(func(s *model.Spacer) { s.Size = 1000 })},
		"spacer line style": {Type: "spacer", Spacer: line(func(s *model.Spacer) { s.LineStyle = "wavy" })},
		"spacer direction":  {Type: "spacer", Spacer: line(func(s *model.Spacer) { s.Orientation = "diagonal" })},
	} {
		t.Run(name, func(t *testing.T) {
			require.ErrorIs(t, normalizeBlock(&model.Link{LinkBase: block}), ErrInvalidInput)
		})
	}
}
