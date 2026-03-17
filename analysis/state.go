package analysis

import (
	"educationalLsp/lsp"
	"fmt"
	"regexp"
	"strings"
)

type State struct {
	// Map of files names to contents
	Documents map[string]string
}

func NewState() State {
	return State{Documents: map[string]string{}}
}

func (s *State) OpenDocument(uri, text string) {
	s.Documents[uri] = text
}

func (s *State) UpdateDocument(uri, text string) {
	s.Documents[uri] = text
}

func (s *State) Hover(id int, uri string, position lsp.Position) lsp.HoverResponse {

	document := s.Documents[uri]
	documentLines := strings.Split(document, "\n")

	return lsp.HoverResponse{
		Response: lsp.Response{
			RPC: "2.0",
			ID:  &id,
		},
		Result: lsp.HoverResult{
			Contents: fmt.Sprintf("File: %s, word: %v", uri, getWordByCharacterPos(documentLines[position.Line], position.Character)),
		},
	}
}

func getWordByCharacterPos(line string, characterPos uint) string {
	var prefixSpacePos uint
	var suffixSpacePos uint

	spacePositions := []uint{}
	startsAndEnds := regexp.MustCompile(" ").FindAllStringIndex(line, -1)
	for _, startAndEnd := range startsAndEnds {
		spacePositions = append(spacePositions, uint(startAndEnd[0]))
	}

	suffixSpacePos = uint(len(line))
	for _, pos := range spacePositions {
		if pos < characterPos && pos > prefixSpacePos {
			prefixSpacePos = pos
		}

		if pos > characterPos && pos < suffixSpacePos {
			suffixSpacePos = pos
		}
	}

	return line[prefixSpacePos:suffixSpacePos]
}

func (s *State) Definition(id int, uri string, position lsp.Position) lsp.DefinitionResponse {
	return lsp.DefinitionResponse{
		Response: lsp.Response{
			RPC: "2.0",
			ID:  &id,
		},
		Result: lsp.Location{
			URI: uri,
			Range: lsp.Range{
				Start: lsp.Position{
					Line:      position.Line - 1,
					Character: 0,
				},
				End: lsp.Position{
					Line:      position.Line - 1,
					Character: 0,
				},
			},
		},
	}
}

func (s *State) CodeAction(id int, uri string) lsp.CodeActionResponse {
	// text := s.Documents[uri]

	// actions := []lsp.CodeAction{}

	return lsp.CodeActionResponse{
		Response: lsp.Response{
			RPC: "2.0",
			ID:  &id,
		},
		Result: []lsp.CodeAction{},
	}
}
