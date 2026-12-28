package tree_sitter_gn_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_gn "github.com/tree-sitter-grammars/tree-sitter-gn/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_gn.Language())
	if language == nil {
		t.Errorf("Error loading GN (Generate Ninja) grammar")
	}
}
