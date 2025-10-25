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
