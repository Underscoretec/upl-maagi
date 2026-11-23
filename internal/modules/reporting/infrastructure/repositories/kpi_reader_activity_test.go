package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaintenanceActivitySummary(t *testing.T) {
	assert.Equal(t, "Jean Dupont reported 'Leaking tap', Unit 204",
		maintenanceActivitySummary("Jean Dupont", "Leaking tap", "204", "Résidence Plateau"))
	assert.Equal(t, "Jean Dupont reported 'Broken gate', Résidence Plateau",
		maintenanceActivitySummary("Jean Dupont", "Broken gate", "", "Résidence Plateau"))
	assert.Equal(t, "Someone reported 'Leaking tap'",
		maintenanceActivitySummary("", "Leaking tap", "", ""))
}
