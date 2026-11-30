package main

import (
	"maps"
	"slices"
	"testing"
)

func TestGetModHashes(t *testing.T) {

	h, err := getHashes("leotorrez", "ZZ-Model-Importer-Assets", "PlayerCharacterData")

	t.Log(slices.Collect(maps.Keys(h)))

	t.Error(err)
}
