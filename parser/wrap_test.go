package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWrapChoice(t *testing.T) {
	require.Equal(t, "Go home", wrapChoice("Go home", 0))
	require.Equal(t, "Go home", wrapChoice("Go home", 7))
	require.Equal(t, "Go\nhome", wrapChoice("Go home", 5))
	require.Equal(t, "左へ\n進む", wrapChoice("左へ進む", 2))
	require.Equal(t, "abc\ndef", wrapChoice("abcdef", 3))
}

func TestWrappedChoiceDOT(t *testing.T) {
	g := NewGraph(RenpyGraphOptions{ShowEdgesLabels: true, EdgeWidth: 5})
	g.AddNode(Tag{}, "start")
	g.AddNode(Tag{}, "end")
	require.NoError(t, g.AddEdge(Tag{}, "start", "end", "Go home"))
	require.Contains(t, g.String(), "label=\"Go\\nhome\"")
}
