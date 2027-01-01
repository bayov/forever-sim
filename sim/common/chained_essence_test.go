package common

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

// The cloud's reach in the sim is the one in the client's tables (tools/sources/use_items.py).
func TestChainedEssenceRadius(t *testing.T) {
	data, err := os.ReadFile("../../assets/db_inputs/forever_use_items.json")
	if err != nil {
		t.Fatal(err)
	}
	var uses struct {
		Items map[string]struct {
			Radius float64 `json:"radius"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &uses); err != nil {
		t.Fatal(err)
	}
	if got := uses.Items[strconv.Itoa(ChainedEssenceOfEranikus)].Radius; got != chainedEssenceRadius {
		t.Errorf("the client's cloud reaches %g yd, the sim's %d", got, chainedEssenceRadius)
	}
}
